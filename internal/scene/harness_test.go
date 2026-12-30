package scene

import (
	"image"
	"strings"
	"testing"

	"github.com/noxer/worlds/assets"
	"github.com/noxer/worlds/internal/combat"
	"github.com/noxer/worlds/internal/content"
	"github.com/noxer/worlds/internal/entity"
	"github.com/noxer/worlds/internal/gfx"
	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/sim"
	"github.com/noxer/worlds/internal/world"
)

// Helpers shared by the scene's tests.

// ---- The harness: a game with the real world, driven by input frames.

// harness runs the real scene stack on the shipped content, tick by tick,
// with injected input. Nothing is drawn.
type harness struct {
	t     *testing.T
	w     *world.World
	in    *input.State
	stack *Stack
	e     *Explore
}

func newHarness(t *testing.T) *harness {
	t.Helper()
	c, err := content.Load(assets.FS)
	if err != nil {
		t.Fatal(err)
	}
	w := c.World
	party := entity.NewParty(&entity.Actor{Name: "leader"})
	for i := 0; i < 3; i++ {
		if err := party.Add(&entity.Actor{}); err != nil {
			t.Fatal(err)
		}
	}
	e, err := NewExplore(ExploreConfig{World: w, Sheets: gfx.NewSheets(assets.FS), Dialogs: c.Dialogs, Party: party, Start: c.Start})
	if err != nil {
		t.Fatal(err)
	}
	h := &harness{t: t, w: w, in: &input.State{}, e: e}
	h.stack = NewStack(h.in, e)
	h.stack.SetSize(320, 180)
	h.tick(input.Frame{})
	return h
}

// newBattleHarness is a game with the real world, the combat rules and the
// four party members.
func newBattleHarness(t *testing.T) *harness {
	t.Helper()
	c, err := content.Load(assets.FS)
	if err != nil {
		t.Fatal(err)
	}
	if c.Combat == nil {
		t.Fatal("no combat rules")
	}
	party := entity.NewParty(&entity.Actor{Name: "Ari"})
	for _, n := range []string{"Bryn", "Cato", "Dagny"} {
		if err := party.Add(&entity.Actor{Name: n}); err != nil {
			t.Fatal(err)
		}
	}
	e, err := NewExplore(ExploreConfig{World: c.World, Sheets: gfx.NewSheets(assets.FS), Dialogs: c.Dialogs,
		Party: party, Start: c.Start, Infra: c.Infra, Combat: c.Combat, Items: c.Items, Shops: c.Shops, Quests: c.Quests,
		Wild: c.Wild, Villages: c.Villages, Roads: c.Roads, Presets: c.Debug})
	if err != nil {
		t.Fatal(err)
	}
	h := &harness{t: t, w: c.World, in: &input.State{}, e: e}
	h.stack = NewStack(h.in, e)
	h.stack.SetSize(320, 180)
	h.tick(input.Frame{})
	return h
}

// newCrowdHarness is newHarness with the world's settlements, so the
// crowd turns up.
func newCrowdHarness(t *testing.T) (*harness, *infra.Infra) {
	t.Helper()
	c, err := content.Load(assets.FS)
	if err != nil {
		t.Fatal(err)
	}
	party := entity.NewParty(&entity.Actor{Name: "leader"})
	e, err := NewExplore(ExploreConfig{World: c.World, Sheets: gfx.NewSheets(assets.FS), Dialogs: c.Dialogs,
		Party: party, Start: c.Start, Infra: c.Infra, Wild: c.Wild, Villages: c.Villages, Roads: c.Roads})
	if err != nil {
		t.Fatal(err)
	}
	h := &harness{t: t, w: c.World, in: &input.State{}, e: e}
	h.stack = NewStack(h.in, e)
	h.stack.SetSize(320, 180)
	return h, c.Infra
}

func (h *harness) tick(f input.Frame) {
	h.in.Apply(f)
	h.stack.Update()
}

func (h *harness) press(a input.Action) {
	var f input.Frame
	f.Held[a] = true
	h.tick(f)
	h.tick(input.Frame{})
}

func (h *harness) hold(a input.Action, ticks int) {
	var f input.Frame
	f.Held[a] = true
	for i := 0; i < ticks; i++ {
		h.tick(f)
	}
	h.tick(input.Frame{})
}

func (h *harness) runUntil(what string, max int, cond func() bool) {
	h.t.Helper()
	for i := 0; i < max; i++ {
		if cond() {
			return
		}
		h.tick(input.Frame{})
	}
	h.t.Fatalf("timed out waiting for %s; leader at %v", what, h.leader().Pos)
}

