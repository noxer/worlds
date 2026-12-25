package scene

import (
	"fmt"
	"maps"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/noxer/worlds/internal/dialog"
	"github.com/noxer/worlds/internal/geom"
	"github.com/noxer/worlds/internal/world"
)

// Fog and lights (Kelmouth's chapter). Thick fog hides what is in it and
// can't be walked into; light burns it off. The pieces are objects on the
// maps:
//
//   - "fog": a rectangle of fog. With "until", it lifts for good once that
//     story flag is set.
//   - "lamp": a fog lamp. Confirm puts one of the party's flames (the item
//     "flame") in it, or takes it back. Lit, it clears the fog within its
//     "radius" (in tiles, 4.5 if not given), but not through walls. A
//     "fixed" lamp always burns.
//   - "beacon": a lighthouse's light, always burning, which throws a beam
//     three tiles wide in its "facing" until a wall stops it; confirm turns
//     it a quarter clockwise. Close round it there is never fog.
//   - "mirror": turns a beam round a corner; confirm flips it between "/"
//     and "\" (its "slash" says how it starts).
//   - "eye": a light-stone, on while a beam falls on it: a source for doors
//     like a lever (see puzzle.go).
//   - "hearth": where the flames come home: confirm offers to put
//     everything back as it was, all flames in hand.
//
// Nothing may be done that would leave whoever does it standing in fog
// ("not from here"). So every change can be undone from where it was made,
// and the party can't lock itself in. A lost fight can still leave its
// flames behind, out of reach; that is what the hearths are for, which
// stand clear of the fog.
//
// What is lit and turned is kept as story flags: "lamp.<key>",
// "beacon.<key>.<direction>" and "mirror.<key>".

const (
	flameItem    = "flame"
	lampRadius   = 4.5 // tiles a lamp clears, unless it says otherwise
	beaconRadius = 1.5 // and a beacon, close round it
	fogShift     = 24  // ticks the fog takes to come or go on screen
)

type fogBank struct {
	cells []world.Pos
	until string // the story flag that lifts it
}

type fogLamp struct {
	key        string
	pos        world.Pos
	radius     float64
	lit, fixed bool
}

type fogBeacon struct {
	key       string
	pos       world.Pos
	dir, home world.Dir
}

type fogMirror struct {
	key         string
	pos         world.Pos
	slash, home bool // "/", otherwise "\"
}

// fogState is the fog and what burns it off.
type fogState struct {
	banks   []*fogBank
	lamps   []*fogLamp
	beacons []*fogBeacon
	mirrors []*fogMirror
	hearths map[world.Pos]bool
	walls   map[world.Pos]bool // what stops light, on the maps with fog

	fogged map[world.Pos]bool // tiles in fog now
	beams  map[world.Pos]bool // tiles a beam runs along (its middle)

	wasFogged map[world.Pos]bool // before the last change, to fade from
	changedAt int64              // when that was, in ticks
}

