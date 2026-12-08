package scene

import (
	"testing"

	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/world"
)

// fakeSounds records what is played.
type fakeSounds struct {
	played []string
	song   string
	on     bool
}

func (f *fakeSounds) Play(name string)  { f.played = append(f.played, name) }
func (f *fakeSounds) Music(name string) { f.song = name }
func (f *fakeSounds) On() bool          { return f.on }
func (f *fakeSounds) SetOn(on bool)     { f.on = on }

func (f *fakeSounds) heard(name string) bool {
	for _, p := range f.played {
		if p == name {
			return true
		}
	}
	return false
}

// TestSounds: steps, levers and menus make their sounds; the music follows
// the place, and fights.
func TestSounds(t *testing.T) {
	h := newBattleHarness(t)
	snd := &fakeSounds{on: true}
	h.e.sounds = snd
	h.stack.SetSounds(snd)

	h.tick(input.Frame{})
	if snd.song != "village" {
		t.Errorf("in Brookhaven: %q", snd.song)
	}
	h.walk(input.Left)
	if !snd.heard("step") {
		t.Error("no footsteps")
	}
	h.press(input.Menu)
	h.press(input.Down)
	if !snd.heard("move") {
		t.Error("the menu is silent")
	}
	h.menuTo("Sound")
	if snd.on {
		t.Error("Sound in the menu didn't turn it off")
	}
	h.press(input.Cancel)

	// The open country, and the mine.
	if g, ok := h.e.wildAt(10, 3000); ok {
		h.e.party.PlaceAll(g.spots[0], world.Down)
		if m := h.e.musicHere(); m != "country" {
			t.Errorf("in the wild: %q", m)
		}
	}
	h.e.party.PlaceAll(mine1(15, 2), world.Down)
	if m := h.e.musicHere(); m != "mine" {
		t.Errorf("in the mine: %q", m)
	}
	lever := h.e.puzzle.byKey["mine_2/lever_1"]
	h.e.pullLever(lever)
	if !snd.heard("lever") {
		t.Error("the lever is silent")
	}

	// A fight, and the boss.
	b := h.meadowBattle()
	if snd.song != "fight" {
		t.Errorf("fight music: %q", snd.song)
	}
	_ = b
	var boss *NPC
	for _, n := range h.e.npcs {
		if n.enemy == "lake_horror" {
			boss = n
		}
	}
	at, _ := h.standNear(boss.Pos, 3)
	h.e.party.PlaceAll(at, world.Down)
	if newBattle(h.e, boss) == nil || snd.song != "boss" {
		t.Errorf("boss music: %q", snd.song)
	}
}