func (h *harness) leader() *entity.Actor { return h.e.party.Leader() }

func (h *harness) top() Scene { return h.stack.scenes[len(h.stack.scenes)-1] }

func (h *harness) npc(name string) *NPC {
	for _, n := range h.e.npcs {
		if n.Name == name {
			return n
		}
	}
	h.t.Fatalf("no npc %q", name)
	return nil
}

func (h *harness) idle() bool {
	return !h.e.party.Busy() && h.e.fade == 0 && !h.e.hasGoal
}

// checkQueue verifies the party forms a connected queue. Followers lag a
// few ticks behind, so it compares where everyone is heading.
func (h *harness) checkQueue() {
	h.t.Helper()
	ms := h.e.party.Members
	for i := 1; i < len(ms); i++ {
		a, b := ms[i].Dest(), ms[i-1].Dest()
		if a == b {
			continue
		}
		if _, ok := h.w.DirBetween(a, b); !ok {
			h.t.Errorf("member %d heading to %v is not next to member %d heading to %v", i, a, i-1, b)
		}
	}
}

// ---- Moving about.

// walk presses a direction until the leader has stepped (or bumped) once.
func (h *harness) walk(d input.Action) {
	h.t.Helper()
	from := h.leader().Pos
	var f input.Frame
	f.Held[d] = true
	facing := h.leader().Facing
	for k := 0; k < 40; k++ {
		h.tick(f)
		// A step began (the position changes at once), or a bump: facing
		// that way and still there after the turn delay.
		if h.leader().Pos != from || (k > 12 && h.leader().Facing != facing) || k > 20 {
			break
		}
	}
	h.tick(input.Frame{})
	for k := 0; k < 40 && h.leader().Moving(); k++ {
		h.tick(input.Frame{})
	}
}

// walkTo walks the leader along a route of single steps.
func (h *harness) walkTo(steps ...input.Action) {
	h.t.Helper()
	for _, d := range steps {
		h.walk(d)
	}
}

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

// standNear finds a walkable free tile about d steps from p.
func (h *harness) standNear(p world.Pos, d int64) (world.Pos, bool) {
	for r := d; r <= d+6; r++ {
		for _, o := range [][2]int64{{0, -r}, {0, r}, {-r, 0}, {r, 0}, {-r, -r}, {r, r}, {-r, r}, {r, -r}} {
			q, ok := h.w.Offset(p, o[0], o[1])
			if ok && !h.w.Solid(q) && h.w.Terrain(q) == world.Land && h.e.npcAt(q) == nil && h.w.WarpAt(q) == nil {
				return q, true
			}
		}
	}
	return world.Pos{}, false
}

// ---- Talking, menus and taps.

// owned counts an item in the bag and on the party.
func (h *harness) owned(id string) int {
	n := h.e.story.Count(id)
	for _, slots := range h.e.gear {
		for _, worn := range slots {
			n += boolCount(worn == id)
		}
	}
	return n
}

// speakWith stands the party next to the NPC called name and talks to
// it, picking the choices whose text starts with one of picks in turn
// (and the last choice offered when none does), until the dialog is over.
func (h *harness) speakWith(name string, picks ...string) {
	h.t.Helper()
	for _, n := range h.e.npcs {
		if n.Name != name {
			continue
		}
		for _, d := range world.Dirs {
			p, ok := h.w.Neighbor(n.Pos, d)
			if !ok || h.w.Solid(p) || h.w.Terrain(p) != world.Land || h.e.npcAt(p) != nil {
				continue
			}
			h.e.party.PlaceAll(p, d.Opposite())
			h.press(input.Confirm)
			for k := 0; k < 600 && h.top() != Scene(h.e); k++ {
				box, ok := h.top().(*DialogBox)
				if !ok {
					if _, shop := h.top().(*Shop); shop && len(picks) == 0 {
						return // the dialog opened a shop
					}
					h.t.Fatalf("talking to %s: top is %T", name, h.top())
				}
				if cs := box.choices(); len(cs) > 0 && box.typed() {
					box.cursor = len(cs) - 1
					if len(picks) > 0 {
						for i, c := range cs {
							if strings.HasPrefix(c.Text, picks[0]) {
								box.cursor, picks = i, picks[1:]
								break
							}
						}
					}
				}
				h.press(input.Confirm)
			}
			if h.top() != Scene(h.e) {
				h.t.Fatalf("the dialog with %s never ended", name)
			}
			if len(picks) > 0 {
				h.t.Fatalf("talking to %s: never offered %q", name, picks[0])
			}
			return
		}
		h.t.Fatalf("nowhere to stand next to %s", name)
	}
	h.t.Fatalf("no NPC called %s", name)
}

