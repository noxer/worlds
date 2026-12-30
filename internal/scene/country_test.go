package scene

import (
	"testing"

	"github.com/noxer/worlds/internal/geom"
	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/world"
)

// inPatch is a tile of a patch on the main map.
func (h *harness) inPatch(patch world.MapID, x, y int64) world.Pos {
	h.t.Helper()
	o, ok := h.w.PatchOrigin(patch)
	if !ok {
		h.t.Fatalf("no patch %s", patch)
	}
	p, _ := h.w.Offset(o, x, y)
	return p
}

func (h *harness) wantFlags(flags ...string) {
	h.t.Helper()
	h.e.updateQuests()
	for _, f := range flags {
		if !h.e.story.Flag(f) {
			h.t.Fatalf("flag %q isn't set", f)
		}
	}
}

// atInn takes the party into the inn of a village near Brookhaven.
func (h *harness) atInn(name string) {
	h.t.Helper()
	p := h.e.home
	for _, s := range h.e.infra.SitesIn(p.X-8000, p.Y-8000, 16_000, 16_000) {
		if h.e.infra.Name(s.S) == name {
			step, _ := h.w.Neighbor(h.doorOf(s, infra.RoleInn), world.Down)
			h.e.party.PlaceAll(step, world.Up)
			h.tick(input.Frame{})
			h.walk(input.Up)
			h.runUntil("the inn", 300, func() bool { return h.e.fade == 0 && !h.leader().Pos.Map.IsMain() })
			h.tick(input.Frame{})
			return
		}
	}
	h.t.Fatalf("no village %s", name)
}

// TestCountryByThePath: the small places lie a few steps from the path the
// quest log names, and can be walked to from it.
func TestCountryByThePath(t *testing.T) {
	h, in := newCrowdHarness(t)
	for _, c := range []struct {
		patch    world.MapID
		x, y     int64 // somewhere one comes to in it
		from, to string
	}{
		{"mill", 12, 10, "Redbridge", "Brookhaven"},
		{"moot", 11, 7, "Garwick", "Redbridge"},
		{"show", 15, 12, "Marbridge", "Brookhaven"},
		{"wood", 14, 16, "", ""}, // from the show
	} {
		p := h.inPatch(c.patch, c.x, c.y)
		if h.w.Solid(p) {
			t.Fatalf("%s: %v is solid", c.patch, p)
		}
		var reached func(world.Pos) bool
		if c.from == "" {
			show := h.inPatch("show", 15, 19)
			reached = func(q world.Pos) bool { return q == show }
		} else {
			var way *infra.Way
			for _, s := range in.Near(p.X, p.Y, 6000, infra.Village) {
				for _, ed := range in.Edges(infra.Path, s) {
					if a, b := in.Name(ed.A), in.Name(ed.B); a == c.from && b == c.to || a == c.to && b == c.from {
						way = in.WayOf(ed)
					}
				}
			}
			if way == nil {
				t.Fatalf("no path from %s to %s", c.from, c.to)
			}
			near := int64(1 << 40)
			on := map[world.Pos]bool{}
			for _, pt := range way.Pts {
				q := mainPos(geom.Mod(way.OX+geom.FloorDiv(pt[0], 16), h.w.W), geom.Mod(way.OY+geom.FloorDiv(pt[1], 16), h.w.H))
				on[q] = true
				near = min(near, h.e.dist2(p, q))
			}
			if near > 28*28 {
				t.Errorf("%s is far from the path (%d squared)", c.patch, near)
			}
			reached = func(q world.Pos) bool { return on[q] }
		}
		seen, there := map[world.Pos]bool{p: true}, false
		for queue := []world.Pos{p}; len(queue) > 0 && !there && len(seen) < 700_000; queue = queue[1:] {
			for d := range world.Dir(4) {
				q, ok := h.w.Neighbor(queue[0], d)
				if !ok || seen[q] || !h.e.walkable(q) {
					continue
				}
				seen[q] = true
				queue = append(queue, q)
				there = there || reached(q)
			}
		}
		if !there {
			t.Errorf("%s can't be walked to (%d tiles seen)", c.patch, len(seen))
		}
	}
}

