package scene

import (
	"testing"

	"github.com/noxer/worlds/internal/world"
)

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