// toastTitles returns the titles of the banners queued.
func (h *harness) toastTitles() []string {
	var out []string
	for _, t := range h.e.toasts {
		out = append(out, t.title)
	}
	return out
}

// talkTo stands the party next to the NPC called name, facing it, and
// talks until the dialog is over.
func (h *harness) talkTo(name string) {
	h.t.Helper()
	for _, n := range h.e.npcs {
		if n.Name != name {
			continue
		}
		for _, d := range world.Dirs {
			p, ok := h.w.Neighbor(n.Pos, d)
			if !ok || h.w.Solid(p) || h.w.Terrain(p) != world.Land || h.e.npcAt(p) != nil {
				continue
			}
			h.e.party.PlaceAll(p, d.Opposite())
			h.press(input.Confirm)
			if _, ok := h.top().(*DialogBox); !ok {
				h.t.Fatalf("no dialog with %s (top: %T)", name, h.top())
			}
			for k := 0; k < 400 && h.top() != Scene(h.e); k++ {
				h.press(input.Confirm)
			}
			if h.top() != Scene(h.e) {
				h.t.Fatalf("the dialog with %s never ended", name)
			}
			return
		}
		h.t.Fatalf("nowhere to stand next to %s", name)
	}
	h.t.Fatalf("no NPC called %s", name)
}

// speakAt confirms at tile p (the party beside it, facing it) and picks a
// choice by its prefix in the dialog that opens.
func (h *harness) speakAt(p world.Pos, pick string) {
	h.t.Helper()
	h.press(input.Confirm)
	for k := 0; k < 600 && h.top() != Scene(h.e); k++ {
		box, ok := h.top().(*DialogBox)
		if !ok {
			h.t.Fatalf("top is %T", h.top())
		}
		if cs := box.choices(); len(cs) > 0 && box.typed() {
			box.cursor = len(cs) - 1
			for i, c := range cs {
				if strings.HasPrefix(c.Text, pick) {
					box.cursor, pick = i, "\\x00"
					break
				}
			}
		}
		h.press(input.Confirm)
	}
	if pick != "\\x00" {
		h.t.Fatalf("never offered %q", pick)
	}
}

// choose picks the dialog choice whose action starts with prefix.
func (h *harness) choose(prefix string) {
	h.t.Helper()
	box, ok := h.top().(*DialogBox)
	if !ok {
		h.t.Fatalf("no dialog open (top: %T)", h.top())
	}
	for i, c := range box.r.Choices() {
		if strings.HasPrefix(c.Do, prefix) {
			box.cursor = i
			for k := 0; k < 20 && h.top() != Scene(h.e); k++ {
				h.press(input.Confirm) // reveal the text, then choose
			}
			if h.top() != Scene(h.e) {
				h.t.Fatal("the dialog didn't close")
			}
			return
		}
	}
	h.t.Fatalf("no choice %q in %+v", prefix, box.r.Choices())
}

// menuTo presses Down until the menu's cursor is on the item with text, and
// confirms it.
func (h *harness) menuTo(text string) {
	h.t.Helper()
	m, ok := h.top().(*Menu)
	if !ok {
		h.t.Fatalf("no menu open (top: %T)", h.top())
	}
	for range 10 {
		if its := m.items(); m.cursor < len(its) && len(its[m.cursor].text) >= len(text) && its[m.cursor].text[:len(text)] == text {
			h.press(input.Confirm)
			return
		}
		h.press(input.Down)
	}
	h.t.Fatalf("no menu item %q in %v", text, m.items())
}

func (h *harness) tapAt(p image.Point) {
	h.t.Helper()
	h.tick(input.Frame{Tap: p, Tapped: true})
	h.tick(input.Frame{})
}

// ---- Fights.

// settle ticks until the battle shows nothing more (walks, pauses).
func (h *harness) settle(b *Battle) {
	h.t.Helper()
	for k := 0; k < 2000; k++ {
		if !b.busy() && (b.f.Outcome() != combat.Ongoing || b.f.Active().Team == combat.Party) {
			return
		}
		h.tick(input.Frame{})
	}
	h.t.Fatal("the battle never settled")
}

// enemies returns the enemies on the main map (the meadow's).
func (h *harness) enemies() []*NPC {
	var out []*NPC
	for _, n := range h.e.npcs {
		if n.enemy != "" && n.Pos.Map.IsMain() {
			out = append(out, n)
		}
	}
	return out
}

