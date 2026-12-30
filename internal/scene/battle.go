package scene

import (
	"fmt"
	"image"
	"image/color"
	"maps"
	"slices"
	"sort"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/noxer/worlds/internal/combat"
	"github.com/noxer/worlds/internal/entity"
	"github.com/noxer/worlds/internal/geom"
	"github.com/noxer/worlds/internal/gfx"
	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/world"
)

// A fight happens where the party stands, on the map it is exploring: the
// Battle scene goes on top of the exploration scene (which stands still
// and keeps drawing the world), takes the party's members and the enemies
// near by as combatants (package combat holds the rules), and plays turns
// until one side is down.
//
// Enemies are NPCs with an "enemy" property (their kind in combat.yaml).
// They are in plain sight on the map; a fight starts when one sees the
// party (sightTiles, with a line of sight) or the party walks into one.
//
// On the party's turns: arrows move a cursor over the tiles, Menu cycles
// the action (move, the member's abilities, end the turn), Confirm does
// it on the cursor's tile; a tap on a tile does the same there, a tap on
// the action bar picks an action. Moving onto an enemy with the cursor
// while "Move" is picked uses the first ability that can reach it.

const (
	sightTiles    = 5  // an enemy this near (in steps) with a line of sight starts a fight
	battleRadius  = 10 // enemies this near the one that started it join the fight
	battleStep    = 8  // ticks per tile walked in a fight
	battlePause   = 24 // ticks after an ability, to read what happened
	popupTicks    = 50
	cursorRepeat  = 8 // ticks between cursor steps while a direction is held
	battleButtonW = 8
)

// lookOut starts a fight if an enemy sees the party.
func (e *Explore) lookOut() {
	if e.calm > 0 {
		return
	}
	if e.combat == nil || e.pendingBattle != nil || e.ride != nil {
		return
	}
	l := e.party.Leader()
	board := battleBoard{e: e}
	for _, n := range e.npcs {
		if !n.active || n.enemy == "" || n.busy || n.Pos.Map != l.Pos.Map || e.fogged[n.Pos] {
			continue
		}
		dx, dy, ok := e.w.Delta(n.Pos, l.Pos)
		if !ok || geom.Abs(dx)+geom.Abs(dy) > sightTiles || !combat.Sight(board, n.Pos, l.Pos) {
			continue
		}
		e.pendingBattle = n
		return
	}
}

// battleBoard is the map a fight stands on, for the rules.
type battleBoard struct {
	e      *Explore
	others map[world.Pos]bool // bystanders' tiles: nobody stands there
}

func (b battleBoard) Offset(p world.Pos, dx, dy int64) (world.Pos, bool) {
	return b.e.w.Offset(p, dx, dy)
}

func (b battleBoard) Delta(p, q world.Pos) (int64, int64) {
	dx, dy, _ := b.e.w.Delta(p, q)
	return dx, dy
}

func (b battleBoard) Walkable(p world.Pos) bool {
	return !b.e.w.Solid(p) && b.e.w.Terrain(p) == world.Land && !b.others[p]
}

func (b battleBoard) Opaque(p world.Pos) bool { return b.e.w.Solid(p) }

// Battle is a fight on the map.
type Battle struct {
	hinted [2]int // what the first hint was shown at: move and action points left
	e      *Explore
	f      *combat.Fight
	rules  *combat.Rules
	actors []*entity.Actor // by combatant ID
	foes   []*NPC          // by combatant ID; nil for the party's members
	auto   bool            // the AI plays the party's turns too (debug: J)

	cursor world.Pos
	action int  // index into actions(): what Confirm does
	items  bool // the bar shows the items to use instead of the abilities
	hold   int  // ticks a direction has been held, for the cursor's repeat

	walker *entity.Actor // someone walking a path
	path   []world.Pos
	pause  int // ticks to wait before going on
	popups []battlePopup
	log    string
	done   bool // the outcome has been shown and acknowledged
	ctx    *Context
	w, h   int
}

type battlePopup struct {
	text  string
	at    world.Pos
	ticks int
	col   color.Color
}

// battleAction is an entry of the action bar.
type battleAction struct {
	label   string
	ability combat.AbilityID // "" for move and end
	end     bool
	item    string // the id of an item to use
	bag     bool   // opens the items
	back    bool   // closes them
	run     bool   // runs away
}

// hintFlag, with 1 or 2, is set when the first fight's hints were shown.
const hintFlag = "hint.fight"

