package scene

import (
	"fmt"
	"slices"
	"strings"

	"github.com/noxer/worlds/internal/entity"
	"github.com/noxer/worlds/internal/geom"
	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/sim"
	"github.com/noxer/worlds/internal/story"
	"github.com/noxer/worlds/internal/world"
)

// Life on the long roads: small things to come across beside the roads and
// paths of the main map, between the places. Nothing marks them, and none
// has to be done. What there is follows from the world's seed and the day:
// the map is divided into cells of roadCell tiles, and some of those that a
// way crosses hold something, for a day or for a night (a "shift"); a few
// hold a milestone, for good. The texts are in assets/roads.yaml.
//
// By day: people with news, some of them walking; a cart with its wheel
// off (help, and get a lift); a peddler; a parcel somebody lost, which
// becomes a delivery job (jobs.go); and, where bandits live, a carter being
// robbed. By night: people at a fire with room for more.
//
// Everything stands there as NPCs, things as well as people, only while
// the party is near. They turn up out of its sight.

const (
	roadCell    = 64  // tiles: the grid of possible encounters
	roadChance  = 3   // one cell in this many has one
	stoneChance = 6   // and of the others, one in this many a milestone
	roadReach   = 44  // tiles: they are placed this close to the party
	roadMargin  = 24  // tiles kept clear beyond a place's radius
	hailReach   = 7   // tiles: how close somebody calls out
	hailTicks   = 170 // how long it can be read
	helpHours   = 1   // lifting a cart

	roadNight   = 14 * 60 // minutes from nightTo until nightFrom
	walkerTicks = 24      // a step of somebody walking the road
	walkerStops = 4       // tiles from the party: who walks stands still
)

// encounter is one of them, near the party.
type encounter struct {
	key    string // "<cx>,<cy>:<shift>"
	kind   string // "" if there was no room for it after all
	at     world.Pos
	who    string // the NPC who speaks
	hail   string // called out when the party comes by; "" once it was
	hailed int64  // when
	a, b   infra.Settlement
	names  map[string]string // the placeholders' values
	fire   world.Pos         // the camp's
	lit    bool
	walk   *roadWalk
}

// roadWalk is somebody on the way along a road.
type roadWalk struct {
	n    *NPC
	pts  []world.Pos // the bends to go by
	next int
}

// roadShift is the number of the present day or night: nights are odd.
func (e *Explore) roadShift() int64 {
	m := e.clock.Minutes() - nightTo*60
	s := 2 * geom.FloorDiv(m, sim.MinutesPerDay)
	if geom.Mod(m, sim.MinutesPerDay) >= roadNight {
		s++
	}
	return s
}

// updateRoads places what lies along the ways near the party, and takes
// away what it has left behind. Called once a second; and with arriving
// while the screen is black, when things may turn up close by.
func (e *Explore) updateRoads(arriving bool) {
	l := e.party.Leader().Pos
	if e.infra == nil || len(e.roads.Travellers) == 0 {
		return
	}
	for cell, x := range e.encounters {
		far := int64(wildDrop)
		if x.kind == "" { // x.at is the middle of its cell
			far += roadCell
		}
		if x.walk != nil {
			x.at = x.walk.n.Pos
		}
		if !l.Map.IsMain() || e.tilesApart(l, x.at) > far {
			delete(e.encounters, cell)
			if x.who != "" {
				e.removeNPCs(func(n *NPC) bool { return strings.HasPrefix(n.Name, x.who) })
			}
		}
	}
	for k, t := range e.roadDone {
		if e.clock.Ticks()-t > 2*sim.MinutesPerDay*sim.TicksPerMinute {
			delete(e.roadDone, k)
		}
	}
	if !l.Map.IsMain() {
		return
	}
	for _, x := range e.encounters {
		e.roadChanges(x)
	}
	c0x, c0y := geom.FloorDiv(l.X-roadReach, roadCell), geom.FloorDiv(l.Y-roadReach, roadCell)
	c1x, c1y := geom.FloorDiv(l.X+roadReach, roadCell), geom.FloorDiv(l.Y+roadReach, roadCell)
	for cy := c0y; cy <= c1y; cy++ {
		for cx := c0x; cx <= c1x; cx++ {
			e.updateRoadCell(geom.Mod(cx, e.w.W/roadCell), geom.Mod(cy, e.w.H/roadCell), arriving)
		}
	}
}