// playBattle plays a fight to its end through the battle's controls, the
// party's moves chosen by the rules' AI, and goes back to exploring.
func (h *harness) playBattle(b *Battle) combat.Outcome {
	h.t.Helper()
	pick := func(i int) {
		for k := 0; k < 20 && b.action != i; k++ {
			h.press(input.Menu)
		}
	}
	for turns := 0; turns < 400 && b.f.Outcome() == combat.Ongoing; turns++ {
		h.settle(b)
		if b.f.Outcome() != combat.Ongoing {
			break
		}
		switch a := b.f.Next(); a.Kind {
		case combat.ActMove:
			pick(0)
			b.cursor = a.To
			h.press(input.Confirm)
		case combat.ActUse:
			for i, act := range b.actions() {
				if act.ability == a.Ability {
					pick(i)
				}
			}
			b.cursor = a.To
			h.press(input.Confirm)
		default:
			pick(len(b.actions()) - 1)
			h.press(input.Confirm)
		}
	}
	h.settle(b)
	o := b.f.Outcome()
	for k := 0; k < 100 && !b.done; k++ {
		h.tick(input.Frame{})
	}
	for k := 0; k < 100 && h.top() != Scene(h.e); k++ {
		h.press(input.Confirm)
	}
	h.runUntil("back to exploring", 300, func() bool { return h.top() == Scene(h.e) && h.e.fade == 0 })
	return o
}

// meadowBattle walks the party up to the meadow's first slime and returns
// the fight that starts.
func (h *harness) meadowBattle() *Battle {
	h.t.Helper()
	foes := h.enemies()
	at, ok := h.w.Offset(foes[0].Pos, -4, 0)
	if !ok {
		h.t.Fatal("no room west of the slime")
	}
	h.e.party.PlaceAll(at, world.Right)
	for k := 0; k < 30 && h.top() == Scene(h.e); k++ {
		h.tick(input.Frame{})
	}
	b, ok := h.top().(*Battle)
	if !ok {
		h.t.Fatalf("no fight (top: %T)", h.top())
	}
	return b
}

func (h *harness) combatant(b *Battle, name string) *combat.Combatant {
	for _, c := range b.f.Combatants() {
		if c.Name == name {
			return c
		}
	}
	h.t.Fatalf("%s is not in the fight", name)
	return nil
}

// ---- Time.

// setTime sets the world clock.
func (h *harness) setTime(hour, minute int) { h.e.clock = sim.NewClock(1, hour, minute) }

// setClock sets the time of day and lets the tides follow.
func (h *harness) setClock(hour, minute int) {
	h.setTime(hour, minute)
	h.e.updateTides()
}

// ---- Places.

// startX, startY: where a new game starts, Brookhaven's square (the spawn
// world.yaml names as the start; TestStartIsBrookhaven keeps them in step).
// Generated places are found round about it.
const startX, startY = 1048570, 193771

// spawnPos looks up a spawn point of the shipped content.
func (h *harness) spawnPos(name string) world.Pos {
	h.t.Helper()
	sp, ok := h.w.Spawn(world.MainMap, name)
	if !ok {
		h.t.Fatalf("no spawn %q", name)
	}
	return sp.Pos
}

// poiNear finds a point of interest of a kind near Brookhaven.
func (h *harness) poiNear(kind string) *infra.POILayout {
	h.t.Helper()
	for _, p := range h.e.infra.POIsIn(startX-4000, startY-4000, 8000, 8000) {
		switch {
		case p.Kind != kind:
		case kind == infra.POIFarm && len(p.Spots) > 0, kind == infra.POICave && len(p.Marks) > 0,
			kind != infra.POIFarm && kind != infra.POICave && p.HasChest:
			return p
		}
	}
	h.t.Fatalf("no %s near Brookhaven", kind)
	return nil
}

// marbridge returns the generated village east of Brookhaven's layout.
func (h *harness) marbridge() *infra.Site {
	h.t.Helper()
	for _, s := range h.e.infra.SitesIn(startX-6000, startY-6000, 12000, 12000) {
		if h.e.infra.Name(s.S) == "Marbridge" {
			return s
		}
	}
	h.t.Fatal("no village called Marbridge near the start")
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

// draymoorDoor returns the door of a role in Draymoor.
func (h *harness) draymoorDoor(role string) world.Pos {
	h.t.Helper()
	d, ok := h.e.draymoorDoor(role)
	if !ok {
		h.t.Fatalf("no %s in %s", role, archiveCity)
	}
	return d
}

// TestStartIsBrookhaven: startX, startY are where a new game starts.
func TestStartIsBrookhaven(t *testing.T) {
	h := newHarness(t)
	if h.e.home.X != startX || h.e.home.Y != startY {
		t.Fatalf("the start is %v, the tests think (%d, %d)", h.e.home, startX, startY)
	}
}
