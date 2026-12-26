package scene

import (
	"github.com/noxer/worlds/internal/combat"
	"github.com/noxer/worlds/internal/content"
	"github.com/noxer/worlds/internal/geom"
	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/world"
)

// Debug shortcuts, for trying things out; they work while the debug
// overlay (F3) is on:
//   - T (input.DebugTravel): debugTravel, a jump to the next kind of place.
//   - J (input.DebugChapter): debugChapter, a start of the archive's, the
//     Tidecallers', Kelmouth's or the Hollow Isle's chapter, or a level further down. In a fight, J instead
//     lets the AI fight for the party as well (battle.auto, see battle.go).
//   - N (input.DebugTime): an hour on.

// debugTravel jumps (through the usual fade) to the plaza of the nearest
// generated village, then town, then city, then the end of the nearest
// ferry pier, the nearest bus stop, the nearest airport, the nearest cave
// mouth, then back home: a quick way to look at places that are hours
// apart on foot.
func (e *Explore) debugTravel() {
	if e.infra == nil {
		return
	}
	from := e.home
	var dest world.Pos
	found := false
	tiers := []infra.Tier{infra.Village, infra.Town, infra.City}
	for k := e.travel; k < len(tiers) && !found; k++ {
		e.travel = k + 1
		best := int64(-1)
		for _, s := range e.infra.Near(from.X, from.Y, 4*tiers[k].Cell(), tiers[k]) {
			if s.ID.Tier != tiers[k] || s.Fixed != "" {
				continue
			}
			if d := e.dist2(from, mainPos(s.X, s.Y)); best < 0 || d < best {
				best = d
				dest, found = e.arrivalAt(s), true
			}
		}
	}
	facing := world.Down
	if !found && e.travel == len(tiers) {
		// Then the nearest harbour with a ferry: the end of its pier,
		// looking out to sea.
		e.travel++
		if _, pier, ok := e.ferryHarbourNear(from); ok {
			end := pier.Cells[len(pier.Cells)-1]
			dest, found = mainPos(end.X, end.Y), true
			facing, _ = e.w.DirBetween(dest, mainPos(pier.Tip.X, pier.Tip.Y))
		}
	}
	if !found && e.travel == len(tiers)+1 {
		// Then the nearest bus stop, beside its post.
		e.travel++
		if st, ok := e.busStopNear(from); ok {
			// Next to the post on the side towards the road, facing it.
			pole := mainPos(st.Pole.X, st.Pole.Y)
			dx, dy, _ := e.w.Delta(pole, mainPos(st.Stop.X, st.Stop.Y))
			toRoad := world.Down
			switch {
			case geom.Abs(dx) >= geom.Abs(dy) && dx > 0:
				toRoad = world.Right
			case geom.Abs(dx) >= geom.Abs(dy):
				toRoad = world.Left
			case dy < 0:
				toRoad = world.Up
			}
			if q, ok := e.w.Neighbor(pole, toRoad); ok {
				dest, facing, found = q, toRoad.Opposite(), true
			}
		}
	}
	if !found && e.travel == len(tiers)+2 {
		// Then the nearest airport, before its departures board.
		e.travel++
		if a, ok := e.airportNear(from); ok {
			b := a.Board()
			dest, facing, found = mainPos(b.X, b.Y+1), world.Up, true
		}
	}
	if !found && e.travel == len(tiers)+3 {
		// Then the nearest cave mouth, in front of it.
		e.travel++
		if p, ok := e.caveMouthNear(from); ok {
			dest, facing, found = mainPos(p.S.X, p.S.Y+1), world.Up, true
		}
	}
	if !found {
		dest, e.travel = e.home, 0
	}
	// Somewhere free nearby.
	for r := int64(0); r < 8 && (e.w.Solid(dest) || e.w.Terrain(dest) != world.Land); r++ {
		dest, _ = e.w.Offset(dest, 1, 0)
	}
	e.warpTo(dest, facing, true)
}

