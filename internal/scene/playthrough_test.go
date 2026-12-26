package scene

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"testing"

	"github.com/noxer/worlds/internal/combat"
	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/world"
)

// TestPlaythrough plays the whole story with the game's own rules: real
// fights (the party's moves chosen by the AI, no items used), real wounds,
// levels and coins, the inns to heal, the shops for gear. Up to the lake
// horror the puzzles are solved by moving their pieces, and the party is
// put next to whoever it talks to; after it only the fights are played, in
// the story's order (each chapter's own test does the rest). It logs how
// the party stands after each fight, and fails if the story can't be
// finished, or the party isn't at the level a chapter was made for
// (combat.yaml's xp). STORY_RUNS=n plays it n times, each with other dice.
func TestPlaythrough(t *testing.T) {
	if testing.Short() {
		t.Skip("long")
	}
	runs, _ := strconv.Atoi(os.Getenv("STORY_RUNS"))
	for run := range max(runs, 1) {
		t.Run(fmt.Sprintf("five %d", run), func(t *testing.T) { playStory(t, true, run) })
		t.Run(fmt.Sprintf("four %d", run), func(t *testing.T) { playStory(t, false, run) })
	}
}

// playStory plays the story, with Wil in the party or without.
func playStory(t *testing.T, wil bool, run int) {
	h := newBattleHarness(t)
	dice := func() { h.e.clock.AdvanceTicks(int64(run) * 61) } // they are rolled by the clock
	status := func(what string) {
		t.Helper()
		hp, mx := 0, 0
		for _, m := range h.e.party.Members {
			a, b := h.e.hp(m.Name)
			hp, mx = hp+a, mx+b
		}
		t.Logf("%-28s level %d, HP %d/%d, %d coins", what, h.e.level("Ari"), hp, mx, h.e.story.Count("coin"))
	}
	settleFade := func() {
		h.runUntil("the fade", 400, func() bool { return h.e.fade == 0 && h.e.warp == nil })
	}
	// rest sleeps at an inn by its keeper's name and pick.
	rest := func(keeper, pick string) {
		t.Helper()
		h.speakWith(keeper, pick)
		settleFade()
	}
	losses := 0
	fight := func(what string, lead *NPC) {
		t.Helper()
		for try := 1; ; try++ {
			at, ok := h.standNear(lead.Pos, 4)
			if !ok {
				t.Fatalf("%s: nowhere to stand", what)
			}
			h.e.party.PlaceAll(at, world.Down)
			dice()
			b := newBattle(h.e, lead)
			h.stack.scenes = append(h.stack.scenes, b)
			if h.playBattle(b) == combat.Victory {
				status(what)
				return
			}
			losses++
			status(what + ": LOST")
			if try == 6 {
				t.Fatalf("%s: lost every time", what)
			}
			h.e.healAll()
			h.setTime(8, try)
		}
	}
	enemiesOn := func(m world.MapID) []*NPC {
		var out []*NPC
		for _, n := range h.e.npcs {
			if n.enemy != "" && n.active && n.Pos.Map.Template == m {
				out = append(out, n)
			}
		}
		return out
	}
	clearMap := func(m world.MapID) {
		t.Helper()
		for k := 0; k < 20; k++ {
			left := enemiesOn(m)
			if len(left) == 0 {
				return
			}
			fight(string(m)+" "+left[0].enemy, left[0])
		}
		t.Fatalf("%s: enemies left", m)
	}
	// healIfHurt sleeps at an inn when the party is below two thirds.
	healIfHurt := func(keeper, pick string) {
		hp, mx := 0, 0
		for _, m := range h.e.party.Members {
			a, b := h.e.hp(m.Name)
			hp, mx = hp+a, mx+b
		}
		if hp*3 < mx*2 && h.e.story.Count("coin") >= 6 {
			rest(keeper, pick)
			status("rested")
		}
	}

	// Brookhaven: the elder's slimes.
	h.speakWith("elder", "Is there work")
	b := h.meadowBattle()
	h.stack.scenes = h.stack.scenes[:len(h.stack.scenes)-1]
	h.stack.scenes = append(h.stack.scenes, b)
	if o := h.playBattle(b); o != combat.Victory {
		t.Fatalf("the meadow: %v", o)
	}
	status("the meadow")
	h.e.updateQuests()
	h.speakWith("elder")
	if !h.e.story.Flag("quest.meadow_slimes.done") {
		t.Fatal("the slimes' quest isn't done")
	}

	// Hilde's crate: the cellar.
	h.speakWith("smith", "We'll get it back")
	h.e.pullLever(h.e.puzzle.byKey["cellar/lever_1"])
	h.e.moveBlock(h.e.puzzle.byKey["cellar/crate_1"], cell(12, 6))
	h.e.updatePuzzles()
	clearMap("cellar")
	for _, pk := range h.e.pickups {
		if pk.item == "crate" {
			h.e.take(pk)
		}
	}
	h.e.updateQuests()
	h.speakWith("smith")
	if !h.e.story.Flag("quest.hilde_delivery.done") {
		t.Fatal("Hilde's quest isn't done")
	}
	rest("innkeeper", "A night's rest")
	status("Brookhaven inn")

	// The forge: what the coins buy, weapons first.
	h.speakWith("smith", "Show us")
	for _, buy := range []struct{ item, who string }{{"iron_sword", "Ari"}, {"yew_bow", "Bryn"}, {"ash_spear", "Cato"}, {"iron_sword", "Dagny"}, {"leather_vest", "Dagny"}} {
		if price := h.e.items[buy.item].Price; h.e.story.Count("coin") >= price {
			h.e.story.Take("coin", price)
			h.e.story.Give(buy.item, 1)
			h.e.wear(buy.who, h.e.items[buy.item].Equip.Slot, buy.item)
		}
	}
	for h.top() != Scene(h.e) {
		h.press(input.Cancel)
	}
	status("after the forge")

	// To Greyfell (the cart is tested elsewhere): Hale and his key.
	h.speakWith("smith", "Any other work")
	h.setTime(10, 0)
	sq, _ := h.w.Spawn(world.MainMap, "start_greyfell")
	h.e.party.PlaceAll(sq.Pos, world.Down)
	h.e.refreshReach()
	for range 120 {
		h.tick(input.Frame{})
	}
	h.speakWith("hale", "Let us go down")
	rest("kettle_keeper", "A bed for the night")

	// The mine: its doors by their pieces, its fights for real.
	h.e.openLock(h.e.puzzle.byKey["main/mine_door"])
	clearMap("mine_1")
	healIfHurt("kettle_keeper", "A bed for the night")
	h.e.moveBlock(h.e.puzzle.byKey["mine_1/crate_1"], h.e.puzzle.byKey["mine_1/plate_1"].pos)
	h.e.updatePuzzles()
	h.e.openLock(h.e.puzzle.byKey["mine_1/lock_1"])
	clearMap("mine_2")
	healIfHurt("kettle_keeper", "A bed for the night")
	for _, k := range []string{"mine_2/lever_1", "mine_2/lever_2"} {
		h.e.pullLever(h.e.puzzle.byKey[k])
	}
	// The cave: the spiders by the shore, then the lake horror rested for.
	for _, n := range enemiesOn("cave") {
		if n.enemy != "lake_horror" && n.active {
			fight("cave "+n.enemy, n)
		}
	}
	rest("kettle_keeper", "A bed for the night")
	status("before the lake horror")
	clearMap("cave")
	h.e.updateQuests()

	// Hale.
	h.e.party.PlaceAll(sq.Pos, world.Down)
	h.e.refreshReach()
	for range 120 {
		h.tick(input.Frame{})
	}
	h.speakWith("hale")
	if !h.e.story.Flag("quest.greyfell_deep.report") {
		t.Fatal("the Greyfell Deep isn't done")
	}
	status("Greyfell is safe")

	// On from there, by the sea. The puzzles and the talking are tested in
	// each chapter's own test; here the fights are fought in the story's
	// order, with the levels, coins and gear the ones before them gave.
	hurt := func() bool {
		hp, mx := 0, 0
		for _, m := range h.e.party.Members {
			a, b := h.e.hp(m.Name)
			hp, mx = hp+a, mx+b
		}
		return hp*5 < mx*3
	}
	rests := 0
	level := func(m world.MapID, flags ...string) {
		t.Helper()
		clearFog(h.e)
		h.e.updateHidden()
		for {
			var next *NPC
			for _, n := range enemiesOn(m) { // the boss last
				if next == nil || h.e.combat.Combatants[next.enemy].Boss {
					next = n
				}
			}
			if next == nil {
				break
			}
			if hurt() || h.e.combat.Combatants[next.enemy].Boss && h.e.hurt() {
				h.e.camp() // as a player would, without walking back to an inn
				rests++
			}
			fight(string(m)+" "+next.enemy, next)
			h.e.updateHidden()
		}
		for _, pk := range slices.Clone(h.e.pickups) {
			if pk.pos.Map.Template == m {
				h.e.take(pk)
			}
		}
		for _, f := range flags {
			h.e.story.SetFlag(f, true)
		}
		h.e.updateQuests()
		h.e.updateHidden()
	}
	// wearBest puts on the best of what the party has or can pay for.
	wearBest := func(shop string) {
		for _, m := range h.e.party.Members {
			for _, slot := range []string{"weapon", "armour"} {
				worth := func(id string) int {
					if id == "" {
						return 0
					}
					q := h.e.items[id].Equip
					return 6*q.Power + 6*q.Guard + q.HP
				}
				best, buy := h.e.worn(m.Name, slot), false
				for id, it := range h.e.items {
					q := it.Equip
					if q == nil || q.Slot != slot || len(q.Who) > 0 && !slices.Contains(q.Who, m.Name) || worth(id) <= worth(best) {
						continue
					}
					if h.e.story.Count(id) > 0 {
						best, buy = id, false
					} else if s := h.e.shops[shop]; slices.Contains(s.Sells, id) && it.Price <= h.e.story.Count("coin") {
						best, buy = id, true
					}
				}
				if best != h.e.worn(m.Name, slot) {
					if buy {
						h.e.story.Take("coin", h.e.items[best].Price)
						h.e.story.Give(best, 1)
					}
					h.e.wear(m.Name, slot, best)
				}
			}
		}
	}
	if wil {
		h.e.recruit("Wil")
	}
	level("cave") // what lies there
	wearBest("forge")
	h.e.story.SetFlag("pearl_lead", true)
	for _, c := range []struct {
		name, shop string
		level      int // that it was made for
		maps       []world.MapID
		flags      []string
	}{
		{"the archive", "", 6, []world.MapID{"archive_1", "archive_2", "archive_3"}, []string{"ysolde_seen", "draymoor_archive", "ward_mended", "pearl_told"}},
		{"the Gullet", "saltmere", 9, []world.MapID{"gullet_1", "gullet_2"}, []string{"tide_lead", "ilse_met", "tide_told", "tam_missing", "tam_found", "tam_thanked"}},
		{"Kelmouth", "kelmouth", 11, []world.MapID{"kelmouth_1", "kelmouth_2", "wolf_rocks", "wolf_cave"}, []string{"kel_lead", "flames_given", "kelmouth_ward_seen", "wolf_lead", "kelmouth_mended", "kel_thanked", "keeper_missing", "keeper_found", "keeper_thanked"}},
		{"the Hollow Isle", "", 13, []world.MapID{"hollow_isle", "hollow_1", "hollow_2"}, []string{"hollow_lead", "isle_lead", "hedda_met"}},
	} {
		h.e.healAll()
		wearBest(c.shop)
		status("before " + c.name)
		if l := h.e.level("Ari"); l < c.level-1 || l > c.level+1 {
			t.Errorf("%s was made for level %d; the party comes at level %d", c.name, c.level, l)
		}
		for _, m := range c.maps {
			level(m)
			wearBest("")
		}
		level("", c.flags...)
		for range 8 {
			h.e.updateQuests()
		}
		for _, m := range h.e.party.Members {
			t.Logf("    %-6s %s, %s", m.Name, h.e.worn(m.Name, "weapon"), h.e.worn(m.Name, "armour"))
		}
	}
	level("hollow_3") // the knight before the king
	h.e.story.SetFlag("king_woken", true)
	level("hollow_3")
	status("the end")
	if losses > 6 {
		t.Errorf("lost %d fights", losses)
	}
	t.Logf("%d fights lost, %d rests on the way", losses, rests)

	// After the end: the counting house, then a great beast of each kind.
	losses, rests = 0, 0
	h.e.story.Give("hallow_crown", 1)
	h.e.story.SetFlag("isle_end", true)
	h.e.healAll()
	wearBest("kelmouth")
	level("counting_1")
	wearBest("")
	level("counting_2")
	wearBest("")
	level("counting_3") // the clerks before the desk
	h.e.story.SetFlag("count_called", true)
	level("counting_3")
	status("the counting house")
	x, y := h.e.home.X-5400, h.e.home.Y-300
	for !func() bool { _, ok := h.e.wildSpots(x, y, 3); return ok }() {
		x++
	}
	for _, g := range h.e.wild.Great {
		wearBest("")
		if h.e.hurt() {
			h.e.camp()
		}
		spots, _ := h.e.wildSpots(x, y, 1+len(g.With))
		h.e.placeGroup(wildGroup{key: "great " + g.Kind, spots: spots, kinds: append([]string{g.Kind}, g.With...)})
		fight("great "+g.Kind, h.npc("wild_great "+g.Kind+"_0"))
	}
	status("after the end")
	if losses > 4 {
		t.Errorf("lost %d fights after the end", losses)
	}
	t.Logf("%d fights lost after the end", losses)
}
