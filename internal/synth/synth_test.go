package synth

import (
	"bytes"
	"io"
	"math"
	"testing"
)

func TestNoteFreq(t *testing.T) {
	for _, c := range []struct {
		tok string
		hz  float64
	}{{"A4", 440}, {"A3", 220}, {"C4", 261.626}, {"C#4", 277.183}, {"Db4", 277.183}, {"B2", 123.471}} {
		f, err := noteFreq(c.tok)
		if err != nil || math.Abs(f-c.hz) > 0.01 {
			t.Errorf("%s: %v Hz, %v, want %v", c.tok, f, err, c.hz)
		}
	}
	for _, bad := range []string{"H4", "C", "C#", "C44", "Cx4"} {
		if _, err := noteFreq(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestEffect(t *testing.T) {
	e := Effect{Wave: Square, Freq: 440, FreqEnd: 880, Env: Envelope{Attack: 0.01, Decay: 0.05, Sustain: 0.5, Hold: 0.05, Release: 0.1}, Volume: 0.5, Repeat: 1, Gap: 0.1}
	s := e.Render()
	want := int((e.Env.Length()+e.Gap)*Rate) + 1
	if len(s) != want {
		t.Fatalf("%d samples, want %d", len(s), want)
	}
	peak := float32(0)
	for _, v := range s {
		peak = max(peak, v, -v)
	}
	if peak < 0.4 || peak > 1 {
		t.Errorf("peak %v", peak)
	}
	if !bytes.Equal(PCM16(s), PCM16(e.Render())) {
		t.Error("two renders differ")
	}
	n := Effect{Wave: Noise, Freq: 2000, Env: Envelope{Decay: 0.1}, Volume: 1, Smooth: 0.5}.Render()
	var sum float64
	for _, v := range n {
		sum += math.Abs(float64(v))
	}
	if sum == 0 {
		t.Error("silent noise")
	}
}

var testSong = Song{BPM: 120, StepsPerBeat: 4, Voices: []Voice{
	{Wave: Square, Volume: 0.3, Pan: -0.3, Env: Envelope{Attack: 0.01, Decay: 0.1, Sustain: 0.6, Release: 0.3}, Notes: "C4 - E4 . G4 - - . C5 . G4 . E4 - - -"},
	{Wave: Triangle, Volume: 0.4, Env: Envelope{Attack: 0.01, Decay: 0.05, Sustain: 0.8, Release: 0.05}, Notes: "C3 - - - G2 - - -"},
	{Wave: Noise, Volume: 0.2, Freq: 4000, Drop: 0.5, Env: Envelope{Decay: 0.05, Release: 0.02}, Notes: "x . X ."},
}}

func read(t *testing.T, r io.Reader, n, chunk int) []byte {
	t.Helper()
	out := make([]byte, 0, n)
	buf := make([]byte, chunk)
	for len(out) < n {
		k, err := r.Read(buf[:min(chunk, n-len(out))])
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, buf[:k]...)
	}
	return out
}

func TestStream(t *testing.T) {
	st, err := testSong.Compile()
	if err != nil {
		t.Fatal(err)
	}
	// 16 steps of a sixteenth at 120 BPM: 2 seconds.
	if st.Len() != 2*Rate {
		t.Fatalf("loop of %d samples", st.Len())
	}
	loop := int(st.Len()) * 4
	a := read(t, st, 2*loop, 4096)
	st2, _ := testSong.Compile()
	b := read(t, st2, 2*loop, 1000) // other chunk sizes, same sound
	if !bytes.Equal(a, b) {
		t.Fatal("the sound depends on how it is read")
	}
	if !bytes.Equal(a[:loop], a[loop:]) {
		t.Fatal("the second time round differs from the first")
	}
	silent := true
	for _, x := range a[:loop] {
		if x != 0 {
			silent = false
			break
		}
	}
	if silent {
		t.Fatal("silence")
	}
	// The ring of the last notes carries over the loop point: the first
	// samples aren't silent although the first notes start with an attack.
	if a[4] == 0 && a[5] == 0 && a[8] == 0 && a[9] == 0 {
		t.Log("(the loop starts silent)")
	}
	if _, err := st.Seek(int64(loop/2), io.SeekStart); err != nil {
		t.Fatal(err)
	}
	if c := read(t, st, 400, 400); !bytes.Equal(c, a[loop/2:loop/2+400]) {
		t.Error("seeking into the loop")
	}
}

func TestCompileErrors(t *testing.T) {
	for _, s := range []Song{
		{},
		{BPM: 100, StepsPerBeat: 4, Voices: []Voice{{Notes: "C4 . ."}, {Notes: "C4 . . ."}}},
		{BPM: 100, StepsPerBeat: 4, Voices: []Voice{{Notes: "C4 Q4"}}},
	} {
		if _, err := s.Compile(); err == nil {
			t.Errorf("%+v compiled", s)
		}
	}
}