// caveMouthNear returns the cave mouth nearest p, within 6000 tiles. Laying
// points of interest out is slow, so it looks in growing squares, stopping
// at the first that holds one no farther than the square's half-size
// (anything outside the square is farther).
func (e *Explore) caveMouthNear(p world.Pos) (*infra.POILayout, bool) {
	for _, r := range []int64{750, 1500, 3000, 6000} {
		best := int64(-1)
		var bp *infra.POILayout
		for _, c := range e.infra.POIsIn(p.X-r, p.Y-r, 2*r, 2*r) {
			if c.Kind != infra.POICave || len(c.Marks) == 0 {
				continue
			}
			if d := e.dist2(p, mainPos(c.S.X, c.S.Y)); best < 0 || d < best {
				best, bp = d, c
			}
		}
		if best >= 0 && (best <= r*r || r == 6000) {
			return bp, true
		}
	}
	return nil, false
}

// airportNear returns the airport nearest p.
func (e *Explore) airportNear(p world.Pos) (infra.Airport, bool) {
	best := int64(-1)
	var ba infra.Airport
	for _, s := range e.infra.Near(p.X, p.Y, 400000, infra.Metropolis) {
		a, ok := e.infra.Airport(s)
		if !ok {
			continue
		}
		if d := e.dist2(p, mainPos(a.X, a.Y)); best < 0 || d < best {
			best, ba = d, a
		}
	}
	return ba, best >= 0
}

// busStopNear returns the bus stop nearest p (of the towns within reach).
func (e *Explore) busStopNear(p world.Pos) (infra.BusStop, bool) {
	best := int64(-1)
	var bs infra.BusStop
	for _, s := range e.infra.Near(p.X, p.Y, 4*infra.Town.Cell(), infra.Town) {
		for _, edge := range e.infra.Edges(infra.Road, s) {
			r := e.infra.BusRoute(edge)
			if r == nil {
				continue
			}
			for _, st := range []infra.BusStop{r.A, r.B} {
				if d := e.dist2(p, mainPos(st.Stop.X, st.Stop.Y)); best < 0 || d < best {
					best, bs = d, st
				}
			}
		}
	}
	return bs, best >= 0
}

// ferryHarbourNear returns the harbour with a ferry nearest p (as the crow
// flies, within the longest sea lane's reach).
func (e *Explore) ferryHarbourNear(p world.Pos) (infra.Settlement, infra.Pier, bool) {
	best := int64(-1)
	var bs infra.Settlement
	var bp infra.Pier
	for _, s := range e.infra.Near(p.X, p.Y, 400000, infra.Town) {
		d := e.dist2(p, mainPos(s.X, s.Y))
		if best >= 0 && d >= best {
			continue
		}
		pier, ok := e.infra.Harbour(s)
		if !ok {
			continue
		}
		for _, edge := range e.infra.Edges(infra.SeaLane, s) {
			if len(e.infra.FerryRoute(edge)) >= 2 {
				best, bs, bp = d, s, pier
				break
			}
		}
	}
	return bs, bp, best >= 0
}

// The chapter starts (where a debug chapter start puts the party: the
// story flags set, the things given, everyone's level and gear) are in
// assets/debug.yaml (e.presets): "archive", "tidecallers",
// "kelmouth" and "hollow".

// applyPreset sets the story, levels and gear of a preset, and heals
// everyone.
func (e *Explore) applyPreset(p content.DebugPreset) {
	for _, f := range p.Flags {
		e.story.SetFlag(f, true)
	}
	for it, n := range p.Give {
		e.story.Give(it, n)
	}
	if e.xp == nil {
		e.xp = map[string]int{}
	}
	for _, m := range e.party.Members {
		e.xp[m.Name] = max(e.xp[m.Name], combat.XPFor(p.Level))
		for _, it := range p.Gear[m.Name] {
			slot := e.items[it].Equip.Slot
			if worn := e.worn(m.Name, slot); worn == it || (!p.Swap && worn != "") {
				continue
			}
			e.story.Give(it, 1)
			e.wear(m.Name, slot, it)
		}
	}
	e.wounds = nil
	// The quests catch up at once; only the last news is shown.
	for range len(e.quests) * 8 {
		e.updateQuests()
	}
	if n := len(e.toasts); n > 1 {
		e.toasts, e.toastAge = e.toasts[n-1:], 0
	}
}

