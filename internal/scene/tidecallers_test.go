package scene

import (
	"testing"

	"github.com/noxer/worlds/assets"
	"github.com/noxer/worlds/internal/content"
	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/sim"
	"github.com/noxer/worlds/internal/world"
)

// setClock sets the time of day and lets the tides follow.
func (h *harness) setClock(hour, minute int) {
	h.setTime(hour, minute)
	h.e.updateTides()
}

// TestTides: the tide is out from 02:00 to 06:00 and 14:00 to 18:00; the
// flats are dry then and deep otherwise, the rock pools the other way
// round; whoever is out on the flats as the tide comes in is washed back
// to the shore; a tide stone waits for the turn.
func TestTides(t *testing.T) {
	for _, c := range []struct {
		min       int64
		low       bool
		turnsIn   int
		turnsAt   string
		turnsText string
	}{{0, false, 120, "02:00", ""}, {3 * 60, true, 180, "06:00", ""}, {10 * 60, false, 240, "14:00", ""}, {17*60 + 30, true, 30, "18:00", ""}, {23 * 60, false, 180, "02:00", ""}} {
		if lowTideAt(c.min) != c.low || tideTurns(c.min) != c.turnsIn || clockText(c.min+int64(tideTurns(c.min))) != c.turnsAt {
			t.Errorf("at %s: low %v, turns in %d", clockText(c.min), lowTideAt(c.min), tideTurns(c.min))
		}
	}
	h := newBattleHarness(t)
	shore, _ := h.w.Spawn(saltmereMap, "shore")
	h.e.party.PlaceAll(shore.Pos, world.Right)
	h.setClock(10, 0)
	flat, pool := onMap(saltmereMap, 30, 15), onMap(saltmereMap, 30, 19)
	if h.w.Terrain(flat) != world.Deep || h.w.Terrain(pool) != world.Shallow {
		t.Fatal("the flats aren't under the sea at high tide")
	}
	mouth := onMap(saltmereMap, 35, 25)
	if r, _ := h.reach(shore.Pos); r[mouth] {
		t.Fatal("the Gullet can be reached at high tide")
	}
	h.setClock(3, 0)
	if h.w.Terrain(flat) != world.Land || !h.w.Solid(pool) {
		t.Fatal("the flats aren't dry at low tide")
	}
	if r, _ := h.reach(shore.Pos); !r[mouth] {
		t.Fatal("the Gullet can't be reached at low tide")
	}
	// Caught by the tide.
	h.e.party.PlaceAll(flat, world.Right)
	h.setClock(6, 0)
	if h.leader().Pos != shore.Pos {
		t.Fatalf("not washed back: at %v", h.leader().Pos)
	}
	// The tide stone.
	h.e.party.PlaceAll(onMap(saltmereMap, 21, 14), world.Right)
	h.tick(input.Frame{})
	h.press(input.Confirm)
	box, ok := h.top().(*DialogBox)
	if !ok {
		t.Fatalf("the tide stone: top %T", h.top())
	}
	for k := 0; k < 200 && h.top() != Scene(h.e); k++ {
		if cs := box.choices(); len(cs) > 0 && box.typed() {
			box.cursor = 0 // wait
		}
		h.press(input.Confirm)
	}
	if !h.e.lowTide() || h.e.clock.Minutes()%sim.MinutesPerDay != 14*60 {
		t.Fatalf("after waiting: %s", clockText(h.e.clock.Minutes()))
	}
}

