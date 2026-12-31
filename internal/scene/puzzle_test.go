package scene

import (
	"strings"
	"testing"

	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/save"
	"github.com/noxer/worlds/internal/world"
)

// cell is a tile of the cellar.
func cell(x, y int64) world.Pos { return world.Pos{Map: world.Detail("cellar"), X: x, Y: y} }

// TestCellarPuzzle: the lever opens the first door; the crate pushed onto
// the plate opens the second; a save keeps both.
func TestCellarPuzzle(t *testing.T) {
	h := newBattleHarness(t)
	store := save.Memory{}
	h.e.saves = store
	door1, door2 := h.e.puzzle.byKey["cellar/door_1"], h.e.puzzle.byKey["cellar/door_2b"]
	lever, crate := h.e.puzzle.byKey["cellar/lever_1"], h.e.puzzle.byKey["cellar/crate_1"]
	if door1 == nil || door2 == nil || lever == nil || crate == nil {
		t.Fatal("the cellar's pieces aren't all there")
	}
	// Down the hatch in the meadow.
	sp, ok := h.w.Spawn(world.MainMap, "cellar_door")
	if !ok {
		t.Fatal("no spawn by the cellar hatch")
	}
	hatch, _ := h.w.Neighbor(sp.Pos, world.Up)
	h.e.party.PlaceAll(sp.Pos, world.Up)
	h.walk(input.Up)
	h.runUntil("going down", 200, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == "cellar" })
	if h.leader().Pos != cell(7, 10) {
		t.Fatalf("down the hatch at %v, want the cellar's entrance (hatch %v)", h.leader().Pos, hatch)
	}
	// The first door is shut.
	if !h.w.Solid(door1.pos) || door1.on {
		t.Fatal("the first door is open from the start")
	}
	// To the lever (3,8): left 3, up 2 to (4,8), face left, pull.
	h.walkTo(input.Left, input.Left, input.Left, input.Up, input.Up)
	if h.leader().Pos != cell(4, 8) {
		t.Fatalf("at %v, want 4,8", h.leader().Pos)
	}
	h.walk(input.Left) // bumps the lever: it is solid
	if h.leader().Pos != cell(4, 8) || h.leader().Facing != world.Left {
		t.Fatalf("walked onto the lever: %v", h.leader().Pos)
	}
	h.press(input.Confirm)
	if !lever.on || !door1.on || h.w.Solid(door1.pos) || !h.e.story.Flag("lever.cellar/lever_1") {
		t.Fatalf("after pulling: lever %v, door %v", lever.on, door1.on)
	}
	// Through the door (8,7) into the store room: right 4 to (8,8), up.
	h.walkTo(input.Right, input.Right, input.Right, input.Right, input.Up)
	if h.leader().Pos != cell(8, 7) {
		t.Fatalf("at %v, want in the doorway 8,7", h.leader().Pos)
	}
	// The lever pulled back with someone in the doorway: it stays open.
	lever.on = false
	h.e.updatePuzzles()
	if !door1.on {
		t.Fatal("the door shut on the party")
	}
	lever.on = true
	h.e.updatePuzzles()
	// The crate (10,3) to the plate (12,6): from 9,3 push right twice,
	// from 12,2 push down three times.
	h.walkTo(input.Up, input.Up, input.Up, input.Up, input.Right)
	if h.leader().Pos != cell(9, 3) {
		t.Fatalf("at %v, want 9,3", h.leader().Pos)
	}
	h.walkTo(input.Right, input.Right)
	if crate.pos != cell(12, 3) || h.leader().Pos != cell(11, 3) {
		t.Fatalf("after pushing right twice: crate %v, leader %v", crate.pos, h.leader().Pos)
	}
	h.walkTo(input.Up, input.Right)
	if h.leader().Pos != cell(12, 2) {
		t.Fatalf("at %v, want 12,2", h.leader().Pos)
	}
	if door2.on {
		t.Fatal("the second door is open before the crate is on the plate")
	}
	h.walkTo(input.Down, input.Down)
	if crate.pos != cell(12, 5) || door2.on {
		t.Fatalf("crate at %v (door %v), want just short of the plate", crate.pos, door2.on)
	}
	h.walkTo(input.Down)
	if crate.pos != cell(12, 6) {
		t.Fatalf("crate at %v, want on the plate 12,6", crate.pos)
	}
	for _, k := range []string{"cellar/door_2a", "cellar/door_2b", "cellar/door_2c"} {
		if d := h.e.puzzle.byKey[k]; !d.on || h.w.Solid(d.pos) {
			t.Fatalf("the crate on the plate didn't open %s", k)
		}
	}
	// Against the wall it won't go.
	h.walkTo(input.Down)
	if crate.pos != cell(12, 6) || h.leader().Pos != cell(12, 5) {
		t.Fatalf("crate moved to %v, leader at %v", crate.pos, h.leader().Pos)
	}
	// Save, scramble, load.
	h.press(input.Menu)
	h.menuTo("Save")
	h.menuTo("1")
	h.e.moveBlock(crate, crate.home)
	h.e.story.SetFlag("lever.cellar/lever_1", false)
	h.e.restorePuzzles(nil)
	if door1.on || door2.on {
		t.Fatal("scrambling didn't shut the doors")
	}
	h.press(input.Menu)
	h.menuTo("Load")
	h.menuTo("1")
	h.runUntil("loading", 200, func() bool { return h.e.fade == 0 })
	if !lever.on || crate.pos != cell(12, 6) || !door1.on || !door2.on {
		t.Fatalf("after loading: lever %v, crate %v, doors %v %v", lever.on, crate.pos, door1.on, door2.on)
	}
	if !h.w.Solid(crate.pos) || h.w.Solid(crate.home) {
		t.Error("the crate's blocking didn't move with it")
	}
}