// TestMill plays the story of Harrow's mill, with the truth told to Merrit
// or kept from her.
func TestMill(t *testing.T) {
	for pick, truth := range map[string]bool{"There is": true, "It got held up": false} {
		t.Run(pick, func(t *testing.T) {
			h := newBattleHarness(t)
			h.quiet()
			h.setTime(12, 0)
			h.speakWith("tilly", "We'll look into it", "We'll wait here")
			h.wantFlags("quest.mill.tilly", "night")
			if !h.e.sailsTurn() {
				t.Error("the sails stand still by night")
			}
			// In with the key; he is there by night only.
			h.e.party.PlaceAll(h.inPatch("mill", 12, 10), world.Up)
			h.tick(input.Frame{})
			h.press(input.Confirm)
			if h.top() != Scene(h.e) {
				t.Fatalf("the lock: %T", h.top())
			}
			h.walk(input.Up)
			h.runUntil("the mill", 300, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == "mill_1" })
			h.setTime(12, 0)
			h.tick(input.Frame{})
			if h.npcByNameActive("harrow") {
				t.Error("the ghost is there by day")
			}
			h.setTime(22, 0)
			h.tick(input.Frame{})
			h.speakWith("harrow")
			h.wantFlags("quest.mill.harrow")

			// The hoist: both crates onto the scales.
			h.push(onMap("mill_1", 7, 6), world.Down, 1)
			h.push(onMap("mill_1", 7, 7), world.Left, 4)
			h.push(onMap("mill_1", 10, 7), world.Down, 1)
			h.push(onMap("mill_1", 10, 8), world.Left, 7)
			if !h.e.puzzle.byKey["mill_1/hoist_door"].on {
				t.Fatal("the loft is still shut with weight on both scales")
			}
			for _, pk := range h.e.pickups {
				if pk.item == "last_sack" || pk.item == "false_weights" {
					h.e.take(pk)
				}
			}
			h.wantFlags("quest.mill.loft")
			h.speakWith("harrow", "What about the weights")
			h.atInn("Redbridge")
			h.speakWith("merrit", pick)
			h.wantFlags("quest.mill.merrit")
			if h.e.story.Flag("merrit_truth") != truth || h.e.story.Count("last_sack") != 0 {
				t.Error("Merrit has the wrong end of it")
			}
			h.setTime(22, 0)
			h.e.party.PlaceAll(onMap("mill_1", 10, 7), world.Up)
			h.tick(input.Frame{})
			h.speakWith("harrow")
			h.wantFlags("quest.mill.rest")
			h.tick(input.Frame{})
			if h.npcByNameActive("harrow") || h.e.sailsTurn() {
				t.Error("he still grinds")
			}
			h.setTime(12, 0)
			h.tick(input.Frame{})
			h.speakWith("tilly")
			h.wantFlags("quest.mill.done")
			if !h.e.sailsTurn() || h.e.story.Count("millers_coat") != boolCount(truth) {
				t.Error("the mill doesn't work by day, or the wrong thanks")
			}
		})
	}
}

func boolCount(b bool) int { return int(boolInt(b)) }

// TestMootStone plays the quarrel over the stone, which goes or stays.
func TestMootStone(t *testing.T) {
	for _, stays := range []bool{false, true} {
		h := newBattleHarness(t)
		h.quiet()
		h.setTime(12, 0)
		h.atInn("Redbridge")
		h.speakWith("merrit", "Any news")
		h.speakWith("borin")
		h.atInn("Garwick")
		h.speakWith("aldith")
		h.wantFlags("quest.stone.reeves")
		h.speakWith("moot_stone", "Sit down")
		h.tick(input.Frame{})
		if h.npcByNameActive("moot_stone") || !h.npcByNameActive("grumm") {
			t.Fatal("the stone sleeps on by night")
		}
		if stays {
			h.speakWith("grumm", "Would you like", "We'll come back")
			h.e.story.Give("honey_cake", 3)
			h.speakWith("grumm", "Would you like", "Good evening")
		} else {
			h.speakWith("grumm", "Go home")
		}
		h.wantFlags("quest.stone.night", "quest.stone.grumm")
		h.setTime(12, 0)
		h.tick(input.Frame{})
		if h.npcByNameActive("moot_stone") != stays || h.npcByNameActive("pella") {
			t.Error("the stone, or the market, isn't where it should be")
		}
		h.atInn(map[bool]string{false: "Garwick", true: "Redbridge"}[stays])
		h.speakWith(map[bool]string{false: "aldith", true: "borin"}[stays])
		h.wantFlags("quest.stone.done")
		h.tick(input.Frame{})
		if !h.npcByNameActive("pella") || !h.npcByNameActive("stall_1") {
			t.Error("no market after the peace")
		}
	}
}

