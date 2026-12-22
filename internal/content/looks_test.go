package content

import (
	"testing"

	"github.com/noxer/worlds/assets"
	"github.com/noxer/worlds/internal/world"
)

// TestLooks: round Brookhaven, what is drawn joins up, and nothing drawn
// says otherwise than the map about where one can go.
func TestLooks(t *testing.T) {
	c, err := LoadWith(assets.FS, Options{})
	if err != nil {
		t.Fatal(err)
	}
	w := c.World
	ts := w.Tilesets()
	looks, err := world.NewLooks(ts)
	if err != nil || looks == nil {
		t.Fatalf("no looks: %v", err)
	}
	cobble := ts.MustTile("tinytown", 43)
	changed, cobbles := 0, 0
	for y := int64(193752); y < 193852; y++ {
		for x := int64(-24); x < 76; x++ {
			p, _ := w.Normalize(world.Pos{Map: world.Main, X: x, Y: y})
			for l := range world.NumLayers {
				is := w.Tile(p, l)
				drawn, over := looks.At(w, p, l)
				if is == cobble {
					cobbles++
					if ts.Get(drawn.Set()).Name != "edges" {
						t.Errorf("%v: a lone cobble", p)
					}
				}
				if is == drawn {
					continue
				}
				changed++
				if ts.Terrain(is) != ts.Terrain(drawn) {
					t.Errorf("%v: drawn as other terrain", p)
				}
				if ts.Solid(drawn) && !w.Solid(p) || !over.Empty() && !w.Solid(p) {
					t.Errorf("%v: drawn solid, but isn't", p)
				}
			}
		}
	}
	if changed == 0 || cobbles == 0 {
		t.Errorf("%d tiles drawn differently, %d cobbles", changed, cobbles)
	}
}
