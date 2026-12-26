package scene

import (
	"testing"

	"github.com/noxer/worlds/internal/geom"
	"github.com/noxer/worlds/internal/infra"
)

// TestNamesUnique: no two cells of the world's grids can hold places of the
// same name, nor of a name out of the story, and names fit on the map.
func TestNamesUnique(t *testing.T) {
	h, in := newCrowdHarness(t)
	seen := map[string]infra.ID{}
	for _, id := range h.w.Templates() {
		if n := h.w.TemplateProps(id).String("title"); n != "" {
			seen[n] = infra.ID{}
		}
	}
	for tier := infra.Village; tier < infra.NumTiers; tier++ {
		for cy := range h.w.H / tier.Cell() {
			for cx := range h.w.W / tier.Cell() {
				s := infra.Settlement{ID: infra.ID{Tier: tier, CX: cx, CY: cy}}
				if at, ok := in.Get(s.ID); ok && at.Fixed != "" {
					s = at
				}
				n := in.Name(s)
				if o, dup := seen[n]; dup {
					t.Fatalf("%s is the name of both %v and %v", n, o, s.ID)
				}
				if len(n) < 3 || len(n) > 13 {
					t.Errorf("%q: too short or too long", n)
				}
				seen[n] = s.ID
			}
		}
	}
	// The country the story begins in keeps its names.
	p := h.leader().Pos
	for name, at := range map[string][2]int64{"Marbridge": {2808, 224}, "Draymoor": {34777, 33329}, "Glenminster": {-5499, -1829}} {
		x, y := geom.Mod(p.X+at[0], h.w.W), geom.Mod(p.Y+at[1], h.w.H)
		if s := in.Near(x, y, 10, infra.Village); len(s) != 1 || in.Name(s[0]) != name {
			t.Errorf("%s is not where it was", name)
		}
	}
}