// TestPlateUnderTheParty: standing on a plate presses it; stepping off
// lets it up.
func TestPlateUnderTheParty(t *testing.T) {
	h := newBattleHarness(t)
	plate, door2 := h.e.puzzle.byKey["cellar/plate_1"], h.e.puzzle.byKey["cellar/door_2b"]
	h.e.party.PlaceAll(plate.pos, world.Up)
	h.tick(input.Frame{})
	if !plate.on || !door2.on {
		t.Fatal("the party on the plate doesn't press it")
	}
	h.e.party.PlaceAll(cell(10, 6), world.Up)
	h.tick(input.Frame{})
	if plate.on || door2.on {
		t.Fatal("the plate stays down with nobody on it")
	}
}

// TestStuckCrateResets: a crate pushed into a corner goes back when the
// party leaves; one on its plate stays.
func TestStuckCrateResets(t *testing.T) {
	h := newBattleHarness(t)
	crate := h.e.puzzle.byKey["cellar/crate_1"]
	h.e.party.PlaceAll(cell(7, 10), world.Up)
	h.tick(input.Frame{})
	h.e.moveBlock(crate, cell(14, 1)) // in the corner
	h.e.warp = &world.Warp{To: h.e.home}
	h.e.fade = fadeTicks
	h.runUntil("leaving", 200, func() bool { return h.e.fade == 0 })
	if crate.pos != crate.home || !h.w.Solid(crate.home) || h.w.Solid(cell(14, 1)) {
		t.Fatalf("after leaving: crate at %v", crate.pos)
	}
	// On its plate, it stays.
	h.e.party.PlaceAll(cell(7, 10), world.Up)
	h.e.moveBlock(crate, cell(12, 6))
	h.e.warp = &world.Warp{To: h.e.home}
	h.e.fade = fadeTicks
	h.runUntil("leaving", 200, func() bool { return h.e.fade == 0 })
	if crate.pos != cell(12, 6) {
		t.Fatalf("the crate left its plate: %v", crate.pos)
	}
}

