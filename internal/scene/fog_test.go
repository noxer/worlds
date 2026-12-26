package scene

import (
	"fmt"
	"strings"
	"testing"

	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/world"
)

// TestFog: fog is solid and hides what is in it; a flame in a lamp clears
// it, and can't be taken back from where that would leave the party in it;
// another light makes it possible; the hearth calls the flames home; saves
// keep the lights.
func TestFog(t *testing.T) {
	h := newBattleHarness(t)
	h.quiet()
	at := func(x, y int64) world.Pos { return onMap(kelmouthMap, x, y) }
	h.e.party.PlaceAll(at(17, 13), world.Right)
	h.tick(input.Frame{})
	h.walk(input.Right)
	if h.leader().Pos != at(17, 13) || h.e.notice == nil || !strings.HasPrefix(h.e.notice.text, "Fog") {
		t.Fatalf("into the fog: at %v", h.leader().Pos)
	}
	// Without a flame a lamp stays cold.
	first, second := h.e.lampAt(at(17, 12)), h.e.lampAt(at(21, 12))
	h.e.useLamp(first)
	if first.lit {
		t.Fatal("lit without a flame")
	}
	h.e.story.Give(flameItem, 2)
	h.e.useLamp(first)
	if !first.lit || h.e.story.Count(flameItem) != 1 || h.e.fogged[at(20, 13)] || !h.e.fogged[at(23, 13)] {
		t.Fatal("the first lamp doesn't clear the fog round it, or clears too much")
	}
	h.e.party.PlaceAll(at(18, 13), world.Up)
	h.e.useLamp(first)
	if !first.lit || h.leader().Pos != at(18, 13) {
		t.Fatal("the flame came away with the party in its light only")
	}
	h.e.useLamp(second)
	h.e.useLamp(first)
	if first.lit || !second.lit || h.e.story.Count(flameItem) != 1 || h.e.fogged[at(24, 13)] {
		t.Fatal("not on to the second lamp")
	}
	st, err := h.e.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	h2 := newBattleHarness(t)
	h2.quiet()
	if err := h2.e.Restore(st); err != nil {
		t.Fatal(err)
	}
	h2.runUntil("loaded", 200, func() bool { return h2.e.fade == 0 })
	if h2.e.lampAt(first.pos).lit || !h2.e.lampAt(second.pos).lit || h2.e.fogged[h2.leader().Pos] || h2.e.fogged[at(24, 13)] {
		t.Fatal("the save has other lights")
	}
	// The hearth.
	h.e.party.PlaceAll(at(13, 13), world.Up)
	h.tick(input.Frame{})
	h.speakAt(at(13, 13), "Call the flames")
	if second.lit || h.e.story.Count(flameItem) != 2 {
		t.Fatalf("after the hearth: lit %v, %d flames", second.lit, h.e.story.Count(flameItem))
	}
}

// quiet takes the enemies off the hand-made maps.
func (h *harness) quiet() {
	for _, n := range h.e.npcs {
		if n.enemy != "" && !n.Pos.Map.IsMain() {
			n.active, n.defeated = false, true
		}
	}
}

