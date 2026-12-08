package scene

import (
	"strings"
	"testing"

	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/transit"
	"github.com/noxer/worlds/internal/world"
)

// TestCartJourney: Brookhaven's cart stop shows the cart to Greyfell; the
// party waits for it, rides, and gets off at Greyfell's gate.
func TestCartJourney(t *testing.T) {
	h, in := newCrowdHarness(t)
	var post world.Pos
	for p, s := range h.e.cartStops {
		if s.Fixed == "town" {
			post = p
		}
	}
	if post == (world.Pos{}) {
		t.Fatal("no cart stop in Brookhaven")
	}
	below, _ := h.w.Neighbor(post, world.Down)
	left, _ := h.w.Neighbor(post, world.Left)
	stand, facing := left, world.Right
	if h.w.Solid(left) {
		stand, facing = below, world.Up
	}
	h.e.party.PlaceAll(stand, facing)
	h.e.nearLines = nil
	h.tick(input.Frame{})
	h.press(input.Confirm)
	if _, ok := h.top().(*DialogBox); !ok {
		t.Fatalf("no timetable at the cart stop (top: %T)", h.top())
	}
	if st, ok := h.e.stopAt(post, ""); !ok || len(st.edges) != 1 || in.Name(st.edges[0].B) != "Greyfell" && in.Name(st.edges[0].A) != "Greyfell" {
		t.Fatalf("the cart stop's lines: %+v", st)
	}
	h.choose("wait")
	h.runUntil("boarding", 200, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == cartMap })
	r := h.e.ride
	if r == nil || r.line.Kind != transit.Cart || in.Name(r.to) != "Greyfell" {
		t.Fatalf("not on the cart to Greyfell: %+v", r)
	}
	// Minutes, not hours: a trot over 3.5 km.
	if mins := r.line.Travel / 360; mins < 10 || mins > 40 {
		t.Errorf("the ride takes %d minutes", mins)
	}
	// The tailboard stays latched on the way.
	for !r.line.At(float64(h.e.clock.Ticks())).Moving {
		h.tick(input.Frame{})
	}
	h.e.leaveVehicle(false)
	if h.e.fade != 0 || h.leader().Pos.Map.Template != cartMap {
		t.Fatal("got off a moving cart")
	}
	// Sit until Greyfell.
	var seat world.Pos
	for p, id := range h.e.signs {
		if id == "cart_seat" && p.Map == h.leader().Pos.Map && p.Y == 2 {
			seat = p
			break
		}
	}
	above, _ := h.w.Neighbor(seat, world.Up)
	if h.w.Solid(above) {
		above, _ = h.w.Neighbor(seat, world.Down)
		h.e.party.PlaceAll(above, world.Up)
	} else {
		h.e.party.PlaceAll(above, world.Down)
	}
	h.press(input.Confirm)
	h.choose("rest")
	h.tick(input.Frame{})
	h.tick(input.Frame{})
	if !h.e.ride.arrived || h.e.notice == nil || !strings.Contains(h.e.notice.text, "Greyfell") {
		t.Fatalf("not arrived at Greyfell: %+v, notice %+v", h.e.ride, h.e.notice)
	}
	h.e.leaveVehicle(false)
	h.runUntil("getting off", 200, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.IsMain() })
	p := h.leader().Pos
	if h.w.Solid(p) || h.w.Terrain(p) != world.Land {
		t.Errorf("off at %v: not walkable land", p)
	}
	gate, _ := h.w.Spawn(world.MainMap, "cart_arrival")
	if dx, dy := p.X-gate.Pos.X, p.Y-gate.Pos.Y; dx*dx+dy*dy > 25 {
		t.Errorf("off at %v, far from Greyfell's gate %v", p, gate.Pos)
	}
}
