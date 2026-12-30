package scene

import (
	"strings"
	"testing"
	"time"

	"github.com/noxer/worlds/internal/geom"
	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/world"
)

// wayCells calls f for the cells along the paths and roads round the start
// until it returns true; at is a tile of the way in the cell.
func (h *harness) wayCells(f func(cx, cy int64, at world.Pos) bool) {
	h.t.Helper()
	e := h.e
	for _, s := range e.infra.Near(e.home.X, e.home.Y, 9000, infra.Village) {
		for _, edge := range e.infra.Edges(infra.Path, s) {
			way := e.infra.WayOf(edge)
			if way == nil {
				continue
			}
			for _, q := range way.Pts {
				p := mainPos(geom.Mod(way.OX+q[0]/16, h.w.W), geom.Mod(way.OY+q[1]/16, h.w.H))
				if f(geom.FloorDiv(p.X, roadCell), geom.FloorDiv(p.Y, roadCell), p) {
					return
				}
			}
		}
	}
	h.t.Fatal("no such cell on any path")
}

// encounterOf puts the party next to an encounter of a kind, one for which
// all of the conditions hold.
func (h *harness) encounterOf(kind string, conds ...func(*encounter) bool) *encounter {
	h.t.Helper()
	e := h.e
	night := kind == "camp"
	hour := 9
	if night {
		hour = 22
	}
	var x *encounter
	for day := 0; day < 6 && x == nil; day++ {
		h.setTime(hour, 0)
		e.clock.Advance(day * 24 * 60)
		h.wayCells2(func(cx, cy int64, at world.Pos) bool {
			if e.roadKind(cx, cy, e.roadShift()) != kind || h.w.Solid(at) || h.w.Terrain(at) != world.Land {
				return false
			}
			e.party.PlaceAll(at, world.Up)
			e.updateWild() // clears the locals far away
			e.updateRoads(true)
			for _, y := range e.encounters {
				ok := y.kind == kind
				for _, c := range conds {
					ok = ok && c(y)
				}
				if ok {
					x = y
					return true
				}
			}
			return false
		})
	}
	if x == nil {
		h.t.Fatalf("no %s anywhere", kind)
	}
	return x
}

// wayCells2 is wayCells that may find nothing.
func (h *harness) wayCells2(f func(cx, cy int64, at world.Pos) bool) {
	n := 0
	h.wayCells(func(cx, cy int64, at world.Pos) bool { n++; return n > 1500 || f(cx, cy, at) })
}

// TestRoadThings: all that stands by the road can be drawn.
func TestRoadThings(t *testing.T) {
	h := newBattleHarness(t)
	for _, name := range []string{"handcart 0,0", "handcart 1,0", "handcart broken 0,0", "handcart broken 1,0", "loose wheel", "milestone", "parcel", "stall blue"} {
		if _, err := h.w.Tilesets().Named("country", name); err != nil {
			t.Error(err)
		}
	}
	if _, err := h.w.Tilesets().Named(sheetWorlds, "campfire"); err != nil {
		t.Error(err)
	}
}

// TestRoadside: how much there is along the paths, off the way itself and
// never in a village, and that it is there again the same after a while.
func TestRoadside(t *testing.T) {
	h := newBattleHarness(t)
	e := h.e
	h.setTime(9, 0)
	seen, kinds := map[string]world.Pos{}, map[string]int{}
	cells := map[[2]int64]bool{}
	var worst time.Duration
	n := 0
	h.wayCells(func(cx, cy int64, at world.Pos) bool {
		if h.w.Solid(at) || h.w.Terrain(at) != world.Land {
			return false
		}
		cells[[2]int64{cx, cy}] = true
		h.w.Tile(at, 0)
		e.party.PlaceAll(at, world.Up)
		e.updateWild()
		start := time.Now()
		e.updateRoads(false)
		worst = max(worst, time.Since(start))
		for _, x := range e.encounters {
			if x.kind == "" || x.walk != nil {
				continue
			}
			if old, ok := seen[x.key]; ok && old != x.at {
				t.Errorf("%s moved from %v to %v", x.key, old, x.at)
			}
			if _, ok := seen[x.key]; !ok {
				kinds[x.kind]++
				if e.settled(x.at) {
					// The way it is on is outside; the rectangle may reach in a little.
					t.Logf("%s %s is close to a place", x.kind, x.key)
				}
				for _, npc := range e.npcs {
					if !strings.HasPrefix(npc.Name, x.who) {
						continue
					}
					e.infra.Paint(npc.Pos.X, npc.Pos.Y, 1, func(int, infra.Network) { t.Errorf("%s stands on the way", npc.Name) })
				}
			}
			seen[x.key] = x.at
		}
		n++
		return n >= 700
	})
	t.Logf("%d cells: %v; slowest update %v", len(cells), kinds, worst)
	total := 0
	for _, k := range kinds {
		total += k
	}
	if total*12 < len(cells) || total*2 > len(cells) {
		t.Errorf("%d encounters in %d cells", total, len(cells))
	}
}

