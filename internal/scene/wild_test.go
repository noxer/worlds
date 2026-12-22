package scene

import (
	"testing"

	"github.com/noxer/worlds/internal/geom"
	"github.com/noxer/worlds/internal/world"
)

// TestWildGroups: groups in the wild keep away from the start and get
// tougher with distance; they are placed near the party and taken away
// when it leaves; one beaten is back after a day, also after loading.
func TestWildGroups(t *testing.T) {
	h := newBattleHarness(t)
	home := h.e.home
	// Scan a band of cells round the start.
	tierOf := map[string]int{}
	for i, tr := range h.e.wild.Tiers {
		for _, g := range tr.Groups {
			for _, k := range g {
				if _, ok := tierOf[k]; !ok {
					tierOf[k] = i
				}
			}
		}
	}
	var far wildGroup
	found := 0
	c0x, c0y := geom.FloorDiv(home.X, wildCell), geom.FloorDiv(home.Y, wildCell)
	for dy := int64(-40); dy <= 40; dy += 2 {
		for dx := int64(-40); dx <= 40; dx += 2 {
			g, ok := h.e.wildAt(geom.Mod(c0x+dx, h.w.W/wildCell), geom.Mod(c0y+dy, h.w.H/wildCell))
			if !ok {
				continue
			}
			found++
			ddx, ddy, _ := h.w.Delta(home, g.spots[0])
			d := geom.Isqrt(ddx*ddx + ddy*ddy)
			if d < h.e.wild.Tiers[0].From-wildCell {
				t.Errorf("a group %d tiles from the start", d)
			}
			for _, p := range g.spots {
				if h.w.Solid(p) || h.w.Terrain(p) != world.Land {
					t.Errorf("a group member on %v, not open land", p)
				}
			}
			if d > 1700 && d < 3800 && far.key == "" {
				far = g
				for _, k := range g.kinds {
					if tierOf[k] > 1 {
						t.Errorf("%s at %d tiles", k, d)
					}
				}
			}
		}
	}
	if found < 50 || far.key == "" {
		t.Fatalf("%d groups found, none 2-4 km out", found)
	}

	// Near it, the group is there.
	at, ok := h.w.Offset(far.spots[0], 0, -20)
	if !ok {
		t.Fatal("off the map")
	}
	h.e.party.PlaceAll(at, world.Down)
	h.e.updateWild()
	var members []*NPC
	for _, n := range h.e.npcs {
		if n.wild == far.key {
			members = append(members, n)
		}
	}
	if len(members) != len(far.kinds) {
		t.Fatalf("%d of the group's %d placed", len(members), len(far.kinds))
	}
	// Beaten: gone, and not back until a day has passed.
	for _, n := range members {
		n.defeated, n.active = true, false
	}
	h.e.wildBeat(members[0])
	h.e.updateWild()
	count := func() int {
		k := 0
		for _, n := range h.e.npcs {
			if n.wild == far.key {
				k++
			}
		}
		return k
	}
	if count() != 0 {
		t.Fatal("the beaten group is still there")
	}
	st, err := h.e.Snapshot()
	if err != nil || st.Wild[far.key] == 0 {
		t.Fatalf("not in the save: %v, %v", st.Wild, err)
	}
	h.e.clock.AdvanceTicks(wildBack / 2)
	if err := h.e.Restore(st); err != nil {
		t.Fatal(err)
	}
	h.e.party.PlaceAll(at, world.Down)
	h.e.clock.AdvanceTicks(wildBack / 2)
	h.e.updateWild()
	if count() != 0 {
		t.Fatal("back after half a day")
	}
	h.e.clock.AdvanceTicks(wildBack)
	h.e.updateWild()
	if count() != len(far.kinds) {
		t.Fatalf("not back after a day: %d", count())
	}
	// Far away: taken away.
	away, _ := h.w.Offset(at, 500, 0)
	h.e.party.PlaceAll(away, world.Down)
	h.e.updateWild()
	if count() != 0 {
		t.Fatal("the group stays when the party is far")
	}
}

// TestWildWander: a group's members move about, within a few tiles of
// their spots, on open land.
func TestWildWander(t *testing.T) {
	h := newBattleHarness(t)
	var g wildGroup
	c0x, c0y := geom.FloorDiv(h.e.home.X, wildCell), geom.FloorDiv(h.e.home.Y, wildCell)
	for k := int64(0); k < 400 && g.key == ""; k++ {
		if gg, ok := h.e.wildAt(geom.Mod(c0x+20+k%20, h.w.W/wildCell), geom.Mod(c0y+k/20, h.w.H/wildCell)); ok {
			g = gg
		}
	}
	if g.key == "" {
		t.Fatal("no group found")
	}
	// The party far enough off not to be seen, near enough to keep it.
	at, _ := h.w.Offset(g.spots[0], 0, -30)
	h.e.party.PlaceAll(at, world.Down)
	h.e.updateWild()
	var members []*NPC
	for _, n := range h.e.npcs {
		if n.wild == g.key {
			members = append(members, n)
		}
	}
	if len(members) == 0 {
		t.Fatal("not placed")
	}
	moved := false
	for k := 0; k < 600; k++ {
		h.e.updateWander()
		h.e.clock.Tick()
		for _, n := range members {
			dx, dy, _ := h.w.Delta(n.home, n.Pos)
			if max(geom.Abs(dx), geom.Abs(dy)) > wanderRadius {
				t.Fatalf("%s wandered %d,%d from its spot", n.Name, dx, dy)
			}
			if h.w.Solid(n.Pos) || h.w.Terrain(n.Pos) != world.Land {
				t.Fatalf("%s on %v", n.Name, n.Pos)
			}
			moved = moved || n.Pos != n.home
		}
	}
	if !moved {
		t.Error("nobody moved in ten seconds")
	}
}