// newBattle starts a fight with the enemy n and its neighbours; nil if
// there are no rules or nowhere to stand.
func newBattle(e *Explore, n *NPC) *Battle {
	if e.combat == nil || n.enemy == "" || !n.active {
		return nil
	}
	b := &Battle{e: e, rules: e.combat}
	board := battleBoard{e: e, others: map[world.Pos]bool{}}
	var cs []combat.Combatant
	taken := map[world.Pos]bool{}
	// The enemies: the one that started it and those near it that can
	// walk to it (not those behind a wall).
	near := e.openGround(n.Pos, 2*battleRadius)
	for _, m := range e.npcs {
		if !m.active || m.Pos.Map != n.Pos.Map {
			continue
		}
		dx, dy, _ := e.w.Delta(n.Pos, m.Pos)
		if m.enemy == "" || max(geom.Abs(dx), geom.Abs(dy)) > battleRadius || !near[m.Pos] {
			if max(geom.Abs(dx), geom.Abs(dy)) <= 2*battleRadius {
				board.others[m.Pos] = true // a bystander
			}
			continue
		}
		name := strings.ReplaceAll(strings.ToUpper(m.enemy[:1])+m.enemy[1:], "_", " ")
		if m.title != "" {
			name = m.title
		}
		c := e.combat.Combatant(m.enemy, name, combat.Enemy)
		c.Pos = m.Pos
		c.HP -= (c.HP*e.scars(m)*scarQ + 99) / 100
		taken[m.Pos] = true
		cs = append(cs, c)
		b.actors, b.foes = append(b.actors, &m.Actor), append(b.foes, m)
	}
	// The party gathers round its leader (rather than staying strung out
	// in its marching line): the leader where it stands, the others on the
	// free tiles nearest to it, those towards the enemy first.
	e.riding = false
	spots, ok := b.deploy(board, taken, e.party.Leader().Pos, n.Pos, len(e.party.Members))
	if !ok {
		return nil
	}
	for i, m := range e.party.Members {
		p := spots[i]
		taken[p] = true
		m.Place(p, m.Facing)
		c := e.member(m.Name)
		c.Pos = p
		c.HP, _ = e.hp(m.Name) // wounds carry over
		cs = append(cs, c)
		b.actors, b.foes = append(b.actors, m), append(b.foes, nil)
	}
	b.f = combat.New(e.combat, board, e.w.Seed^uint64(e.clock.Ticks()), cs)
	// The camera stays on the middle of the fight.
	var sx, sy int64
	for _, c := range cs {
		dx, dy, _ := e.w.Delta(n.Pos, c.Pos)
		sx, sy = sx+dx, sy+dy
	}
	if mid, ok := e.w.Offset(n.Pos, sx/int64(len(cs)), sy/int64(len(cs))); ok {
		e.camLock = &mid
	}
	e.camBottom, e.camTop = 0, 0
	e.notice = nil
	b.log = "A fight!"
	e.tune("fight")
	for _, c := range cs {
		if c.Team == combat.Enemy && e.combat.Combatants[c.Kind].Boss {
			e.tune("boss")
		}
	}
	b.startTurn()
	return b
}

// openGround returns the tiles within steps of p over open ground (people
// left aside: they move).
func (e *Explore) openGround(p world.Pos, steps int) map[world.Pos]bool {
	seen := map[world.Pos]bool{p: true}
	frontier := []world.Pos{p}
	for k := 0; k < steps && len(frontier) > 0; k++ {
		var next []world.Pos
		for _, q := range frontier {
			for _, d := range world.Dirs {
				r, ok := e.w.Neighbor(q, d)
				if !ok || seen[r] || e.w.Solid(r) || e.w.Terrain(r) != world.Land {
					continue
				}
				seen[r] = true
				next = append(next, r)
			}
		}
		frontier = next
	}
	return seen
}

// deploy returns n tiles for the party round its leader at p: the nearest
// free tile to p first, then the free tiles nearest to it (by steps over
// open ground), the ones nearer the enemy at foe first among those as
// near. False if there aren't n within reach.
func (b *Battle) deploy(board battleBoard, taken map[world.Pos]bool, p, foe world.Pos, n int) ([]world.Pos, bool) {
	start, ok := b.freeNear(board, taken, p)
	if !ok {
		return nil, false
	}
	type spot struct {
		pos          world.Pos
		steps, toFoe int64
	}
	queue := []spot{{start, 0, 0}}
	seen := map[world.Pos]bool{start: true}
	var free []spot
	for i := 0; i < len(queue) && i < 400; i++ {
		s := queue[i]
		if !taken[s.pos] && board.Walkable(s.pos) {
			dx, dy, _ := b.e.w.Delta(s.pos, foe)
			s.toFoe = geom.Abs(dx) + geom.Abs(dy)
			free = append(free, s)
		}
		for _, d := range world.Dirs {
			if q, ok := b.e.w.Neighbor(s.pos, d); ok && !seen[q] && board.Walkable(q) && !taken[q] {
				seen[q] = true
				queue = append(queue, spot{q, s.steps + 1, 0})
			}
		}
	}
	if len(free) < n {
		return nil, false
	}
	// The leader's tile stays first; the rest by steps, then nearer the foe.
	rest := free[1:]
	sort.SliceStable(rest, func(i, j int) bool {
		if rest[i].steps != rest[j].steps {
			return rest[i].steps < rest[j].steps
		}
		return rest[i].toFoe < rest[j].toFoe
	})
	out := make([]world.Pos, n)
	for i := range out {
		out[i] = free[i].pos
	}
	return out, true
}