// addFog reads one of the fog's objects; false if o is none.
func (e *Explore) addFog(o world.Object) (bool, error) {
	switch o.Type {
	case "fog", "lamp", "beacon", "mirror", "hearth":
	default:
		return false, nil
	}
	if o.Name == "" {
		return true, fmt.Errorf("%v: a %s has no name", o.Pos, o.Type)
	}
	key := string(o.Pos.Map.Template) + "/" + o.Name
	if o.Type != "fog" {
		e.w.SetBlocked(o.Pos, true)
	}
	switch o.Type {
	case "fog":
		b := &fogBank{until: o.Props.String("until")}
		for y := o.Pos.Y; y < o.Pos.Y+max(1, o.H); y++ {
			for x := o.Pos.X; x < o.Pos.X+max(1, o.W); x++ {
				b.cells = append(b.cells, world.Pos{Map: o.Pos.Map, X: x, Y: y})
			}
		}
		e.banks = append(e.banks, b)
	case "lamp":
		l := &fogLamp{key: key, pos: o.Pos, radius: lampRadius, fixed: o.Props.Bool("fixed")}
		if r := o.Props.Float("radius"); r > 0 {
			l.radius = r
		}
		l.lit = l.fixed
		e.lamps = append(e.lamps, l)
	case "beacon":
		d, ok := world.ParseDir(o.Props.String("facing"))
		if !ok {
			return true, fmt.Errorf("%v: beacon %q: which way does it face?", o.Pos, o.Name)
		}
		e.beacons = append(e.beacons, &fogBeacon{key: key, pos: o.Pos, dir: d, home: d})
	case "mirror":
		s := o.Props.Bool("slash")
		e.mirrors = append(e.mirrors, &fogMirror{key: key, pos: o.Pos, slash: s, home: s})
	case "hearth":
		if e.hearths == nil {
			e.hearths = map[world.Pos]bool{}
		}
		e.hearths[o.Pos] = true
	}
	return true, nil
}

// wireFog finds the walls on the fog's maps and lets the fog in, once every
// object has been read (and before doors are shut and water let in, which
// don't stop light).
func (e *Explore) wireFog() error {
	if len(e.banks) == 0 {
		return nil
	}
	pieces := map[world.Pos]bool{}
	for _, l := range e.lamps {
		pieces[l.pos] = true
	}
	for _, m := range e.mirrors {
		pieces[m.pos] = true
	}
	for _, b := range e.beacons {
		pieces[b.pos] = true
	}
	e.walls = map[world.Pos]bool{}
	done := map[world.MapRef]bool{}
	for _, b := range e.banks {
		m := b.cells[0].Map
		if done[m] {
			continue
		}
		done[m] = true
		w, h, _ := e.w.Size(m)
		for y := int64(0); y < h; y++ {
			for x := int64(0); x < w; x++ {
				if p := (world.Pos{Map: m, X: x, Y: y}); !pieces[p] && e.w.Solid(p) {
					e.walls[p] = true
				}
			}
		}
	}
	for h := range e.hearths {
		for _, b := range e.banks {
			for _, c := range b.cells {
				if dx, dy, ok := e.w.Delta(h, c); ok && geom.Abs(dx)+geom.Abs(dy) <= 1 {
					return fmt.Errorf("%v: a hearth has to stand clear of the fog", h)
				}
			}
		}
	}
	e.settleFog()
	return nil
}

// clockwise is d turned a quarter clockwise.
func clockwise(d world.Dir) world.Dir {
	return map[world.Dir]world.Dir{world.Up: world.Right, world.Right: world.Down, world.Down: world.Left, world.Left: world.Up}[d]
}

// reflect is the way a beam going d leaves a mirror.
func reflect(d world.Dir, slash bool) world.Dir {
	if slash { // "/"
		return map[world.Dir]world.Dir{world.Up: world.Right, world.Right: world.Up, world.Down: world.Left, world.Left: world.Down}[d]
	}
	return map[world.Dir]world.Dir{world.Up: world.Left, world.Left: world.Up, world.Down: world.Right, world.Right: world.Down}[d]
}

// shine clears the fog within r tiles of a light at p. Light spreads from
// tile to tile, onto walls but not through them.
func (e *Explore) shine(fog map[world.Pos]bool, p world.Pos, r float64) {
	seen := map[world.Pos]bool{p: true}
	for todo := []world.Pos{p}; len(todo) > 0; {
		q := todo[0]
		todo = todo[1:]
		delete(fog, q)
		if e.walls[q] {
			continue
		}
		for _, d := range world.Dirs {
			n, ok := e.w.Neighbor(q, d)
			if !ok || seen[n] {
				continue
			}
			if dx, dy, _ := e.w.Delta(p, n); float64(dx*dx+dy*dy) <= r*r {
				seen[n] = true
				todo = append(todo, n)
			}
		}
	}
}