// tilesApart is how far apart two tiles of a map are, along the longer axis.
func (e *Explore) tilesApart(p, q world.Pos) int64 {
	dx, dy, _ := e.w.Delta(p, q)
	return max(geom.Abs(dx), geom.Abs(dy))
}

// roadKind picks what a cell holds in a shift, "" for nothing.
func (e *Explore) roadKind(cx, cy, shift int64) string {
	h := seedHash(e.w.Seed, 0x737465, cx, cy) // "ste"
	if h%stoneChance == 0 {
		return "milestone"
	}
	h = seedHash(e.w.Seed, 0x726f61, cx, cy, shift) // "roa"
	if h%roadChance != 0 {
		return ""
	}
	k := (h >> 8) % 100
	robbers := e.tierAt(cx*roadCell, cy*roadCell) >= 1
	if shift%2 != 0 { // by night
		switch {
		case k < 65:
			return "camp"
		case k < 80:
			return "parcel"
		case k < 90 && robbers:
			return "robbed"
		}
		return ""
	}
	switch {
	case k < 42:
		return "traveller"
	case k < 62:
		return "cart"
	case k < 76:
		return "peddler"
	case k < 88 || !robbers:
		return "parcel"
	}
	return "robbed"
}

// roadRoom is how much room a kind needs beside the way, in tiles.
func roadRoom(kind string) (w, h int64) {
	switch kind {
	case "cart", "robbed":
		return 4, 3
	case "camp":
		return 3, 3
	case "peddler":
		return 3, 2
	}
	return 1, 2
}

// updateRoadCell places a cell's encounter if it's time.
func (e *Explore) updateRoadCell(cx, cy int64, arriving bool) {
	cell := fmt.Sprintf("%d,%d", cx, cy)
	if e.encounters[cell] != nil {
		return
	}
	shift := e.roadShift()
	kind := e.roadKind(cx, cy, shift)
	x := &encounter{key: fmt.Sprintf("%s:%d", cell, shift), at: mainPos(cx*roadCell+roadCell/2, cy*roadCell+roadCell/2)}
	keep := func() {
		if e.encounters == nil {
			e.encounters = map[string]*encounter{}
		}
		e.encounters[cell] = x
	}
	if _, done := e.roadDone[x.key]; kind == "" || done {
		keep()
		return
	}
	// Along the ways in the cell, starting anywhere, on either side.
	const pad = 8
	const n = roadCell + 2*pad
	way := [n * n]bool{}
	var on [][2]int64
	e.infra.Paint(cx*roadCell-pad, cy*roadCell-pad, n, func(i int, net infra.Network) {
		way[i] = true
		x, y := int64(i%n), int64(i/n)
		if net != infra.Rail && x >= pad && y >= pad && x < n-pad && y < n-pad {
			on = append(on, [2]int64{x, y})
		}
	})
	if len(on) == 0 {
		keep()
		return
	}
	w, h := roadRoom(kind)
	l := e.party.Leader().Pos
	inSight := max(e.viewW, e.viewH)/(2*tile) + 3
	r := seedHash(e.w.Seed, 0x737074, cx, cy, shift) // "spt"
	for k := range uint64(12) {
		a := on[(r+k*uint64(len(on))/12)%uint64(len(on))]
		p := mainPos(geom.Mod(cx*roadCell-pad+a[0], e.w.W), geom.Mod(cy*roadCell-pad+a[1], e.w.H))
		if e.tilesApart(l, p) > roadReach {
			return // not yet: when the party is close to where it may be
		}
		if e.settled(p) {
			continue
		}
		for s := range uint64(4) {
			c, ok := besideWay(&way, n, a, world.Dirs[(r>>8+s)%4], w, h)
			if !ok {
				continue
			}
			q := mainPos(geom.Mod(cx*roadCell-pad+c[0], e.w.W), geom.Mod(cy*roadCell-pad+c[1], e.w.H))
			if !arriving && e.tilesApart(l, q) < inSight {
				continue
			}
			if !e.roomAt(q, w, h) {
				continue
			}
			x.at, x.kind = q, kind
			if !e.placeEncounter(x, p) {
				x.kind = ""
			}
			keep()
			return
		}
	}
	keep()
}

