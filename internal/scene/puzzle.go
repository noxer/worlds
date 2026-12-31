package scene

import (
	"fmt"
	"sort"
	"strings"

	"github.com/noxer/worlds/internal/world"
)

// Puzzle pieces are objects on the maps, wired up by name in Tiled:
//
//   - "lever": confirm while facing it to pull it, on or off. Its "target"
//     names the doors it works (comma-separated, on the same map).
//   - "plate": a pressure plate, pressed while a block or a party member
//     stands on it; "target" as for a lever.
//   - "block": a crate the party pushes a tile by walking into it, if the
//     tile beyond is free floor. A crate pushed into a corner can't come
//     out, so when the party leaves a map, its crates go back to where
//     they started, unless they rest on a plate.
//   - "door": shut until every lever and plate wired to it is on (or any
//     one of them, with the property "mode" set to "any"). It doesn't shut
//     on anyone standing in it.
//   - "lock": a locked door, opened by confirming while facing it with the
//     item named by its property "key" (used up, unless "keep" is true);
//     it stays open.
//   - "eye": a light-stone, on while a beam falls on it (see fog.go);
//     "target" as for a lever.
//   - "peal": carved bells that wake to a tune (see bells.go); "target" as
//     for a lever.
//
// Levers, blocks, shut doors and locks are solid. A lever's position is
// kept as the story flag "lever.<map>/<name>", an open lock as
// "unlocked.<map>/<name>", so dialogs and quests can ask about them;
// blocks moved are kept in the save.

type pieceKind uint8

const (
	pzLever pieceKind = iota
	pzPlate
	pzBlock
	pzDoor
	pzLock
	pzEye
	pzPeal
)

var pieceKinds = map[string]pieceKind{"lever": pzLever, "plate": pzPlate, "block": pzBlock, "door": pzDoor, "lock": pzLock, "eye": pzEye, "peal": pzPeal}

// piece is a puzzle piece.
type piece struct {
	key       string // "<map>/<name>", unique
	kind      pieceKind
	pos, home world.Pos // where it is, and where it started (blocks move)
	targets   []string  // lever, plate: the keys of its doors
	any       bool      // door: opens when any one of its sources is on
	sources   []*piece  // door: the levers and plates wired to it
	on        bool      // lever pulled, plate pressed, door or lock open
	keyItem   string    // lock: the item that opens it
	keep      bool      // lock: the key isn't used up
	tune      []string  // peal: the tones that wake it
	flag      string    // peal: a story flag it sets ("": none)
	text      string    // peal: what is said as it wakes ("": the usual)
}

// puzzles are all the pieces in the world.
type puzzles struct {
	all   []*piece
	byKey map[string]*piece
}

// addPiece reads a puzzle object; false if o isn't one.
func (e *Explore) addPiece(o world.Object) (bool, error) {
	kind, ok := pieceKinds[o.Type]
	if !ok {
		return false, nil
	}
	if e.puzzle.byKey == nil {
		e.puzzle.byKey = map[string]*piece{}
	}
	key := string(o.Pos.Map.Template) + "/" + o.Name
	if o.Pos.Map.IsMain() {
		key = "main/" + o.Name
	}
	if o.Name == "" {
		return true, fmt.Errorf("%v: a %s has no name", o.Pos, o.Type)
	}
	if _, dup := e.puzzle.byKey[key]; dup {
		return true, fmt.Errorf("%v: two puzzle pieces are called %q", o.Pos, o.Name)
	}
	p := &piece{key: key, kind: kind, pos: o.Pos, home: o.Pos, any: o.Props.String("mode") == "any",
		keyItem: o.Props.String("key"), keep: o.Props.Bool("keep")}
	if kind == pzLock && p.keyItem == "" {
		return true, fmt.Errorf("%v: lock %q has no key", o.Pos, o.Name)
	}
	if kind == pzPeal {
		var err error
		if p.tune, err = readTune(o.Props.String("tune")); err != nil {
			return true, fmt.Errorf("%v: peal %q: %w", o.Pos, o.Name, err)
		}
		p.flag, p.text = o.Props.String("flag"), o.Props.String("text")
	}
	prefix := key[:strings.LastIndex(key, "/")+1]
	for _, t := range strings.Split(o.Props.String("target"), ",") {
		if t = strings.TrimSpace(t); t != "" {
			p.targets = append(p.targets, prefix+t)
		}
	}
	if (kind == pzLever || kind == pzPlate || kind == pzEye || kind == pzPeal && p.flag == "") && len(p.targets) == 0 {
		return true, fmt.Errorf("%v: %s %q has no target", o.Pos, o.Type, o.Name)
	}
	e.puzzle.all = append(e.puzzle.all, p)
	e.puzzle.byKey[key] = p
	return true, nil
}

