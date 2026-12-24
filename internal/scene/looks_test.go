package scene

import (
	"testing"

	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/world"
)

// TestSeaLooks: where shallow and deep sea meet, both are drawn with a
// slope, and what is drawn is as deep as what is there.
func TestSeaLooks(t *testing.T) {
	h := newBattleHarness(t)
	ts := h.w.Tilesets()
	slopes := map[world.Terrain]int{}
	for dy := int64(-12); dy <= 12; dy++ {
		for dx := int64(-20); dx <= 20; dx++ {
			p := world.Pos{Map: world.Main, X: 1044270 + dx, Y: 189471 + dy}
			is := h.w.Tile(p, world.LayerGround)
			drawn, _ := h.e.looks.At(h.w, p, world.LayerGround)
			if ts.Terrain(is) != ts.Terrain(drawn) {
				t.Fatalf("%v: drawn as %v, but it is %v", p, ts.Terrain(drawn), ts.Terrain(is))
			}
			if ts.Get(drawn.Set()).Name == "depths" {
				slopes[ts.Terrain(drawn)]++
			}
		}
	}
	if slopes[world.Shallow] < 20 || slopes[world.Deep] < 20 {
		t.Errorf("hardly any slopes: %v", slopes)
	}
}

// TestRuinLooks: a ruin's walls stop whoever walks into them, its floor
// doesn't, and both are drawn with the ruins' tiles.
func TestRuinLooks(t *testing.T) {
	h := newBattleHarness(t)
	ts := h.w.Tilesets()
	at := h.leader().Pos
	seen := map[string]int{}
	for _, poi := range h.e.infra.POIsIn(at.X-1500, at.Y-1500, 3000, 3000) {
		if poi.Kind != infra.POIRuin {
			continue
		}
		for _, m := range poi.Marks {
			p := world.Pos{Map: world.Main, X: m.X, Y: m.Y}
			layer := world.LayerDeco
			if m.What == "floor" {
				layer = world.LayerGround
			}
			drawn, _ := h.e.looks.At(h.w, p, layer)
			if drawn.Empty() || ts.Get(drawn.Set()).Name != "edges" {
				t.Fatalf("%s at %v isn't drawn as a ruin's", m.What, p)
			}
			if solid := m.What != "floor"; h.w.Solid(p) != solid {
				t.Errorf("%s at %v: solid %v", m.What, p, !solid)
			}
			seen[m.What]++
		}
	}
	if seen["floor"] == 0 || seen["wall"] == 0 {
		t.Errorf("no ruins found: %v", seen)
	}
}
