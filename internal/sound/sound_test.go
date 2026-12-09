package sound

import (
	"testing"

	"github.com/noxer/worlds/internal/synth"
)

// The effects, jingles and songs all render, and none is silent or
// clipped hard. (Playing needs an audio device; this doesn't.)
func TestEverythingRenders(t *testing.T) {
	check := func(name string, pcm []byte) {
		t.Helper()
		peak, clipped := 0, 0
		for i := 0; i+1 < len(pcm); i += 2 {
			v := int(int16(uint16(pcm[i]) | uint16(pcm[i+1])<<8))
			if v < 0 {
				v = -v
			}
			peak = max(peak, v)
			if v >= 32767 {
				clipped++
			}
		}
		if peak < 1000 {
			t.Errorf("%s: silent (peak %d)", name, peak)
		}
		if clipped > len(pcm)/2/1000 {
			t.Errorf("%s: %d samples clipped", name, clipped)
		}
	}
	for name, e := range effects {
		check(name, synth.PCM16(e.Render()))
	}
	for name, s := range jingles {
		pcm, err := Render(s)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		check(name, pcm)
	}
	for name, s := range songs {
		pcm, err := Render(s)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		check(name, pcm)
		secs := float64(len(pcm)) / 4 / synth.Rate
		if secs < 12 || secs > 40 {
			t.Errorf("%s: %.1f s a loop", name, secs)
		}
	}
	fx, music := Names()
	if len(fx) < 20 || len(music) != 5 {
		t.Errorf("%d effects, %d songs", len(fx), len(music))
	}
}
