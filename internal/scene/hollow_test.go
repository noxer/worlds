package scene

import (
	"strings"
	"testing"

	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/world"
)

// TestHollow plays the last chapter's story, with either ending: a night's
// sleep and Maren's chart, Hedda, the ringers' door, Colm, the names, the
// lullaby, Sabeth, the king, the choice, the last pages and the last scene.
func TestHollow(t *testing.T) {
	for _, c := range []struct {
		name, pick, sure, flag, gift, title string
	}{
		{"sleep", "Sleep. We'll", "We're sure. Sleep", "hollow_slept", "kings_mantle", "The King Sleeps"},
		{"free", "You've held it", "We're sure. You're", "hollow_freed", "hallow_crown", "The King Goes Home"},
	} {
		t.Run(c.name, func(t *testing.T) {
			h := newBattleHarness(t)
			h.quiet()
			for _, f := range h.e.presets["hollow"].Flags {
				if f != "hollow_rested" && f != "isle_lead" {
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
			arrive := func(m world.MapID) {
				t.Helper()
				h.runUntil("to "+string(m), 300, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == m })
				h.tick(input.Frame{})
			}
			// Maren needs a night.
			innStep, _ := h.w.Neighbor(h.draymoorDoor(infra.RoleInn), world.Down)
			h.e.party.PlaceAll(innStep, world.Up)
			h.tick(input.Frame{})
			h.walk(input.Up)
			arrive(cityInnMap)
			flag("quest.hollow")
			h.speakWith("maren")
			if h.e.story.Flag("isle_lead") {
				t.Fatal("Maren found it without a night's sleep")
			}
			h.e.slept()
			h.speakWith("maren")
			flag("isle_lead")
			h.speakWith("fenn", "Row us to the Hollow Isle")
			arrive("hollow_isle")
			h.speakWith("hedda")
			flag("quest.lullaby")
			flag("quest.names")
			h.speakWith("perrin")
			flag("quest.colm")
			h.speakWith("hedda", "May we rest")
			arrive("hollow_isle") // a night by the fire, on the isle
			if h.e.inn != "hollow_isle" {
				t.Fatalf("resting by the fire: woke in %s", h.e.inn)
			}
			h.read(onMap("hollow_isle", 35, 24))

			h.ring("hollow_isle", "hearth", "dawn", "night", "hearth")
			flag("quest.hollow.door")
			h.step("hollow_isle", 24, 7, input.Up, "hollow_1")
			h.read(onMap("hollow_1", 4, 6))
			h.ring("hollow_1", "tide", "salt", "dawn", "night")
			h.read(onMap("hollow_1", 29, 6))
			flag("lullaby_2")
			h.read(onMap("hollow_1", 34, 10))
			h.ring("hollow_1", "hearth", "tide", "dawn")
			h.speakWith("colm")
			h.tick(input.Frame{})
			if h.npcByNameActive("colm") || !h.npcByNameActive("colm_home") {
				t.Fatal("Colm hasn't gone up")
			}
			h.step("hollow_1", 40, 18, input.Right, "hollow_2")
			h.read(onMap("hollow_2", 24, 23))
			flag("lullaby_3")
			h.ring("hollow_2", "salt", "hearth", "dawn", "salt")
			h.ring("hollow_2", "night", "tide", "hearth", "salt", "dawn", "night")
			for _, d := range []world.Pos{onMap("hollow_2", 23, 7), onMap("hollow_2", 27, 13)} {
				if !h.e.pieceAt(d, pzDoor).on {
					t.Fatalf("the door at %v is shut", d)
				}
			}
			h.beat("hollow_2_tide_mother_1")
			h.e.story.Give("hollow_key", 1) // her drop
			h.read(onMap("hollow_2", 39, 8))
			for _, l := range []world.Pos{onMap("hollow_2", 41, 13), onMap("hollow_isle", 30, 7)} {
				h.e.tryLock(h.e.pieceAt(l, pzLock))
				if h.w.Solid(l) {
					t.Fatalf("Sabeth's key doesn't open %v", l)
				}
			}
			// The names, told on the way (up the short stair and down again).
			h.step("hollow_3", 17, 23, input.Right, "hollow_isle")
			h.speakWith("hedda")
			h.speakWith("perrin")
			flag("quest.names.done")
			flag("quest.colm.done")
			h.step("hollow_isle", 30, 7, input.Up, "hollow_3")

			// The guard, the king asleep, awake, beaten, and the choice.
			guard, second := h.npc("hollow_3_drowned_knight_1"), h.npc("hollow_3_drowned_knight_2")
			guard.defeated, second.defeated = false, false // quiet took them
			h.tick(input.Frame{})
			if !guard.active || second.active {
				t.Fatal("the king's guard: one stands, one waits")
			}
			h.e.story.SetFlag("king_woken", true)
			h.e.updateHidden()
			if !second.active {
				t.Fatal("nobody rises with the king")
			}
			h.e.story.SetFlag("king_woken", false)
			h.e.party.PlaceAll(onMap("hollow_3", 14, 24), world.Up) // out of its sight
			h.ring("hollow_3", "dawn", "tide", "hearth", "salt", "night")
			flag("quest.lullaby.done")
			h.tick(input.Frame{})
			if guard.active {
				t.Fatal("the guard stands after the lullaby")
			}
			king := h.npc("hollow_3_drowned_king_1")
			king.defeated = false
			h.tick(input.Frame{})
			if king.active || !h.npcByNameActive("aurren") {
				t.Fatal("the king isn't asleep")
			}
			h.speakTo("aurren", "Go back")
			if h.top() == Scene(h.e) {
				h.tick(input.Frame{})
			}
			b, ok := h.top().(*Battle)
			if !ok {
				t.Fatalf("no fight: %T", h.top())
			}
			if n := len(h.enemiesIn(b)); n != 1 {
				t.Fatalf("%d enemies, want the king alone", n)
			}
			h.stack.scenes = h.stack.scenes[:len(h.stack.scenes)-1]
			h.e.camLock = nil
			h.beat("hollow_3_drowned_king_1")
			h.tick(input.Frame{})
			if king.active || h.npcByNameActive("aurren") || !h.npcByNameActive("aurren_beaten") {
				t.Fatal("beaten, he should be there to talk to, and only once")
			}
			h.speakWith("aurren_beaten", "Let us think", "Not yet")
			if h.e.story.Flag("isle_end") {
				t.Fatal("chosen without choosing")
			}
			h.speakTo("aurren_beaten", c.pick, c.sure)
			flag(c.flag)
			if h.owned(c.gift) != 1 {
				t.Fatalf("no %s", c.gift)
			}
			p, ok := h.top().(*Epilogue)
			if !ok || p.title != c.title {
				t.Fatalf("no last pages: %T", h.top())
			}
			for k := 0; k < 40 && h.top() != Scene(h.e); k++ {
				h.press(input.Confirm)
			}
			arrive("hollow_isle")
			street := onMap("hollow_isle", 24, 21)
			if dry := h.w.Terrain(street) == world.Land; dry != (c.name == "free") {
				t.Fatalf("Hallow dry: %v", dry)
			}
			for _, n := range []string{"maren_isle", "odalys_isle", "ilse_isle", "hedda", "fenn_isle"} {
				if !h.npcByNameActive(n) {
					t.Fatalf("%s isn't there", n)
				}
				h.speakWith(n)
			}
			flag("quest.hollow.done")
			if h.npcByNameActive("aurren_sleeping") != (c.name == "sleep") {
				t.Fatal("the king's stone")
			}
			look := h.w.Tile(onMap("hollow_3", 15, 5), world.LayerDeco)
			if look != h.e.tiles.ward[boolInt(c.name == "sleep")][0] {
				t.Fatal("the great ward looks wrong")
			}
			h.speakWith("fenn_isle", "Row us back")
			h.runUntil("to Draymoor", 300, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.IsMain() })
			h.tick(input.Frame{})
			if h.npcByNameActive("maren_isle") {
				t.Fatal("Maren stayed on the isle")
			}
			// A save after the end is as it was.
			st, err := h.e.Snapshot()
			if err != nil {
				t.Fatal(err)
			}
			h2 := newBattleHarness(t)
			if err := h2.e.Restore(st); err != nil {
				t.Fatal(err)
			}
			h2.runUntil("loaded", 200, func() bool { return h2.e.fade == 0 })
			if dry := h2.w.Terrain(street) == world.Land; dry != (c.name == "free") {
				t.Fatalf("Hallow dry after loading: %v", dry)
			}
			if h2.npcByNameActive("hollow_3_drowned_king_1") {
				t.Fatal("the king is back after loading")
			}
		})
	}
}

