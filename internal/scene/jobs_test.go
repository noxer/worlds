package scene

import (
	"strings"
	"testing"

	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/sim"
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
	if len(offered) < 2 || offered[0].Kind != jobClear || offered[1].Kind != jobDeliver {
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
	take("Deal with")
	take("Take the parcel")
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

// TestFetchAndBounty: a fetch's bundle lies at its camp or ruin and is
// claimed back at the board; a bounty's beast is out there under its name,
// and once beaten its bounty is paid.
func TestFetchAndBounty(t *testing.T) {
	h := newBattleHarness(t)
	site := h.marbridge()
	board := world.Pos{Map: world.Main, X: site.Board.X, Y: site.Board.Y}
	s, _ := h.e.villageAt(board)
	var fetch, beast job
	for day := 1; day < 40 && (fetch.ID == "" || beast.ID == ""); day++ {
		h.e.clock = sim.NewClock(int64(day), 9, 0)
		for _, j := range h.e.jobsOffered(s) {
			switch {
			case j.Kind == jobFetch && fetch.ID == "":
				fetch = j
			case j.Kind == jobBeast && beast.ID == "":
				beast = j
			}
		}
	}
	if fetch.ID == "" || beast.ID == "" {
		t.Fatalf("no fetch or no bounty in 40 days: %+v %+v", fetch, beast)
	}
	h.e.takeJob(fetch)
	h.e.takeJob(beast)

	// The fetch: the bundle at the place.
	h.e.party.PlaceAll(world.Pos{Map: world.Main, X: fetch.TX, Y: fetch.TY + 8}, world.Up)
	h.e.updateWild()
	h.e.updatePOIs()
	h.e.jobThings()
	pk := h.e.pickupByKey("job/" + fetch.ID)
	if pk == nil {
		t.Fatal("no bundle at the place")
	}
	h.e.take(pk)
	if !h.e.jobs[0].Done || h.e.story.Count(fetch.Item) != 1 {
		t.Fatalf("after taking the bundle: %+v", h.e.jobs[0])
	}

	// The bounty: the beast, under its name.
	h.e.party.PlaceAll(world.Pos{Map: world.Main, X: beast.TX, Y: beast.TY + 12}, world.Up)
	h.e.updateWild()
	h.e.jobThings()
	var b *NPC
	for _, n := range h.e.npcs {
		if n.wild == beast.Target {
			b = n
		}
	}
	if b == nil || b.title != beast.BeastName || b.enemy != beast.Beast {
		t.Fatalf("the beast: %+v", b)
	}
	at, _ := h.standNear(b.Pos, 3)
	h.e.party.PlaceAll(at, world.Down)
	fight := newBattle(h.e, b)
	if fight == nil || h.combatant(fight, beast.BeastName) == nil {
		t.Fatal("the fight doesn't know the beast's name")
	}
	h.e.camLock = nil
	b.defeated, b.active = true, false
	h.e.wildBeat(b)
	if !h.e.jobs[1].Done {
		t.Fatal("the hunt isn't done")
	}

	// Both claimed at the board.
	coins := h.e.story.Count("coin")
	below, _ := h.w.Neighbor(board, world.Down)
	for range 2 {
		h.e.party.PlaceAll(below, world.Up)
		h.speakAt(board, "Claim the pay")
	}
	if len(h.e.jobs) != 0 || h.e.story.Count("coin") != coins+fetch.Coins+beast.Coins || h.e.story.Count(fetch.Item) != 0 {
		t.Fatalf("after claiming: %d jobs, %d coins (had %d)", len(h.e.jobs), h.e.story.Count("coin"), coins)
	}
}

// TestGiveUpJob: the journal gives a job up on a second press; its parcel
// goes with it.
func TestGiveUpJob(t *testing.T) {
	h := newBattleHarness(t)
	site := h.marbridge()
	s, _ := h.e.villageAt(world.Pos{Map: world.Main, X: site.Board.X, Y: site.Board.Y})
	h.e.takeJob(h.e.jobsOffered(s)[1]) // the parcel
	if len(h.e.jobs) != 1 || h.e.story.Count(parcelItem) != 1 {
		t.Fatal("no job")
	}
	h.press(input.Menu)
	h.menuTo("Quests")
	h.menuTo("Job:")
	if len(h.e.jobs) != 1 {
		t.Fatal("given up on the first press")
	}
	h.press(input.Confirm)
	if len(h.e.jobs) != 0 || h.e.story.Count(parcelItem) != 0 {
		t.Fatalf("after giving up: %d jobs, %d parcels", len(h.e.jobs), h.e.story.Count(parcelItem))
	}
}
