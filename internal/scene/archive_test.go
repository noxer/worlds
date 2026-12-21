package scene

import (
	"testing"

	"github.com/noxer/worlds/assets"
	"github.com/noxer/worlds/internal/content"
	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/world"
)

// draymoorDoor returns the door of a role in Draymoor.
func (h *harness) draymoorDoor(role string) world.Pos {
	h.t.Helper()
	for _, s := range h.e.infra.Near(1048575, 193770, 80000, infra.City) {
		if h.e.infra.Name(s) != archiveCity {
			continue
		}
		for _, c := range h.e.infra.CitiesIn(s.X, s.Y, 1, 1) {
			for _, b := range c.Buildings(s.X-300, s.Y-300, 600, 600) {
				if b.Role == role {
					d := h.e.infra.Door(b)
					return world.Pos{Map: world.Main, X: d.X, Y: d.Y}
				}
			}
		}
	}
	h.t.Fatalf("no %s in %s", role, archiveCity)
	return world.Pos{}
}

// reach is what can be walked or swum to from p, and the tiles next to it.
func (h *harness) reach(p world.Pos) (reach, near map[world.Pos]bool) {
	reach, near = map[world.Pos]bool{p: true}, map[world.Pos]bool{}
	for todo := []world.Pos{p}; len(todo) > 0; {
		q := todo[0]
		todo = todo[1:]
		for _, d := range world.Dirs {
			r, ok := h.w.Neighbor(q, d)
			if !ok || reach[r] {
				continue
			}
			near[r] = true
			if t := h.w.Terrain(r); !h.w.Solid(r) && (t == world.Land || t == world.Shallow) {
				reach[r] = true
				todo = append(todo, r)
			}
		}
	}
	return reach, near
}

// onMap is a position on a detail map.
func onMap(m world.MapID, x, y int64) world.Pos { return world.Pos{Map: world.Detail(m), X: x, Y: y} }

// push walks the leader into a crate n times from behind it.
func (h *harness) push(crate world.Pos, d world.Dir, n int) {
	h.t.Helper()
	behind, _ := h.w.Neighbor(crate, d.Opposite())
	h.e.party.PlaceAll(behind, d)
	h.tick(input.Frame{})
	a := map[world.Dir]input.Action{world.Up: input.Up, world.Down: input.Down, world.Left: input.Left, world.Right: input.Right}[d]
	for range n {
		h.walk(a)
	}
}