// lightUp works out which tiles are in fog and where the beams run, as the
// lights stand.
func (e *Explore) lightUp() (fog, beams map[world.Pos]bool) {
	fog, beams = map[world.Pos]bool{}, map[world.Pos]bool{}
	for _, b := range e.banks {
		if b.until != "" && e.story.Flag(b.until) {
			continue
		}
		for _, c := range b.cells {
			fog[c] = true
		}
	}
	for _, l := range e.lamps {
		if l.lit {
			e.shine(fog, l.pos, l.radius)
		}
	}
	mirrors := map[world.Pos]*fogMirror{}
	for _, m := range e.mirrors {
		mirrors[m.pos] = m
	}
	for _, b := range e.beacons {
		e.shine(fog, b.pos, beaconRadius)
		p, d := b.pos, b.dir
		turns := map[[2]any]bool{} // mirrors passed, in case they send it round for ever
		for {
			q, ok := e.w.Neighbor(p, d)
			if !ok {
				break
			}
			p = q
			beams[p] = true
			for dy := int64(-1); dy <= 1; dy++ {
				for dx := int64(-1); dx <= 1; dx++ {
					if n, ok := e.w.Offset(p, dx, dy); ok {
						delete(fog, n)
					}
				}
			}
			if m := mirrors[p]; m != nil {
				if k := [2]any{p, d}; turns[k] {
					break
				} else {
					turns[k] = true
				}
				d = reflect(d, m.slash)
			} else if e.walls[p] {
				break
			}
		}
	}
	return fog, beams
}

// letFog makes the fog as worked out: solid where it is.
func (e *Explore) letFog(fog, beams map[world.Pos]bool) {
	for p := range e.fogged {
		if !fog[p] {
			e.w.SetBlocked(p, false)
		}
	}
	for p := range fog {
		if !e.fogged[p] {
			e.w.SetBlocked(p, true)
		}
	}
	if !maps.Equal(e.fogged, fog) {
		e.wasFogged, e.changedAt = e.fogged, ebiten.Tick()
	}
	e.fogged, e.beams = fog, beams
	for _, l := range e.lamps {
		e.w.SetTile(l.pos, world.LayerDeco, e.tiles.lamp[boolInt(l.lit)])
	}
}

// settleFog brings the fog into line with the lights and the story.
func (e *Explore) settleFog() {
	if len(e.banks) > 0 {
		e.letFog(e.lightUp())
	}
}

// relight changes the lights with do, unless that would leave the leader in
// the fog: then undo takes it back, and relight reports false. Members left
// in the fog gather round the leader.
func (e *Explore) relight(do, undo func()) bool {
	do()
	fog, beams := e.lightUp()
	leader := e.party.Leader()
	if fog[leader.Pos] {
		undo()
		e.sfx("refuse")
		e.say("Not from here: the fog would close over you. Stand in another light first.")
		return false
	}
	for _, m := range e.party.Members {
		if fog[m.Pos] {
			e.party.PlaceAll(leader.Pos, leader.Facing)
			break
		}
	}
	e.letFog(fog, beams)
	return true
}

func (e *Explore) lampAt(p world.Pos) *fogLamp {
	for _, l := range e.lamps {
		if l.pos == p {
			return l
		}
	}
	return nil
}

// isLight reports whether p holds a piece of the fog's to press: a lamp, a
// beacon, a mirror or a hearth.
func (e *Explore) isLight(p world.Pos) bool {
	if e.lampAt(p) != nil || e.hearths[p] {
		return true
	}
	for _, b := range e.beacons {
		if b.pos == p {
			return true
		}
	}
	for _, m := range e.mirrors {
		if m.pos == p {
			return true
		}
	}
	return false
}

