// Package synth makes the game's sounds and music from numbers: a few
// oscillators (square, triangle, saw, sine, noise), envelopes and pitch
// slides, sound effects described as data and songs written as patterns of
// notes. Everything is computed, deterministically, so there are no
// recorded assets, and it can be tested without an audio device.
//
// Samples are float32 in [-1, 1]; PCM for playing is 16-bit little-endian
// stereo at Rate.
package synth

import (
	"math"
)

// Rate is the sample rate, in samples per second.
const Rate = 44100

// Wave is an oscillator's shape.
type Wave uint8

const (
	Square Wave = iota
	Triangle
	Saw
	Sine
	Noise
)

// osc returns the oscillator's value at phase (in cycles; only the
// fraction counts). duty is a square wave's high part; noise uses its own
// state.
func osc(w Wave, phase, duty float64, n *noise) float64 {
	f := phase - math.Floor(phase)
	switch w {
	case Square:
		if f < duty {
			return 1
		}
		return -1
	case Triangle:
		if f < 0.5 {
			return 4*f - 1
		}
		return 3 - 4*f
	case Saw:
		return 2*f - 1
	case Sine:
		return math.Sin(2 * math.Pi * f)
	case Noise:
		return n.at(phase)
	}
	return 0
}

// noise is pitched noise: a new random level every eighth of a cycle of
// the phase (so the frequency sets how rough it sounds). The levels come
// from a hash of the step, so any point of a sound can be computed on its
// own (music is computed piece by piece as it plays).
type noise struct{ seed uint64 }

func (n *noise) at(phase float64) float64 {
	h := uint64(int64(math.Floor(phase*8))) ^ n.seed
	h ^= h >> 33
	h *= 0xff51afd7ed558ccd
	h ^= h >> 33
	h *= 0xc4ceb9fe1a85ec53
	h ^= h >> 33
	return float64(h>>11)/float64(1<<53)*2 - 1
}

func newNoise() *noise { return &noise{seed: 0x9e3779b97f4a7c15} }

// Envelope shapes a sound's loudness: up in Attack seconds, down to
// Sustain (0..1) in Decay, held for Hold, gone in Release.
type Envelope struct {
	Attack, Decay, Sustain, Hold, Release float64
}

// Length is the envelope's whole length in seconds.
func (e Envelope) Length() float64 { return e.Attack + e.Decay + e.Hold + e.Release }

// at returns the level t seconds in.
func (e Envelope) at(t float64) float64 {
	switch {
	case t < 0:
		return 0
	case t < e.Attack:
		return t / e.Attack
	case t < e.Attack+e.Decay:
		return 1 - (1-e.Sustain)*(t-e.Attack)/e.Decay
	case t < e.Attack+e.Decay+e.Hold:
		return e.Sustain
	case t < e.Length():
		return e.Sustain * (1 - (t-e.Attack-e.Decay-e.Hold)/e.Release)
	}
	return 0
}

// Effect is a sound effect: an oscillator gliding from Freq to FreqEnd
// (Hz; 0: no glide) under an envelope, perhaps repeated.
type Effect struct {
	Wave          Wave
	Freq, FreqEnd float64
	Duty          float64 // square: the high part of a cycle (0: a half)
	Env           Envelope
	Volume        float64 // 0..1
	Smooth        float64 // 0..1: a low-pass, for softer noise
	Repeat        int     // plays this many more times,
	Gap           float64 // this many seconds apart,
	Step          float64 // each time this much higher (a ratio; 0: the same)
}

// Render returns the effect's samples.
func (e Effect) Render() []float32 {
	one := e.Env.Length()
	total := one + float64(e.Repeat)*e.Gap
	out := make([]float32, int(total*Rate)+1)
	for k := 0; k <= e.Repeat; k++ {
		start := int(float64(k) * e.Gap * Rate)
		f0, f1 := e.Freq, e.FreqEnd
		if e.Step > 0 {
			r := math.Pow(e.Step, float64(k))
			f0, f1 = f0*r, f1*r
		}
		e.renderOne(out[start:], one, f0, f1)
	}
	return out
}

func (e Effect) renderOne(out []float32, length, f0, f1 float64) {
	if f1 == 0 {
		f1 = f0
	}
	duty := e.Duty
	if duty == 0 {
		duty = 0.5
	}
	n := newNoise()
	phase, lp := 0.0, 0.0
	for i := 0; i < len(out) && float64(i) < length*Rate; i++ {
		t := float64(i) / Rate
		f := f0 + (f1-f0)*t/length
		phase += f / Rate
		v := osc(e.Wave, phase, duty, n)
		if e.Smooth > 0 {
			lp += (v - lp) * (1 - e.Smooth)
			v = lp
		}
		out[i] += float32(v * e.Env.at(t) * e.Volume)
	}
}

// PCM16 turns samples into 16-bit little-endian stereo PCM (both sides
// the same), clipped to [-1, 1].
func PCM16(samples []float32) []byte {
	out := make([]byte, len(samples)*4)
	for i, s := range samples {
		v := int16(math.Round(float64(clip(s)) * 32767))
		out[4*i], out[4*i+1] = byte(v), byte(v>>8)
		out[4*i+2], out[4*i+3] = byte(v), byte(v>>8)
	}
	return out
}

func clip(s float32) float32 { return min(max(s, -1), 1) }
