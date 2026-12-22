package assets_test

import (
	"testing"

	"github.com/noxer/worlds/internal/world"
)

// TestWarpsLeadBack: a way from one hand-made map to another arrives next
// to the way back. (A pair of exits swapped would pass every other test.)
func TestWarpsLeadBack(t *testing.T) {
	c := load(t)
	type way struct{ from, to world.MapID }
	exits := map[way][]world.Pos{}
	type arrival struct {
		way
		name string
		at   world.Pos
	}
	var arrivals []arrival
	for _, o := range c.World.Objects() {
		if o.Type != "warp" {
			continue
		}
		wp := c.World.WarpAt(o.Pos)
		if wp == nil || wp.To.Map.IsMain() || o.Pos.Map.IsMain() {
			continue
		}
		k := way{o.Pos.Map.Template, wp.To.Map.Template}
		exits[k] = append(exits[k], o.Pos)
		arrivals = append(arrivals, arrival{k, o.Name, wp.To})
	}
	if len(arrivals) == 0 {
		t.Fatal("no warps")
	}
	for _, a := range arrivals {
		near := false
		for _, p := range exits[way{a.to, a.from}] {
			dx, dy := p.X-a.at.X, p.Y-a.at.Y
			near = near || dx*dx+dy*dy <= 5
		}
		if !near {
			t.Errorf("%s: %s arrives at %v, with no way back beside it", a.from, a.name, a.at)
		}
	}
}