// speakTo talks to someone and picks, until something other than the talk
// is on top (or it ends).
func (h *harness) speakTo(name string, picks ...string) {
	h.t.Helper()
	n := h.npc(name)
	below, _ := h.w.Neighbor(n.Pos, world.Down)
	h.e.party.PlaceAll(below, world.Up)
	h.press(input.Confirm)
	for k := 0; k < 900; k++ {
		box, ok := h.top().(*DialogBox)
		if !ok {
			if len(picks) > 0 {
				h.t.Fatalf("talking to %s: never offered %q", name, picks[0])
			}
			return
		}
		if cs := box.choices(); len(cs) > 0 && box.typed() {
			if len(picks) > 0 && len(cs) > 1 {
				for i, c := range cs {
					if strings.HasPrefix(c.Text, picks[0]) {
						box.cursor, picks = i, picks[1:]
						break
					}
				}
				h.press(input.Confirm)
				continue
			}
			box.cursor = 0
		}
		h.press(input.Confirm)
	}
	h.t.Fatalf("the dialog with %s never ended", name)
}

// read reads the sign or book above tile p.
func (h *harness) read(p world.Pos) {
	h.t.Helper()
	h.e.party.PlaceAll(p, world.Up)
	h.press(input.Confirm)
	if _, ok := h.top().(*DialogBox); !ok {
		h.t.Fatalf("nothing to read at %v", p)
	}
	h.runUntil("read", 900, func() bool {
		if h.top() != Scene(h.e) {
			h.press(input.Confirm)
		}
		return h.top() == Scene(h.e)
	})
}

// enemiesIn are the enemies of a fight.
func (h *harness) enemiesIn(b *Battle) []*NPC {
	var out []*NPC
	for _, n := range b.foes {
		if n != nil {
			out = append(out, n)
		}
	}
	return out
}

// TestDebugHollow: J at the end of Kelmouth's chapter starts the Hollow
// Isle's, and goes on level by level.
func TestDebugHollow(t *testing.T) {
	h := newBattleHarness(t)
	h.quiet()
	h.e.party.PlaceAll(onMap("wolf_cave", 3, 10), world.Down)
	h.press(input.Debug)
	for _, m := range []world.MapID{"hollow_isle", "hollow_1", "hollow_2", "hollow_3"} {
		h.press(input.DebugChapter)
		h.runUntil("to "+string(m), 300, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == m })
	}
	if h.e.level("Ari") < 13 {
		t.Fatalf("level %d", h.e.level("Ari"))
	}
}