// freeNear returns p, or the nearest tile to it someone can stand on that
// isn't taken.
func (b *Battle) freeNear(board battleBoard, taken map[world.Pos]bool, p world.Pos) (world.Pos, bool) {
	queue, seen := []world.Pos{p}, map[world.Pos]bool{p: true}
	for i := 0; i < len(queue) && i < 200; i++ {
		q := queue[i]
		if board.Walkable(q) && !taken[q] {
			return q, true
		}
		for _, d := range world.Dirs {
			if r, ok := b.e.w.Neighbor(q, d); ok && !seen[r] && !b.e.w.Solid(r) {
				seen[r] = true
				queue = append(queue, r)
			}
		}
	}
	return p, false
}

// actions are the entries of the action bar for the active combatant.
func (b *Battle) actions() []battleAction {
	if b.items {
		out := []battleAction{{label: "Back", back: true}}
		for _, it := range b.usable() {
			out = append(out, battleAction{label: fmt.Sprintf("%s x%d", it.name, it.n), item: it.id})
		}
		return out
	}
	out := []battleAction{{label: "Move"}}
	for _, id := range b.f.Active().Abilities {
		ab := b.rules.Abilities[id]
		out = append(out, battleAction{label: fmt.Sprintf("%s %d", ab.Name, ab.AP), ability: id})
	}
	if len(b.usable()) > 0 {
		out = append(out, battleAction{label: fmt.Sprintf("Items %d", combat.ItemAP), bag: true})
	}
	return append(out, battleAction{label: "Run", run: true}, battleAction{label: "End", end: true})
}

// calmTicks is how long after running away no enemy picks a fight (the
// party walks off).
const calmTicks = 240

// flee ends the fight by running away: no boss lets the party go. Wounds
// stay, the fallen get up with 1 hit point, the enemies beaten stay
// beaten, the others stay where they are.
func (b *Battle) flee(ctx *Context) {
	e := b.e
	for i, c := range b.f.Combatants() {
		if n := b.foes[i]; n == nil {
			continue
		} else if !c.Down && e.combat.Combatants[c.Kind].Boss {
			b.log = "There's no getting away from this one!"
			e.sfx("refuse")
			return
		}
	}
	for i, c := range b.f.Combatants() {
		switch n := b.foes[i]; {
		case n == nil:
			e.setHP(c.Name, c.HP)
		case c.Down && n.wild == "":
			e.story.SetFlag(defeatedFlag(n), true)
		}
	}
	e.camLock = nil
	ctx.Pop()
	l := e.party.Leader()
	e.party.PlaceAll(l.Pos, l.Facing)
	e.calm = calmTicks
	e.musicMap = world.MapRef{} // the place's music again
	e.say("You get away.")
}

// usable returns the party's items that can be used in a fight.
func (b *Battle) usable() []itemEntry {
	var out []itemEntry
	for _, it := range b.e.itemList() {
		if b.e.items[it.id].Use != nil {
			out = append(out, it)
		}
	}
	return out
}

// treatment is what using an item does, for the fight.
func (b *Battle) treatment(id string) combat.Treatment {
	it := b.e.items[id]
	return combat.Treatment{Name: it.Name, Heal: it.Use.Heal, Revive: it.Use.Revive, Cure: it.Use.Cure}
}

// openItems shows the items on the bar, or the abilities again.
func (b *Battle) openItems(on bool) {
	b.items, b.action = on, 0
	if on {
		b.action = 1
	}
}

// startTurn sets the cursor for whoever's turn it is.
func (b *Battle) startTurn() {
	c := b.f.Active()
	b.action, b.items = 0, false
	if c.Team == combat.Party {
		b.cursor = c.Pos
	}
	b.recentre()
}

// recentre puts the camera on the middle of everyone still standing (of
// the box round them, so a crowd on one side doesn't push the others out
// of view), so a foe left behind as the fight moves comes back into view.
func (b *Battle) recentre() {
	from := b.f.Active().Pos
	var x0, y0, x1, y1 int64
	for _, c := range b.f.Combatants() {
		if c.HP <= 0 {
			continue
		}
		dx, dy, _ := b.e.w.Delta(from, c.Pos)
		x0, y0, x1, y1 = min(x0, dx), min(y0, dy), max(x1, dx), max(y1, dy)
	}
	if mid, ok := b.e.w.Offset(from, geom.FloorDiv(x0+x1, 2), geom.FloorDiv(y0+y1, 2)); ok {
		b.e.camLock = &mid
	}
}

// busy reports whether something is still being shown.
func (b *Battle) busy() bool { return b.walker != nil || b.pause > 0 }

// walk sends a combatant's actor along a path.
func (b *Battle) walk(a *entity.Actor, path []world.Pos) {
	if len(path) == 0 {
		return
	}
	b.walker, b.path = a, path
	b.stepOn()
}