// flamesLeft says how many flames are in hand.
func (e *Explore) flamesLeft() string {
	switch n := e.story.Count(flameItem); n {
	case 0:
		return "That was your last flame."
	case 1:
		return "One flame left in hand."
	case 2:
		return "Two flames in hand."
	case 3:
		return "Three flames in hand."
	default:
		return fmt.Sprintf("%d flames in hand.", n)
	}
}

// useLamp lights a lamp, or takes its flame back.
func (e *Explore) useLamp(l *fogLamp) {
	switch {
	case l.fixed:
		e.say("This lamp has burned here longer than anyone remembers. Its flame won't come away.")
	case l.lit:
		if !e.relight(func() { l.lit = false }, func() { l.lit = true }) {
			return
		}
		e.story.SetFlag("lamp."+l.key, false)
		e.story.Give(flameItem, 1)
		e.sfx("back")
		e.tell("You take the flame back, and the fog rolls in where it burned. " + e.flamesLeft())
	case e.story.Count(flameItem) == 0:
		e.sfx("refuse")
		text := "A fog lamp, cold. You have no flame to put in it."
		for _, o := range e.lamps {
			if o.lit && !o.fixed { // they may be a boat ride away
				text += " A flame hearth would call back those you left burning."
				break
			}
		}
		e.say(text)
	default:
		l.lit = true
		e.settleFog()
		e.story.Take(flameItem, 1)
		e.story.SetFlag("lamp."+l.key, true)
		e.sfx("flame")
		e.tell("The flame takes, and the fog shrinks back from it. " + e.flamesLeft())
	}
}

// useLight works the lamp, beacon, mirror or hearth at p; it reports
// whether there was one.
func (e *Explore) useLight(ctx *Context, p world.Pos) bool {
	if l := e.lampAt(p); l != nil {
		e.useLamp(l)
		return true
	}
	for _, b := range e.beacons {
		if b.pos == p {
			was := b.dir
			if e.relight(func() { b.dir = clockwise(was) }, func() { b.dir = was }) {
				e.story.SetFlag(beaconFlag(b, was), false)
				e.story.SetFlag(beaconFlag(b, b.dir), true)
				e.sfx("lever")
				e.say("The great lamp grinds round a quarter turn. Its beam swings across the fog.")
			}
			return true
		}
	}
	for _, m := range e.mirrors {
		if m.pos == p {
			flip := func() { m.slash = !m.slash }
			if e.relight(flip, flip) {
				e.story.SetFlag("mirror."+m.key, m.slash != m.home)
				e.sfx("lever")
				e.tell("The mirror tips over on its frame.")
			}
			return true
		}
	}
	if e.hearths[p] {
		e.notice = nil
		e.converse(ctx, &dialog.Dialog{ID: "hearth", Start: "main", Nodes: map[string]*dialog.Node{
			"main": {Speaker: "The flame hearth", Lines: []string{"A bowl of white ash that never quite goes cold. Flames find their way back to it, if they're called."},
				Choices: []dialog.Choice{{Text: "Call the flames home, and start over.", Do: "flames_home"}, {Text: "Leave it."}}},
		}})
		return true
	}
	return false
}

func beaconFlag(b *fogBeacon, d world.Dir) string { return "beacon." + b.key + "." + d.String() }

// flamesHome puts the lamps out, every flame in the party's hands, and this
// map's beams and mirrors back as they started. Other maps' stay: one may
// light the way out of here. Only for places clear of the fog.
func (e *Explore) flamesHome() {
	here := e.party.Leader().Pos.Map
	n := 0
	for _, l := range e.lamps {
		if l.lit && !l.fixed {
			l.lit = false
			n++
			e.story.SetFlag("lamp."+l.key, false)
		}
	}
	for _, b := range e.beacons {
		if b.pos.Map != here {
			continue
		}
		e.story.SetFlag(beaconFlag(b, b.dir), false)
		b.dir = b.home
	}
	for _, m := range e.mirrors {
		if m.pos.Map != here {
			continue
		}
		e.story.SetFlag("mirror."+m.key, false)
		m.slash = m.home
	}
	if n > 0 {
		e.story.Give(flameItem, n)
	}
	leader := e.party.Leader()
	e.party.PlaceAll(leader.Pos, leader.Facing) // nobody left behind in it
	e.settleFog()
	e.sfx("flame")
	e.say(fmt.Sprintf("The flames come home. You have %d. Out in the fog, the lights are as you first found them.", e.story.Count(flameItem)))
}

