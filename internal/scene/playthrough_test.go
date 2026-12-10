package scene

import (
	"testing"

	"github.com/noxer/worlds/assets"
	"github.com/noxer/worlds/internal/combat"
	"github.com/noxer/worlds/internal/content"
	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/world"
)

// TestPlaythrough plays the story from the start to the lake horror with
// the game's own rules: real fights (the party's moves chosen by the AI,
// no items used), real wounds, levels and coins, the inns to heal, the
// forge for gear. Puzzles are solved by moving their pieces, and the party
// is put next to whoever it talks to (walking is tested elsewhere). It
// logs how the party stands after each fight, and fails if the story
// can't be finished.
func TestPlaythrough(t *testing.T) {
	if testing.Short() {
		t.Skip("long")
	}
	c, err := content.Load(assets.FS)
	if err != nil {
		t.Fatal(err)
	}
	h := newBattleHarness(t)
	h.e.quests = c.Quests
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
	fight := func(what string, lead *NPC) {
		t.Helper()
		at, ok := h.standNear(lead.Pos, 4)
		if !ok {
			t.Fatalf("%s: nowhere to stand", what)
		}
		h.e.party.PlaceAll(at, world.Down)
		b := newBattle(h.e, lead)
		if b == nil {
			t.Fatalf("%s: no fight", what)
		}
		h.stack.scenes = append(h.stack.scenes, b)
		if o := h.playBattle(b); o != combat.Victory {
			status(what + ": LOST")
			t.Fatalf("%s: %v", what, o)
		}
		status(what)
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
	if !h.e.story.Flag("quest.greyfell_deep.done") {
		t.Fatal("the Greyfell Deep isn't done")
	}
	status("the end")
}
