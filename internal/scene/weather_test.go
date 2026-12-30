package scene

import (
	"testing"

	"github.com/noxer/worlds/internal/sim"
)

// TestStorms: they come now and then, last a few minutes, build up and
// clear up without a jump, and the first morning is dry.
func TestStorms(t *testing.T) {
	h := newBattleHarness(t)
	e := h.e
	const minute = sim.TicksPerMinute
	storms, wet, bolts, last := 0, 0, 0, 0.0
	const days = 20
	for m := int64(sim.MinutesPerDay * 4); m < (days+1)*sim.MinutesPerDay*4; m++ { // quarter minutes
		ticks := m * minute / 4
		s := e.stormAt(ticks)
		if d := s - last; d > 0.2 || d < -0.2 {
			t.Fatalf("a jump from %v to %v at %d", last, s, ticks)
		}
		if s > 0 && last == 0 {
			storms++
			if storms <= 3 {
				t.Logf("a storm from tick %d (%v)", ticks, sim.ClockAt(ticks))
			}
		}
		if s > 0 {
			wet++
			if ticks < (24+stormFirst)*60*minute {
				t.Fatal("a storm on the first morning")
			}
		}
		if a := e.boltAge(ticks); a >= 0 && a < minute/4 {
			bolts++
		}
		last = s
	}
	t.Logf("%d storms in %d days, %d minutes of rain, %d bolts", storms, days, wet/4, bolts)
	if storms < 2*days || storms > 6*days || bolts < storms {
		t.Errorf("%d storms and %d bolts in %d days", storms, bolts, days)
	}
	if s := e.storm(); s != 0 {
		t.Errorf("a storm of %v at the start", s)
	}
}

// TestStormFlag: what people say goes by the flag, and indoors it's dry.
func TestStormFlag(t *testing.T) {
	h := newBattleHarness(t)
	for m := int64(0); h.e.stormAt(h.e.clock.Ticks()) < 1; m++ {
		h.e.clock.Advance(1)
		if m > 5000 {
			t.Fatal("no storm")
		}
	}
	h.e.updateWeather()
	if !h.e.story.Flag(stormFlag) || h.e.ambient() == sim.LightAt(h.e.clock.Minutes()) {
		t.Error("the storm isn't noticed")
	}
	h.e.party.PlaceAll(onMap("inn", 4, 5), 0)
	h.e.updateWeather()
	if h.e.story.Flag(stormFlag) || h.e.storm() != 0 {
		t.Error("it rains into the inn")
	}
}