func (b *Battle) stepOn() {
	a, to := b.walker, b.path[0]
	b.path = b.path[1:]
	d, ok := b.e.w.DirBetween(a.Pos, to)
	if !ok {
		a.Place(to, a.Facing)
		return
	}
	a.BeginStep(d, to, battleStep)
}

// show reports a result: the damage over the target, the log line, and
// the target's push or fall.
func (b *Battle) show(r combat.Result) {
	t := b.f.Combatants()[r.Target]
	actor, target := b.actors[r.Actor], b.actors[r.Target]
	if d, ok := b.faceTo(actor.Pos, t.Pos); ok {
		actor.Facing = d
	}
	b.log = b.f.String(r)
	switch {
	case r.Healed > 0 || r.Cured:
		b.e.sfx("heal")
	case r.Shielded || r.Quickened > 0:
		b.e.sfx("quest")
	case r.Pushed || r.Pulled:
		b.e.sfx("shove")
	case r.Damage >= 6:
		b.e.sfx("hard")
	case r.Damage > 0 || len(r.Others) > 0:
		b.e.sfx("hit")
	}
	switch {
	case r.Healed > 0:
		b.popups = append(b.popups, battlePopup{fmt.Sprintf("+%d", r.Healed), t.Pos, popupTicks, battleHPOwn})
	case r.Cured:
		b.popups = append(b.popups, battlePopup{"cured", t.Pos, popupTicks, battleHPOwn})
	case r.Pushed:
		b.walk(target, []world.Pos{r.To})
		b.popups = append(b.popups, battlePopup{"pushed", r.To, popupTicks, gfx.ColorPaper})
	case r.Pulled:
		b.walk(target, r.Drag)
	}
	for _, x := range append([]combat.Result{r}, r.Others...) {
		at := b.f.Combatants()[x.Target].Pos
		switch {
		case x.Healed > 0 && r.Item == "":
			b.popups = append(b.popups, battlePopup{fmt.Sprintf("+%d", x.Healed), at, popupTicks, battleHPOwn})
		case x.Damage > 0:
			b.popups = append(b.popups, battlePopup{fmt.Sprintf("-%d", x.Damage), at, popupTicks, gfx.ColorAccent})
		case x.Stunned:
			b.popups = append(b.popups, battlePopup{"stunned", at, popupTicks, gfx.ColorPaper})
		case x.Exposed:
			b.popups = append(b.popups, battlePopup{"exposed", at, popupTicks, gfx.ColorAccent})
		case x.Shielded:
			b.popups = append(b.popups, battlePopup{"shielded", at, popupTicks, battleShield})
		case x.Quickened > 0:
			b.popups = append(b.popups, battlePopup{fmt.Sprintf("+%d AP", x.Quickened), at, popupTicks, battleQuick})
		}
		switch {
		case x.Downed:
			b.e.sfx("down")
		case x.Stunned:
			b.e.sfx("stun")
		case x.Poisoned:
			b.e.sfx("poison")
		}
		if x.Downed {
			b.fell(x.Target)
		}
	}
	b.pause = battlePause
}

// fell marks a combatant down: an enemy is gone from the map.
func (b *Battle) fell(id int) {
	if n := b.foes[id]; n != nil {
		n.active, n.defeated = false, true
	}
}

// showNotes shows what happened by itself (poison, stuns) as turns
// passed; it reports whether there was anything.
func (b *Battle) showNotes() bool {
	notes := b.f.TakeNotes()
	for _, n := range notes {
		c := b.f.Combatants()[n.Who]
		b.log = n.Text
		if n.Damage > 0 {
			b.popups = append(b.popups, battlePopup{fmt.Sprintf("-%d", n.Damage), c.Pos, popupTicks, battlePoison})
			b.e.sfx("poison")
		} else {
			b.e.sfx("stun")
		}
		if n.Downed {
			b.fell(n.Who)
		}
	}
	if len(notes) > 0 {
		b.pause = battlePause
	}
	return len(notes) > 0
}

// faceTo returns the direction from p towards q along the longer axis.
func (b *Battle) faceTo(p, q world.Pos) (world.Dir, bool) {
	dx, dy, ok := b.e.w.Delta(p, q)
	switch {
	case !ok || (dx == 0 && dy == 0):
		return 0, false
	case geom.Abs(dx) >= geom.Abs(dy) && dx > 0:
		return world.Right, true
	case geom.Abs(dx) >= geom.Abs(dy):
		return world.Left, true
	case dy > 0:
		return world.Down, true
	}
	return world.Up, true
}