// wirePuzzles connects levers and plates to their doors and blocks the
// solid pieces, once every object has been read.
func (e *Explore) wirePuzzles() error {
	for _, p := range e.puzzle.all {
		for _, t := range p.targets {
			d, ok := e.puzzle.byKey[t]
			if !ok || d.kind != pzDoor {
				return fmt.Errorf("%s: target %q is not a door on its map", p.key, t)
			}
			d.sources = append(d.sources, p)
		}
	}
	for _, p := range e.puzzle.all {
		if p.kind == pzDoor && len(p.sources) == 0 {
			return fmt.Errorf("%s: no lever, plate, eye or peal opens this door", p.key)
		}
		if p.kind != pzPlate {
			e.w.SetBlocked(p.pos, true) // doors start shut
		}
	}
	return nil
}

// pieceAt returns the piece of a kind on tile p, if any.
func (e *Explore) pieceAt(p world.Pos, kind pieceKind) *piece {
	for _, q := range e.puzzle.all {
		if q.kind == kind && q.pos == p {
			return q
		}
	}
	return nil
}

// leverFlag is the story flag of a lever pulled.
func leverFlag(l *piece) string { return "lever." + l.key }

// pullLever turns a lever over.
func (e *Explore) pullLever(l *piece) {
	l.on = !l.on
	e.story.SetFlag(leverFlag(l), l.on)
	e.updatePuzzles()
	e.sfx("lever")
	for _, t := range l.targets {
		if d := e.puzzle.byKey[t]; l.on && !d.on {
			e.tell("Clunk. Something else still holds the door.")
			return
		}
	}
	e.tell("Clunk.")
}

// unlockFlag is the story flag of a lock opened.
func unlockFlag(l *piece) string { return "unlocked." + l.key }

// tryLock opens a lock if the party has its key, or says what it needs.
func (e *Explore) tryLock(l *piece) {
	if l.on {
		return
	}
	name := e.itemName(l.keyItem)
	if e.story.Count(l.keyItem) == 0 {
		e.sfx("refuse")
		e.say("Locked. It needs " + name + ".")
		return
	}
	if !l.keep {
		e.story.Take(l.keyItem, 1)
	}
	e.openLock(l)
	e.sfx("unlock")
	e.say("The key turns. (" + capitalize(name) + ")")
}

func (e *Explore) openLock(l *piece) {
	l.on = true
	e.story.SetFlag(unlockFlag(l), true)
	e.w.SetBlocked(l.pos, false)
}

// pushBlock moves a block a tile in direction d, if the tile beyond is free
// floor; it reports whether it did. A block on a plate stays there if it
// couldn't be pushed back: one step too many would undo it for good.
func (e *Explore) pushBlock(b *piece, d world.Dir) bool {
	to, ok := e.w.Neighbor(b.pos, d)
	if !ok || e.w.Solid(to) || e.w.Terrain(to) != world.Land || e.npcAt(to) != nil || e.party.Occupies(to) ||
		e.w.WarpAt(to) != nil {
		return false
	}
	from := b.pos
	e.moveBlock(b, to)
	if e.pieceAt(from, pzPlate) != nil && e.wedged(b) {
		e.moveBlock(b, from)
		return false
	}
	e.sfx("crate")
	return true
}

func (e *Explore) moveBlock(b *piece, to world.Pos) {
	e.w.SetBlocked(b.pos, false)
	b.pos = to
	e.w.SetBlocked(b.pos, true)
}

