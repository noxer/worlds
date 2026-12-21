package scene

import (
	"strings"
	"testing"

	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/save"
)

// TestStoryInDialogs: the wanderer hands over a honey cake, once; the
// party is told; the menu lists it; a save keeps it and what was said.
func TestStoryInDialogs(t *testing.T) {
	h := newBattleHarness(t)
	h.e.combat = nil // no fights here: the slimes are close by
	store := save.Memory{}
	h.e.saves = store

	h.talkTo("wanderer")
	if n := h.e.story.Count("honey_cake"); n != 1 || !h.e.story.Flag("wanderer_cake") {
		t.Fatalf("after talking: %d cakes, flag %v", n, h.e.story.Flag("wanderer_cake"))
	}
	if h.e.notice == nil || h.e.notice.text != "Received: Honey cake." {
		t.Errorf("notice %+v, want the cake announced", h.e.notice)
	}
	h.talkTo("wanderer")
	if n := h.e.story.Count("honey_cake"); n != 1 {
		t.Fatalf("a second talk gave another cake: %d", n)
	}
	if h.e.notice != nil && strings.Contains(h.e.notice.text, "Received") {
		t.Errorf("a second talk announced %q", h.e.notice.text)
	}

	// The menu's Items page.
	h.press(input.Menu)
	h.menuTo("Items")
	m := h.top().(*Menu)
	if its := m.items(); len(its) != 2 || its[0].text != "Honey cake" {
		t.Fatalf("the items page lists %v", its)
	}
	if its := m.items(); !strings.Contains(its[m.cursor].about, "Brookhaven") {
		t.Errorf("about the cake: %q", its[m.cursor].about)
	}
	h.press(input.Cancel)
	// Save, forget everything, load.
	h.menuTo("Save")
	h.menuTo("1")
	h.e.story.Restore(nil, nil)
	h.press(input.Menu)
	h.menuTo("Load")
	h.menuTo("1")
	h.runUntil("loading", 200, func() bool { return h.e.fade == 0 })
	if n := h.e.story.Count("honey_cake"); n != 1 || !h.e.story.Flag("wanderer_cake") {
		t.Fatalf("after loading: %d cakes, flag %v", n, h.e.story.Flag("wanderer_cake"))
	}
}

// TestDefeatedEnemiesStayGone: enemies beaten are saved; loading a game
// from before brings them back.
func TestDefeatedEnemiesStayGone(t *testing.T) {
	h := newBattleHarness(t)
	h.e.combat = nil
	store := save.Memory{}
	h.e.saves = store
	save1 := func(slot string) {
		h.press(input.Menu)
		h.menuTo("Save")
		h.menuTo(slot)
	}
	load := func(slot string) {
		h.press(input.Menu)
		h.menuTo("Load")
		h.menuTo(slot)
		h.runUntil("loading", 200, func() bool { return h.e.fade == 0 })
	}
	foes := h.enemies()
	save1("1") // everyone still there
	// As after a won fight.
	for _, n := range foes[:2] {
		n.active, n.defeated = false, true
		h.e.story.SetFlag(defeatedFlag(n), true)
	}
	save1("2")
	load("1")
	for _, n := range foes {
		if !n.active || n.defeated {
			t.Errorf("after loading the earlier game, %s is gone", n.Name)
		}
	}
	load("2")
	for i, n := range foes {
		if gone := i < 2; n.active == gone || n.defeated != gone {
			t.Errorf("after loading the later game, %s: active %v, defeated %v", n.Name, n.active, n.defeated)
		}
	}
}