// act does the picked action on tile p for the party member whose turn
// it is.
func (b *Battle) act(p world.Pos) {
	acts := b.actions()
	a := acts[min(b.action, len(acts)-1)]
	c := b.f.Active()
	switch {
	case a.end:
		b.endTurn()
	case a.bag:
		b.openItems(true)
	case a.run:
		b.flee(b.ctx)
	case a.back:
		b.openItems(false)
	case a.item != "":
		r, err := b.f.Treat(b.treatment(a.item), p)
		if err != nil {
			b.log = capitalize(err.Error()) + "."
			return
		}
		b.e.story.Take(a.item, 1)
		b.openItems(false)
		b.show(r)
	case a.ability != "":
		b.use(a.ability, p)
	default:
		// Move; onto an enemy: the first attack that reaches it.
		if t := b.f.At(p); t != nil && t.Team != c.Team {
			for _, id := range c.Abilities {
				if b.rules.Abilities[id].Damage[1] > 0 && b.f.CanUse(id, p) == nil {
					b.use(id, p)
					return
				}
			}
			b.log = "Out of reach."
			return
		}
		if p == c.Pos {
			return
		}
		path, err := b.f.Move(p)
		if err != nil {
			b.log = capitalize(err.Error()) + "."
			return
		}
		b.walk(b.actors[c.ID], path)
	}
}

func (b *Battle) use(id combat.AbilityID, p world.Pos) {
	r, err := b.f.Use(id, p)
	if err != nil {
		b.log = capitalize(err.Error()) + "."
		return
	}
	b.show(r)
}

func (b *Battle) endTurn() {
	b.f.EndTurn()
	b.startTurn()
}

// barRects returns the action bar's panel and its buttons: a line of
// text, then the buttons in as many rows as the screen's width needs.
func (b *Battle) barRects() (bar image.Rectangle, buttons []image.Rectangle) {
	rowH := max(gfx.LineHeight+5, touchSize)
	x, row := boxMargin, 0
	for _, a := range b.actions() {
		w := gfx.TextWidth(a.label) + 2*battleButtonW
		if x > boxMargin && x+w > b.w-boxMargin {
			x, row = boxMargin, row+1
		}
		buttons = append(buttons, image.Rect(x, row*rowH, x+w, (row+1)*rowH-2))
		x += w + 3
	}
	h := gfx.LineHeight + 3 + (row+1)*rowH
	bar = image.Rect(0, b.h-h, b.w, b.h)
	for i := range buttons {
		buttons[i] = buttons[i].Add(image.Pt(0, bar.Min.Y+gfx.LineHeight+3))
	}
	return bar, buttons
}

// tileAt returns the tile under a screen pixel.
func (b *Battle) tileAt(p image.Point) (world.Pos, bool) {
	m := b.f.Active().Pos.Map
	return b.e.w.Normalize(world.Pos{Map: m,
		X: geom.FloorDiv(b.e.camX+int64(p.X), tile), Y: geom.FloorDiv(b.e.camY+int64(p.Y), tile)})
}

// meant returns the tile a tap is for: the one under it, or, if there is
// nothing to do there, one that a finger may have missed narrowly.
func (b *Battle) meant(p image.Point, a battleAction) (world.Pos, bool) {
	t, ok := b.tileAt(p)
	if touchSize == 0 || !ok {
		return t, ok
	}
	var may []world.Pos
	switch {
	case a.ability != "":
		may = b.f.Targets(a.ability)
	case a.item != "":
		may = b.f.Patients(b.treatment(a.item))
	default:
		for _, r := range b.f.Reachable() {
			may = append(may, r.Pos)
		}
		for _, m := range b.f.Combatants() {
			if !m.Down {
				may = append(may, m.Pos)
			}
		}
	}
	if slices.Contains(may, t) {
		return t, true
	}
	if q, ok := nearest(p, may, func(q world.Pos) image.Rectangle {
		x, y := b.e.screen(q.Map, q.X*tile, q.Y*tile)
		return image.Rect(x, y, x+tile, y+tile)
	}); ok {
		return q, true
	}
	return t, true
}