// TestDancingBear plays the show's story: the bear comes back, or stays in
// the wood.
func TestDancingBear(t *testing.T) {
	for _, back := range []bool{false, true} {
		h := newBattleHarness(t)
		h.quiet()
		h.setTime(12, 0)
		h.speakWith("halloran", "We'll find her")
		h.speakWith("jonna", "The lock")
		h.wantFlags("quest.bear.jonna")
		h.speakWith("bruna")
		for _, n := range []string{"trapper_1", "trapper_2", "trapper_3", "trapper_4"} {
			h.beat(n)
		}
		h.speakWith("bruna", map[bool]string{false: "Stay", true: "Come on"}[back])
		h.wantFlags("quest.bear.wood")
		h.tick(input.Frame{})
		if h.npcByNameActive("bruna") || h.npcByNameActive("bruna_home") != back {
			t.Error("the bear isn't where she should be")
		}
		h.speakWith("jonna")
		coins := h.e.story.Count("coin")
		if back {
			h.speakWith("halloran", "No chain")
		} else {
			h.speakWith("halloran")
		}
		h.wantFlags("quest.bear.done")
		if got := h.e.story.Count("coin") - coins; got != 80*boolCount(back) || h.e.story.Count("brunas_ribbon") != boolCount(!back) {
			t.Errorf("back %v: %d coins, %d ribbons", back, got, h.e.story.Count("brunas_ribbon"))
		}
		h.speakWith("halloran", "We'll wait")
		h.speakWith("halloran", "Watch the show")
	}
}

// TestCountryOutOfOrder: done the other way round, the small stories still
// come to their ends.
func TestCountryOutOfOrder(t *testing.T) {
	h := newBattleHarness(t)
	h.quiet()
	h.setTime(12, 0)
	// The bear before anybody asked for her.
	for _, n := range []string{"trapper_1", "trapper_2", "trapper_3", "trapper_4"} {
		h.beat(n)
	}
	h.speakWith("bruna", "Come on")
	h.speakWith("halloran", "No chain")
	h.wantFlags("quest.bear.done")
	// The sack by day, without a word to the ghost.
	h.speakWith("tilly", "We'll look into it", "We'll go in")
	for _, pk := range h.e.pickups {
		if pk.item == "last_sack" {
			h.e.take(pk)
		}
	}
	h.atInn("Redbridge")
	h.speakWith("merrit", "It got held up")
	h.setTime(22, 0)
	h.e.party.PlaceAll(onMap("mill_1", 10, 7), world.Up)
	h.tick(input.Frame{})
	h.speakWith("harrow")
	h.speakWith("tilly")
	h.wantFlags("quest.mill.done")
	// The stone before either reeve.
	h.speakWith("grumm", "Go home")
	h.atInn("Garwick")
	h.speakWith("aldith")
	h.wantFlags("quest.stone.done")
}

// TestLifts: everybody who offers the party a cart takes it there, and
// nobody has to walk the story's long ways twice.
func TestLifts(t *testing.T) {
	h := newBattleHarness(t)
	h.quiet()
	h.setTime(12, 0)
	h.e.story.SetFlag("opening", true)
	arrive := func(where string, at world.Pos, within int64) {
		t.Helper()
		h.runUntil("off the cart in "+where, 400, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.IsMain() })
		h.tick(input.Frame{})
		if p := h.leader().Pos; h.w.Solid(p) || h.e.dist2(p, at) > within*within {
			t.Errorf("the cart to %s stops at %v", where, p)
		}
	}
	red, _ := h.e.innStep("Redbridge")
	gar, _ := h.e.innStep("Garwick")
	h.speakWith("tilly", "We'll look into it", "Can you take us", "To Redbridge")
	arrive("Redbridge", red, 0)
	h.atInn("Redbridge")
	h.speakWith("borin", "To Garwick")
	arrive("Garwick", gar, 0)
	h.atInn("Garwick")
	h.speakWith("aldith", "To the stone")
	arrive("the stone", h.inPatch("moot", 11, 5), 0)
	h.atInn("Garwick")
	h.speakWith("aldith", "To Redbridge")
	arrive("Redbridge", red, 0)
	h.atInn("Redbridge")
	h.speakWith("merrit", "Is there a cart", "To the mill")
	arrive("the mill", h.inPatch("mill", 12, 10), 0)
	h.atInn("Redbridge")
	h.speakWith("merrit", "Is there a cart", "To Brookhaven")
	arrive("Brookhaven", h.e.home, 0)
}

// TestRideHint: a new player is told of the bicycles on the first long way.
func TestRideHint(t *testing.T) {
	h := newBattleHarness(t)
	h.quiet()
	h.e.story.SetFlag("opening", true)
	wait := func() {
		for range 120 {
			h.tick(input.Frame{})
		}
	}
	told := func() bool {
		for _, x := range h.e.toasts {
			if x.title == "The bicycles" {
				return true
			}
		}
		return false
	}
	wait()
	if told() {
		t.Fatal("told at home")
	}
	h.e.party.PlaceAll(h.inPatch("mill", 12, 15), world.Down)
	wait()
	if !told() {
		t.Fatal("not told on the way")
	}
	if !h.e.story.Flag("hint.ride") {
		t.Error("told again and again")
	}
}