// besideWay finds a w by h rectangle next to the way tile a on the given
// side, off all ways, in an n by n region: its top left tile.
func besideWay(way *[80 * 80]bool, n int64, a [2]int64, side world.Dir, w, h int64) ([2]int64, bool) {
	for gap := int64(1); gap <= 3; gap++ {
		c := a
		switch side {
		case world.Up:
			c[0], c[1] = a[0]-w/2, a[1]-gap-h+1
		case world.Down:
			c[0], c[1] = a[0]-w/2, a[1]+gap
		case world.Left:
			c[0], c[1] = a[0]-gap-w+1, a[1]-h/2
		case world.Right:
			c[0], c[1] = a[0]+gap, a[1]-h/2
		}
		if c[0] < 0 || c[1] < 0 || c[0]+w > n || c[1]+h > n {
			return c, false
		}
		free := true
		for y := c[1]; y < c[1]+h; y++ {
			for x := c[0]; x < c[0]+w; x++ {
				free = free && !way[y*n+x]
			}
		}
		if free {
			return c, true
		}
	}
	return a, false
}

// settled reports whether p is in or close to a place, a point of interest
// or hand-made country.
func (e *Explore) settled(p world.Pos) bool {
	for _, s := range e.infra.Near(p.X, p.Y, 1200, infra.Village) {
		if r := s.Radius + roadMargin; e.dist2(p, mainPos(s.X, s.Y)) < r*r {
			return true
		}
	}
	if len(e.nearPOIs(p, roadMargin)) > 0 {
		return true
	}
	for _, q := range e.w.Patches() {
		dx, dy := geom.WrapDelta(q.X, p.X, e.w.W), geom.WrapDelta(q.Y, p.Y, e.w.H)
		if dx >= -8 && dx < q.W+8 && dy >= -8 && dy < q.H+8 {
			return true
		}
	}
	return false
}

// roomAt reports whether the w by h tiles from p are open, dry and empty.
func (e *Explore) roomAt(p world.Pos, w, h int64) bool {
	for i := range w * h {
		q, ok := e.w.Offset(p, i%w, i/w)
		if !ok || e.w.Solid(q) || e.w.Terrain(q) != world.Land || e.npcAt(q) != nil || e.party.Occupies(q) || e.pickupAt(q) != nil {
			return false
		}
	}
	return true
}

