package scene

import (
	"image"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/noxer/worlds/internal/geom"
	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/world"
)

// openMap opens the map with its key and lets it settle.
func openMap(t *testing.T, h *harness) *WorldMap {
	t.Helper()
	h.press(input.Map)
	m, ok := h.top().(*WorldMap)
	if !ok {
		t.Fatalf("no world map (top: %T)", h.top())
	}
	h.tick(input.Frame{})
	return m
}

func (m *WorldMap) place(name string) *mapPlace {
	for k := range m.places {
		if m.places[k].name == name {
			return &m.places[k]
		}
	}
	return nil
}

// TestWorldMap: the map opens on the party, names the places the story
// begins with, moves while an arrow is held, zooms in steps of two, and
// closes; every zoom but the widest has some name on it.
func TestWorldMap(t *testing.T) {
	h, _ := newCrowdHarness(t)
	h.tick(input.Frame{})
	h.e.updateTaxis() // the start counts as visited
	p := h.leader().Pos
	m := openMap(t, h)
	if x, y := m.pixelOf(p.X, p.Y); x != m.w/2 || y != m.h/2 {
		t.Errorf("the party is at pixel %d,%d, not the middle", x, y)
	}
	for _, name := range []string{"Brookhaven", "Marbridge", "Greyfell"} {
		pl := m.place(name)
		if pl == nil || pl.label.Empty() {
			t.Errorf("%s has no name on the first view", name)
			continue
		}
		x, y := m.pixelOf(pl.s.X, pl.s.Y)
		if r := pl.label.Add(image.Pt(x, y)); !r.In(image.Rect(0, 0, m.w, m.h-15)) {
			t.Errorf("%s's name is out of view: %v", name, r)
		}
	}
	if got := m.reading()[0]; got != "You are in Brookhaven." {
		t.Errorf("at the party: %q", got)
	}
	// What is under a pixel is back under it.
	x, y := m.worldAt(40, 50)
	if px, py := m.pixelOf(x, y); px != 40 || py != 50 {
		t.Errorf("pixel 40,50 came back as %d,%d", px, py)
	}
	// Held, an arrow moves the view on and on.
	var f input.Frame
	f.Held[input.Right] = true
	for range 30 {
		h.tick(f)
	}
	if got := geom.WrapDelta(p.X, m.cx, h.w.W); got != 30*mapPan*m.scale() {
		t.Errorf("moved %d m in 30 ticks", got)
	}
	h.press(input.Ride)
	if m.cx != p.X {
		t.Error("R didn't go back to the party")
	}
	for range 20 {
		h.press(input.ZoomOut)
	}
	if m.zoom != 0 || int64(m.w)*m.scale() > h.w.W || int64(m.h)*m.scale() > h.w.H {
		t.Errorf("the widest view (zoom %d) shows the world twice", m.zoom)
	}
	for z := range mapZooms {
		h.tick(input.Frame{})
		named := 0
		var boxes []image.Rectangle
		for _, pl := range m.places {
			if pl.label.Empty() {
				continue
			}
			named++
			x, y := m.pixelOf(pl.s.X, pl.s.Y)
			r := pl.label.Add(image.Pt(x, y))
			if overlaps(boxes, r) {
				t.Errorf("zoom %d: %s's name lies over another", z, pl.name)
			}
			boxes = append(boxes, r)
		}
		if named == 0 {
			t.Errorf("zoom %d: no names", z)
		}
		h.press(input.ZoomIn)
	}
	h.press(input.Map)
	if h.top() != Scene(h.e) || h.leader().Pos != p {
		t.Fatalf("the map didn't close, or the party moved (top: %T)", h.top())
	}
	// It opens at the zoom it had.
	if m = openMap(t, h); m.zoom != len(mapZooms)-1 {
		t.Errorf("opened again at zoom %d", m.zoom)
	}
}

