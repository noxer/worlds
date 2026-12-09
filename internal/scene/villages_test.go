package scene

import (
	"github.com/noxer/worlds/assets"
	"github.com/noxer/worlds/internal/content"
	"image"
	"strings"
	"testing"

	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/world"
)

// marbridge returns the generated village east of Brookhaven's layout.
func (h *harness) marbridge() *infra.Site {
	h.t.Helper()
	for _, s := range h.e.infra.SitesIn(2802, 193995, 1, 1) {
		return s
	}
	h.t.Fatal("no village at Marbridge")
	return nil
}

// doorOf returns the door of a village's house with a role.
func (h *harness) doorOf(s *infra.Site, role string) world.Pos {
	h.t.Helper()
	for _, b := range s.Buildings {
		if b.Role == role {
			d := h.e.infra.Door(b)
			return world.Pos{Map: world.Main, X: d.X, Y: d.Y}
		}
	}
	h.t.Fatalf("no %s", role)
	return world.Pos{}
}

// TestVillageInn: a generated village's inn: in at its door, a keeper with
// a bed for the night, waking there, and out of the same door.
func TestVillageInn(t *testing.T) {
	h := newBattleHarness(t)
	s := h.marbridge()
	door := h.doorOf(s, infra.RoleInn)
	step, _ := h.w.Neighbor(door, world.Down)
	h.e.party.PlaceAll(step, world.Up)
	h.tick(input.Frame{})
	h.walk(input.Up)
	h.runUntil("going in", 200, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == villageInnMap })
	inside := h.leader().Pos.Map
	if inside.Instance == 0 {
		t.Fatal("in the default instance")
	}
	h.tick(input.Frame{})
	var keeper *NPC
	for _, n := range h.e.npcs {
		if n.keeper && strings.HasPrefix(n.Name, "keeper_") && n.Pos.Map == inside {
			keeper = n
		}
	}
	if keeper == nil {
		t.Fatal("no keeper")
	}
	h.e.story.Give("coin", 9)
	h.e.setHP("Ari", 3)
	h.speakWith(keeper.Name, "A bed for the night")
	h.runUntil("waking up", 300, func() bool { return h.e.fade == 0 && h.e.warp == nil })
	if h.e.story.Count("coin") != 4 || h.e.hurt() {
		t.Fatalf("after the night: %d coins, wounds %v", h.e.story.Count("coin"), h.e.wounds)
	}
	if h.leader().Pos.Map != inside {
		t.Fatalf("woke on %v, want %v", h.leader().Pos.Map, inside)
	}
	if h.e.notice == nil || !strings.Contains(h.e.notice.text, "Morning") {
		t.Errorf("morning notice %+v", h.e.notice)
	}
	// Out of the way back: at the inn's front step.
	exit := world.Pos{Map: inside, X: 4, Y: 7}
	h.e.party.PlaceAll(exit, world.Down)
	h.walk(input.Down)
	h.runUntil("going out", 200, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.IsMain() })
	if h.leader().Pos != step {
		t.Fatalf("out at %v, want the front step %v", h.leader().Pos, step)
	}
	// A defeat now ends in that inn.
	if inn := h.e.lastInn(); inn != inside || !strings.HasPrefix(h.e.innName(inn), "the ") {
		t.Errorf("last inn %v (%q)", inn, h.e.innName(inn))
	}
	// Saved and loaded, still so.
	st, err := h.e.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	h.e.inn, h.e.innInst, h.e.hasInnBack = "", 0, false
	if err := h.e.Restore(st); err != nil {
		t.Fatal(err)
	}
	if h.e.lastInn() != inside {
		t.Errorf("after loading the last inn is %v", h.e.lastInn())
	}
}

// TestVillageShop: a generated village's shop sells the healing things.
func TestVillageShop(t *testing.T) {
	h := newBattleHarness(t)
	s := h.marbridge()
	door := h.doorOf(s, infra.RoleShop)
	step, _ := h.w.Neighbor(door, world.Down)
	h.e.party.PlaceAll(step, world.Up)
	h.press(input.Confirm) // facing the door
	h.runUntil("going in", 200, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == villageShopMap })
	h.tick(input.Frame{})
	var keeper *NPC
	for _, n := range h.e.npcs {
		if n.keeper && strings.HasPrefix(n.Name, "keeper_") {
			keeper = n
		}
	}
	if keeper == nil {
		t.Fatal("no keeper")
	}
	h.speakWith(keeper.Name, "Let's trade")
	shop, ok := h.top().(*Shop)
	if !ok {
		t.Fatalf("no shop (top: %T)", h.top())
	}
	if !strings.HasSuffix(shop.shop.Name, "Stores") || len(shop.shop.Sells) < 2 {
		t.Errorf("shop %+v", shop.shop)
	}
}

