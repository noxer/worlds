package scene

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/noxer/worlds/internal/gfx"
	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/save"
	"github.com/noxer/worlds/internal/world"
)

// TestMeadowQuest: the elder gives the job, the slimes are beaten, the
// elder pays; the journal follows, banners tell, a save keeps it.
func TestMeadowQuest(t *testing.T) {
	h := newBattleHarness(t)
	if len(h.e.quests) == 0 {
		t.Fatal("no quests")
	}
	h.e.combat = nil // the fight itself is tested elsewhere
	store := save.Memory{}
	h.e.saves = store
	journal := func() []menuItem {
		h.press(input.Menu)
		h.menuTo("Quests")
		its := h.top().(*Menu).items()
		h.press(input.Cancel)
		h.press(input.Cancel)
		return its
	}
	if its := journal(); len(its) != 2 || !its[0].off {
		t.Fatalf("the journal at the start: %v", its)
	}

	// The elder offers the job.
	h.speakWith("elder", "Is there work")
	if !h.e.story.Flag("slime_job") || !h.e.story.Flag("quest.meadow_slimes") {
		t.Fatalf("after asking for work: flags %v", h.e.story.Flags())
	}
	if got := h.toastTitles(); len(got) != 1 || got[0] != "New quest: Slimes in the meadow" {
		t.Fatalf("banners %v", got)
	}
	if its := journal(); its[0].text != "Slimes in the meadow" || !strings.Contains(its[0].about, "east field") {
		t.Fatalf("the journal with the job: %+v", its[0])
	}
	// Reporting before the work is done gets nothing.
	h.speakWith("elder")
	if h.e.story.Flag("slime_job_done") || h.e.story.Count("coin") != 0 {
		t.Fatal("paid before the field was clear")
	}

	// The field is cleared (as a won fight leaves it).
	for _, n := range h.enemies() {
		n.active, n.defeated = false, true
		h.e.story.SetFlag(defeatedFlag(n), true)
	}
	h.e.toasts = nil
	h.e.updateQuests()
	if got := h.toastTitles(); len(got) != 1 || got[0] != "Slimes in the meadow" || !strings.Contains(h.e.toasts[0].text, "Elder Osric") {
		t.Fatalf("banners after the fight: %v", h.e.toasts)
	}
	// Save here; then report.
	h.press(input.Menu)
	h.menuTo("Save")
	h.menuTo("1")
	h.e.toasts = nil
	h.speakWith("elder")
	if !h.e.story.Flag("quest.meadow_slimes.done") || h.e.story.Count("coin") != 10 {
		t.Fatalf("after reporting: %d coins, flags %v", h.e.story.Count("coin"), h.e.story.Flags())
	}
	if got := h.e.toasts; len(got) != 1 || got[0].title != "Quest completed: Slimes in the meadow" || got[0].text != "Received: Coin x10." {
		t.Fatalf("banners after reporting: %+v", got)
	}
	if its := journal(); !its[0].off || its[1].text != "Completed (1)" {
		t.Fatalf("the journal when done: %+v", its)
	}
	// The elder doesn't pay twice.
	h.speakWith("elder")
	if h.e.story.Count("coin") != 10 {
		t.Fatalf("%d coins after talking again", h.e.story.Count("coin"))
	}
	// Banners pass with time.
	for k := 0; k < toastTicks+5; k++ {
		h.tick(input.Frame{})
	}
	if len(h.e.toasts) != 0 {
		t.Errorf("the banner is still up: %+v", h.e.toasts)
	}
	// The save from before reporting: the quest under way again, unpaid.
	h.press(input.Menu)
	h.menuTo("Load")
	h.menuTo("1")
	h.runUntil("loading", 200, func() bool { return h.e.fade == 0 })
	if h.e.story.Flag("quest.meadow_slimes.done") || !h.e.story.Flag("quest.meadow_slimes.clear") || h.e.story.Count("coin") != 0 {
		t.Fatalf("after loading: %d coins, flags %v", h.e.story.Count("coin"), h.e.story.Flags())
	}
}