// placeEncounter puts an encounter's people and things down at x.at, beside
// the way tile p. It reports whether it could.
func (e *Explore) placeEncounter(x *encounter, p world.Pos) bool {
	r := &e.roads
	h := seedHash(e.w.Seed, 0x656e63, x.at.X, x.at.Y, e.roadShift()) // "enc"
	pick := func(what int64, n int) int { return int(seedHash(h, what) % uint64(n)) }
	var way *infra.Way
	for _, w := range e.infra.WaysIn(p.X, p.Y, 1, 1) {
		if !w.Access && w.Net != infra.Rail {
			way = w
		}
	}
	if way == nil {
		return false
	}
	x.a, x.b = way.Edge.A, way.Edge.B
	dir := func(s infra.Settlement) string { return e.compass(x.at.X, x.at.Y, s.X, s.Y) }
	to := x.a
	if pick(1, 2) == 0 {
		to = x.b
	}
	x.names = map[string]string{
		"{name}": e.villages.KeeperNames[pick(2, len(e.villages.KeeperNames))],
		"{a}":    e.infra.Name(x.a), "{adir}": dir(x.a), "{b}": e.infra.Name(x.b), "{bdir}": dir(x.b),
		"{to}": e.infra.Name(to), "{todir}": dir(to), "{key}": x.key, "{wet}": r.Wet[pick(3, len(r.Wet))],
	}
	x.who = "road_" + x.key
	add := func(name string, dx, dy int64, sprite entity.Sprite, facing world.Dir) *NPC {
		at, _ := e.w.Offset(x.at, dx, dy)
		n := &NPC{Dialog: x.who, active: true, local: true}
		n.Name, n.Sprite = name, sprite
		n.Place(at, facing)
		e.npcs = append(e.npcs, n)
		return n
	}
	thing := func(name string, dx, dy int64) *NPC {
		t, err := e.w.Tilesets().Named("country", name)
		if err != nil {
			return nil // (roads_test checks that they are all there)
		}
		n := add(x.who+"_"+name, dx, dy, entity.Sprite{Sheet: "country", Index: t.Index()}, world.Down)
		n.thing = true
		return n
	}
	hail := func() {
		if hs := r.Hails[x.kind]; len(hs) > 0 {
			x.hail = hs[pick(4, len(hs))]
		}
	}
	e.roadDialog(x, x.kind)
	switch x.kind {
	case "milestone":
		thing("milestone", 0, 0).Name = x.who
	case "parcel":
		if e.jobHeld(x.jobID()) {
			return false
		}
		thing("parcel", 0, 0).Name = x.who
	case "traveller":
		t := r.Travellers[pick(5, len(r.Travellers))]
		x.names["{hello}"] = t.Hello
		e.roadDialog(x, "traveller")
		n := add(x.who, 0, 0, spriteOf(t.Look), world.Dirs[pick(6, 4)])
		if pick(7, 2) == 0 {
			x.walk = e.walkAlong(n, way, pick(8, 2) == 0)
		}
	case "cart":
		thing("handcart broken 0,0", 0, 0)
		thing("handcart broken 1,0", 1, 0)
		thing("loose wheel", 2, 0)
		add(x.who, 3, 0, spriteOf(r.CarterLooks[pick(5, len(r.CarterLooks))]), world.Left)
		hail()
	case "peddler":
		x.names["{shop}"] = x.who
		e.roadDialog(x, "peddler")
		sells := slices.Clone(r.Stock.Always)
		for k, it := range r.Stock.Sometimes {
			if pick(20+int64(k), 2) == 0 {
				sells = append(sells, it)
			}
		}
		e.shops[x.who] = story.Shop{Name: x.names["{name}"] + "'s barrow", Sells: sells}
		thing("stall blue", 0, 0)
		add(x.who, 1, 0, spriteOf(r.PeddlerLooks[pick(5, len(r.PeddlerLooks))]), world.Down)
		hail()
	case "robbed":
		group := "road:" + x.key
		if _, beaten := e.wildBeaten[group]; beaten || e.combat == nil {
			return false
		}
		guards := e.wild.Tiers[e.poiTier(x.at.X, x.at.Y)].Camp.Guards
		var spots []world.Pos
		for _, o := range [][2]int64{{0, 1}, {1, 1}, {0, 2}}[:min(len(guards), 3)] {
			q, _ := e.w.Offset(x.at, o[0], o[1])
			spots = append(spots, q)
		}
		thing("handcart 0,0", 0, 0)
		thing("handcart 1,0", 1, 0)
		add(x.who, 3, 0, spriteOf(r.CarterLooks[pick(5, len(r.CarterLooks))]), world.Left)
		e.placeGroup(wildGroup{key: group, spots: spots, kinds: guards[:len(spots)]})
		for _, n := range e.npcs {
			if n.wild == group {
				n.busy = true
			}
		}
		hail()
	case "camp":
		fire := thing("milestone", 1, 1)
		fire.Name, fire.Sprite = x.who+"_fire", entity.Sprite{Sheet: sheetWorlds}
		x.fire, x.lit = fire.Pos, true
		add(x.who, 0, 1, spriteOf(r.CampLooks[pick(5, len(r.CampLooks))]), world.Right)
		add(x.who+"_2", 2, 1, spriteOf(r.CampLooks[pick(6, len(r.CampLooks))]), world.Left)
		hail()
	}
	return true
}

// roadDialog makes one of the roads' dialogs what the encounter's people
// (and things) say.
func (e *Explore) roadDialog(x *encounter, tmpl string) {
	d := e.roads.Dialogs[tmpl]
	h := seedHash(e.w.Seed, 0x746c6b, x.at.X, x.at.Y, e.roadShift()) // "tlk"
	x.names["{news}"] = e.warning(x.at)
	var told []string
	for _, u := range e.roads.Rumours {
		if e.story.All(u.If) {
			told = append(told, u.Text)
		}
	}
	x.names["{rumour}"] = told[h%uint64(len(told))] // (one has no conditions)
	var pairs []string
	for k, v := range x.names {
		pairs = append(pairs, k, v)
	}
	d = d.Expand(strings.NewReplacer(pairs...))
	d.ID = x.who
	if n := d.Nodes["tale"]; n != nil {
		n.Lines = e.roads.Tales[(h>>16)%uint64(len(e.roads.Tales))]
	}
	e.dialogs[x.who] = d
}

