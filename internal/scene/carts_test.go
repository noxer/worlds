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
	h.choose("rest") // and off, on arrival
	h.runUntil("getting off", 200, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.IsMain() })
	if h.e.notice == nil || !strings.Contains(h.e.notice.text, "Greyfell") {
		t.Errorf("woken with %+v", h.e.notice)
	}
	p := h.leader().Pos
	if h.w.Solid(p) || h.w.Terrain(p) != world.Land {
		t.Errorf("off at %v: not walkable land", p)
	}
	gate, _ := h.w.Spawn(world.MainMap, "cart_arrival")
	if dx, dy := p.X-gate.Pos.X, p.Y-gate.Pos.Y; dx*dx+dy*dy > 25 {
		t.Errorf("off at %v, far from Greyfell's gate %v", p, gate.Pos)
	}
}

// TestTapCart: a tap on the waiting cart gets the party in.
func TestTapCart(t *testing.T) {
	h, _ := newCrowdHarness(t)
	var post world.Pos
	for p, s := range h.e.cartStops {
		if s.Fixed == "town" {
			post = p
		}
	}
	stand, _ := h.w.Offset(post, 0, -3)
	h.e.party.PlaceAll(stand, world.Down)
	h.e.nearLines = nil
	cart := func() (world.Pos, bool) {
		for p, c := range h.e.vehicleCells {
			if !c.st.Moving && h.e.dist2(p, post) < 100 {
				return p, true
			}
		}
		return world.Pos{}, false
	}
	for range 200 {
		if _, ok := cart(); ok {
			break
		}
		h.e.clock.AdvanceTicks(360)
		h.tick(input.Frame{})
	}
	p, ok := cart()
	if !ok {
		t.Fatal("no cart waits")
	}
	h.e.goTo(p)
	h.runUntil("getting in", 2000, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == cartMap })
	if st := h.e.ride.line.At(float64(h.e.clock.Ticks())); st.Until-h.e.clock.Ticks() > boardingTicks {
		t.Errorf("it stands there for %d ticks more", st.Until-h.e.clock.Ticks())
	}
	// And one on its tailboard, before it leaves, gets off.
	for q, id := range h.e.bumps {
		if q.Map == h.leader().Pos.Map && isVehicleExit(id) {
			h.e.goTo(q)
			h.runUntil("getting off", 400, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.IsMain() })
			return
		}
	}
	t.Error("no tailboard")
}

// TestCartStopFound: whoever comes to the south gate while the cart is out
// is told, once, that it comes back; Kit there lets the party wait for it.
func TestCartStopFound(t *testing.T) {
	h, _ := newCrowdHarness(t)
	h.e.story.SetFlag(openingFlag, true)
	kit := h.npc("kit")
	at, _ := h.w.Neighbor(kit.Pos, world.Left)
	h.e.party.PlaceAll(at, world.Right)
	h.e.nearLines = nil
	stop, ok := h.e.cartStopNear(5)
	if !ok {
		t.Fatal("Kit stands far from the stop")
	}
	out := func() bool { return strings.Contains(h.e.cartNews(stop), "is out, and back at") }
	for range 70 {
		if out() {
			break
		}
		h.e.clock.Advance(1)
	}
	if !out() {
		t.Fatal("the cart never leaves")
	}
	h.e.toasts = nil
	h.e.cartHint()
	h.e.cartHint()
	if len(h.e.toasts) != 1 || !strings.Contains(h.e.toasts[0].text, "back at") {
		t.Fatalf("at the empty gate the player hears %v", h.e.toasts)
	}
	h.e.toasts = nil
	h.speakWith("kit", "When does the cart leave", "To Greyfell")
	h.runUntil("getting in", 400, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == cartMap })
}
