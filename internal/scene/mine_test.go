package scene

import (
	"testing"

	"github.com/noxer/worlds/assets"
	"github.com/noxer/worlds/internal/combat"
	"github.com/noxer/worlds/internal/content"
	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/world"
)

func mine1(x, y int64) world.Pos { return world.Pos{Map: world.Detail("mine_1"), X: x, Y: y} }
func mine2(x, y int64) world.Pos { return world.Pos{Map: world.Detail("mine_2"), X: x, Y: y} }

// faceAndPress stands the party next to tile p (on side d of it), facing
// it, and presses confirm.
func (h *harness) faceAndPress(p world.Pos, d world.Dir) {
	h.t.Helper()
	at, ok := h.w.Neighbor(p, d)
	if !ok {
		h.t.Fatalf("no tile %v of %v", d, p)
	}
	h.e.party.PlaceAll(at, d.Opposite())
	h.tick(input.Frame{})
	h.press(input.Confirm)
}

// TestThroughTheMine: Hale's key opens the mine; the crate on the plate
// opens the office, whose strongbox holds the gate key; the gate opens to
// the shaft; the two levers below open the blast door to the cave.
func TestThroughTheMine(t *testing.T) {
	h := newBattleHarness(t)
	for _, n := range h.e.npcs { // the mine's creatures keep out of it
		if n.enemy != "" && !n.Pos.Map.IsMain() {
			n.active, n.defeated = false, true
		}
	}
	door := h.e.puzzle.byKey["main/mine_door"]
	if door == nil || !h.w.Solid(door.pos) {
		t.Fatal("the mine's door isn't locked")
	}
	h.faceAndPress(door.pos, world.Up)
	if door.on || h.e.notice == nil || h.e.notice.text != "Locked. It needs Hale's key." {
		t.Fatalf("without the key: open %v, notice %+v", door.on, h.e.notice)
	}
	h.e.story.Give("mine_key", 1)
	h.press(input.Confirm)
	if !door.on || h.w.Solid(door.pos) || h.e.story.Count("mine_key") != 1 || !h.e.story.Flag("unlocked.main/mine_door") {
		t.Fatalf("with the key: open %v, keys %d", door.on, h.e.story.Count("mine_key"))
	}
	h.walk(input.Down)
	h.runUntil("into the mine", 200, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == "mine_1" })

	// The crate onto the plate opens the office.
	crate, plate, office := h.e.puzzle.byKey["mine_1/crate_1"], h.e.puzzle.byKey["mine_1/plate_1"], h.e.puzzle.byKey["mine_1/door_1"]
	h.e.moveBlock(crate, plate.pos)
	h.e.updatePuzzles()
	if !office.on {
		t.Fatal("the crate on the plate doesn't open the office")
	}
	chest := h.e.pickups[0]
	for _, pk := range h.e.pickups {
		if pk.item == "deep_key" {
			chest = pk
		}
	}
	h.faceAndPress(chest.pos, world.Down)
	if h.e.story.Count("deep_key") != 1 {
		t.Fatal("no gate key from the strongbox")
	}
	gate := h.e.puzzle.byKey["mine_1/lock_1"]
	h.faceAndPress(gate.pos, world.Left)
	if !gate.on {
		t.Fatalf("the gate stays locked (notice %+v)", h.e.notice)
	}
	h.e.party.PlaceAll(mine1(31, 12), world.Right)
	h.walk(input.Right)
	h.runUntil("down the shaft", 200, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == "mine_2" })

	// Both levers for the blast door.
	blast := h.e.puzzle.byKey["mine_2/door_1"]
	for k, l := range []*piece{h.e.puzzle.byKey["mine_2/lever_1"], h.e.puzzle.byKey["mine_2/lever_2"]} {
		if blast.on {
			t.Fatalf("the blast door opened with %d levers", k)
		}
		h.faceAndPress(l.pos, world.Down)
		if !l.on {
			t.Fatalf("lever %d didn't move", k+1)
		}
	}
	if !blast.on {
		t.Fatal("both levers pulled, the blast door is shut")
	}
	h.e.party.PlaceAll(mine2(29, 14), world.Up)
	h.walk(input.Up)
	h.runUntil("into the cave", 200, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == "cave" })

	// Saved and loaded, the doors stay open.
	st, err := h.e.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if err := h.e.Restore(st); err != nil {
		t.Fatal(err)
	}
	if !door.on || !gate.on || h.w.Solid(gate.pos) {
		t.Error("locks shut again after loading")
	}
}

// TestLakeHorrorLoot: beating the lake horror pays its XP and coins and
// leaves its shell and a pearl.
func TestLakeHorrorLoot(t *testing.T) {
	h := newBattleHarness(t)
	var boss *NPC
	for _, n := range h.e.npcs {
		if n.enemy == "lake_horror" {
			boss = n
		}
	}
	at, ok := h.standNear(boss.Pos, 3)
	if !ok {
		t.Fatal("nowhere to stand near the lake horror")
	}
	h.e.party.PlaceAll(at, world.Down)
	b := newBattle(h.e, boss)
	if b == nil {
		t.Fatal("no fight")
	}
	h.stack.scenes = append(h.stack.scenes, b)
	for _, c := range b.f.Combatants() {
		if c.Team == combat.Enemy { // on their last legs
			c.HP = 1
		}
	}
	if o := h.playBattle(b); o != combat.Victory {
		t.Fatalf("outcome %v", o)
	}
	if h.e.story.Count("lakeshell_mail") != 1 || h.e.story.Count("pale_pearl") != 1 {
		t.Fatalf("loot: %v", h.e.story.Items())
	}
	if h.e.story.Count("coin") < 40 || h.e.xp["Ari"] < 50 {
		t.Errorf("coins %d, XP %d", h.e.story.Count("coin"), h.e.xp["Ari"])
	}
}