// outOfFog leads the party to the nearest clear ground, should it ever
// stand in the fog, where it couldn't take a step.
func (e *Explore) outOfFog() {
	from := e.party.Leader().Pos
	if !e.fogged[from] {
		return
	}
	queue, seen := []world.Pos{from}, map[world.Pos]bool{from: true}
	for i := 0; i < len(queue); i++ {
		p := queue[i]
		if !e.fogged[p] && e.w.WarpAt(p) == nil && e.w.Terrain(p) == world.Land && e.canArrive(p) {
			e.cancelPath()
			e.party.PlaceAll(p, e.party.Leader().Facing)
			e.say("You feel your way through the fog, hand in hand, until there is light again.")
			return
		}
		for _, d := range world.Dirs {
			if q, ok := e.w.Neighbor(p, d); ok && !seen[q] {
				seen[q] = true
				queue = append(queue, q)
			}
		}
	}
}

// restoreFog sets the lights as the story has them (after loading).
func (e *Explore) restoreFog() {
	for _, l := range e.lamps {
		l.lit = l.fixed || e.story.Flag("lamp."+l.key)
	}
	for _, b := range e.beacons {
		b.dir = b.home
		for _, d := range world.Dirs {
			if e.story.Flag(beaconFlag(b, d)) {
				b.dir = d
			}
		}
	}
	for _, m := range e.mirrors {
		m.slash = m.home != e.story.Flag("mirror."+m.key)
	}
	e.settleFog()
}

// fogBump says what stands in the way at p, if it is the fog or one of its
// lights; it reports whether it was.
func (e *Explore) fogBump(p world.Pos) bool {
	if l := e.lampAt(p); l != nil {
		switch {
		case l.fixed:
			e.say("A lamp that never goes out.")
		case l.lit:
			e.say("A fog lamp, burning. Press to take the flame back.")
		default:
			e.say("A cold fog lamp. Press to put a flame in it.")
		}
		return true
	}
	if e.hearths[p] {
		e.say("A flame hearth. Press to call your flames home.")
		return true
	}
	for _, b := range e.beacons {
		if b.pos == p {
			e.say("A great lamp on a turning frame. Press to turn it.")
			return true
		}
	}
	for _, m := range e.mirrors {
		if m.pos == p {
			e.say("A tall mirror on a pivot. Press to tip it.")
			return true
		}
	}
	if e.fogged[p] {
		e.say("Fog, thick as wool. A step into it and you'd not know up from down. Only light will shift it.")
		return true
	}
	return false
}

