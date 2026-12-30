package scene

import (
	"testing"

	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/world"
)

// TestPartyTalks: after a rest the others talk, once in each part of the
// story, and only about the part it is in.
func TestPartyTalks(t *testing.T) {
	h := newBattleHarness(t)
	camp := func() (said string) {
		h.t.Helper()
		h.e.setHP("Ari", 1)
		h.e.camp()
		h.tick(input.Frame{})
		if h.top() != Scene(h.e) {
			t.Fatal("they talk over the notice of the rest")
		}
		h.press(input.Confirm) // puts the notice away
		h.tick(input.Frame{})
		for k := 0; k < 400 && h.top() != Scene(h.e); k++ {
			if box, ok := h.top().(*DialogBox); ok && said == "" {
				said = box.r.Speaker() + ": " + box.r.Line()
			}
			h.press(input.Confirm)
		}
		return said
	}
	if got := camp(); got != "Dagny: I said I'd come along for a day." {
		t.Errorf("first camp: %q", got)
	}
	if got := camp(); got != "" {
		t.Errorf("second camp: %q again", got)
	}
	seen := map[string]bool{}
	for _, flags := range [][]string{{"deep_done", "wil_joined"}, {"pearl_told"}, {"tide_told"}, {"kelmouth_mended"},
		{"hedda_met"}, {"isle_end", "hollow_slept"}} {
		for _, f := range flags {
			h.e.story.SetFlag(f, true)
		}
		got := camp()
		if got == "" || seen[got] {
			t.Errorf("after %v: %q", flags, got)
		}
		seen[got] = true
		if again := camp(); again != "" {
			t.Errorf("after %v, again: %q", flags, again)
		}
	}
	// A press to put the camp's notice away does nothing else.
	h.e.party.PlaceAll(world.Pos{Map: world.Detail("archive_2"), X: 6, Y: 4}, world.Right) // at a sluice wheel
	drained := h.e.story.Flag("drained.archive_2/west_pool")
	camp()
	if h.e.story.Flag("drained.archive_2/west_pool") != drained {
		t.Error("putting the notice away turned the wheel")
	}
}
