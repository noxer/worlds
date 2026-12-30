package scene

import (
	"image"
	"testing"

	"github.com/noxer/worlds/internal/dialog"
	"github.com/noxer/worlds/internal/gfx"
	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/world"
)

// phones are the game's screen on some phones (see game.LogicalSize), with
// what a finger needs there.
var phones = []struct {
	name         string
	w, h, finger int
}{
	{"upright", 292, 562, 29},
	{"upright, small", 270, 480, 26},
	{"on its side", 422, 195, 19},
	{"on its side, small", 320, 180, 19},
}

// onPhones runs f for each phone.
func onPhones(t *testing.T, f func(t *testing.T, h *harness, screen image.Rectangle)) {
	for _, p := range phones {
		t.Run(p.name, func(t *testing.T) {
			h := newBattleHarness(t)
			h.quiet()
			SetTouch(p.finger)
			t.Cleanup(func() { SetTouch(0) })
			h.stack.SetSize(p.w, p.h)
			h.tick(input.Frame{})
			f(t, h, image.Rect(0, 0, p.w, p.h))
		})
	}
}

// wantRows checks that a list's rows and buttons are on the screen, apart
// from each other and big enough.
func wantRows(t *testing.T, what string, screen image.Rectangle, rs []image.Rectangle) {
	t.Helper()
	for i, r := range rs {
		if r.Empty() {
			continue
		}
		if !r.In(screen) {
			t.Errorf("%s: %v is off the screen %v", what, r, screen)
		}
		if r.Dy() < touchSize-2 {
			t.Errorf("%s: %v is too low for a finger (%d)", what, r, touchSize)
		}
		for _, q := range rs[:i] {
			if r.Overlaps(q) {
				t.Errorf("%s: %v and %v overlap", what, r, q)
			}
		}
	}
}

func TestPhoneLists(t *testing.T) {
	onPhones(t, func(t *testing.T, h *harness, screen image.Rectangle) {
		for id := range h.e.items {
			h.e.story.Give(id, 1) // more than fits
		}
		h.press(input.Menu)
		m := h.top().(*Menu)
		for _, page := range []menuPage{menuMain, menuItems, menuQuests, menuGear} {
			m.open(page)
			l := m.layout()
			wantRows(t, m.title(), screen, append([]image.Rectangle{l.up, l.down}, l.rows...))
		}
		// Every item can be paged to.
		m.open(menuItems)
		seen := map[int]bool{}
		for range 40 {
			l := m.layout()
			for i, r := range l.rows {
				seen[i] = seen[i] || !r.Empty()
			}
			if l.down.Empty() {
				t.Fatal("no button to page")
			}
			h.tapAt(centre(l.down))
		}
		if n := len(m.items()); len(seen) != n || !seen[n-1] {
			t.Errorf("paged to the last of %d items: %v", n, seen[n-1])
		}
	})
}

// TestPhoneShop: a first tap shows what the thing is, a second buys it.
func TestPhoneShop(t *testing.T) {
	onPhones(t, func(t *testing.T, h *harness, screen image.Rectangle) {
		h.e.story.Give("coin", 100)
		for id, shop := range h.e.shops {
			s := NewShop(h.e, shop)
			h.stack.Push(s)
			h.tick(input.Frame{})
			l := s.layout()
			wantRows(t, id, screen, append([]image.Rectangle{l.up, l.down}, l.rows...))
			h.stack.ctx.Pop()
		}
		s := NewShop(h.e, h.e.shops["moot"])
		h.stack.Push(s)
		h.tick(input.Frame{})
		row := centre(s.layout().rows[1])
		h.tapAt(row)
		if h.e.story.Count("herb_tonic") != 0 {
			t.Fatal("bought at the first tap")
		}
		h.tapAt(row)
		if h.e.story.Count("herb_tonic") != 1 {
			t.Fatal("not bought at the second tap")
		}
	})
}

// TestPhoneTalk: all choices of all dialogs fit above the box.
func TestPhoneTalk(t *testing.T) {
	onPhones(t, func(t *testing.T, h *harness, screen image.Rectangle) {
		for id, d := range h.e.dialogs {
			for name, n := range d.Nodes {
				if len(n.Choices) == 0 {
					continue
				}
				var cs []dialog.Choice // all, whatever they ask for
				for _, c := range n.Choices {
					cs = append(cs, dialog.Choice{Text: c.Text})
				}
				b := NewDialogBox(dialog.NewRunnerWith(&dialog.Dialog{ID: id, Start: name, Nodes: map[string]*dialog.Node{
					name: {Lines: []string{"-"}, Choices: cs}}}, nil), nil)
				b.w, b.h = screen.Dx(), screen.Dy()
				rs := b.choiceRects()
				if !rs[0].In(screen) {
					t.Errorf("%s/%s: the choices %v are off the screen", id, name, rs[0])
				}
				for i, r := range rs[1:] {
					if r.Dy() < min(touchSize, 17) {
						t.Errorf("%s/%s: a row of %d pixels", id, name, r.Dy())
					}
					for _, l := range b.choiceLines(cs[i].Text) {
						if gfx.TextWidth(l)+2*boxPad+8 > rs[0].Dx() {
							t.Errorf("%s/%s: %q runs out of its panel", id, name, l)
						}
					}
				}
			}
		}
	})
}

