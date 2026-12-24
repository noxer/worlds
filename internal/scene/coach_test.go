package scene

import (
	"testing"

	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/world"
)

// TestCoach: from Tobin to Maren with nothing but what the people offer:
// Ysolde names Wystan, whose mail coach takes the party to Draymoor (no
// other way leads there), and back north again.
func TestCoach(t *testing.T) {
	h := newBattleHarness(t)
	h.quiet()
	h.e.story.SetFlag("pearl_lead", true)
	enter := func(door world.Pos, to world.MapID) {
		t.Helper()
		step, _ := h.w.Neighbor(door, world.Down)
		h.e.party.PlaceAll(step, world.Up)
		h.tick(input.Frame{})
		h.walk(input.Up)
		h.runUntil("into the inn", 200, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == to })
		h.tick(input.Frame{})
	}
	arrive := func(at world.Pos) {
		t.Helper()
		h.runUntil("off the coach", 400, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.IsMain() })
		h.tick(input.Frame{})
		if h.leader().Pos != at || h.w.Solid(at) {
			t.Fatalf("the coach stops at %v, not %v", h.leader().Pos, at)
		}
	}
	step := func(door world.Pos) world.Pos { s, _ := h.w.Neighbor(door, world.Down); return s }
	north, south := h.doorOf(h.marbridge(), infra.RoleInn), h.draymoorDoor(infra.RoleInn)

	enter(north, "village_inn")
	h.talkTo("wystan")
	if h.leader().Pos.Map.IsMain() || h.e.warp != nil {
		t.Fatal("off to Draymoor before there's a reason to go")
	}
	h.speakWith("ysolde")
	day := h.e.clock.Ticks()
	h.speakWith("wystan", "Take us to Draymoor")
	arrive(step(south))
	if h.e.clock.Ticks()-day < coachHours*60 {
		t.Error("no time passed on the way")
	}
	enter(south, cityInnMap)
	h.speakWith("maren")
	if h.e.story.Count(archiveKey) != 1 {
		t.Fatal("no key from Maren")
	}
	h.speakWith("wystan", "Take us to Marbridge")
	arrive(step(north))
	enter(north, "village_inn")
	h.speakWith("wystan", "Take us to Draymoor")
	arrive(step(south))
	enter(south, cityInnMap)
	h.speakWith("wystan", "Take us to Brookhaven")
	arrive(h.e.home)
}

// TestArchiveDirections: the way Maren describes to the archive (east along
// the street from the inn, then south, on the left) is the way it is.
func TestArchiveDirections(t *testing.T) {
	h := newBattleHarness(t)
	inn, archive := h.draymoorDoor(infra.RoleInn), h.draymoorDoor(infra.RoleArchive)
	at, _ := h.w.Neighbor(inn, world.Down)
	go1 := func(d world.Dir, stop func() bool) {
		t.Helper()
		for n := 0; !stop(); n++ {
			next, ok := h.w.Neighbor(at, d)
			if !ok || h.w.Solid(next) || n > 60 {
				t.Fatalf("no way on at %v", next)
			}
			at = next
		}
	}
	go1(world.Down, func() bool { return at.Y == inn.Y+1 })
	go1(world.Right, func() bool { return at.X == inn.X+25 })
	go1(world.Down, func() bool { return at.Y == archive.Y+1 })
	go1(world.Right, func() bool { return at.X == archive.X })
}

// TestTobinsLamp: Tobin's thanks for the lamp don't hide what the quest
// sent the party to him for.
func TestTobinsLamp(t *testing.T) {
	h := newBattleHarness(t)
	h.quiet()
	h.e.story.SetFlag("deep_done", true)
	h.e.story.Give("miners_lamp", 1)
	h.setTime(10, 0)
	sq, _ := h.w.Spawn(world.MainMap, "start_greyfell")
	h.e.party.PlaceAll(sq.Pos, world.Down) // scheduled people are placed once the party is near
	h.e.refreshReach()
	for range 120 {
		h.tick(input.Frame{})
	}
	h.speakWith("tobin")
	if !h.e.story.Flag("pearl_lead") || h.e.story.Count("miners_lamp") != 0 {
		t.Fatalf("one talk with Tobin is not enough: pearl_lead %v, %d lamps", h.e.story.Flag("pearl_lead"), h.e.story.Count("miners_lamp"))
	}
}

// TestReadBeforeUndo: the press that puts away "The flame takes" doesn't
// take the flame out again; the one after it does.
func TestReadBeforeUndo(t *testing.T) {
	h := newBattleHarness(t)
	h.e.story.Give(flameItem, 2)
	h.e.party.PlaceAll(onMap(kelmouthMap, 17, 13), world.Up)
	h.tick(input.Frame{})
	l := h.e.lampAt(onMap(kelmouthMap, 17, 12))
	for i, lit := range []bool{true, true, false, false} {
		h.press(input.Confirm)
		h.tick(input.Frame{})
		if l.lit != lit {
			t.Fatalf("after press %d the lamp is lit: %v", i+1, l.lit)
		}
	}
	// Bumping into a lamp says what a press does: that one isn't in the way.
	h.e.fogBump(l.pos)
	if h.press(input.Confirm); !l.lit {
		t.Fatal("a hint swallowed the press")
	}
}

// TestGearHint: the first thing to wear comes with where to put it on, once.
func TestGearHint(t *testing.T) {
	h := newBattleHarness(t)
	h.e.story.SetFlag(openingFlag, true)
	h.e.story.Give("herb_tonic", 1)
	if got := h.e.gearHint(); got != "" {
		t.Fatalf("a tonic is no gear: %q", got)
	}
	h.e.story.Give("leather_vest", 1)
	if h.e.gearHint() == "" || h.e.gearHint() != "" {
		t.Fatal("the hint about gear isn't shown once")
	}
}