// TestArchive: Maren in Draymoor's inn gives the key; the archive opens
// with it; each of its three levels is solved by letting water down and
// up again; the warden beaten, the pearl mends the ward; Maren ends the
// quest.
func TestArchive(t *testing.T) {
	c, err := content.Load(assets.FS)
	if err != nil {
		t.Fatal(err)
	}
	h := newBattleHarness(t)
	h.e.quests = c.Quests
	for _, n := range h.e.npcs { // the archive's creatures keep out of it
		if n.enemy != "" && !n.Pos.Map.IsMain() {
			n.active, n.defeated = false, true
		}
	}
	h.e.story.SetFlag("pearl_lead", true)
	h.e.story.SetFlag("ysolde_seen", true)
	h.e.story.Give(tidePearl, 1)

	// Locked without the key.
	door := h.draymoorDoor(infra.RoleArchive)
	if id, _ := h.w.Bump(door); id != "town_archive" {
		t.Fatalf("the archive's door: %q", id)
	}
	step, _ := h.w.Neighbor(door, world.Down)
	h.e.party.PlaceAll(step, world.Up)
	h.tick(input.Frame{})
	h.walk(input.Up)
	if h.e.warp != nil || h.leader().Pos != step {
		t.Fatal("in without the key")
	}
	// Maren, in the inn.
	inn := h.draymoorDoor(infra.RoleInn)
	innStep, _ := h.w.Neighbor(inn, world.Down)
	h.e.party.PlaceAll(innStep, world.Up)
	h.tick(input.Frame{})
	h.walk(input.Up)
	h.runUntil("into the inn", 200, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == cityInnMap })
	h.tick(input.Frame{})
	h.speakWith("maren")
	if h.e.story.Count(archiveKey) != 1 || !h.e.story.Flag("draymoor_archive") {
		t.Fatal("no key from Maren")
	}
	// In.
	h.e.party.PlaceAll(step, world.Up)
	h.tick(input.Frame{})
	h.walk(input.Up)
	h.runUntil("into the archive", 200, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == archiveMap })
	entrance := h.leader().Pos

	// The stacks.
	if h.w.Terrain(onMap("archive_1", 11, 7)) != world.Deep || h.w.Terrain(onMap("archive_1", 5, 6)) != world.Shallow {
		t.Fatal("the stacks don't start flooded")
	}
	stairs1 := onMap("archive_1", 13, 2)
	if r, _ := h.reach(entrance); r[stairs1] {
		t.Fatal("the stairs are open from the start")
	}
	h.faceAndPress(onMap("archive_1", 8, 14), world.Right)
	if h.w.Terrain(onMap("archive_1", 11, 7)) != world.Land || !h.w.Solid(onMap("archive_1", 5, 6)) {
		t.Fatal("the stacks didn't drain")
	}
	h.push(onMap("archive_1", 13, 13), world.Up, 5)
	if h.e.pieceAt(onMap("archive_1", 13, 8), pzBlock) == nil || !h.e.puzzle.byKey["archive_1/door_1"].on {
		t.Fatal("the crate isn't on the plate, or the door shut")
	}
	if r, _ := h.reach(entrance); r[stairs1] {
		t.Fatal("the stairs can be reached at low water")
	}
	h.faceAndPress(onMap("archive_1", 8, 14), world.Right)
	if !h.e.puzzle.byKey["archive_1/door_1"].on {
		t.Fatal("the door shut as the water came")
	}
	if r, _ := h.reach(entrance); !r[stairs1] {
		t.Fatal("the stairs can't be reached at high water")
	}
	h.e.party.PlaceAll(onMap("archive_1", 13, 3), world.Up)
	h.walk(input.Up)
	h.runUntil("down to the reading rooms", 200, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == "archive_2" })

	// The reading rooms.
	arrival := h.leader().Pos
	h.faceAndPress(onMap("archive_2", 7, 4), world.Down) // the west wheel
	h.push(onMap("archive_2", 5, 8), world.Down, 5)
	if !h.e.puzzle.byKey["archive_2/door_1"].on {
		t.Fatal("the east room's door is shut")
	}
	h.faceAndPress(onMap("archive_2", 7, 4), world.Down) // up again
	eastWheel := onMap("archive_2", 14, 12)
	_, near := h.reach(arrival)
	if !near[eastWheel] {
		t.Fatal("the east wheel can't be reached")
	}
	chest := onMap("archive_2", 25, 18)
	if near[chest] {
		t.Fatal("the chest can be reached while the east pool is up")
	}
	h.faceAndPress(eastWheel, world.Right)
	r, near := h.reach(arrival)
	if !near[chest] {
		t.Fatal("the chest can't be reached with the east pool down")
	}
	h.faceAndPress(chest, world.Left)
	if h.e.story.Count("vault_key") != 1 {
		t.Fatal("no vault key")
	}
	lock := onMap("archive_2", 10, 3)
	if !r[onMap("archive_2", 9, 3)] {
		t.Fatal("the lock can't be reached")
	}
	h.faceAndPress(lock, world.Left)
	if h.w.Solid(lock) {
		t.Fatal("the lock didn't open")
	}
	h.e.party.PlaceAll(lock, world.Right)
	h.walk(input.Right)
	h.runUntil("down to the vault", 200, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == "archive_3" })

	// The vault.
	arrival = h.leader().Pos
	h.faceAndPress(onMap("archive_3", 8, 13), world.Right)
	h.push(onMap("archive_3", 16, 13), world.Up, 4)
	if !h.e.puzzle.byKey["archive_3/door_1"].on {
		t.Fatal("the ward's door is shut")
	}
	if _, near = h.reach(arrival); !near[onMap("archive_3", 11, 4)] {
		t.Fatal("the ward can't be reached")
	}
	warden := h.e.npcByName(wardBossName)
	if warden == nil {
		t.Fatal("no warden")
	}
	warden.defeated = false // standing (but kept out of the fight)
	h.faceAndPress(onMap("archive_3", 11, 4), world.Down)
	if h.e.story.Flag(wardMended) {
		t.Fatal("mended with the warden standing")
	}
	warden.defeated, warden.active = true, false
	h.faceAndPress(onMap("archive_3", 11, 4), world.Down)
	if !h.e.story.Flag(wardMended) || h.e.story.Count(tidePearl) != 0 {
		t.Fatal("the ward isn't mended")
	}
	lit, _ := h.w.Tilesets().Named("worlds", "ward mended")
	if h.w.Tile(onMap("archive_3", 11, 3), world.LayerDeco) != lit {
		t.Fatal("the ward doesn't look mended")
	}
	// Saved and loaded: the water and the ward as they were.
	st, err := h.e.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if err := h.e.Restore(st); err != nil {
		t.Fatal(err)
	}
	h.runUntil("loading", 200, func() bool { return h.e.fade == 0 && h.e.warp == nil })
	if h.w.Tile(onMap("archive_3", 11, 3), world.LayerDeco) != lit || h.w.Terrain(onMap("archive_3", 12, 9)) != world.Land ||
		h.w.Terrain(onMap("archive_2", 17, 15)) != world.Land || h.w.Terrain(onMap("archive_2", 3, 11)) != world.Deep {
		t.Fatal("not as it was after loading")
	}
	// Out of the archive's door, and the end with Maren.
	h.e.party.PlaceAll(onMap("archive_1", 11, 15), world.Down)
	h.walk(input.Down)
	h.runUntil("out to Draymoor", 200, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.IsMain() })
	if h.leader().Pos != step {
		t.Errorf("out at %v, want %v", h.leader().Pos, step)
	}
	h.e.updateQuests()
	coins := h.e.story.Count("coin")
	h.e.party.PlaceAll(innStep, world.Up)
	h.walk(input.Up)
	h.runUntil("into the inn", 200, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == cityInnMap })
	h.tick(input.Frame{})
	h.speakWith("maren")
	h.e.updateQuests()
	if !h.e.story.Flag("pearl_told") || !h.e.story.Flag("quest.pale_pearl.done") || h.e.story.Count("coin") < coins+100 {
		t.Fatalf("the quest isn't done: told %v, done %v, coins %d (had %d)", h.e.story.Flag("pearl_told"),
			h.e.story.Flag("quest.pale_pearl.done"), h.e.story.Count("coin"), coins)
	}
}

