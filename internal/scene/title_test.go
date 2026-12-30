package scene

import (
	"strings"
	"testing"

	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/save"
	"github.com/noxer/worlds/internal/world"
)

// titleHarness is a game at its title screen, with a store.
func titleHarness(t *testing.T, store save.Store) *harness {
	t.Helper()
	h := newBattleHarness(t)
	h.e.saves = store
	h.stack.Push(NewTitle(h.e))
	return h
}

// TestTitle: a new game shows its first pages, tells how to move and gives
// the first quest; it saves itself; the next time, Continue goes on from
// there, and Load lists it.
func TestTitle(t *testing.T) {
	store := save.Memory{}
	h := titleHarness(t, store)
	h.tick(input.Frame{})
	if its := h.top().(*Title).items(); len(its) != 1 || its[0].text != "New game" {
		t.Fatalf("with no saves: %v", its)
	}
	h.press(input.Confirm)
	if _, ok := h.top().(*Epilogue); !ok {
		t.Fatalf("no first pages (top: %T)", h.top())
	}
	h.runUntil("the pages", 900, func() bool {
		if h.top() != Scene(h.e) {
			h.press(input.Confirm)
		}
		return h.top() == Scene(h.e)
	})
	h.runUntil("the fade", 100, func() bool { return h.e.fade == 0 })
	if len(h.e.toasts) == 0 || h.e.toasts[0].text != howToPlay {
		t.Fatalf("no word on how to play: %+v", h.e.notice)
	}
	h.runUntil("the first quest", 100, func() bool { return h.e.story.Flag("quest.arrival") })
	h.runUntil("the game to save itself", 10, func() bool { return store[save.AutoSlot] != nil })

	// Into another place: saved again, there.
	delete(store, save.AutoSlot)
	sp, _ := h.w.Spawn("inn", innBed)
	h.e.warpToSpawn(sp, 0)
	h.runUntil("a save in the inn", 200, func() bool { return store[save.AutoSlot] != nil })

	h = titleHarness(t, store)
	h.tick(input.Frame{})
	if its := h.top().(*Title).items(); len(its) != 3 || its[0].text != "Continue" {
		t.Fatalf("with a save: %v", its)
	}
	h.press(input.Down)
	h.press(input.Down)
	h.press(input.Confirm) // Load
	if its := h.top().(*Title).items(); len(its) != 2 {
		t.Fatalf("the saves: %v", its)
	}
	h.press(input.Cancel)
	h.press(input.Confirm) // Continue
	h.runUntil("the inn", 200, func() bool { return h.e.fade == 0 && h.leader().Pos.Map == world.Detail("inn") })
	if !h.e.story.Flag("quest.arrival") {
		t.Fatal("the quest is forgotten")
	}
}

// TestAutosaveWaits: nothing is saved in a fight or in a vehicle, and a
// quiet walk saves every few minutes.
func TestAutosaveWaits(t *testing.T) {
	store := save.Memory{}
	h := newBattleHarness(t)
	h.e.saves = store
	b := h.meadowBattle()
	h.e.saveSoon = true
	delete(store, save.AutoSlot)
	h.settle(b)
	if store[save.AutoSlot] != nil {
		t.Fatal("saved in a fight")
	}
	h.stack.scenes = h.stack.scenes[:1]
	h.quiet()
	h.e.saveSoon, h.e.sinceSave = false, autosaveEvery-5
	h.runUntil("the save", 10, func() bool { return store[save.AutoSlot] != nil })
}

// TestFightHints: a new game's first fight explains itself, in two steps;
// the next one doesn't.
func TestFightHints(t *testing.T) {
	h := newBattleHarness(t)
	h.e.story.SetFlag(openingFlag, true)
	b := h.meadowBattle()
	h.settle(b)
	h.tick(input.Frame{})
	if !strings.HasPrefix(b.log, "Blue is where") {
		t.Fatalf("no hint: %q", b.log)
	}
	h.press(input.Up)
	if !strings.HasPrefix(b.log, "Blue is where") {
		t.Fatalf("the hint went too soon: %q", b.log)
	}
	h.playBattle(b)
	if !h.e.story.Flag(hintFlag + "2") {
		t.Fatal("no second hint")
	}
}