// TestGreyfellDeepQuest: Hilde sends the party to Greyfell; Hale hands
// over his key; the lake horror dead, Hale pays; Tobin takes back his
// nephew's lamp.
func TestGreyfellDeepQuest(t *testing.T) {
	c, err := content.Load(assets.FS)
	if err != nil {
		t.Fatal(err)
	}
	h := newBattleHarness(t)
	h.e.quests = c.Quests
	stage := func() string {
		for _, s := range h.e.quests.Journal(h.e.story) {
			if s.Quest.ID == "greyfell_deep" {
				if s.Done {
					return "done"
				}
				return s.Stage.ID
			}
		}
		return ""
	}
	h.e.story.SetFlag("quest.hilde_delivery.done", true)
	h.speakWith("smith", "Any other work")
	if stage() != "hale" {
		t.Fatalf("after Hilde: stage %q", stage())
	}
	// To Greyfell, at a time Hale is at the mine (scheduled people are
	// placed once the party is near).
	h.setTime(10, 0)
	sq, _ := h.w.Spawn(world.MainMap, "start_greyfell")
	h.e.party.PlaceAll(sq.Pos, world.Down)
	h.e.refreshReach()
	for range 120 {
		h.tick(input.Frame{})
	}
	h.speakWith("hale", "Let us go down")
	if stage() != "deep" || h.e.story.Count("mine_key") != 1 {
		t.Fatalf("after Hale: stage %q, keys %d", stage(), h.e.story.Count("mine_key"))
	}
	// The lake horror is beaten (see TestLakeHorrorLoot for the fight).
	h.e.story.SetFlag("defeated.cave_lake_horror_1", true)
	h.e.story.Give("miners_lamp", 1)
	h.e.updateQuests()
	if stage() != "report" {
		t.Fatalf("after the fight: stage %q", stage())
	}
	coins := h.e.story.Count("coin")
	h.speakWith("hale")
	if stage() != "done" || h.e.story.Count("coin") != coins+80 {
		t.Fatalf("after reporting: stage %q, %d coins (had %d)", stage(), h.e.story.Count("coin"), coins)
	}
	h.speakWith("tobin")
	if h.e.story.Count("miners_lamp") != 0 || h.e.story.Count("herb_tonic") != 3 {
		t.Fatalf("Tobin: lamps %d, tonics %d", h.e.story.Count("miners_lamp"), h.e.story.Count("herb_tonic"))
	}
}

// TestWilJoins: once the Deep is safe, Wil joins at the party's level;
// his NPC goes; his father's pick by the lake finishes his quest; the save
// keeps him, and an older save leaves him out.
func TestWilJoins(t *testing.T) {
	c, err := content.Load(assets.FS)
	if err != nil {
		t.Fatal(err)
	}
	h := newBattleHarness(t)
	h.e.quests = c.Quests
	h.e.xp = map[string]int{"Ari": 60, "Bryn": 60, "Cato": 60, "Dagny": 60}
	old, err := h.e.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	h.setTime(10, 0)
	sq, _ := h.w.Spawn(world.MainMap, "start_greyfell")
	h.e.party.PlaceAll(sq.Pos, world.Down)
	h.tick(input.Frame{})
	h.speakWith("wil") // not yet: no choice to join
	if len(h.e.party.Members) != 4 {
		t.Fatal("Wil joined before the Deep was safe")
	}
	h.e.story.SetFlag("deep_done", true)
	h.speakWith("wil", "Come with us")
	if len(h.e.party.Members) != 5 || h.e.party.Members[4].Name != "Wil" || h.e.level("Wil") != h.e.level("Ari") {
		t.Fatalf("party %d, Wil level %d", len(h.e.party.Members), h.e.level("Wil"))
	}
	h.tick(input.Frame{})
	if h.e.hasNPC("wil") && h.e.npcAt(h.npc("wil").Pos) != nil {
		t.Error("Wil's NPC still stands in Greyfell")
	}
	if c := h.e.member("Wil"); c.MaxHP < 13 || len(c.Abilities) < 3 {
		t.Errorf("Wil in a fight: %+v", c)
	}
	// His father's pick.
	h.e.updateQuests()
	for _, pk := range h.e.pickups {
		if pk.item == "fathers_pick" {
			h.e.take(pk)
		}
	}
	if !h.e.story.Flag("quest.wil_pick.done") {
		t.Error("finding the pick doesn't finish Wil's quest")
	}
	if !h.e.wear("Wil", "weapon", "fathers_pick") || h.e.wear("Ari", "weapon", "fathers_pick") {
		t.Error("the pick is Wil's alone")
	}
	// Saved with him, and an older save without him.
	st, err := h.e.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if err := h.e.Restore(old); err != nil {
		t.Fatal(err)
	}
	if len(h.e.party.Members) != 4 {
		t.Fatalf("an older save keeps Wil: %d members", len(h.e.party.Members))
	}
	if err := h.e.Restore(st); err != nil {
		t.Fatal(err)
	}
	if len(h.e.party.Members) != 5 || h.e.worn("Wil", "weapon") != "fathers_pick" {
		t.Fatalf("after loading: %d members, Wil wields %q", len(h.e.party.Members), h.e.worn("Wil", "weapon"))
	}
}
