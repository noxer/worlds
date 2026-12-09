package synth

import (
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strings"
)

// Song is a loop of music: voices playing patterns of notes in step with
// each other.
type Song struct {
	BPM          float64 // beats a minute
	StepsPerBeat int     // the patterns' steps in a beat (4: sixteenths)
	Voices       []Voice
}

// Voice is one line of a song. Notes is its pattern, a token a step:
//
//	C4, F#3, Bb5   a note (name, sharp or flat, octave; A4 is 440 Hz)
//	-              the note before goes on
//	.              silence
//	x, X           a hit (drums: Freq, louder for X)
//
// A pattern shorter than the song's longest repeats to fill it.
type Voice struct {
	Wave   Wave
	Duty   float64 // square: the high part (0: a half)
	Volume float64
	Pan    float64  // -1 left .. 1 right
	Env    Envelope // per note: Attack, Decay, Sustain; Hold is the note's length; Release rings on
	Freq   float64  // hits: the pitch
	Drop   float64  // a ratio the pitch slides to over a note or hit (0: none), for drums
	Notes  string
}

// event is a note of a voice, in samples.
type event struct {
	start, length int64 // the note itself; it rings on for the release
	freq, gain    float64
}

// Stream plays a song over and over: 16-bit little-endian stereo PCM at
// Rate, endless. It seeks within the loop.
type Stream struct {
	voices []streamVoice
	length int64 // samples in the loop
	pos    int64 // sample position
	buf    []float32
}

type streamVoice struct {
	v      Voice
	events []event // sorted by start; those ringing over the loop's end also appear shifted back
	ring   int64   // samples a note rings after it ends (the release)
	span   int64   // the longest any note sounds, with its ring
	l, r   float64 // pan gains
}

// Compile checks a song and returns its stream, at its start.
func (s Song) Compile() (*Stream, error) {
	if s.BPM <= 0 || s.StepsPerBeat <= 0 || len(s.Voices) == 0 {
		return nil, errors.New("synth: a song needs a tempo, steps and voices")
	}
	step := 60 / s.BPM / float64(s.StepsPerBeat) // seconds
	tokens := make([][]string, len(s.Voices))
	longest := 0
	for i, v := range s.Voices {
		tokens[i] = strings.Fields(v.Notes)
		if len(tokens[i]) == 0 {
			return nil, fmt.Errorf("synth: voice %d has no notes", i)
		}
		longest = max(longest, len(tokens[i]))
	}
	st := &Stream{length: int64(math.Round(float64(longest) * step * Rate))}
	for i, v := range s.Voices {
		if longest%len(tokens[i]) != 0 {
			return nil, fmt.Errorf("synth: voice %d's %d steps don't fill the song's %d", i, len(tokens[i]), longest)
		}
		var evs []event
		for k := 0; k < longest; k++ {
			tok := tokens[i][k%len(tokens[i])]
			at := int64(math.Round(float64(k) * step * Rate))
			stepLen := int64(math.Round(float64(k+1)*step*Rate)) - at
			switch {
			case tok == ".":
			case tok == "-":
				if n := len(evs); n > 0 && evs[n-1].start+evs[n-1].length == at {
					evs[n-1].length += stepLen
				}
			case tok == "x" || tok == "X":
				g := 0.7
				if tok == "X" {
					g = 1
				}
				evs = append(evs, event{at, stepLen, v.Freq, g})
			default:
				f, err := noteFreq(tok)
				if err != nil {
					return nil, fmt.Errorf("synth: voice %d step %d: %w", i, k, err)
				}
				evs = append(evs, event{at, stepLen, f, 1})
			}
		}
		ring := int64(v.Env.Release * Rate)
		// Notes ringing over the end of the loop sound at its start too.
		var wrapped []event
		for _, e := range evs {
			if e.start+e.length+ring > st.length {
				w := e
				w.start -= st.length
				wrapped = append(wrapped, w)
			}
		}
		evs = append(wrapped, evs...)
		sort.SliceStable(evs, func(a, b int) bool { return evs[a].start < evs[b].start })
		var span int64
		for _, e := range evs {
			span = max(span, e.length+ring)
		}
		pan := min(max(v.Pan, -1), 1)
		st.voices = append(st.voices, streamVoice{v: v, events: evs, ring: ring, span: span,
			l: math.Sqrt((1 - pan) / 2), r: math.Sqrt((1 + pan) / 2)})
	}
	return st, nil
}