// Update implements Scene.
func (b *Battle) Update(ctx *Context) {
	b.ctx = ctx
	in := ctx.Input
	b.w, b.h = ctx.W, ctx.H
	if bar, _ := b.barRects(); b.f.Outcome() == combat.Ongoing {
		// It only grows during a fight, so the view doesn't jump from turn
		// to turn.
		b.e.camBottom = max(b.e.camBottom, int64(bar.Dy()))
		b.e.camTop = boxMargin + gfx.LineHeight + 6 // the log, one line of it
	}
	b.e.updateCamera(ctx)
	// Show what is going on: walkers walk, damage floats up, pauses pass.
	for _, a := range b.actors {
		a.Update()
	}
	if b.walker != nil && !b.walker.Moving() {
		if len(b.path) > 0 {
			b.stepOn()
		} else {
			b.walker = nil
		}
	}
	for i := 0; i < len(b.popups); {
		if b.popups[i].ticks--; b.popups[i].ticks <= 0 {
			b.popups = append(b.popups[:i], b.popups[i+1:]...)
		} else {
			i++
		}
	}
	if b.pause > 0 {
		b.pause--
	}
	if b.busy() || b.showNotes() {
		return
	}
	if o := b.f.Outcome(); o != combat.Ongoing {
		if !b.done {
			b.done = true
			b.log = map[combat.Outcome]string{combat.Victory: "Victory!", combat.Defeat: "Defeated..."}[o]
			b.e.tune("")
			b.e.sfx(map[combat.Outcome]string{combat.Victory: "victory", combat.Defeat: "defeat"}[o])
			b.pause = battlePause
			return
		}
		if in.Pressed(input.Confirm) || in.Pressed(input.Cancel) || tapped(in) {
			b.finish(ctx, o)
		}
		return
	}
	c := b.f.Active()
	if in.Pressed(input.Debug) { // the overlay works in fights too
		b.e.debug = !b.e.debug
		debugOverlay = b.e.debug
	}
	if debugOverlay && in.Pressed(input.DebugChapter) {
		b.auto = !b.auto // for trying things out: the AI fights for the party
	}
	if c.Team == combat.Enemy || b.auto {
		b.enemyTurn() // the AI's move, whoever's turn it is
		return
	}
	if b.f.Spent() {
		b.endTurn()
		return
	}
	b.hint(c)
	b.playerInput(in)
}

// hint explains fighting in a new game's first fight: how to walk and hit
// on the party's first go, what attacks cost on its next.
func (b *Battle) hint(c *combat.Combatant) {
	st := b.e.story
	if !st.Flag(openingFlag) || st.Flag(hintFlag+"2") {
		return
	}
	at := [2]int{c.MP, c.APLeft}
	if !st.Flag(hintFlag + "1") {
		st.SetFlag(hintFlag+"1", true)
		b.hinted = at
		b.log = fmt.Sprintf("Blue is where %s can walk. Pick a blue tile to go there, or an enemy to hit it.", c.Name)
	} else if at != b.hinted {
		st.SetFlag(hintFlag+"2", true)
		b.log = "Every attack costs the AP beside its name. Choose one below, or with M, then a red tile. End passes the turn."
		if touchSize > 0 {
			b.log = "Every attack costs the AP beside its name. Tap one below, then a red tile. End passes the turn."
		}
	}
}

// enemyTurn carries out the AI's next action.
func (b *Battle) enemyTurn() {
	c := b.f.Active()
	switch a := b.f.Next(); a.Kind {
	case combat.ActMove:
		if path, err := b.f.Move(a.To); err == nil {
			b.walk(b.actors[c.ID], path)
			return
		}
		b.endTurn()
	case combat.ActUse:
		if r, err := b.f.Use(a.Ability, a.To); err == nil {
			b.show(r)
			return
		}
		b.endTurn()
	default:
		b.endTurn()
		b.pause = battlePause / 3
	}
}

func (b *Battle) playerInput(in *input.State) {
	acts := b.actions()
	if in.Pressed(input.Menu) {
		b.action = (b.action + 1) % len(acts)
		b.explain(acts[b.action])
	}
	if in.Pressed(input.Cancel) {
		b.openItems(false)
	}
	if d, ok := in.Dir(); ok {
		if in.DirPressed() || b.hold >= cursorRepeat {
			b.hold = 0
			if p, ok := b.e.w.Neighbor(b.cursor, d); ok && b.onScreen(p) {
				b.cursor = p
			}
		}
		b.hold++
	} else {
		b.hold = 0
	}
	if p, ok := in.Tap(); ok {
		_, buttons := b.barRects()
		for i, r := range buttons {
			if p.In(r) {
				b.action = i
				b.explain(acts[i])
				switch {
				case acts[i].run:
					b.flee(b.ctx)
				case acts[i].end:
					b.endTurn()
				case acts[i].bag:
					b.openItems(true)
				case acts[i].back:
					b.openItems(false)
				}
				return
			}
		}
		if bar, _ := b.barRects(); p.Y < bar.Min.Y {
			if t, ok := b.meant(p, acts[min(b.action, len(acts)-1)]); ok {
				b.cursor = t
				b.act(t)
			}
		}
		return
	}
	if in.Pressed(input.Confirm) {
		b.act(b.cursor)
	}
}

// explain says what a picked ability does, in place of the log.
func (b *Battle) explain(a battleAction) {
	if about := b.rules.Abilities[a.ability].About; about != "" {
		b.log = about
	}
}

// onScreen reports whether a tile is in view (the cursor stays there).
func (b *Battle) onScreen(p world.Pos) bool {
	x, y := b.e.screen(p.Map, p.X*tile, p.Y*tile)
	bar, _ := b.barRects()
	return x >= 0 && y >= 0 && x+tile <= b.w && y+tile <= bar.Min.Y
}