// debugChapter starts the archive's chapter, for trying it out (the
// "archive" preset), with the pale pearl; then a jump to the step before
// Draymoor's inn. Once Maren has given the key, it goes in at the
// archive's door; in Draymoor's inn, it starts the Tidecallers' chapter;
// in a chapter's maps it goes down a level, and at the end of the Gullet
// and of the Wolf Rocks on to the next chapter.
func (e *Explore) debugChapter() {
	// In the archive: down a level, puzzles or not.
	here := e.party.Leader().Pos.Map.Template
	down := map[world.MapID][2]string{"archive_1": {"archive_2", "arrival"}, "archive_2": {"archive_3", "arrival"},
		saltmereMap: {"gullet_1", "entrance"}, "gullet_1": {"gullet_2", "arrival"},
		kelmouthMap: {"kelmouth_1", "entrance"}, "kelmouth_1": {"kelmouth_2", "arrival"},
		"kelmouth_2": {"wolf_rocks", "landing"}, "wolf_rocks": {"wolf_cave", "arrival"},
		"hollow_isle": {"hollow_1", "arrival"}, "hollow_1": {"hollow_2", "arrival"}, "hollow_2": {"hollow_3", "arrival"},
		"counting_1": {"counting_2", "arrival"}, "counting_2": {"counting_3", "arrival"}}
	if here == "hollow_3" { // the end of the story: the counting house, after it
		if p, ok := e.presets["counting"]; ok {
			e.applyPreset(p)
			e.passage([]string{string(countingMap), "entrance"})
		}
		return
	}
	if here == "wolf_cave" { // the end of Kelmouth's: the Hollow Isle's
		if p, ok := e.presets["hollow"]; ok {
			e.applyPreset(p)
			e.passage([]string{"hollow_isle", "landing"})
		}
		return
	}
	if here == "gullet_2" { // the end of the Tidecallers' chapter: the next
		if p, ok := e.presets["kelmouth"]; ok {
			e.applyPreset(p)
			e.passage([]string{string(kelmouthMap), "quay"})
		}
		return
	}
	if next, ok := down[here]; ok {
		if here == kelmouthMap && !e.story.Flag("flames_given") {
			e.story.SetFlag("flames_given", true) // Odalys's, for whoever skips the talk
			e.story.Give(flameItem, 2)
		}
		if sp, ok := e.w.Spawn(world.MapID(next[0]), next[1]); ok {
			e.warpToSpawn(sp, 0)
		}
		return
	}
	// In Draymoor's inn: the Tidecallers' chapter, by Fenn's boat.
	if here == cityInnMap && e.hasBack {
		if s, ok := e.villageAt(e.back); ok && e.infra.Name(s.S) == archiveCity {
			e.debugTidecallers()
			return
		}
	}
	if e.infra == nil {
		return
	}
	// With Maren's key: in at the archive's door.
	if e.story.Count(archiveKey) > 0 {
		if d, ok := e.draymoorDoor(infra.RoleArchive); ok {
			e.enterArchive(d)
		}
		return
	}
	d, found := e.draymoorDoor(infra.RoleInn)
	if !found {
		return
	}
	p, ok := e.presets["archive"]
	if !ok {
		return
	}
	if e.story.Count(tidePearl) == 0 {
		e.story.Give(tidePearl, 1)
	}
	e.applyPreset(p)
	e.warpTo(mainPos(d.X, d.Y+1), world.Up, true)
	e.say("The drowned archive's chapter: level 6, the pale pearl in your pack. Maren is in the inn.")
}

// debugTidecallers starts the Tidecallers' chapter (the "tidecallers"
// preset), and takes Fenn's boat to Saltmere.
func (e *Explore) debugTidecallers() {
	p, ok := e.presets["tidecallers"]
	if !ok {
		return
	}
	e.applyPreset(p)
	e.passage([]string{string(saltmereMap), "quay"})
}