// TestPhoneFight: the actions are on the screen, and a tap that misses a
// foe narrowly still means it.
func TestPhoneFight(t *testing.T) {
	onPhones(t, func(t *testing.T, h *harness, screen image.Rectangle) {
		var foe *NPC
		for _, n := range h.enemies() {
			if n.Name == "trapper_1" {
				foe = n
			}
		}
		at, _ := h.standNear(foe.Pos, 4)
		h.e.party.PlaceAll(at, world.Down)
		b := newBattle(h.e, foe)
		h.stack.Push(b)
		h.tick(input.Frame{})
		bar, buttons := b.barRects()
		wantRows(t, "actions", screen, buttons)
		if bar.Dy() > screen.Dy()/2 {
			t.Errorf("the bar takes %d of %d", bar.Dy(), screen.Dy())
		}
		c := b.f.Combatants()[len(b.f.Combatants())-1]
		x, y := h.e.screen(c.Pos.Map, c.Pos.X*tile, c.Pos.Y*tile)
		if got, _ := b.meant(image.Pt(x+tile/2, y+tile/2), battleAction{}); got != c.Pos {
			t.Errorf("a tap on %v means %v", c.Pos, got)
		}
	})
}

// TestHoldToWalk: a finger held down leads the party on, and it stops when
// the finger is lifted.
func TestHoldToWalk(t *testing.T) {
	onPhones(t, func(t *testing.T, h *harness, screen image.Rectangle) {
		p, _ := h.w.Offset(h.e.home, -300, -44) // the path to Redbridge
		for !h.e.walkable(p) {
			p, _ = h.w.Neighbor(p, world.Down)
		}
		h.e.party.PlaceAll(p, world.Left)
		h.tick(input.Frame{})
		x, y := h.e.screen(p.Map, p.X*tile, p.Y*tile)
		at := image.Pt(x+tile/2-4*tile, y+tile/2)
		h.tick(input.Frame{Tap: at, Tapped: true, Points: []image.Point{at}})
		for range 600 {
			h.tick(input.Frame{Points: []image.Point{at}})
		}
		far := h.e.dist2(p, h.leader().Pos)
		if far < 12*12 {
			t.Fatalf("came only %d tiles (squared) in ten seconds", far)
		}
		for range 300 {
			h.tick(input.Frame{})
		}
		stop := h.leader().Pos
		if got := h.e.dist2(p, stop); got > far+50*50 {
			t.Errorf("walks on after the finger was lifted")
		}
		for range 60 {
			h.tick(input.Frame{})
		}
		if h.leader().Pos != stop {
			t.Error("doesn't stop")
		}
	})
}

// TestLeaving: the game is saved when the player goes away while exploring,
// but not from the title or in a fight.
func TestLeaving(t *testing.T) {
	h := newBattleHarness(t)
	h.e.sinceSave = 5
	h.stack.Push(&Epilogue{})
	h.stack.Leave()
	if h.e.sinceSave != 5 {
		t.Error("saved behind another screen")
	}
	h.stack.ctx.Pop()
	h.stack.Leave()
	if h.e.sinceSave != 0 {
		t.Error("not saved")
	}
}

// TestAskedAlready: back at the elder's questions, the cursor is on one not
// asked yet, so that pressing on comes to an end.
func TestAskedAlready(t *testing.T) {
	h := newBattleHarness(t)
	h.quiet()
	h.talkTo("elder")
	for range 4000 {
		if h.top() == Scene(h.e) {
			return
		}
		h.press(input.Confirm)
	}
	t.Fatal("pressing on goes round in circles")
}

// TestTapSolid: a tap on something solid walks up to it.
func TestTapSolid(t *testing.T) {
	h := newBattleHarness(t)
	h.quiet()
	h.e.party.PlaceAll(h.inPatch("mill", 12, 13), world.Right)
	h.tick(input.Frame{})
	tree := h.inPatch("mill", 4, 6)
	if !h.w.Solid(tree) {
		t.Fatal("no tree there")
	}
	h.e.goTo(tree)
	h.runUntil("a walk", 2000, func() bool { return !h.e.hasGoal && !h.leader().Moving() })
	if d := h.e.dist2(h.leader().Pos, tree); d != 1 {
		t.Errorf("stops %d tiles (squared) from the tree", d)
	}
	at := h.leader().Pos
	h.e.goTo(tree) // there already
	for range 60 {
		h.tick(input.Frame{})
	}
	if h.leader().Pos != at {
		t.Error("walks round the tree")
	}
}