// TestNotShutInTheBackRoom: the crate pushed past the plate, the party
// went in while one of them held the plate down, and after the fight the
// doors shut behind them. The lever inside opens them again.
func TestNotShutInTheBackRoom(t *testing.T) {
	h := newBattleHarness(t)
	for _, n := range h.e.npcs { // the bandits are beaten
		if n.enemy != "" && !n.Pos.Map.IsMain() {
			h.e.story.SetFlag(defeatedFlag(n), true)
			n.active, n.defeated = false, true
		}
	}
	crate, door := h.e.puzzle.byKey["cellar/crate_1"], h.e.puzzle.byKey["cellar/door_2b"]
	h.e.moveBlock(crate, cell(14, 6)) // past the plate, into the corner
	h.e.party.PlaceAll(cell(6, 4), world.Right)
	h.tick(input.Frame{})
	if door.on {
		t.Fatal("the doors are open with nothing on the plate")
	}
	h.walk(input.Right)
	if h.leader().Pos != cell(6, 4) {
		t.Fatalf("walked through a shut door to %v", h.leader().Pos)
	}
	// The lever by the doors, from below.
	h.e.party.PlaceAll(cell(6, 2), world.Up)
	h.tick(input.Frame{})
	h.press(input.Confirm)
	if !door.on {
		t.Fatal("the lever inside doesn't open the doors")
	}
	h.e.party.PlaceAll(cell(6, 4), world.Right)
	h.tick(input.Frame{})
	h.walkTo(input.Right, input.Right)
	if h.leader().Pos != cell(8, 4) {
		t.Fatalf("still shut in: at %v", h.leader().Pos)
	}
}

// TestWedgedCrate: a crate that can no longer reach its plate says so when
// bumped; one that still can doesn't.
func TestWedgedCrate(t *testing.T) {
	h := newBattleHarness(t)
	crate := h.e.puzzle.byKey["cellar/crate_1"]
	for _, c := range []struct {
		at     world.Pos
		wedged bool
	}{
		{crate.home, false},
		{cell(13, 6), false}, // next to the plate, on the wall: push it left
		{cell(12, 6), false}, // on it
		{cell(14, 1), true},  // a corner
		{cell(14, 6), true},  // the corner past the plate
		{cell(10, 1), true},  // along the top wall: never back down
	} {
		h.e.moveBlock(crate, c.at)
		if got := h.e.wedged(crate); got != c.wedged {
			t.Errorf("crate at %v: wedged %v, want %v", c.at, got, c.wedged)
		}
	}
	// Bumped in the corner, it says how to get it back.
	h.e.moveBlock(crate, cell(14, 1))
	h.e.party.PlaceAll(cell(13, 1), world.Right)
	h.tick(input.Frame{})
	h.walk(input.Right)
	if h.e.notice == nil || !strings.Contains(h.e.notice.text, "Leave, and it'll be back") {
		t.Fatalf("bumping the wedged crate: notice %+v", h.e.notice)
	}
	// It can't be pushed off its plate into the corner behind, only back.
	h.e.moveBlock(crate, cell(12, 6))
	if h.e.pushBlock(crate, world.Right) && h.e.wedged(crate) {
		t.Errorf("pushed off its plate to %v, for good", crate.pos)
	}
	pool := h.e.puzzle.byKey["archive_2/crate_1"]
	for _, b := range h.e.basins {
		if b.key == "archive_2/west_pool" {
			h.e.setBasin(b, true)
		}
	}
	plate := world.Pos{Map: world.Detail("archive_2"), X: 5, Y: 13}
	h.e.moveBlock(pool, plate)
	if h.e.pushBlock(pool, world.Down) || pool.pos != plate {
		t.Errorf("pushed off its plate against the wall, to %v", pool.pos)
	}
}

// TestLocksAfterLoading: every lock opens after loading a save from before
// it was opened, however often it is loaded, and shuts again on loading one.
func TestLocksAfterLoading(t *testing.T) {
	h := newBattleHarness(t)
	st, err := h.e.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for round := range 3 {
		if err := h.e.Restore(st); err != nil {
			t.Fatal(err)
		}
		for _, p := range h.e.puzzle.all {
			if p.kind != pzLock || h.e.fogged[p.pos] {
				continue
			}
			n++
			if !h.w.Solid(p.pos) {
				t.Errorf("round %d: %s is open", round, p.key)
			}
			if h.e.openLock(p); h.w.Solid(p.pos) {
				t.Errorf("round %d: %s can't be walked through once unlocked", round, p.key)
			}
		}
	}
	if n == 0 {
		t.Fatal("no locks")
	}
}