// noteFreq returns the frequency of a note such as "C#4".
func noteFreq(tok string) (float64, error) {
	names := map[byte]int{'C': -9, 'D': -7, 'E': -5, 'F': -4, 'G': -2, 'A': 0, 'B': 2}
	semi, ok := names[tok[0]]
	if !ok || len(tok) < 2 {
		return 0, fmt.Errorf("bad note %q", tok)
	}
	rest := tok[1:]
	switch rest[0] {
	case '#':
		semi, rest = semi+1, rest[1:]
	case 'b':
		semi, rest = semi-1, rest[1:]
	}
	if len(rest) != 1 || rest[0] < '0' || rest[0] > '8' {
		return 0, fmt.Errorf("bad note %q", tok)
	}
	semi += (int(rest[0]-'0') - 4) * 12
	return 440 * math.Pow(2, float64(semi)/12), nil
}

// Len returns the loop's length in samples.
func (st *Stream) Len() int64 { return st.length }

// Read implements io.Reader: it never ends.
func (st *Stream) Read(p []byte) (int, error) {
	n := len(p) / 4
	if n == 0 {
		return 0, nil
	}
	if cap(st.buf) < 2*n {
		st.buf = make([]float32, 2*n)
	}
	buf := st.buf[:2*n]
	clear(buf)
	for done := 0; done < n; {
		at := st.pos % st.length
		k := int(min(int64(n-done), st.length-at)) // up to the loop's end
		st.mix(buf[2*done:2*(done+k)], at)
		done += k
		st.pos += int64(k)
	}
	for i := 0; i < n; i++ {
		l := int16(math.Round(float64(clip(buf[2*i])) * 32767))
		r := int16(math.Round(float64(clip(buf[2*i+1])) * 32767))
		p[4*i], p[4*i+1], p[4*i+2], p[4*i+3] = byte(l), byte(l>>8), byte(r), byte(r>>8)
	}
	return n * 4, nil
}

// Seek implements io.Seeker, in bytes (four a sample), within the loop.
func (st *Stream) Seek(offset int64, whence int) (int64, error) {
	var to int64
	switch whence {
	case io.SeekStart:
		to = offset / 4
	case io.SeekCurrent:
		to = st.pos + offset/4
	default:
		return 0, errors.New("synth: can't seek from the end of an endless stream")
	}
	if to < 0 {
		return 0, errors.New("synth: negative position")
	}
	st.pos = to
	return to * 4, nil
}

// mix adds the voices into buf (interleaved stereo) from loop sample at.
func (st *Stream) mix(buf []float32, at int64) {
	n := int64(len(buf) / 2)
	for vi := range st.voices {
		sv := &st.voices[vi]
		v := sv.v
		duty := v.Duty
		if duty == 0 {
			duty = 0.5
		}
		// From the first event that may still sound at sample at (none
		// sounds longer than span).
		first := sort.Search(len(sv.events), func(i int) bool { return sv.events[i].start+sv.span > at })
		for ei := first; ei < len(sv.events); ei++ {
			e := sv.events[ei]
			if e.start >= at+n {
				break
			}
			end := e.start + e.length + sv.ring
			if end <= at {
				continue
			}
			env := v.Env
			env.Hold = max(float64(e.length)/Rate-env.Attack-env.Decay, 0)
			nz := &noise{seed: uint64(e.start) ^ 0x9e3779b97f4a7c15}
			from, to := max(e.start, at), min(end, at+n)
			full := float64(e.length+sv.ring) / Rate
			for s := from; s < to; s++ {
				t := float64(s-e.start) / Rate
				f := e.freq
				phase := f * t
				if v.Drop > 0 {
					// The pitch falls from f to f*Drop over the note: the
					// phase is the integral of the frequency.
					k := math.Log(v.Drop) / full
					phase = f * (math.Exp(k*t) - 1) / k
				}
				x := osc(v.Wave, phase, duty, nz) * env.at(t) * v.Volume * e.gain
				i := 2 * (s - at)
				buf[i] += float32(x * sv.l)
				buf[i+1] += float32(x * sv.r)
			}
		}
	}
}