// roadChanges follows what has happened to an encounter: the robbers were
// beaten, somebody calls out.
func (e *Explore) roadChanges(x *encounter) {
	if x.kind == "robbed" {
		if _, beaten := e.wildBeaten["road:"+x.key]; beaten {
			x.kind = "rescued"
			e.roadDialog(x, "robbed_after")
		}
	}
	if x.hail != "" && x.hailed == 0 && e.ride == nil && e.camLock == nil && !e.atTitle {
		if n := e.npcByName(x.who); n != nil && e.tilesApart(n.Pos, e.party.Leader().Pos) <= hailReach {
			x.hailed = e.clock.Ticks()
		}
	}
}

// encounterBy returns the encounter with a key, near the party.
func (e *Explore) encounterBy(key string) *encounter {
	for _, x := range e.encounters {
		if x.key == key {
			return x
		}
	}
	return nil
}

// roadAction carries out the dialog action "road <what> <key>": "help" lifts
// a cart, "thanks" takes a robbed carter's thanks, "fire" stays at a camp
// until morning, "parcel" takes a lost parcel along.
func (e *Explore) roadAction(ctx *Context, args []string) {
	if len(args) != 2 {
		return
	}
	x := e.encounterBy(args[1])
	if x == nil {
		return
	}
	tier := e.poiTier(x.at.X, x.at.Y)
	pay := func(coins, xp int) {
		e.story.Give("coin", coins)
		e.giveXP(xp)
		e.toasts = append(e.toasts, toast{"On the road", fmt.Sprintf("%s gives you %d coins. %d XP.", x.names["{name}"], coins, xp)})
		e.sfx("coin")
	}
	done := func() {
		if e.roadDone == nil {
			e.roadDone = map[string]int64{}
		}
		e.roadDone[x.key] = e.clock.Ticks()
	}
	switch args[0] {
	case "help":
		if x.kind != "cart" {
			return
		}
		done()
		x.kind, x.hail = "fixed", ""
		e.clock.Advance(helpHours * 60)
		e.removeNPCs(func(n *NPC) bool { return n.Name == x.who+"_loose wheel" })
		for _, half := range []string{"0,0", "1,0"} {
			if n := e.npcByName(x.who + "_handcart broken " + half); n != nil {
				if t, err := e.w.Tilesets().Named("country", "handcart "+half); err == nil {
					n.Sprite.Index = t.Index()
				}
			}
		}
		pay(6+4*tier, 6+4*tier)
		after := "cart_fixed"
		for _, s := range []infra.Settlement{x.b, x.a} {
			if _, ok := e.innStep(e.infra.Name(s)); ok {
				after = "cart_lift"
				x.names["{to}"], x.names["{todir}"] = e.infra.Name(s), e.compass(x.at.X, x.at.Y, s.X, s.Y)
			}
		}
		e.roadDialog(x, after)
		e.converse(ctx, e.dialogs[x.who])
	case "thanks":
		if x.kind != "rescued" {
			return
		}
		done()
		x.kind = "fixed"
		pay(14+8*tier, 4+2*tier)
		e.roadDialog(x, "robbed_done")
	case "fire":
		if x.kind != "camp" {
			return
		}
		e.clock.AdvanceTicks(ticksTo(e.clock, innMorning))
		e.slept()
		for _, m := range e.party.Members {
			_, mx := e.hp(m.Name)
			e.setHP(m.Name, mx)
		}
		x.kind = "slept"
		e.roadDialog(x, "camp_after")
		e.tell("You sleep by the fire until morning, warm and fed.")
		e.rested = true
	case "parcel":
		if x.kind != "parcel" {
			return
		}
		if len(e.jobs) >= maxJobs {
			e.tell("You have your hands full with the jobs you've taken already.")
			return
		}
		done()
		x.kind = ""
		e.removeNPCs(func(n *NPC) bool { return n.Name == x.who })
		to, from := x.a, x.b
		if e.infra.Name(to) != x.names["{to}"] {
			to, from = from, to
		}
		dist := geom.Isqrt(e.dist2(x.at, mainPos(to.X, to.Y)))
		e.story.Give(parcelItem, 1)
		e.jobs = append(e.jobs, job{ID: x.jobID(), Kind: jobDeliver, From: e.infra.Name(from), FromX: from.X, FromY: from.Y,
			Target: e.infra.Name(to), TX: to.X, TY: to.Y, Radius: to.Radius, TakenTicks: e.clock.Ticks(),
			Text:  "A parcel lost on the road, to go to " + e.infra.Name(to) + ".",
			Coins: 6 + int(dist/150), XP: 5 + int(dist/300)})
		e.sfx("chest")
		e.tell("You take the parcel along. The journal says where it goes.")
	}
}