// occupied reports whether someone stands on p (a member of the party, or
// an NPC).
func (e *Explore) occupied(p world.Pos) bool {
	if e.npcAt(p) != nil {
		return true
	}
	for _, m := range e.party.Members {
		if m.Pos == p {
			return true
		}
	}
	return false
}

// updatePuzzles presses the plates that bear something and opens or shuts
// the doors to match.
func (e *Explore) updatePuzzles() {
	for _, p := range e.puzzle.all {
		if p.kind == pzEye {
			p.on = e.beams[p.pos]
		}
		if p.kind != pzPlate {
			continue
		}
		p.on = e.pieceAt(p.pos, pzBlock) != nil
		for _, m := range e.party.Members {
			p.on = p.on || m.Pos == p.pos
		}
	}
	for _, d := range e.puzzle.all {
		if d.kind != pzDoor {
			continue
		}
		open := !d.any
		for _, s := range d.sources {
			if d.any {
				open = open || s.on
			} else {
				open = open && s.on
			}
		}
		switch {
		case open && !d.on:
			d.on = true
			e.w.SetBlocked(d.pos, false)
		case !open && d.on && !e.occupied(d.pos):
			d.on = false
			e.w.SetBlocked(d.pos, true)
		}
	}
}

// wedged reports whether a block can no longer be pushed onto any plate of
// its map (pushed into a corner, or along a wall away from them). Each push
// needs room beyond the block and somewhere to stand behind it; people in
// the way are left aside, as they move. A map without plates has nothing
// to wedge.
func (e *Explore) wedged(b *piece) bool {
	plates := map[world.Pos]bool{}
	for _, q := range e.puzzle.all {
		if q.kind == pzPlate && q.pos.Map == b.pos.Map {
			plates[q.pos] = true
		}
	}
	if len(plates) == 0 {
		return false
	}
	floor := func(p world.Pos) bool {
		// The block's own tile is solid only because of the block.
		// A flooded walkway will be floor again when let down.
		return (p == b.pos || !e.w.Solid(p) && e.w.Terrain(p) == world.Land || e.isWalkway(p)) && e.w.WarpAt(p) == nil
	}
	seen := map[world.Pos]bool{b.pos: true}
	queue := []world.Pos{b.pos}
	for len(queue) > 0 && len(seen) < 1024 {
		at := queue[0]
		queue = queue[1:]
		if plates[at] {
			return false
		}
		for _, d := range world.Dirs {
			to, ok1 := e.w.Neighbor(at, d)
			from, ok2 := e.w.Neighbor(at, d.Opposite())
			if ok1 && ok2 && !seen[to] && floor(to) && floor(from) {
				seen[to] = true
				queue = append(queue, to)
			}
		}
	}
	return len(seen) < 1024 // searched it all and found no plate
}

// puzzleBump says what a piece is when the party walks into it; it reports
// whether there was one.
func (e *Explore) puzzleBump(p world.Pos) bool {
	switch {
	case e.pieceAt(p, pzLever) != nil:
		e.say("A lever. Press to pull it.")
	case e.pieceAt(p, pzEye) != nil:
		e.say(map[bool]string{false: "A dull glass eye set in the stone. It seems to be waiting for light.", true: "The glass eye blazes in the beam."}[e.pieceAt(p, pzEye).on])
	case e.pieceAt(p, pzPeal) != nil:
		if q := e.pieceAt(p, pzPeal); q.on {
			e.say("The carved bells glow. They have heard what they wanted to hear.")
		} else {
			e.say(fmt.Sprintf("Small bells are carved in the stone, %d in a row, worn smooth. They seem to be listening.", len(q.tune)))
		}
	case e.pieceAt(p, pzBlock) != nil:
		if e.pieceAt(p, pzPlate) != nil {
			e.say("It sits fast on the plate under it.")
		} else if e.wedged(e.pieceAt(p, pzBlock)) {
			e.say("It's wedged fast and won't get anywhere useful now. Leave, and it'll be back where it was.")
		} else {
			e.say("It won't budge that way.")
		}
	case e.pieceAt(p, pzDoor) != nil:
		e.say("The door is shut fast. There's no keyhole.")
	case e.pieceAt(p, pzLock) != nil:
		if l := e.pieceAt(p, pzLock); e.story.Count(l.keyItem) > 0 {
			e.say("Locked, but you have the key. Press to unlock it.")
		} else {
			e.say("Locked. Press to try it.")
		}
	case e.sluiceAt(p) != nil:
		e.say("A sluice wheel. Press to turn it.")
	case e.pickupAt(p) != nil:
		e.say("Press to take a look.")
	default:
		return false
	}
	return true
}

