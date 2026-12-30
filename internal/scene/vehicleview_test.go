package scene

import (
	"math"
	"testing"

	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/world"
)

// TestViewTurnsSmoothly: along a whole line, both ways, the view neither
// jumps nor snaps round, always looks the way it goes, and stands right at
// the stops.
func TestViewTurnsSmoothly(t *testing.T) {
	h, in := newCrowdHarness(t)
	city, _, _ := stationDoor(t, in)
	line := h.e.line(in.Edges(infra.Rail, city)[0])
	w, ht := float64(h.w.W), float64(h.w.H)
	const step = 0.25
	turned := 0.0
	for _, heading := range []float64{1, -1} {
		h.e.ride = &ride{line: line, toB: heading > 0}
		px, py, pa := 0.0, 0.0, 0.0
		for k := range int(min(line.Length, 4000) / step) {
			s := float64(k) * step
			if heading < 0 {
				s = line.Length - s
			}
			x, y, a := h.e.viewAt(s, heading)
			if k > 0 {
				dx, dy := wrapDelta(x-px, w), wrapDelta(y-py, ht)
				if d := math.Hypot(dx, dy); d > 3*step {
					t.Fatalf("at %.2f, heading %v: jumped %.2f tiles", s, heading, d)
				}
				da := math.Abs(wrapDelta(a-pa, 2*math.Pi))
				if turned += da; da > 0.1 {
					t.Fatalf("at %.2f, heading %v: snapped round by %.2f", s, heading, da)
				}
			}
			px, py, pa = x, y, a
		}
	}
	if turned < 1 {
		t.Errorf("the line hardly turned (%.2f): nothing tested", turned)
	}
	for _, s := range []float64{0, line.Length} {
		x, y, _ := h.e.viewAt(s, 1)
		wx, wy, _ := line.Pos(s)
		if math.Hypot(wrapDelta(x-wx, w), wrapDelta(y-wy, ht)) > 0.01 {
			t.Errorf("at the stop %.0f: (%.2f, %.2f), want (%.2f, %.2f)", s, x, y, wx, wy)
		}
	}
}

// TestStandsUp: trees and signs stay upright as the world turns, houses and
// fences don't.
func TestStandsUp(t *testing.T) {
	h, _ := newCrowdHarness(t)
	at := h.leader().Pos
	trees, built := 0, 0
	for dy := int64(-60); dy <= 60; dy++ {
		for dx := int64(-60); dx <= 60; dx++ {
			p, ok := h.w.Offset(at, dx, dy)
			if !ok || h.w.Tile(p, world.LayerDeco).Empty() {
				continue
			}
			stands, _ := h.e.standsUp(p)
			if stands {
				trees++
			} else {
				built++
			}
			if stands && h.e.isBush(h.w.Tile(p, world.LayerDeco)) == false {
				if _, tall := h.w.Tilesets().Above(h.w.Tile(p, world.LayerDeco)); !tall {
					for _, d := range world.Dirs {
						q, _ := h.w.Neighbor(p, d)
						if n := h.w.Tile(q, world.LayerDeco); n == h.w.Tile(p, world.LayerDeco) {
							t.Errorf("%v stands up in a row", p)
						}
					}
				}
			}
		}
	}
	if trees == 0 || built == 0 {
		t.Errorf("%d things stand, %d don't", trees, built)
	}
}