// TestTownInn: a generated town (Glenminster) has an inn and a shop by its
// square, with city-style interiors, and a notice board whose deliveries
// go by bus.
func TestTownInn(t *testing.T) {
	h := newBattleHarness(t)
	var town infra.Settlement
	for _, s := range h.e.infra.Near(1048575, 193770, 20000, infra.Town) {
		if h.e.infra.Name(s) == "Glenminster" {
			town = s
		}
	}
	if town.Fixed != "" || town.ID.Tier != infra.Town {
		t.Fatalf("no generated town Glenminster: %+v", town)
	}
	var plan *infra.CityPlan
	for _, c := range h.e.infra.CitiesIn(town.X, town.Y, 1, 1) {
		plan = c
	}
	if plan == nil {
		t.Fatal("no plan")
	}
	roles := map[string]world.Pos{}
	for _, b := range plan.Buildings(town.X-200, town.Y-200, 400, 400) {
		if b.Role != "" {
			d := h.e.infra.Door(b)
			roles[b.Role] = world.Pos{Map: world.Main, X: d.X, Y: d.Y}
		}
	}
	door, ok := roles[infra.RoleInn]
	if !ok || len(roles) != 2 {
		t.Fatalf("roles %v", roles)
	}
	if id, _ := h.w.Bump(door); id != "town_inn" {
		t.Fatalf("the inn's door: %q", id)
	}
	step, _ := h.w.Neighbor(door, world.Down)
	h.e.party.PlaceAll(step, world.Up)
	h.tick(input.Frame{})
	h.walk(input.Up)
	h.runUntil("going in", 200, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == cityInnMap })
	h.tick(input.Frame{})
	keeper := false
	for _, n := range h.e.npcs {
		if n.keeper && n.Sprite.Sheet == "rpgurban" {
			keeper = true
		}
	}
	if !keeper {
		t.Fatal("no town keeper")
	}
	// The board on the square.
	b, ok := plan.Board()
	if !ok {
		t.Fatal("no notice board")
	}
	bp := world.Pos{Map: world.Main, X: b.X, Y: b.Y}
	if id, _ := h.w.Bump(bp); id != "notice_board" {
		t.Fatalf("board bump %q", id)
	}
	pl, _ := h.e.villageAt(bp)
	jobs := h.e.jobsOffered(pl)
	if len(jobs) < 2 || jobs[1].Kind != jobDeliver || !strings.Contains(jobs[1].Text, "by bus") {
		t.Errorf("jobs %+v", jobs)
	}
}

// TestTapBoard: tapping a notice board's board (the tile above its post)
// walks up to it and reads it.
func TestTapBoard(t *testing.T) {
	h := newBattleHarness(t)
	site := h.marbridge()
	board := world.Pos{Map: world.Main, X: site.Board.X, Y: site.Board.Y}
	at, _ := h.w.Offset(board, -3, 3)
	h.e.party.PlaceAll(at, world.Up)
	h.tick(input.Frame{})
	above, _ := h.w.Neighbor(board, world.Up)
	cx, cy := h.e.cameraAt(0)
	x, y := h.e.screenAt(above.Map, float64(above.X*tile), float64(above.Y*tile), cx, cy)
	h.tapAt(image.Pt(int(x)+8, int(y)+8))
	for k := 0; k < 300 && h.top() == Scene(h.e); k++ {
		h.tick(input.Frame{})
	}
	if _, ok := h.top().(*DialogBox); !ok {
		t.Fatalf("tapping the board: top %T, leader at %v", h.top(), h.leader().Pos)
	}
}

// TestPearlThread: after the Deep, Tobin points to Ysolde at Marbridge's
// inn, who points to Draymoor; Hilde has her copper.
func TestPearlThread(t *testing.T) {
	c, err := content.Load(assets.FS)
	if err != nil {
		t.Fatal(err)
	}
	h := newBattleHarness(t)
	h.e.quests = c.Quests
	h.e.story.SetFlag("deep_done", true)
	h.e.story.SetFlag("quest.hilde_delivery.done", true)
	h.setTime(10, 0)
	sq, _ := h.w.Spawn(world.MainMap, "start_greyfell")
	h.e.party.PlaceAll(sq.Pos, world.Down)
	h.e.refreshReach()
	for range 120 {
		h.tick(input.Frame{})
	}
	h.speakWith("tobin")
	h.e.updateQuests()
	if !h.e.story.Flag("pearl_lead") || !h.e.story.Flag("quest.pale_pearl") {
		t.Fatal("Tobin gave no lead")
	}
	// Into Marbridge's inn: Ysolde sits there.
	s := h.marbridge()
	door := h.doorOf(s, infra.RoleInn)
	step, _ := h.w.Neighbor(door, world.Down)
	h.e.party.PlaceAll(step, world.Up)
	h.walk(input.Up)
	h.runUntil("going in", 200, func() bool { return h.e.fade == 0 && h.leader().Pos.Map.Template == villageInnMap })
	h.tick(input.Frame{})
	if !h.e.hasNPC("ysolde") {
		t.Fatal("no Ysolde at the inn")
	}
	h.speakWith("ysolde")
	h.e.updateQuests()
	var stage string
	for _, q := range h.e.quests.Journal(h.e.story) {
		if q.Quest.ID == "pale_pearl" && q.Stage != nil {
			stage = q.Stage.ID
		}
	}
	if stage != "draymoor" {
		t.Fatalf("the pearl's quest at %q", stage)
	}
	// Hilde, with copper again.
	h.speakWith("smith", "Show us")
	if _, ok := h.top().(*Shop); !ok {
		t.Fatalf("Hilde's copper line has no forge (top %T)", h.top())
	}
}