// puzzleDrawables are the pieces on map m to draw, relative to the camera
// at alpha.
func (e *Explore) puzzleDrawables(m world.MapRef, alpha float64) []drawable {
	cx, cy := e.cameraAt(alpha)
	var out []drawable
	for _, s := range e.sluices {
		if s.pos.Map != m {
			continue
		}
		x, y := e.screenAt(m, float64(s.pos.X*tile), float64(s.pos.Y*tile), cx, cy)
		if e.offscreen(x, y) {
			continue
		}
		if img, ok := e.vehicleTile(map[bool]string{false: "sluice", true: "sluice turned"}[s.basin.drained]); ok {
			out = append(out, drawable{img: img, x: x, y: y})
		}
	}
	for _, p := range e.puzzle.all {
		if p.pos.Map != m {
			continue
		}
		name, priority := "", 0
		switch p.kind {
		case pzLever:
			name = map[bool]string{false: "lever off", true: "lever on"}[p.on]
		case pzPlate:
			name, priority = map[bool]string{false: "plate", true: "plate down"}[p.on], -1000 // under whoever stands on it
		case pzEye:
			name = map[bool]string{false: "eye", true: "eye lit"}[p.on]
		case pzPeal:
			name = map[bool]string{false: "peal", true: "peal awake"}[p.on]
		case pzBlock:
			name = "block"
		case pzDoor, pzLock:
			name, priority = map[bool]string{false: "door closed", true: "door open"}[p.on], -1000
		}
		x, y := e.screenAt(m, float64(p.pos.X*tile), float64(p.pos.Y*tile), cx, cy)
		if e.offscreen(x, y) {
			continue
		}
		if img, ok := e.vehicleTile(name); ok {
			out = append(out, drawable{img: img, x: x, y: y, priority: priority})
		}
	}
	return out
}

// resetBlocks puts the crates of map m back where they started, except
// those on a plate (the party has left the map: a crate stuck in a corner
// gets another go).
func (e *Explore) resetBlocks(m world.MapRef) {
	for _, p := range e.puzzle.all {
		if p.kind == pzBlock && p.pos.Map == m && p.pos != p.home && e.pieceAt(p.pos, pzPlate) == nil {
			e.moveBlock(p, p.home)
		}
	}
	e.updatePuzzles()
}

// Saving: the blocks moved; levers and peals are story flags.

// puzzleBlocks returns the blocks away from where they started, by key.
func (e *Explore) puzzleBlocks() map[string][2]int64 {
	var out map[string][2]int64
	for _, p := range e.puzzle.all {
		if p.kind == pzBlock && p.pos != p.home {
			if out == nil {
				out = map[string][2]int64{}
			}
			out[p.key] = [2]int64{p.pos.X, p.pos.Y}
		}
	}
	return out
}

// restorePuzzles puts the pieces as a save has them: levers by their
// flags (the story must be restored first), blocks where they were.
func (e *Explore) restorePuzzles(blocks map[string][2]int64) {
	e.rung, e.playing = nil, nil
	keys := make([]string, 0, len(e.puzzle.byKey))
	for k := range e.puzzle.byKey {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		p := e.puzzle.byKey[k]
		switch p.kind {
		case pzLever:
			p.on = e.story.Flag(leverFlag(p))
		case pzPeal:
			p.on = e.story.Flag(pealFlag(p))
		case pzLock:
			// Only on a change: blocks are counted, and a door blocked twice
			// would stay shut for good.
			if on := e.story.Flag(unlockFlag(p)); on != p.on {
				p.on = on
				e.w.SetBlocked(p.pos, !on)
			}
		case pzBlock:
			to := p.home
			if xy, ok := blocks[k]; ok {
				to.X, to.Y = xy[0], xy[1]
			}
			e.moveBlock(p, to)
		}
	}
	e.updatePuzzles()
}
