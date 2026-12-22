package scene

import (
	"testing"

	"github.com/noxer/worlds/internal/world"
)

// TestEdgeMask: corners count only on their own.
func TestEdgeMask(t *testing.T) {
	seen := map[int]bool{}
	for m := range 256 {
		seen[edgeMask(func(dx, dy int64) bool { return m&edgeBit(dx, dy) != 0 })] = true
	}
	if len(seen) != 47 {
		t.Errorf("%d masks, want 47", len(seen))
	}
	if got := edgeMask(func(dx, dy int64) bool { return dy == -1 }); got != 1 {
		t.Errorf("all along the north: mask %d, want 1", got)
	}
	if got := edgeMask(func(dx, dy int64) bool { return dx == 1 && dy == 1 }); got != 8 {
		t.Errorf("only the south-east corner: mask %d, want 8", got)
	}
}

// TestHighWater: every basin's walkways lie under deep water at high water
// and its pits under shallow water; let down, one is dry and the other solid.
func TestHighWater(t *testing.T) {
	h := newBattleHarness(t)
	ts := h.w.Tilesets()
	if len(h.e.basins) < 6 {
		t.Fatalf("only %d basins", len(h.e.basins))
	}
	for key, b := range h.e.basins {
		check := func(cells []world.Pos, terrain world.Terrain, solid bool) {
			for _, p := range cells {
				g := h.w.Tile(p, world.LayerGround)
				if g.Empty() || ts.Terrain(g) != terrain || ts.Solid(g) != solid {
					t.Errorf("%s, drained %v: %v is terrain %v, solid %v", key, b.drained, p, ts.Terrain(g), ts.Solid(g))
				}
			}
		}
		h.e.setBasin(b, false)
		check(b.walks, world.Deep, false)
		check(b.pits, world.Shallow, false)
		h.e.setBasin(b, true)
		check(b.walks, world.Land, false)
		check(b.pits, world.Land, true)
	}
}