// TestBrokenCart: helped once, the carter pays, and has gone the next time.
func TestBrokenCart(t *testing.T) {
	h := newBattleHarness(t)
	x := h.encounterOf("cart")
	coins, before := h.e.story.Count("coin"), h.e.clock.Minutes()
	h.speakWith(x.who, "We'll lift", "We'll walk")
	if h.e.story.Count("coin") <= coins || h.e.clock.Minutes() < before+60 {
		t.Fatalf("%d coins, %d minutes later", h.e.story.Count("coin")-coins, h.e.clock.Minutes()-before)
	}
	if h.e.hasNPC(x.who + "_loose wheel") {
		t.Error("the wheel still lies there")
	}
	coins = h.e.story.Count("coin")
	h.speakWith(x.who)
	if h.e.story.Count("coin") != coins {
		t.Error("paid twice")
	}
	// Kept in a save, too.
	st, err := h.e.Snapshot()
	if err != nil || st.Roads[x.key] == 0 {
		t.Fatalf("not in the save: %v, %v", st.Roads, err)
	}
	at := h.leader().Pos
	h.e.party.PlaceAll(h.e.home, world.Down)
	h.e.updateRoads(true)
	h.e.party.PlaceAll(at, world.Down)
	h.e.updateRoads(true)
	if h.e.hasNPC(x.who) {
		t.Error("the carter is still there")
	}
}

// TestRoadCamp: a night at the fire heals, and the fire gives light.
func TestRoadCamp(t *testing.T) {
	h := newBattleHarness(t)
	h.e.story.SetFlag("talk.first", true)
	x := h.encounterOf("camp")
	if len(h.e.roadLights(world.Main)) == 0 {
		t.Error("the fire is dark")
	}
	h.e.setHP("Ari", 1)
	h.speakWith(x.who, "Tell us a story", "We'll stay")
	if h.e.hurt() || h.e.isNight() {
		t.Errorf("still hurt or night: %v %v", h.e.wounds, h.e.clock)
	}
}

// TestLostParcel: it becomes a delivery, and lies there no more.
func TestLostParcel(t *testing.T) {
	h := newBattleHarness(t)
	x := h.encounterOf("parcel")
	h.speakWith(x.who, "Take it there")
	if len(h.e.jobs) != 1 || h.e.story.Count(parcelItem) != 1 || h.e.hasNPC(x.who) {
		t.Fatalf("jobs %+v, %d parcels", h.e.jobs, h.e.story.Count(parcelItem))
	}
	j := h.e.jobs[0]
	coins := h.e.story.Count("coin")
	h.e.party.PlaceAll(mainPos(j.TX, j.TY), world.Down)
	h.e.updateJobs()
	if len(h.e.jobs) != 0 || h.e.story.Count("coin") != coins+j.Coins {
		t.Fatalf("not delivered: %+v", h.e.jobs)
	}
	if !h.e.jobHeld(x.jobID()) {
		t.Error("it could be found again")
	}
}

// TestRobbed: the robbers don't attack first; beaten, the carter pays.
func TestRobbed(t *testing.T) {
	h := newBattleHarness(t)
	x := h.encounterOf("robbed")
	h.e.lookOut()
	if h.e.pendingBattle != nil {
		t.Fatal("they attack first")
	}
	h.speakWith(x.who)
	robbers := 0
	for _, n := range h.e.npcs {
		if n.wild == "road:"+x.key {
			robbers++
			n.defeated, n.active = true, false
			h.e.wildBeat(n)
		}
	}
	if robbers == 0 {
		t.Fatal("no robbers")
	}
	h.e.updateWild()
	h.e.updateRoads(false)
	coins := h.e.story.Count("coin")
	h.speakWith(x.who, "Look after yourself")
	if h.e.story.Count("coin") <= coins {
		t.Error("no thanks")
	}
}

// TestRoadPeople: travellers and peddlers can be talked to, milestones
// read, and who walks gets somewhere along the way.
func TestRoadPeople(t *testing.T) {
	h := newBattleHarness(t)
	for _, kind := range []string{"traveller", "peddler", "milestone"} {
		x := h.encounterOf(kind)
		d := h.e.dialogs[x.who]
		if s := strings.Join(d.Strings(), "\n"); strings.Contains(s, "{") {
			t.Errorf("%s: a placeholder is left in %q", kind, s)
		}
		if kind == "milestone" {
			h.speakWith(x.who)
			continue
		}
		h.speakWith(x.who, map[string]string{"traveller": "Safe travels", "peddler": "Just passing"}[kind])
	}
	x := h.encounterOf("traveller", func(x *encounter) bool { return x.walk != nil })
	from := x.walk.n.Pos
	for d := int64(10); d < 30; d++ {
		if p, ok := h.w.Offset(from, d, d); ok && !h.w.Solid(p) && h.w.Terrain(p) == world.Land {
			h.e.party.PlaceAll(p, world.Up)
			break
		}
	}
	for range 60 * 20 {
		h.e.updateWalkers()
	}
	if h.e.tilesApart(from, x.walk.n.Pos) < 8 {
		t.Errorf("came only from %v to %v", from, x.walk.n.Pos)
	}
}