// TestTidecallers: from Maren's lead by Fenn's boat to Saltmere; across
// the flats at low tide into the Gullet; Tam on his ledge at high tide;
// the grotto's ward at high tide; the high caller beaten, Maren is told.
func TestTidecallers(t *testing.T) {
	c, err := content.Load(assets.FS)
	if err != nil {
		t.Fatal(err)
	}
	h := newBattleHarness(t)
	h.e.quests = c.Quests
	for _, n := range h.e.npcs { // the Gullet's creatures keep out of it
		if n.enemy != "" && !n.Pos.Map.IsMain() {
			n.active, n.defeated = false, true
		}
	}
	for _, f := range []string{"pearl_lead", "ysolde_seen", "draymoor_archive", "ward_mended", "pearl_told"} {
		h.e.story.SetFlag(f, true)
	}
	// Maren's lead, and Fenn's boat.
	innStep, _ := h.w.Neighbor(h.draymoorDoor(infra.RoleInn), world.Down)
	h.e.party.PlaceAll(innStep, world.Up)
	h.tick(input.Frame{})
	h.walk(input.Up)
	h.runUntil("into the inn", 200, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == cityInnMap })
	h.tick(input.Frame{})
	h.speakWith("maren")
	h.e.updateQuests()
	if !h.e.story.Flag("tide_lead") || !h.e.story.Flag("quest.tidecallers") {
		t.Fatal("no lead from Maren")
	}
	h.speakWith("fenn", "Row us")
	h.runUntil("to Saltmere", 300, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == saltmereMap })
	// Saltmere's people.
	h.speakWith("ilse")
	h.speakWith("bryony")
	h.e.updateQuests()
	if !h.e.story.Flag("ilse_met") || !h.e.story.Flag("quest.tam") {
		t.Fatal("Ilse or Bryony")
	}
	// Into the Gullet at low tide.
	h.setClock(3, 0)
	h.e.party.PlaceAll(onMap(saltmereMap, 35, 25), world.Up)
	h.tick(input.Frame{})
	h.walk(input.Up)
	h.runUntil("into the Gullet", 300, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == "gullet_1" })
	h.tick(input.Frame{})
	entrance := h.leader().Pos
	stairs, ledge := onMap("gullet_1", 16, 2), onMap("gullet_1", 5, 6)
	r, near := h.reach(entrance)
	if !near[stairs] || r[ledge] {
		t.Fatalf("at low tide: the stairs %v, the ledge %v", near[stairs], r[ledge])
	}
	h.setClock(10, 0)
	r, near = h.reach(entrance)
	if near[stairs] || !r[ledge] {
		t.Fatalf("at high tide: the stairs %v, the ledge %v", near[stairs], r[ledge])
	}
	h.speakWith("tam")
	h.tick(input.Frame{})
	if !h.e.story.Flag("tam_found") || h.npcByNameActive("tam") {
		t.Fatal("Tam isn't found, or still there")
	}
	// Out at high tide: refused (the mouth is under the sea).
	h.e.party.PlaceAll(entrance, world.Down)
	h.walk(input.Down)
	if h.leader().Pos.Map.Template != "gullet_1" || h.e.warp != nil {
		t.Fatal("out through the sea at high tide")
	}
	// Down to the grotto at low tide; the ward's cave at high tide.
	h.setClock(15, 0)
	h.e.party.PlaceAll(onMap("gullet_1", 16, 3), world.Up)
	h.walk(input.Up)
	h.runUntil("down to the grotto", 300, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == "gullet_2" })
	arrival := h.leader().Pos
	ward := onMap("gullet_2", 18, 16)
	if _, near = h.reach(arrival); near[ward] {
		t.Fatal("the ward can be reached at low tide")
	}
	h.setClock(20, 0)
	if _, near = h.reach(arrival); !near[ward] {
		t.Fatal("the ward can't be reached at high tide")
	}
	boss := h.e.npcByName(gulletBoss)
	if boss == nil {
		t.Fatal("no high caller")
	}
	boss.defeated = true
	h.e.story.SetFlag(defeatedFlag(boss), true)
	h.e.updateQuests()
	// Home: Tam and Bryony, then Maren.
	h.e.party.PlaceAll(onMap(saltmereMap, 20, 8), world.Up)
	h.tick(input.Frame{})
	if !h.npcByNameActive("tam_home") {
		t.Fatal("Tam isn't home")
	}
	h.speakWith("bryony")
	h.speakWith("fenn_saltmere", "Row us back")
	h.runUntil("back to Draymoor", 300, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.IsMain() })
	if h.leader().Pos != innStep {
		t.Fatalf("ashore at %v", h.leader().Pos)
	}
	h.walk(input.Up)
	h.runUntil("into the inn", 200, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == cityInnMap })
	h.tick(input.Frame{})
	coins := h.e.story.Count("coin")
	h.speakWith("maren")
	h.e.updateQuests()
	if !h.e.story.Flag("quest.tidecallers.done") || !h.e.story.Flag("quest.tam.done") || h.e.story.Count("coin") < coins+150 {
		t.Fatalf("quests: tidecallers %v, tam %v; coins %d (had %d)", h.e.story.Flag("quest.tidecallers.done"),
			h.e.story.Flag("quest.tam.done"), h.e.story.Count("coin"), coins)
	}
}

func (h *harness) npcByNameActive(name string) bool {
	n := h.e.npcByName(name)
	return n != nil && n.active
}

// TestDebugTidecallers: J in Draymoor's inn starts the Tidecallers'
// chapter at Saltmere's quay; in Saltmere it goes down into the Gullet.
func TestDebugTidecallers(t *testing.T) {
	h := newBattleHarness(t)
	h.press(input.Debug)
	h.press(input.DebugChapter)
	h.runUntil("to Draymoor", 300, func() bool { return h.e.fade == 0 && h.e.warp == nil })
	h.walk(input.Up)
	h.runUntil("into the inn", 200, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == cityInnMap })
	h.tick(input.Frame{})
	h.press(input.DebugChapter)
	h.runUntil("to Saltmere", 300, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == saltmereMap })
	if h.e.level("Ari") < 9 || !h.e.story.Flag("tide_lead") || h.e.worn("Ari", "weapon") != "tidesteel_blade" {
		t.Fatalf("level %d, lead %v, weapon %q", h.e.level("Ari"), h.e.story.Flag("tide_lead"), h.e.worn("Ari", "weapon"))
	}
	h.press(input.DebugChapter)
	h.runUntil("into the Gullet", 300, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == "gullet_1" })
}