// TestMapPointer: dragging moves the map and a tap doesn't; the wheel and
// two fingers zoom about where they are; a tapped name is read out.
func TestMapPointer(t *testing.T) {
	h, _ := newCrowdHarness(t)
	h.tick(input.Frame{})
	m := openMap(t, h)
	cx, cy := m.cx, m.cy
	drag := func(ps ...image.Point) {
		h.tick(input.Frame{Tap: ps[0], Tapped: true, Points: ps[:1]})
		for _, p := range ps[1:] {
			h.tick(input.Frame{Points: []image.Point{p}})
		}
		h.tick(input.Frame{})
	}
	drag(image.Pt(100, 100), image.Pt(110, 105), image.Pt(140, 90))
	if dx, dy := geom.WrapDelta(cx, m.cx, h.w.W), geom.WrapDelta(cy, m.cy, h.w.H); dx != -40*m.scale() || dy != 10*m.scale() {
		t.Errorf("a drag by 40,-10 moved the view by %d,%d m", dx, dy)
	}
	if m.picked {
		t.Error("the drag also picked a spot")
	}
	m.toParty()
	h.tick(input.Frame{})
	mar := m.place("Marbridge")
	x, y := m.pixelOf(mar.s.X, mar.s.Y)
	cx = m.cx
	drag(centre(mar.label.Add(image.Pt(x, y))), centre(mar.label.Add(image.Pt(x+1, y))))
	if got := m.reading(); m.cx != cx || len(got) != 2 || got[0] != "Marbridge, a village" || got[1] != "2.8 km east of you" {
		t.Errorf("a tap on Marbridge's name: %q", got)
	}
	// The wheel: what is under the pointer stays there.
	at := image.Pt(x, y)
	h.tick(input.Frame{Cursor: at, Wheel: 1})
	if nx, ny := m.pixelOf(mar.s.X, mar.s.Y); m.zoom != mapStart+1 || max(nx-x, x-nx, ny-y, y-ny) > 2 {
		t.Errorf("after the wheel, zoom %d, Marbridge went from %v to %d,%d", m.zoom, at, nx, ny)
	}
	// Two fingers apart: closer.
	h.tick(input.Frame{Tap: image.Pt(150, 90), Tapped: true, Points: []image.Point{{X: 150, Y: 90}}})
	for _, d := range []int{10, 14, 22} {
		h.tick(input.Frame{Points: []image.Point{{X: 160 - d, Y: 90}, {X: 160 + d, Y: 90}}})
	}
	h.tick(input.Frame{})
	if m.zoom != mapStart+2 {
		t.Errorf("zoom %d after two fingers went apart, want %d", m.zoom, mapStart+2)
	}
}

// TestMapWays: the ways round the start turn up, and the path from
// Brookhaven to Marbridge is among them.
func TestMapWays(t *testing.T) {
	h, _ := newCrowdHarness(t)
	h.tick(input.Frame{})
	m := openMap(t, h)
	for t0 := time.Now(); !m.chart.Done() && time.Since(t0) < 30*time.Second; {
		time.Sleep(5 * time.Millisecond)
	}
	h.tick(input.Frame{})
	found := slices.ContainsFunc(m.chart.Ways(), func(w *infra.Way) bool {
		a, b := h.e.infra.Name(w.Edge.A), h.e.infra.Name(w.Edge.B)
		return a == "Brookhaven" && b == "Marbridge" || a == "Marbridge" && b == "Brookhaven"
	})
	if !found {
		t.Error("no path from Brookhaven to Marbridge on the map")
	}
	drawn := 0
	for i := 3; i < len(m.lines.pix); i += 4 {
		if m.lines.pix[i] != 0 {
			drawn++
		}
	}
	if drawn < 200 {
		t.Errorf("only %d pixels of ways", drawn)
	}
	h.press(input.Cancel)
}

// TestMapNotes: the quests' texts can be read over the map, and from the
// Quests page the map opens with the one picked.
func TestMapNotes(t *testing.T) {
	h := newBattleHarness(t)
	h.e.story.SetFlag("opening", true)
	h.e.story.SetFlag("pearl_lead", true)
	h.e.updateQuests()
	h.e.toasts = nil
	m := openMap(t, h)
	if _, lines := m.noteBox(); lines != nil {
		t.Errorf("a text is up already: %q", lines)
	}
	h.press(input.Confirm)
	if _, lines := m.noteBox(); len(lines) < 2 || !strings.HasPrefix(lines[0], "An Empty Purse (1/") {
		t.Errorf("first text: %q", lines)
	}
	n := len(h.e.notes())
	for range n {
		h.press(input.Confirm)
	}
	if _, lines := m.noteBox(); lines != nil {
		t.Errorf("after the last text: %q", lines)
	}
	h.press(input.Cancel)
	h.press(input.Menu)
	h.menuTo("Quests")
	h.menuTo("The pale pearl")
	m, ok := h.top().(*WorldMap)
	if !ok {
		t.Fatalf("picking a quest opened %T", h.top())
	}
	h.tick(input.Frame{})
	if r, lines := m.noteBox(); len(lines) < 2 || !strings.HasPrefix(lines[0], "The pale pearl") || !r.In(image.Rect(0, 0, 320, 180)) {
		t.Errorf("the pearl's text: %v %q", r, lines)
	}
}

// TestMapOffMap: on the coasts only boats find, the map says so.
func TestMapOffMap(t *testing.T) {
	h := newBattleHarness(t)
	for _, id := range []string{"saltmere", "saltmere_inn", "gullet_1", "kelmouth", "kelmouth_inn", "wolf_rocks", "hollow_isle", "hollow_3"} {
		title := h.w.TemplateProps(world.MapID(id)).String("title")
		if title == "" || !h.w.TemplateProps(world.MapID(id)).Bool("offmap") {
			t.Errorf("%s: title %q, not marked offmap", id, title)
		}
	}
}