// TestDebugChapter: with the overlay on, J starts the archive's chapter
// before Draymoor's inn, at level 6 with the pearl; Maren gives the key.
func TestDebugChapter(t *testing.T) {
	h := newBattleHarness(t)
	h.press(input.Debug)
	h.press(input.DebugChapter)
	h.runUntil("the jump", 300, func() bool { return h.e.fade == 0 && h.e.warp == nil })
	innStep, _ := h.w.Neighbor(h.draymoorDoor(infra.RoleInn), world.Down)
	if h.leader().Pos != innStep {
		t.Fatalf("at %v, want %v", h.leader().Pos, innStep)
	}
	for _, m := range h.e.party.Members {
		if h.e.level(m.Name) < 6 || h.e.worn(m.Name, "armour") == "" {
			t.Errorf("%s at level %d wearing %q", m.Name, h.e.level(m.Name), h.e.worn(m.Name, "armour"))
		}
	}
	if h.e.story.Count(tidePearl) != 1 {
		t.Fatal("no pearl")
	}
	h.walk(input.Up)
	h.runUntil("into the inn", 200, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == cityInnMap })
	h.tick(input.Frame{})
	h.speakWith("maren")
	if h.e.story.Count(archiveKey) != 1 {
		t.Fatal("no key from Maren")
	}
}
