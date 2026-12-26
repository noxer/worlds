package scene

import (
	"strings"
	"testing"

	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/world"
)

// beat marks an enemy as beaten, as a fight won does.
func (h *harness) beat(name string) {
	h.t.Helper()
	n := h.e.npcByName(name)
	if n == nil {
		h.t.Fatalf("no enemy %q", name)
	}
	n.active, n.defeated = false, true
	h.e.story.SetFlag(defeatedFlag(n), true)
	h.e.settleFog()
	h.e.updateQuests()
}

// step puts the party at (x, y) of a map and walks a step, through to
// where that leads.
func (h *harness) step(m world.MapID, x, y int64, d input.Action, to world.MapID) {
	h.t.Helper()
	h.e.party.PlaceAll(onMap(m, x, y), world.Down)
	h.tick(input.Frame{})
	h.walk(d)
	h.runUntil("into "+string(to), 300, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == to })
	h.tick(input.Frame{})
}

// TestKelmouth plays the chapter's story: Maren's letter, Odalys's flames,
// the ward without its heart, the Wolf Rocks and their keeper, Corvane's
// pearl put back, and the town dry and clear again. (TestFogSolvable
// checks the ways through the fog.)
func TestKelmouth(t *testing.T) {
	h := newBattleHarness(t)
	h.quiet()
	p := h.e.presets["kelmouth"]
	for _, f := range p.Flags {
		if f != "kel_lead" {
			h.e.story.SetFlag(f, true)
		}
	}
	flag := func(f string) {
		t.Helper()
		h.e.updateQuests()
		if !h.e.story.Flag(f) {
			t.Fatalf("flag %q isn't set", f)
		}
	}
	innStep, _ := h.w.Neighbor(h.draymoorDoor(infra.RoleInn), world.Down)
	enterInn := func() {
		h.e.party.PlaceAll(innStep, world.Up)
		h.tick(input.Frame{})
		h.walk(input.Up)
		h.runUntil("into the inn", 200, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == cityInnMap })
		h.tick(input.Frame{})
	}
	arrive := func(m world.MapID) {
		t.Helper()
		h.runUntil("to "+string(m), 300, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == m })
		h.tick(input.Frame{})
	}
	enterInn()
	h.speakWith("maren")
	flag("quest.kelmouth")
	h.speakWith("fenn", "Row us to Kelmouth")
	arrive(kelmouthMap)

	h.speakWith("odalys")
	h.speakWith("nessa")
	flag("quest.keeper")
	if n := h.e.story.Count(flameItem); n != 2 {
		t.Fatalf("%d flames", n)
	}
	// The strongbox, once somebody has got to it.
	h.speakWith("merrow")
	h.runUntil("out of the shop", 60, func() bool {
		if h.top() != Scene(h.e) {
			h.press(input.Cancel)
		}
		return h.top() == Scene(h.e)
	})
	h.e.story.Give("merrows_box", 1)
	h.speakWith("merrow")
	flag("quest.strongbox.done")

	// The lamplighters' stair is locked; the ward's heart is gone.
	stair := h.e.pieceAt(onMap(kelmouthMap, 12, 11), pzLock)
	h.e.tryLock(stair)
	if stair.on {
		t.Fatal("the stair opens without its key")
	}
	h.e.party.PlaceAll(onMap("kelmouth_2", 28, 10), world.Up)
	w := h.e.wardAt(onMap("kelmouth_2", 28, 9))
	if w == nil {
		t.Fatal("no ward")
	}
	boss := h.e.npcByName(w.boss)
	boss.defeated = false
	h.e.touchWard(w)
	if h.e.story.Flag(w.seen) {
		t.Fatal("the ward was seen past the fogmaw")
	}
	h.beat(w.boss)
	h.e.touchWard(w)
	flag("kelmouth_ward_seen")
	h.step("kelmouth_2", 26, 5, input.Up, kelmouthMap)
	h.speakWith("odalys")
	flag("wolf_lead")
	h.e.tryLock(stair)
	if !stair.on {
		t.Fatal("Odalys's key doesn't open the stair")
	}

	// The Wolf Rocks.
	h.speakWith("fenn_kelmouth", "Row us to the Wolf Rocks")
	arrive("wolf_rocks")
	h.e.useLamp(h.e.lampAt(onMap("wolf_rocks", 6, 7)))
	h.speakWith("aldous")
	h.tick(input.Frame{})
	if h.npcByNameActive("aldous") {
		t.Fatal("Aldous is still on his rock")
	}
	if !h.e.fogged[onMap("wolf_rocks", 30, 5)] || !h.e.fogged[onMap(kelmouthMap, 30, 22)] {
		t.Fatal("no fog")
	}
	// The light-stone opens Corvane's door only while the beam is on it.
	door := h.e.pieceAt(onMap("wolf_cave", 25, 10), pzDoor)
	if door.on {
		t.Fatal("Corvane's door is open")
	}
	for _, m := range h.e.mirrors {
		if m.pos.Map.Template == "wolf_cave" {
			m.slash = !m.slash
		}
	}
	h.e.settleFog()
	h.e.updatePuzzles()
	if !door.on {
		t.Fatal("the beam on the light-stone doesn't open the door")
	}
	h.beat("wolf_cave_fog_caller_1")
	h.e.story.Give("kelmouth_pearl", 1) // his drop
	if h.e.fogged[onMap("wolf_rocks", 30, 5)] || !h.e.fogged[onMap(kelmouthMap, 30, 22)] {
		t.Fatal("beating Corvane should lift the Rocks' fog, and only that")
	}
	h.speakWith("fenn_rocks", "Row us back to Kelmouth")
	arrive(kelmouthMap)
	h.speakWith("nessa")
	flag("quest.keeper.done")

	// Down the stair, and the pearl back in the ward.
	street := onMap(kelmouthMap, 30, 18)
	if h.w.Terrain(street) != world.Deep {
		t.Fatal("the low quarter isn't flooded")
	}
	h.e.party.PlaceAll(onMap(kelmouthMap, 12, 12), world.Up)
	h.tick(input.Frame{})
	h.walk(input.Up)
	if h.leader().Pos != stair.pos {
		t.Fatalf("not through the open door: at %v", h.leader().Pos)
	}
	h.step(kelmouthMap, 12, 11, input.Up, "kelmouth_2")
	h.e.touchWard(w)
	flag(w.flag)
	fogged := 0
	for p := range h.e.fogged {
		if strings.HasPrefix(string(p.Map.Template), "kelmouth") {
			fogged++
		}
	}
	if fogged != 0 || h.w.Solid(street) || h.w.Terrain(street) != world.Land {
		t.Fatalf("Kelmouth isn't clear and dry: %d tiles in fog, terrain %v", fogged, h.w.Terrain(street))
	}
	h.step("kelmouth_2", 26, 5, input.Up, kelmouthMap)
	h.speakWith("odalys")
	flag("quest.kelmouth.home") // and then on to Maren
	h.e.story.SetFlag("hollow_lead", true)
	h.e.updateQuests()
	flag("quest.kelmouth.done")
	h.speakWith("fenn_kelmouth", "Row us back to Draymoor")
	h.runUntil("to Draymoor", 300, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.IsMain() })
	enterInn()
	h.speakWith("maren")
	flag("hollow_lead")
}

// TestDebugKelmouth: J at the end of the Gullet starts Kelmouth's chapter,
// and then goes on level by level.
func TestDebugKelmouth(t *testing.T) {
	h := newBattleHarness(t)
	h.quiet()
	h.e.party.PlaceAll(onMap("gullet_2", 3, 2), world.Down)
	h.press(input.Debug)
	for _, m := range []world.MapID{kelmouthMap, "kelmouth_1", "kelmouth_2", "wolf_rocks", "wolf_cave"} {
		h.press(input.DebugChapter)
		h.runUntil("to "+string(m), 300, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == m })
	}
	if h.e.level("Ari") < 11 || h.e.story.Count(flameItem) != 2 {
		t.Fatalf("level %d, %d flames", h.e.level("Ari"), h.e.story.Count(flameItem))
	}
}