// finish ends the fight: after a victory the party gathers and walks on;
// after a defeat it wakes up at the inn (see health.go), and the enemies
// are back.
func (b *Battle) finish(ctx *Context, o combat.Outcome) {
	e := b.e
	e.camLock = nil
	ctx.Pop()
	l := e.party.Leader()
	if o == combat.Victory {
		for _, n := range b.foes {
			switch {
			case n == nil:
			case n.wild != "":
				e.wildBeat(n) // back in a day
			default:
				e.story.SetFlag(defeatedFlag(n), true) // they stay gone
			}
		}
		e.settleFog() // some of it goes with who called it
		e.saveSoon = true
		for i, c := range b.f.Combatants() {
			if b.foes[i] == nil {
				e.setHP(c.Name, c.HP) // the fallen get up with 1 hit point
			}
		}
		var kinds []string
		for i, n := range b.foes {
			if n != nil {
				kinds = append(kinds, b.f.Combatants()[i].Kind)
			}
		}
		e.party.PlaceAll(l.Pos, l.Facing)
		had := e.story.Items()
		note := "The fight is won."
		if got := e.reward(kinds); got != "" {
			note = "The fight is won: " + got + "."
		}
		hint := e.campHint()
		e.say(note + hint)
		e.updateQuests()
		var who strings.Builder
		for _, id := range slices.Sorted(maps.Keys(e.story.Items())) {
			if e.story.Count(id) > had[id] {
				who.WriteString(e.tryOn(id))
			}
		}
		if who.Len() > 0 {
			e.say(note + who.String() + e.gearHint() + hint)
		}
		return
	}
	for _, n := range b.foes {
		if n != nil {
			n.active, n.defeated = true, false
			e.scar(n)
		}
	}
	e.defeated()
}

// Whoever beats the party doesn't come away unhurt: each of the story's
// enemies is missing scarQ percent of its hit points the next time for every
// fight it has won, up to maxScars times.
const (
	scarQ    = 12
	maxScars = 3
)

// scars is how often an enemy has won, as far as it counts (the flags
// "scar1.<name>" and on).
func (e *Explore) scars(n *NPC) int {
	k := 0
	for n.wild == "" && k < maxScars && e.story.Flag(scarFlag(n, k+1)) {
		k++
	}
	return k
}

func (e *Explore) scar(n *NPC) {
	if k := e.scars(n); n.wild == "" && k < maxScars {
		e.story.SetFlag(scarFlag(n, k+1), true)
	}
}

func scarFlag(n *NPC, k int) string { return fmt.Sprintf("scar%d.%s", k, n.Name) }

var (
	battleReach  = color.NRGBA{0x60, 0xa0, 0xff, 0x48}
	battleTarget = color.NRGBA{0xff, 0x50, 0x40, 0x60}
	battleHeal   = color.NRGBA{0x58, 0xd0, 0x58, 0x60}
	battleShield = color.NRGBA{0x8c, 0xc8, 0xf0, 0xff}
	battleQuick  = color.NRGBA{0xf4, 0xd0, 0x58, 0xff}
	battlePoison = color.NRGBA{0x9c, 0xd0, 0x40, 0xff}
	battleHPBack = color.NRGBA{0x2b, 0x1d, 0x23, 0xff}
	battleHPFoe  = color.NRGBA{0xd0, 0x48, 0x40, 0xff}
	battleHPOwn  = color.NRGBA{0x58, 0xb0, 0x58, 0xff}
)

// status is the bar's line: whose turn it is, and their numbers. The round
// is left out where it doesn't fit.
func (b *Battle) status(c *combat.Combatant) string {
	s := fmt.Sprintf("%s  HP %d/%d  Move %d  AP %d", c.Name, c.HP, c.MaxHP, c.MP, c.APLeft)
	if long := fmt.Sprintf("%s   Round %d", s, b.f.Round); gfx.TextWidth(long) <= b.w-2*boxMargin {
		return long
	}
	return s
}

