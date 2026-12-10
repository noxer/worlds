package scene

import (
	"fmt"
	"testing"

	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/world"
)

// TestCaves: in at a cave mouth, into a cave carved for it; its groups and
// its chest can be reached from the entrance; the chest is taken once;
// out again at the mouth.
func TestCaves(t *testing.T) {
	h := newBattleHarness(t)
	cave := h.poiNear(infra.POICave)
	mouth := world.Pos{Map: world.Main, X: cave.S.X, Y: cave.S.Y}
	if id, ok := h.w.Bump(mouth); !ok || id != "cave_mouth" || !h.w.Solid(mouth) {
		t.Fatalf("the mouth: bump %q %v, solid %v", id, ok, h.w.Solid(mouth))
	}
	step, _ := h.w.Neighbor(mouth, world.Down)
	h.e.party.PlaceAll(step, world.Up)
	h.tick(input.Frame{})
	h.walk(input.Up)
	h.runUntil("going in", 200, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == caveMap })
	inside := h.leader().Pos.Map
	if inside.Instance != h.e.caveInstance(cave) || !h.w.Carved(inside) {
		t.Fatalf("in %v, carved %v", inside, h.w.Carved(inside))
	}
	h.tick(input.Frame{})
	h.e.updateWild()
	// What can be walked to from the entrance (the creatures standing
	// aside), and the tiles next to it.
	reach := map[world.Pos]bool{h.leader().Pos: true}
	near := map[world.Pos]bool{}
	for todo := []world.Pos{h.leader().Pos}; len(todo) > 0; {
		q := todo[0]
		todo = todo[1:]
		for _, d := range world.Dirs {
			r, ok := h.w.Neighbor(q, d)
			if !ok || reach[r] {
				continue
			}
			near[r] = true
			if !h.w.Solid(r) && h.w.Terrain(r) == world.Land {
				reach[r] = true
				todo = append(todo, r)
			}
		}
	}
	groups := map[string]int{}
	for _, n := range h.e.npcs {
		if n.wild != "" && n.Pos.Map == inside {
			groups[n.wild]++
			if !reach[n.Pos] {
				t.Errorf("%s at %v can't be reached", n.Name, n.Pos)
			}
		}
	}
	if len(groups) < 2 {
		t.Fatalf("groups %v", groups)
	}
	chest := h.e.pickupByKey(fmt.Sprintf("cave:%d", inside.Instance))
	if chest == nil || !h.w.Solid(chest.pos) || !near[chest.pos] {
		t.Fatalf("no chest, or out of reach: %+v, reach %d", chest, len(reach))
	}
	for _, n := range h.e.npcs { // all beaten
		if n.wild != "" && n.Pos.Map == inside {
			n.defeated, n.active = true, false
			h.e.wildBeat(n)
		}
	}
	h.e.updateWild()
	coins := h.e.story.Count("coin")
	for _, d := range world.Dirs {
		if q, _ := h.w.Neighbor(chest.pos, d); reach[q] {
			h.faceAndPress(chest.pos, d)
			break
		}
	}
	if h.e.story.Count("coin") <= coins {
		t.Fatalf("the chest: %d coins (had %d)", h.e.story.Count("coin"), coins)
	}
	// Out at the mouth.
	exit := world.Pos{Map: inside, X: caveEntX, Y: caveEntY}
	h.e.party.PlaceAll(exit, world.Down)
	h.walk(input.Down)
	h.runUntil("going out", 200, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.IsMain() })
	if h.leader().Pos != step {
		t.Errorf("out at %v, want %v", h.leader().Pos, step)
	}
}
