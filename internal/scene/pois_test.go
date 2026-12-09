package scene

import (
	"testing"

	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/world"
)

// poiNear finds a point of interest of a kind near Brookhaven.
func (h *harness) poiNear(kind string) *infra.POILayout {
	h.t.Helper()
	for _, p := range h.e.infra.POIsIn(1048575-4000, 193770-4000, 8000, 8000) {
		switch {
		case p.Kind != kind:
		case kind == infra.POIFarm && len(p.Spots) > 0, kind == infra.POICave && len(p.Marks) > 0,
			kind != infra.POIFarm && kind != infra.POICave && p.HasChest:
			return p
		}
	}
	h.t.Fatalf("no %s near Brookhaven", kind)
	return nil
}

// TestPOIs: a farm's farmer spares food once; a camp has bandits and a
// chest taken once; a ruin has guards.
func TestPOIs(t *testing.T) {
	h := newBattleHarness(t)
	farm := h.poiNear(infra.POIFarm)
	h.e.party.PlaceAll(world.Pos{Map: world.Main, X: farm.S.X, Y: farm.S.Y + 6}, world.Up)
	h.e.updateWild()
	h.e.updatePOIs()
	farmer := "farmer_" + poiKey(farm)
	if !h.e.hasNPC(farmer) {
		t.Fatal("no farmer")
	}
	h.speakWith(farmer, "Could you spare")
	if h.e.story.Count("honey_cake") != 2 {
		t.Fatalf("%d cakes from the farmer", h.e.story.Count("honey_cake"))
	}
	h.speakWith(farmer) // no more
	if h.e.story.Count("honey_cake") != 2 {
		t.Fatal("the farmer gave twice")
	}

	camp := h.poiNear(infra.POICamp)
	h.e.party.PlaceAll(world.Pos{Map: world.Main, X: camp.S.X, Y: camp.S.Y + 8}, world.Up)
	h.e.updateWild()
	h.e.updatePOIs()
	if h.e.hasNPC(farmer) {
		t.Error("the farmer stays when the party is far")
	}
	guards := 0
	for _, n := range h.e.npcs {
		if n.wild == poiKey(camp) {
			guards++
			if n.enemy != "bandit" && n.enemy != "bandit_archer" {
				t.Errorf("a %s guards the camp", n.enemy)
			}
		}
	}
	if guards < 2 {
		t.Fatalf("%d guards at the camp", guards)
	}
	chest := h.e.pickupByKey(poiKey(camp))
	if chest == nil || !h.w.Solid(chest.pos) {
		t.Fatal("no chest at the camp")
	}
	for _, n := range h.e.npcs { // beaten
		if n.wild == poiKey(camp) {
			n.defeated, n.active = true, false
			h.e.wildBeat(n)
		}
	}
	h.e.updateWild()
	coins := h.e.story.Count("coin")
	h.faceAndPress(chest.pos, world.Down)
	if h.e.story.Count("coin") <= coins || h.e.pickupAt(chest.pos) != nil {
		t.Fatalf("the chest: %d coins (had %d)", h.e.story.Count("coin"), coins)
	}
	st, err := h.e.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if err := h.e.Restore(st); err != nil {
		t.Fatal(err)
	}
	h.e.updatePOIs()
	if h.e.pickupAt(chest.pos) != nil {
		t.Error("the chest is full again after loading")
	}

	ruin := h.poiNear(infra.POIRuin)
	h.e.party.PlaceAll(world.Pos{Map: world.Main, X: ruin.S.X, Y: ruin.S.Y + 8}, world.Up)
	h.e.updateWild()
	h.e.updatePOIs()
	guards = 0
	for _, n := range h.e.npcs {
		if n.wild == poiKey(ruin) {
			guards++
		}
	}
	if guards == 0 || h.e.pickupByKey(poiKey(ruin)) == nil {
		t.Errorf("the ruin: %d guards", guards)
	}
}