// Draw implements Scene.
func (b *Battle) Draw(dst *ebiten.Image) {
	e := b.e
	c := b.f.Active()
	tileRect := func(p world.Pos) image.Rectangle {
		x, y := e.screen(p.Map, p.X*tile, p.Y*tile)
		return image.Rect(x, y, x+tile, y+tile)
	}
	playing := c.Team == combat.Party && !b.busy() && b.f.Outcome() == combat.Ongoing
	if playing {
		acts := b.actions()
		a := acts[min(b.action, len(acts)-1)]
		switch {
		case a.ability != "":
			col := battleTarget
			if b.rules.Abilities[a.ability].Ally {
				col = battleHeal // healing: on friends
			}
			for _, p := range b.f.Targets(a.ability) {
				gfx.FillRect(dst, tileRect(p), col)
			}
		case a.item != "":
			for _, p := range b.f.Patients(b.treatment(a.item)) {
				gfx.FillRect(dst, tileRect(p), battleHeal)
			}
		case a.bag || a.back:
		case !a.end:
			for _, r := range b.f.Reachable() {
				gfx.FillRect(dst, tileRect(r.Pos).Inset(1), battleReach)
			}
		}
		// The cursor: a frame round its tile.
		r := tileRect(b.cursor)
		for _, edge := range []image.Rectangle{
			image.Rect(r.Min.X, r.Min.Y, r.Max.X, r.Min.Y+1), image.Rect(r.Min.X, r.Max.Y-1, r.Max.X, r.Max.Y),
			image.Rect(r.Min.X, r.Min.Y, r.Min.X+1, r.Max.Y), image.Rect(r.Max.X-1, r.Min.Y, r.Max.X, r.Max.Y),
		} {
			gfx.FillRect(dst, edge, gfx.ColorPaper)
		}
	}
	// Health bars over everyone standing, where their sprites are; a
	// marker over whoever's turn it is.
	for _, m := range b.f.Combatants() {
		if m.Down {
			continue
		}
		a := b.actors[m.ID]
		fx, fy, _ := e.placement(a, true, 0)
		x, y := int(fx), int(fy)
		bar := image.Rect(x+1, y-5, x+tile-1, y-1)
		gfx.FillRect(dst, bar, battleHPBack)
		col := battleHPFoe
		if m.Team == combat.Party {
			col = battleHPOwn
		}
		w := (bar.Dx() - 2) * m.HP / m.MaxHP
		gfx.FillRect(dst, image.Rect(bar.Min.X+1, bar.Min.Y+1, bar.Min.X+1+w, bar.Max.Y-1), col)
		// Marks: poison, a green drop left of the health bar; a stun, a pale
		// line over it; a shield, a blue line under it; on its right end, red
		// for one that is exposed, on its left, gold for more action points
		// to come.
		if m.Shield > 0 {
			gfx.FillRect(dst, image.Rect(bar.Min.X, bar.Max.Y, bar.Max.X, bar.Max.Y+1), battleShield)
		}
		if m.Poison > 0 {
			gfx.FillRect(dst, image.Rect(bar.Min.X-3, bar.Min.Y, bar.Min.X-1, bar.Max.Y), battlePoison)
		}
		if m.Stunned {
			gfx.FillRect(dst, image.Rect(bar.Min.X, bar.Min.Y-3, bar.Max.X, bar.Min.Y-2), gfx.ColorPaper)
		}
		if m.Exposed > 0 {
			gfx.FillRect(dst, image.Rect(bar.Max.X-4, bar.Min.Y-3, bar.Max.X, bar.Min.Y), gfx.ColorAccent)
		}
		if m.Quick > 0 {
			gfx.FillRect(dst, image.Rect(bar.Min.X, bar.Min.Y-3, bar.Min.X+4, bar.Min.Y), battleQuick)
		}
		if m == c && (ebiten.Tick()/15)%2 == 0 {
			gfx.FillRect(dst, image.Rect(x+6, y-10, x+10, y-7), gfx.ColorPaper)
		}
	}
	for _, p := range b.popups {
		r := tileRect(p.at)
		rise := (popupTicks - p.ticks) / 5
		w := gfx.TextWidth(p.text)
		x, y := r.Min.X+tile/2-w/2, r.Min.Y-14-rise
		gfx.FillRect(dst, image.Rect(x-1, y+1, x+w+1, y+gfx.LineHeight), color.NRGBA{0x1b, 0x1b, 0x28, 0xb0})
		gfx.Text(dst, p.text, x, y, p.col)
	}
	// What happened, at the top.
	if b.log != "" {
		// Wrapped to the screen (several hits make a long line).
		lines := gfx.Wrap(b.log, b.w-2*boxMargin-2*boxPad)
		w := 0
		for _, l := range lines {
			w = max(w, gfx.TextWidth(l))
		}
		r := image.Rect(boxMargin, boxMargin, boxMargin+w+2*boxPad, boxMargin+len(lines)*gfx.LineHeight+6)
		gfx.Box(dst, r)
		for i, l := range lines {
			gfx.Text(dst, l, r.Min.X+boxPad, r.Min.Y+2+i*gfx.LineHeight, gfx.ColorInk)
		}
	}
	// The bar: whose turn, with their numbers; on the party's turns, the
	// actions.
	bar, buttons := b.barRects()
	gfx.FillRect(dst, bar, color.NRGBA{0x1b, 0x1b, 0x28, 0xd8})
	gfx.Text(dst, b.status(c), boxMargin, bar.Min.Y+1, gfx.ColorPaper)
	if c.Team != combat.Party || b.f.Outcome() != combat.Ongoing {
		return
	}
	for i, a := range b.actions() {
		r := buttons[i]
		fill, ink := color.Color(buttonFill), color.Color(gfx.ColorInk)
		if i == b.action {
			fill, ink = gfx.ColorPaper, gfx.ColorAccent
		}
		gfx.FillRect(dst, r, gfx.ColorInk)
		gfx.FillRect(dst, r.Inset(1), fill)
		gfx.Text(dst, a.label, r.Min.X+battleButtonW, r.Min.Y+(r.Dy()-gfx.LineHeight)/2, ink)
	}
}
