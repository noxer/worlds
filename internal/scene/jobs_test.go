package scene

import (
	"strings"
	"testing"

	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/world"
)

// TestJobs: Marbridge's notice board offers a clearing and a delivery; the
// party takes both, beats the group and claims the pay at the board, and
// is paid for the parcel on arrival; jobs survive saving.
func TestJobs(t *testing.T) {
	h := newBattleHarness(t)
	site := h.marbridge()
	if !site.HasBoard {
		t.Fatal("Marbridge has no notice board")
	}
	s, _ := h.e.villageAt(world.Pos{Map: world.Main, X: site.Board.X, Y: site.Board.Y})
	offered := h.e.jobsOffered(s)
	if len(offered) != 2 || offered[0].Kind != jobClear || offered[1].Kind != jobDeliver {
		t.Fatalf("offered %+v", offered)
	}
	if again := h.e.jobsOffered(s); again[0].ID != offered[0].ID || again[0].Target != offered[0].Target {
		t.Error("the board changes within a day")
	}
	board := world.Pos{Map: world.Main, X: s.Board.X, Y: s.Board.Y}
	take := func(prefix string) {
		t.Helper()
		below, _ := h.w.Neighbor(board, world.Down)
		h.e.party.PlaceAll(below, world.Up)
		h.e.notice = nil
		h.speakAt(board, prefix)
	}
	take("Take job 1")
	take("Take job 2")
	if len(h.e.jobs) != 2 || h.e.story.Count(parcelItem) != 1 {
		t.Fatalf("jobs %d, parcels %d", len(h.e.jobs), h.e.story.Count(parcelItem))
	}
	names, _ := h.e.jobEntries()
	if len(names) != 2 || !strings.Contains(names[1], "parcel") {
		t.Errorf("journal %v", names)
	}

	// The group is beaten.
	clear := h.e.jobs[0]
	h.e.wildBeat(&NPC{wild: clear.Target})
	if !h.e.jobs[0].Done {
		t.Fatal("beating the group didn't finish the clearing")
	}
	st, err := h.e.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	h.e.jobs = nil
	if err := h.e.Restore(st); err != nil {
		t.Fatal(err)
	}
	if len(h.e.jobs) != 2 || !h.e.jobs[0].Done {
		t.Fatalf("after loading: %+v", h.e.jobs)
	}
	coins, xp := h.e.story.Count("coin"), h.e.xp["Ari"]
	h.runUntil("the load's fade", 300, func() bool { return h.e.fade == 0 && h.e.warp == nil })
	take("Claim the pay")
	if h.e.story.Count("coin") != coins+clear.Coins || h.e.xp["Ari"] != xp+clear.XP || len(h.e.jobs) != 1 {
		t.Fatalf("after claiming: %d coins (had %d), %d XP (had %d), %d jobs", h.e.story.Count("coin"), coins, h.e.xp["Ari"], xp, len(h.e.jobs))
	}
	// The same clearing isn't offered again today.
	if !h.e.jobHeld(clear.ID) {
		t.Error("a finished job can be taken again")
	}

	// The parcel, delivered.
	parcel := h.e.jobs[0]
	coins = h.e.story.Count("coin")
	h.e.party.PlaceAll(world.Pos{Map: world.Main, X: parcel.TX, Y: parcel.TY}, world.Down)
	h.e.updateJobs()
	if len(h.e.jobs) != 0 || h.e.story.Count(parcelItem) != 0 || h.e.story.Count("coin") != coins+parcel.Coins {
		t.Fatalf("after delivering: %d jobs, %d parcels, %d coins", len(h.e.jobs), h.e.story.Count(parcelItem), h.e.story.Count("coin"))
	}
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
