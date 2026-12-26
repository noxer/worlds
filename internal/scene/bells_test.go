package scene

import (
	"slices"
	"testing"

	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/world"
)

// ring rings the bell of a tone on map m.
func (h *harness) ring(m world.MapID, tones ...string) {
	h.t.Helper()
	for _, tone := range tones {
		i := slices.IndexFunc(h.e.bells, func(b *bell) bool { return b.pos.Map.Template == m && b.tone == tone })
		if i < 0 {
			h.t.Fatalf("%s: no %s bell", m, tone)
		}
		h.e.ringBell(h.e.bells[i])
	}
}

// TestBells: a peal wakes to the last bells rung, whatever came before,
// opens its door for good, and the save keeps it; leaving the map forgets
// what was rung.
func TestBells(t *testing.T) {
	h := newBattleHarness(t)
	h.quiet()
	const isle world.MapID = "hollow_isle"
	h.e.party.PlaceAll(onMap(isle, 8, 15), world.Left)
	h.tick(input.Frame{})
	h.press(input.Confirm) // the Night bell, by hand
	if !slices.Equal(h.e.rung, []string{"night"}) {
		t.Fatalf("rung %v", h.e.rung)
	}
	door := h.e.pieceAt(onMap(isle, 24, 7), pzDoor)
	h.ring(isle, "hearth", "dawn", "dawn", "hearth", "dawn", "night")
	if door.on {
		t.Fatal("open too soon")
	}
	h.ring(isle, "hearth")
	if !door.on || h.w.Solid(door.pos) {
		t.Fatal("the right tune after wrong notes doesn't open the door")
	}
	st, err := h.e.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	h2 := newBattleHarness(t)
	h2.quiet()
	if err := h2.e.Restore(st); err != nil {
		t.Fatal(err)
	}
	if !h2.e.pieceAt(door.pos, pzDoor).on || h2.w.Solid(door.pos) {
		t.Fatal("the door is shut after loading")
	}
	h.ring(isle, "night")
	h.step(isle, 24, 7, input.Up, "hollow_1") // through the open door
	if len(h.e.rung) != 0 {
		t.Fatalf("still sounding: %v", h.e.rung)
	}
}

// TestEcho: an echo plays its notes one by one, and stops when the party
// walks off.
func TestEcho(t *testing.T) {
	h := newBattleHarness(t)
	h.quiet()
	snd := &fakeSounds{on: true}
	h.e.sounds = snd
	h.e.party.PlaceAll(onMap("hollow_1", 17, 7), world.Up)
	h.tick(input.Frame{})
	h.press(input.Confirm)
	heard := func() (out []string) {
		for _, p := range snd.played {
			if len(p) > 5 && p[:5] == "bell_" {
				out = append(out, p[5:])
			}
		}
		return out
	}
	h.runUntil("the echo ends", 400, func() bool { return h.e.playing == nil })
	if got := heard(); !slices.Equal(got, []string{"night", "dawn", "salt", "tide"}) {
		t.Fatalf("heard %v", got)
	}
	snd.played = nil
	h.press(input.Confirm)
	h.walk(input.Down)
	h.runUntil("silence", 60, func() bool { return h.e.playing == nil })
	if n := len(heard()); n > 2 {
		t.Fatalf("%d notes", n)
	}
}

// TestBellsSolvable: on each map, from where the party arrives, every peal
// can be woken: its bells are in reach before its door opens, and so are
// echoes that give its whole tune, or else a note in writing (riddles).
func TestBellsSolvable(t *testing.T) {
	riddles := map[string]bool{"hollow_2/peal_2": true, "hollow_3/peal_1": true, "counting_1/peal_2": true}
	h := newBattleHarness(t)
	h.quiet()
	h.e.story.Give("hollow_key", 1)
	h.e.story.Give("back_key", 1)
	h.lightTheEye()
	clearFog(h.e) // the way through it is TestFogSolvable's
	for m, spawn := range map[world.MapID]string{"hollow_isle": "landing", "hollow_1": "arrival", "hollow_2": "arrival", "hollow_3": "arrival",
		"counting_1": "entrance", "counting_2": "arrival", "counting_3": "arrival"} {
		sp, ok := h.w.Spawn(m, spawn)
		if !ok {
			t.Fatalf("%s: no spawn %s", m, spawn)
		}
		var left []*piece
		for _, p := range h.e.puzzle.all {
			if p.pos.Map.Template == m && p.kind == pzPeal {
				left = append(left, p)
			}
		}
		for len(left) > 0 {
			_, near := h.reach(sp.Pos)
			i := slices.IndexFunc(left, func(p *piece) bool {
				if !near[p.pos] {
					return false // the stone says how many bells it wants
				}
				for _, tone := range p.tune {
					if !slices.ContainsFunc(h.e.bells, func(b *bell) bool { return b.tone == tone && near[b.pos] }) {
						return false
					}
				}
				var parts []string
				for _, k := range h.e.echoes {
					if k.peal == p && near[k.pos] {
						parts = append(parts, k.how)
					}
				}
				return riddles[p.key] || slices.Contains(parts, "straight") || slices.Contains(parts, "back") ||
					slices.Contains(parts, "first") && slices.Contains(parts, "second")
			})
			if i < 0 {
				t.Fatalf("%s: %d peals can't be woken, %s first", m, len(left), left[0].key)
			}
			h.e.party.PlaceAll(sp.Pos, world.Down)
			h.ring(m, left[i].tune...)
			if !left[i].on {
				t.Fatalf("%s doesn't wake", left[i].key)
			}
			left = slices.Delete(left, i, i+1)
		}
		// Everything on the map can be got to now.
		for _, l := range h.e.puzzle.all {
			if l.pos.Map.Template == m && l.kind == pzLock {
				h.e.openLock(l)
			}
		}
		_, near := h.reach(sp.Pos)
		for _, o := range h.w.Objects() {
			if o.Pos.Map.Template == m && slices.Contains([]string{"npc", "pickup", "sign", "bell", "echo", "peal", "warp"}, o.Type) &&
				!near[o.Pos] && o.Props.String("dialog") != "hollow_door_drowned" {
				t.Errorf("%s: %s at %v can't be reached", m, o.Name, o.Pos)
			}
		}
	}
}