// TestQuestsSayWhere: with no markers, the quests' texts have to say where
// to go. Each names a place; the distances and directions they give are
// the map's own; and each fits on the smallest screen, over the map and
// under the journal.
func TestQuestsSayWhere(t *testing.T) {
	h := newBattleHarness(t)
	e := h.e
	p := h.leader().Pos
	at := map[string]infra.Settlement{}
	for _, s := range e.infra.Near(p.X, p.Y, 60_000, infra.Village) {
		name := e.infra.Name(s)
		if old, ok := at[name]; !ok || e.dist2(p, mainPos(s.X, s.Y)) < e.dist2(p, mainPos(old.X, old.Y)) {
			at[name] = s
		}
	}
	places := []string{"Brookhaven", "Willow Meadow", "Greyfell", "Marbridge", "Draymoor", "Saltmere", "Kelmouth", "Wolf Rocks",
		"Hollow Isle", "Hallow", "king's hall", "ringers' hall", "Glenminster", "counting house",
		"Garwick", "Redbridge", "Harrow's mill", "Moot Stone", "travelling show", "bee wood"}
	for _, p := range e.infra.POIsIn(p.X-9000, p.Y-9000, 18_000, 18_000) {
		if slices.ContainsFunc(p.Marks, func(m infra.Mark) bool { return m.What == "old_stair" }) {
			at["counting house"] = p.S
		}
	}
	for name, patch := range map[string]world.MapID{"Harrow's mill": "mill", "Moot Stone": "moot", "travelling show": "show", "bee wood": "wood"} {
		o, ok := h.w.PatchOrigin(patch)
		if !ok {
			t.Fatalf("no patch %s", patch)
		}
		at[name] = infra.Settlement{X: o.X + 12, Y: o.Y + 10}
	}
	where := regexp.MustCompile(`([\d.]+ k?m [a-z-]+) of ([A-Z][a-z]+)`)
	told := map[string]bool{}
	m := NewWorldMap(e)
	m.w, m.h = 320, 180
	for _, q := range e.quests {
		for _, st := range q.Stages {
			id := q.ID + "." + st.ID
			if !slices.ContainsFunc(places, func(p string) bool { return strings.Contains(st.Text, p) }) {
				t.Errorf("%s names no place: %q", id, st.Text)
			}
			for _, f := range where.FindAllStringSubmatchIndex(st.Text, -1) {
				how, from := st.Text[f[2]:f[3]], at[st.Text[f[4]:f[5]]]
				// Whichever place it is that lies there: the last one named before.
				to, last := "", -1
				for _, name := range places {
					if k := strings.LastIndex(st.Text[:f[0]], name); k > last {
						to, last = name, k
					}
				}
				if got := e.compass(from.X, from.Y, at[to].X, at[to].Y); to == "" || got != how {
					t.Errorf("%s says %s is %q, the map %q", id, to, how, got)
				}
				told[to] = true
			}
			lines := gfx.Wrap(st.Text, mapButton(m.w, 0).Min.X-2*boxMargin-2*boxPad)
			if n := (len(lines)+1)*gfx.LineHeight + 2*boxPad; n > 125 {
				t.Errorf("%s: %d lines, too many over the map", id, len(lines))
			}
		}
	}
	for _, name := range []string{"Greyfell", "Marbridge", "Draymoor"} {
		if !told[name] {
			t.Errorf("no quest says how far %s is, and which way", name)
		}
	}
}

// TestLongJournal: with more quests than fit, the list scrolls with the
// cursor, and what is said about each stays on the screen.
func TestLongJournal(t *testing.T) {
	h := newBattleHarness(t)
	for _, q := range h.e.quests {
		h.e.story.SetFlag("quest."+q.ID, true)
	}
	h.press(input.Menu)
	h.menuTo("Quests")
	m := h.top().(*Menu)
	its := m.items()
	if len(its) != len(h.e.quests)+1 {
		t.Fatalf("%d entries for %d quests", len(its), len(h.e.quests))
	}
	for k := range its {
		if m.cursor != k {
			t.Fatalf("the cursor is on %d, not %d", m.cursor, k)
		}
		box, rows := m.rects()
		under := 0
		if a := its[k].about; a != "" {
			under = len(gfx.Wrap(a, 320-2*boxMargin-2*boxPad))*gfx.LineHeight + 2*boxPad
		}
		if rows[k].Empty() || box.Max.Y+under > 180 {
			t.Errorf("%q: row %v, box %v, %d pixels to say underneath", its[k].text, rows[k], box, under)
		}
		h.press(input.Down)
	}
}