// jobID is the id of the job a lost parcel becomes: like a board's, with
// the day it is from (see updateJobs).
func (x *encounter) jobID() string {
	var cx, cy, shift int64
	fmt.Sscanf(x.key, "%d,%d:%d", &cx, &cy, &shift)
	return fmt.Sprintf("%d,%d:%d:road", cx, cy, geom.FloorDiv(shift, 2)+1)
}

// walkAlong sends n along a way, towards its start or its end.
func (e *Explore) walkAlong(n *NPC, way *infra.Way, back bool) *roadWalk {
	w := &roadWalk{n: n}
	best := int64(-1)
	for k, q := range way.Pts {
		p := mainPos(geom.Mod(way.OX+geom.FloorDiv(q[0], 16), e.w.W), geom.Mod(way.OY+geom.FloorDiv(q[1], 16), e.w.H))
		w.pts = append(w.pts, p)
		if d := e.dist2(n.Pos, p); best < 0 || d < best {
			best, w.next = d, k
		}
	}
	if back {
		slices.Reverse(w.pts)
		w.next = len(w.pts) - 1 - w.next
	}
	return w
}

// updateWalkers moves those on the road, and keeps the fires burning.
func (e *Explore) updateWalkers() {
	for _, x := range e.encounters {
		if x.lit {
			if n := e.npcByName(x.who + "_fire"); n != nil {
				if t, err := e.w.Tilesets().Named(sheetWorlds, "campfire"); err == nil {
					n.Sprite.Index = e.w.Tilesets().Frame(t, animationClock(), 0, 0).Index()
				}
			}
		}
		if x.walk != nil {
			e.stepWalker(x.walk)
		}
	}
}

func (e *Explore) stepWalker(w *roadWalk) {
	n := w.n
	n.Update()
	if n.Moving() || w.next >= len(w.pts) || e.camLock != nil {
		return
	}
	if n.wait > 0 {
		n.wait--
		return
	}
	if e.tilesApart(n.Pos, e.party.Leader().Pos) <= walkerStops {
		n.wait = 60 // here comes somebody: a moment to talk
		return
	}
	dx, dy, _ := e.w.Delta(n.Pos, w.pts[w.next])
	if max(geom.Abs(dx), geom.Abs(dy)) <= 1 {
		w.next++
		return
	}
	long, short := world.Right, world.Down
	if dx < 0 {
		long = world.Left
	}
	if dy < 0 {
		short = world.Up
	}
	if geom.Abs(dy) > geom.Abs(dx) {
		long, short = short, long
	}
	for k, d := range []world.Dir{long, short} {
		if k == 1 && min(geom.Abs(dx), geom.Abs(dy)) == 0 {
			break
		}
		q, ok := e.w.Neighbor(n.Pos, d)
		if ok && !e.w.Solid(q) && e.w.Terrain(q) == world.Land && e.npcAt(q) == nil && !e.party.Reserves(q) {
			n.BeginStep(d, q, walkerTicks)
			return
		}
	}
	n.wait = 60
	w.next++ // round it, to the bend after
}

// roadLights are the camps' fires, for the light map.
func (e *Explore) roadLights(m world.MapRef) []lightSpot {
	var out []lightSpot
	for _, x := range e.encounters {
		if !x.lit || x.fire.Map != m {
			continue
		}
		t, err := e.w.Tilesets().Named(sheetWorlds, "campfire")
		if err != nil {
			continue
		}
		if li, ok := e.w.Tilesets().Light(t); ok {
			px, py := e.screen(m, x.fire.X*tile+tile/2, x.fire.Y*tile+tile/2)
			li.Radius *= 1.6 // nothing else gives light out here
			out = append(out, lightSpot{x: float64(px), y: float64(py), Light: li})
		}
	}
	return out
}

// hailsOut are the calls to be read now, by who calls.
func (e *Explore) hailsOut() map[*NPC]string {
	out := map[*NPC]string{}
	for _, x := range e.encounters {
		if x.hail == "" || x.hailed == 0 || e.clock.Ticks()-x.hailed > hailTicks {
			continue
		}
		if n := e.npcByName(x.who); n != nil {
			out[n] = x.hail
		}
	}
	return out
}
