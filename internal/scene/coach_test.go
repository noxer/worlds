package scene

import (
	"strings"
	"testing"

	"github.com/noxer/worlds/internal/combat"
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

// TestTryOn: something new is put on by whoever it helps, with a word on the
// gear page the first time; what helps nobody stays in the bag.
func TestTryOn(t *testing.T) {
	h := newBattleHarness(t)
	h.e.story.SetFlag(openingFlag, true)
	buy := func(id string) string {
		h.e.story.Give("coin", 1000)
		s := &Shop{e: h.e}
		s.buy(id)
		return s.msg
	}
	if m := buy("iron_sword"); !strings.Contains(m, "Ari takes it") || h.e.worn("Ari", "weapon") != "iron_sword" {
		t.Errorf("a sword: %q, Ari has %q", m, h.e.worn("Ari", "weapon"))
	}
	if buy("iron_sword"); h.e.worn("Dagny", "weapon") != "iron_sword" {
		t.Error("the second sword isn't Dagny's")
	}
	if m := buy("iron_sword"); strings.Contains(m, "takes it") || h.e.story.Count("iron_sword") != 1 {
		t.Errorf("a third sword: %q", m)
	}
	if buy("harbour_steel"); h.e.worn("Ari", "weapon") != "harbour_steel" || h.e.story.Count("iron_sword") != 2 {
		t.Error("the better blade doesn't take the old one's place")
	}
	if h.e.gearHint() == "" || h.e.gearHint() != "" {
		t.Fatal("the hint about gear isn't shown once")
	}
}

// TestDefeatNearInn: a lost fight ends at the inn nearest to it.
func TestDefeatNearInn(t *testing.T) {
	h, _ := newCrowdHarness(t)
	at := func(m world.MapID) {
		h.e.party.PlaceAll(world.Pos{Map: world.Detail(m), X: 2, Y: 2}, world.Down)
	}
	for m, inn := range innOf {
		at(m)
		if got := h.e.nearInn(); got != world.Detail(inn) {
			t.Errorf("lost in %s: wakes in %v, want %s", m, got, inn)
		}
		if h.e.innName(world.Detail(inn)) == "the inn" {
			t.Errorf("%s has no name", inn)
		}
	}
	door, ok := h.e.draymoorDoor("archive")
	if !ok {
		t.Fatal("no archive")
	}
	h.e.back, h.e.hasBack = world.Pos{Map: world.Main, X: door.X, Y: door.Y + 1}, true
	at("archive_2")
	inn, _ := h.e.draymoorDoor("inn")
	h.e.defeated()
	h.runUntil("waking up", 400, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == cityInnMap })
	if h.e.back.X != inn.X || h.e.back.Y != inn.Y+1 {
		t.Errorf("out of the inn at %v, its door is %v", h.e.back, inn)
	}
	h.e.party.PlaceAll(h.e.home, world.Down)
	if got := h.e.nearInn(); got != world.Detail(innMap) {
		t.Errorf("lost at home: wakes in %v", got)
	}
}

// TestScars: who has beaten the party is still hurt the next time, up to a
// point, and the player is told what helps.
func TestScars(t *testing.T) {
	h := newBattleHarness(t)
	h.e.story.SetFlag(openingFlag, true)
	last := 1 << 30
	for i := range maxScars + 2 {
		b := h.meadowBattle()
		hp := 0
		for _, c := range b.f.Combatants() {
			if c.Team == combat.Enemy {
				hp += c.HP
			} else {
				c.HP, c.Down = 0, true
			}
		}
		if fewer := hp < last; fewer != (i <= maxScars) || hp <= 0 {
			t.Errorf("fight %d: the enemies have %d HP, before %d", i, hp, last)
		}
		last = hp
		h.playBattle(b)
	}
	if len(h.e.toasts) == 0 || !h.e.story.Flag("hint.lost3") {
		t.Error("no word on what helps")
	}
}