// fogSearch plays every way of working the lights of a map from a start,
// with a number of flames, and reports which goals can be reached (stood
// on or next to). flames goes up by one on touching the chest at extra.
// Every state it finds must have a way back to where it began.
func fogSearch(t *testing.T, m world.MapID, from world.Pos, flames int, extra *world.Pos, goals map[string]world.Pos) map[string]bool {
	t.Helper()
	h := newBattleHarness(t)
	h.quiet()
	e := h.e
	type state struct {
		key string // lights, flames, and the region stood in
	}
	var lamps []*fogLamp
	for _, l := range e.lamps {
		if l.pos.Map.Template == m && !l.fixed {
			lamps = append(lamps, l)
		}
	}
	var turns []func()
	var where []world.Pos
	var code []func() int
	for _, b := range e.beacons {
		if b.pos.Map.Template == m {
			turns, where = append(turns, func() { b.dir = clockwise(b.dir) }), append(where, b.pos)
			code = append(code, func() int { return int(b.dir) })
		}
	}
	for _, k := range e.mirrors {
		if k.pos.Map.Template == m {
			turns, where = append(turns, func() { k.slash = !k.slash }), append(where, k.pos)
			code = append(code, func() int { return int(boolInt(k.slash)) })
		}
	}
	type node struct {
		at    world.Pos
		lit   []bool
		turns []int
		hand  int
		got   bool
	}
	set := func(n node) {
		for i, l := range lamps {
			l.lit = n.lit[i]
		}
		for i, c := range code {
			for c() != n.turns[i] {
				turns[i]()
			}
		}
		e.settleFog()
		e.updatePuzzles()
	}
	read := func(at world.Pos, hand int, got bool) node {
		n := node{at: at, hand: hand, got: got}
		for _, l := range lamps {
			n.lit = append(n.lit, l.lit)
		}
		for _, c := range code {
			n.turns = append(n.turns, c())
		}
		return n
	}
	found := map[string]bool{}
	seen := map[state]int{}
	back := map[int][]int{} // edges reversed, to check the way back
	id := func(n node, reach map[world.Pos]bool) state {
		low := n.at
		for p := range reach {
			if p.Y < low.Y || p.Y == low.Y && p.X < low.X {
				low = p
			}
		}
		return state{fmt.Sprint(n.lit, n.turns, n.hand, n.got, low.X, low.Y)}
	}
	todo := []node{read(from, flames, false)}
	set(todo[0])
	r0, _ := h.reach(from)
	seen[id(todo[0], r0)] = 0
	for k := 0; k < len(todo); k++ {
		n := todo[k]
		set(n)
		reach, near := h.reach(n.at)
		if extra != nil && !n.got && near[*extra] && !e.fogged[*extra] {
			n.got, n.hand = true, n.hand+1
		}
		for name, g := range goals {
			if (reach[g] || near[g]) && !e.fogged[g] {
				found[name] = true
			}
		}
		// try makes a change standing at p.
		try := func(p world.Pos, hand int, do func()) {
			set(n)
			do()
			if fog, _ := e.lightUp(); fog[p] {
				return
			}
			e.settleFog()
			e.updatePuzzles()
			next := read(p, hand, n.got)
			r, _ := h.reach(p)
			s := id(next, r)
			i, ok := seen[s]
			if !ok {
				i = len(todo)
				seen[s] = i
				todo = append(todo, next)
			}
			back[i] = append(back[i], k)
		}
		beside := func(p world.Pos, f func(world.Pos)) {
			for _, d := range world.Dirs {
				if q, ok := h.w.Neighbor(p, d); ok && reach[q] {
					f(q)
				}
			}
		}
		for i, l := range lamps {
			beside(l.pos, func(p world.Pos) {
				switch {
				case n.lit[i]:
					try(p, n.hand+1, func() { l.lit = false })
				case n.hand > 0:
					try(p, n.hand-1, func() { l.lit = true })
				}
			})
		}
		for i := range turns {
			beside(where[i], func(p world.Pos) { try(p, n.hand, turns[i]) })
		}
	}
	home := map[int]bool{}
	for q := []int{0}; len(q) > 0; q = q[1:] {
		if home[q[0]] {
			continue
		}
		home[q[0]] = true
		q = append(q, back[q[0]]...)
	}
	if extra == nil && len(home) != len(todo) {
		t.Errorf("%s: %d of %d states have no way back", m, len(todo)-len(home), len(todo))
	}
	t.Logf("%s with %d flames: %d states, reached %v", m, flames, len(todo), found)
	return found
}