// drawFog draws the fog over the map m into dst (the camera at camX, camY),
// thinning out at its edges, with the shapes of the lights in it showing
// through; it reports whether there was any.
func (e *Explore) drawFog(dst *ebiten.Image, m world.MapRef) bool {
	since := float64(ebiten.Tick()-e.changedAt) / fogShift
	if len(e.fogged) == 0 && since >= 1 {
		return false
	}
	// How thick the fog is at p, 0..1.
	thick := func(p world.Pos) float64 {
		now, was := float64(boolInt(e.fogged[p])), float64(boolInt(e.wasFogged[p]))
		return was + (now-was)*min(1, since)
	}
	sets, ms := e.w.Tilesets(), animationClock()
	sw, sh := int64(dst.Bounds().Dx()), int64(dst.Bounds().Dy())
	any := false
	put := func(t world.Tile, tx, ty int64, a float32) {
		img := e.sheets.Tile(sets.Get(t.Set()).Name, t.Index())
		if img == nil {
			return
		}
		op := &ebiten.DrawImageOptions{}
		op.GeoM.Translate(float64(tx*tile-e.camX), float64(ty*tile-e.camY))
		op.ColorScale.ScaleAlpha(a)
		dst.DrawImage(img, op)
	}
	// The fog's edge on clear ground at p, as it was or is.
	edge := func(fog map[world.Pos]bool, p world.Pos) int {
		return world.EdgeMask(func(dx, dy int64) bool {
			n, ok := e.w.Normalize(world.Pos{Map: p.Map, X: p.X + dx, Y: p.Y + dy})
			return ok && fog[n]
		})
	}
	for ty := geom.FloorDiv(e.camY, tile); ty <= geom.FloorDiv(e.camY+sh-1, tile); ty++ {
		for tx := geom.FloorDiv(e.camX, tile); tx <= geom.FloorDiv(e.camX+sw-1, tile); tx++ {
			p, ok := e.w.Normalize(world.Pos{Map: m, X: tx, Y: ty})
			if !ok {
				continue
			}
			a := thick(p)
			if a > 0 {
				put(sets.Frame(e.tiles.fog, ms, p.X, p.Y), tx, ty, float32(a))
				any = true
			}
			// It billows in over the clear ground next to it.
			was, now := 0, 0
			if !e.wasFogged[p] {
				was = edge(e.wasFogged, p)
			}
			if !e.fogged[p] {
				now = edge(e.fogged, p)
			}
			share := min(1, since)
			if was == now {
				share = 1
			}
			for _, l := range []struct {
				mask  int
				alpha float64
			}{{was, 1 - share}, {now, share}} {
				if l.mask != 0 && l.alpha > 0 {
					put(sets.Frame(e.tiles.fogEdge[l.mask], ms, p.X, p.Y), tx, ty, float32(l.alpha))
					any = true
				}
			}
		}
	}
	if !any {
		return false
	}
	for _, l := range e.lamps {
		if l.pos.Map == m && e.fogged[l.pos] {
			put(e.tiles.lamp[boolInt(l.lit)], l.pos.X, l.pos.Y, 0.5)
		}
	}
	for _, k := range e.mirrors {
		if k.pos.Map == m && e.fogged[k.pos] {
			put(e.tiles.mirror[boolInt(k.slash)], k.pos.X, k.pos.Y, 0.5)
		}
	}
	return true
}

// fogDrawables are the beacons and mirrors on map m, to draw among the
// actors.
func (e *Explore) fogDrawables(m world.MapRef, alpha float64) []drawable {
	cx, cy := e.cameraAt(alpha)
	var out []drawable
	add := func(p world.Pos, t world.Tile) {
		if p.Map != m {
			return
		}
		x, y := e.screenAt(m, float64(p.X*tile), float64(p.Y*tile), cx, cy)
		if !e.offscreen(x, y) {
			out = append(out, drawable{img: e.sheets.Tile(sheetWorlds, t.Index()), x: x, y: y})
		}
	}
	for _, b := range e.beacons {
		add(b.pos, e.tiles.beacon[b.dir])
	}
	for _, k := range e.mirrors {
		add(k.pos, e.tiles.mirror[boolInt(k.slash)])
	}
	return out
}

// beamLights are the lights along the beams on map m, for the light map.
func (e *Explore) beamLights(m world.MapRef) []lightSpot {
	var out []lightSpot
	add := func(p world.Pos, r float64) {
		if p.Map == m {
			out = append(out, lightSpot{x: float64(p.X*tile - e.camX + tile/2), y: float64(p.Y*tile - e.camY + tile/2),
				Light: world.Light{Radius: r, R: 1, G: 0.95, B: 0.75}})
		}
	}
	for p := range e.beams {
		add(p, 2)
	}
	for _, b := range e.beacons {
		add(b.pos, 2.5)
	}
	return out
}
