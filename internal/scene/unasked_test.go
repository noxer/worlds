package scene

import (
	"testing"

	"github.com/noxer/worlds/internal/gfx"
)

// TestUnasked: jobs done before anyone asked for them count all the same,
// with their reward, and leave no quest that can't be finished.
func TestUnasked(t *testing.T) {
	for _, c := range []struct {
		who, pick, quest string
		done             []string
		item             string
	}{
		{"elder", "We've cleared", "meadow_slimes", []string{"met_elder", "defeated.slime_1", "defeated.slime_2", "defeated.wisp_1"}, ""},
		{"smith", "Mind the", "hilde_delivery", []string{"defeated.bandit_1", "defeated.bandit_2", "defeated.bandit_3", "taken.cellar/hilde_crate"}, "crate"},
		{"bryony", "", "tam", []string{"tam_found"}, ""},
		{"nessa", "", "keeper", []string{"keeper_found"}, ""},
		{"perrin", "", "colm", []string{"colm_found"}, ""},
	} {
		t.Run(c.quest, func(t *testing.T) {
			h := newBattleHarness(t)
			h.quiet()
			for _, f := range c.done {
				h.e.story.SetFlag(f, true)
			}
			if c.item != "" {
				h.e.story.Give(c.item, 1)
			}
			h.e.updateHidden()
			coins := h.e.story.Count("coin")
			if c.pick != "" {
				h.speakWith(c.who, c.pick)
			} else {
				h.talkTo(c.who)
			}
			if !h.e.story.Flag("quest." + c.quest + ".done") {
				t.Fatal("the quest isn't done")
			}
			if h.e.story.Count("coin") <= coins {
				t.Error("no reward")
			}
		})
	}
}

// TestChoicesFit: every choice, and no more of them than there is room
// for, fits on the smallest screen.
func TestChoicesFit(t *testing.T) {
	const w, room = 320, 120 // above the text box
	h := newBattleHarness(t)
	for id, d := range h.e.dialogs {
		for name, n := range d.Nodes {
			for _, c := range n.Choices {
				if got := gfx.TextWidth(c.Text) + 2*boxMargin + 2*boxPad + 8; got > w {
					t.Errorf("%s/%s: %q is %d wide", id, name, c.Text, got)
				}
			}
			if got := (len(n.Choices) + 1) * gfx.LineHeight; got > room {
				t.Errorf("%s/%s: %d choices are too many", id, name, len(n.Choices))
			}
		}
	}
}