// TestFogSolvable: with the flames the party has by then, every place that
// matters can be reached, and never with fewer than it is meant to take;
// and nothing that can be done has no way back.
func TestFogSolvable(t *testing.T) {
	chest := onMap("kelmouth_1", 11, 9)
	for _, c := range []struct {
		m      world.MapID
		spawn  string
		flames int
		extra  *world.Pos
		goals  map[string][2]int64
		reach  string // the goals to be reached; the others must not be
	}{
		{kelmouthMap, "quay", 1, nil, map[string][2]int64{"door": {38, 21}, "box": {20, 19}}, ""},
		{kelmouthMap, "quay", 2, nil, map[string][2]int64{"door": {38, 21}, "box": {20, 19}}, "door box"},
		{"kelmouth_1", "entrance", 2, nil, map[string][2]int64{"flame": {11, 9}, "stairs": {25, 19}}, "flame"},
		{"kelmouth_1", "entrance", 2, &chest, map[string][2]int64{"stairs": {25, 19}, "chest": {20, 15}}, "stairs chest"},
		{"kelmouth_2", "arrival", 1, nil, map[string][2]int64{"ward": {28, 9}}, ""},
		{"kelmouth_2", "arrival", 2, nil, map[string][2]int64{"ward": {28, 9}, "chest": {17, 18}}, "ward chest"},
		{"wolf_rocks", "landing", 0, nil, map[string][2]int64{"cave": {30, 13}, "keeper": {6, 10}}, "cave"},
		{"wolf_rocks", "landing", 2, nil, map[string][2]int64{"cave": {30, 13}, "keeper": {6, 10}, "harpoon": {26, 18}, "chest": {28, 25}}, "cave keeper harpoon chest"},
		{"wolf_cave", "arrival", 1, nil, map[string][2]int64{"boss": {29, 10}}, ""},
		{"wolf_cave", "arrival", 2, nil, map[string][2]int64{"boss": {29, 10}, "chest": {23, 19}}, "boss chest"},
		{"counting_1", "entrance", 1, nil, map[string][2]int64{"door": {17, 11}, "shell": {31, 12}}, ""},
		{"counting_1", "entrance", 2, nil, map[string][2]int64{"door": {17, 11}, "west": {12, 11}, "shell": {31, 12}, "hearth": {28, 14}, "tide": {12, 14},
			"night": {22, 12}, "riddle": {34, 14}, "chest": {34, 20}}, "door west shell hearth tide night riddle chest"},
		{"counting_2", "arrival", 0, nil, map[string][2]int64{"salt": {22, 2}, "gallery": {30, 5}}, ""},
		{"counting_2", "arrival", 2, nil, map[string][2]int64{"first": {25, 22}, "tide": {28, 23}, "salt": {22, 2}, "chest": {15, 3},
			"gallery": {30, 5}, "night": {31, 14}}, "first tide salt chest gallery night"},
	} {
		h := newBattleHarness(t)
		sp, ok := h.w.Spawn(c.m, c.spawn)
		if !ok {
			t.Fatalf("%s: no spawn %q", c.m, c.spawn)
		}
		goals := map[string]world.Pos{}
		for n, g := range c.goals {
			goals[n] = onMap(c.m, g[0], g[1])
		}
		found := fogSearch(t, c.m, sp.Pos, c.flames, c.extra, goals)
		for n := range goals {
			if want := strings.Contains(" "+c.reach+" ", " "+n+" "); found[n] != want {
				t.Errorf("%s with %d flames: %s reached: %v, want %v", c.m, c.flames, n, found[n], want)
			}
		}
	}
}

// TestFoggedEnemy: an enemy in the fog doesn't notice the party beside it,
// and does once the fog lifts.
func TestFoggedEnemy(t *testing.T) {
	h := newBattleHarness(t)
	h.quiet()
	sailor := h.e.npcByName("kelmouth_2_drowned_sailor_2")
	sailor.active, sailor.defeated = true, false
	beside, _ := h.w.Neighbor(sailor.Pos, world.Up)
	h.e.fogged[beside] = false
	h.e.party.PlaceAll(beside, world.Down)
	h.e.calm = 0
	if h.e.lookOut(); h.e.pendingBattle != nil {
		t.Fatal("a fight with somebody in the fog")
	}
	clearFog(h.e)
	if h.e.lookOut(); h.e.pendingBattle != sailor {
		t.Fatal("no fight once the fog is gone")
	}
}

// TestHearthInTheCave: the cave's hearth leaves the beams outside alone,
// or its mouth would lie in the fog; and a party that stands in the fog all
// the same (an older save) finds its way out.
func TestHearthInTheCave(t *testing.T) {
	h := newBattleHarness(t)
	h.quiet()
	mouth := onMap("wolf_rocks", 30, 12)
	for _, b := range h.e.beacons {
		if b.pos.Map == mouth.Map {
			b.dir = world.Up
		}
	}
	for _, m := range h.e.mirrors {
		if m.pos.Map == mouth.Map {
			m.slash = !m.slash
		}
	}
	h.e.settleFog()
	if h.e.fogged[mouth] {
		t.Fatal("the beam doesn't reach the cave's mouth")
	}
	h.e.party.PlaceAll(onMap("wolf_cave", 3, 9), world.Up)
	h.e.flamesHome()
	if h.e.fogged[mouth] {
		t.Fatal("the way out of the cave went dark")
	}
	h.e.party.PlaceAll(onMap("wolf_rocks", 2, 12), world.Up)
	h.e.flamesHome()
	if !h.e.fogged[mouth] {
		t.Fatal("the rocks' own hearth doesn't turn the beam back")
	}
	h.e.party.PlaceAll(mouth, world.Up)
	h.tick(input.Frame{})
	if p := h.leader().Pos; h.e.fogged[p] || p.Map != mouth.Map {
		t.Fatalf("still in the fog at %v", p)
	}
}
