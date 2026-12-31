package sound

import "github.com/noxer/worlds/internal/synth"

// The sound effects, by name. Short, soft and chip-like, to sit with the
// pixel art; the volumes are balanced against each other and the music.
var effects = map[string]synth.Effect{
	// Walking: a soft scuff, alternating a little in pitch (see Play).
	"step": {Wave: synth.Noise, Freq: 900, FreqEnd: 500, Env: synth.Envelope{Attack: 0.003, Decay: 0.04, Release: 0.01}, Volume: 0.10, Smooth: 0.6},
	// Walking into something solid.
	"bump": {Wave: synth.Triangle, Freq: 140, FreqEnd: 90, Env: synth.Envelope{Attack: 0.002, Decay: 0.06, Release: 0.02}, Volume: 0.35},
	// A door or a warp: a creak up, then the latch.
	"door": {Wave: synth.Saw, Freq: 180, FreqEnd: 260, Env: synth.Envelope{Attack: 0.02, Decay: 0.12, Sustain: 0.3, Hold: 0.05, Release: 0.08}, Volume: 0.12, Smooth: 0.7},
	// A lever: two clunks.
	"lever": {Wave: synth.Square, Freq: 220, FreqEnd: 110, Duty: 0.3, Env: synth.Envelope{Attack: 0.002, Decay: 0.05, Release: 0.02}, Volume: 0.18, Repeat: 1, Gap: 0.09, Step: 0.75},
	// A crate scraping a tile on.
	"crate": {Wave: synth.Noise, Freq: 300, FreqEnd: 200, Env: synth.Envelope{Attack: 0.02, Decay: 0.1, Sustain: 0.5, Hold: 0.08, Release: 0.05}, Volume: 0.18, Smooth: 0.8},
	// A lock turning.
	"unlock": {Wave: synth.Square, Freq: 1200, Duty: 0.2, Env: synth.Envelope{Attack: 0.001, Decay: 0.03, Release: 0.01}, Volume: 0.12, Repeat: 2, Gap: 0.07, Step: 0.8},
	// A chest opened, an item found: a rising chime.
	"chest": {Wave: synth.Triangle, Freq: 523, Env: synth.Envelope{Attack: 0.005, Decay: 0.08, Sustain: 0.4, Hold: 0.02, Release: 0.15}, Volume: 0.3, Repeat: 2, Gap: 0.08, Step: 1.26},
	// Coins in a shop.
	"coin": {Wave: synth.Square, Freq: 1320, Duty: 0.25, Env: synth.Envelope{Attack: 0.002, Decay: 0.05, Sustain: 0.3, Hold: 0.02, Release: 0.08}, Volume: 0.12, Repeat: 1, Gap: 0.06, Step: 1.33},
	// Menus and dialogs.
	"move":   {Wave: synth.Square, Freq: 880, Duty: 0.25, Env: synth.Envelope{Attack: 0.001, Decay: 0.025, Release: 0.01}, Volume: 0.07},
	"ok":     {Wave: synth.Square, Freq: 660, FreqEnd: 990, Duty: 0.25, Env: synth.Envelope{Attack: 0.002, Decay: 0.05, Release: 0.02}, Volume: 0.09},
	"back":   {Wave: synth.Square, Freq: 660, FreqEnd: 440, Duty: 0.25, Env: synth.Envelope{Attack: 0.002, Decay: 0.05, Release: 0.02}, Volume: 0.08},
	"talk":   {Wave: synth.Square, Freq: 520, Duty: 0.5, Env: synth.Envelope{Attack: 0.001, Decay: 0.02, Release: 0.005}, Volume: 0.04},
	"refuse": {Wave: synth.Square, Freq: 150, Duty: 0.5, Env: synth.Envelope{Attack: 0.002, Decay: 0.1, Release: 0.04}, Volume: 0.1},
	// Fights.
	"hit":    {Wave: synth.Noise, Freq: 2400, FreqEnd: 600, Env: synth.Envelope{Attack: 0.001, Decay: 0.09, Release: 0.03}, Volume: 0.32},
	"hard":   {Wave: synth.Noise, Freq: 1600, FreqEnd: 200, Env: synth.Envelope{Attack: 0.001, Decay: 0.18, Release: 0.05}, Volume: 0.4},
	"shove":  {Wave: synth.Noise, Freq: 500, FreqEnd: 1500, Env: synth.Envelope{Attack: 0.03, Decay: 0.08, Release: 0.04}, Volume: 0.18, Smooth: 0.5},
	"poison": {Wave: synth.Sine, Freq: 300, FreqEnd: 180, Env: synth.Envelope{Attack: 0.01, Decay: 0.08, Release: 0.04}, Volume: 0.25, Repeat: 2, Gap: 0.07, Step: 0.9},
	"stun":   {Wave: synth.Triangle, Freq: 1400, FreqEnd: 700, Env: synth.Envelope{Attack: 0.002, Decay: 0.1, Sustain: 0.3, Hold: 0.05, Release: 0.1}, Volume: 0.18, Repeat: 2, Gap: 0.06},
	"heal":   {Wave: synth.Sine, Freq: 440, Env: synth.Envelope{Attack: 0.01, Decay: 0.1, Sustain: 0.5, Hold: 0.03, Release: 0.15}, Volume: 0.28, Repeat: 3, Gap: 0.06, Step: 1.19},
	"down":   {Wave: synth.Square, Freq: 400, FreqEnd: 80, Duty: 0.4, Env: synth.Envelope{Attack: 0.005, Decay: 0.3, Sustain: 0.4, Hold: 0.05, Release: 0.15}, Volume: 0.15},
	// Washed back by the tide: a wave breaking.
	"splash": {Wave: synth.Noise, Freq: 400, FreqEnd: 2600, Env: synth.Envelope{Attack: 0.08, Decay: 0.3, Sustain: 0.3, Hold: 0.1, Release: 0.35}, Volume: 0.22, Smooth: 0.6},
	// A flame catching in a fog lamp.
	"flame": {Wave: synth.Noise, Freq: 700, FreqEnd: 1900, Env: synth.Envelope{Attack: 0.03, Decay: 0.15, Sustain: 0.25, Hold: 0.05, Release: 0.2}, Volume: 0.2, Smooth: 0.5},
	// Bells (see scene/bells.go), low to high: a strike that rings on.
	"bell_night":  bell(220),
	"bell_salt":   bell(261.6),
	"bell_hearth": bell(293.7),
	"bell_tide":   bell(349.2),
	"bell_dawn":   bell(440),
	// A storm: the rain (started again and again, each fading into the
	// next), and thunder, some way off.
	"rain":    {Wave: synth.Noise, Freq: 2600, FreqEnd: 2500, Env: synth.Envelope{Attack: 0.5, Decay: 0.1, Sustain: 0.9, Hold: 0.4, Release: 0.6}, Volume: 0.05, Smooth: 0.45},
	"thunder": {Wave: synth.Noise, Freq: 90, FreqEnd: 24, Env: synth.Envelope{Attack: 0.06, Decay: 0.5, Sustain: 0.45, Hold: 0.5, Release: 1.2}, Volume: 0.4, Smooth: 0.8},
	// The cart's horse.
	"hoof": {Wave: synth.Noise, Freq: 700, FreqEnd: 300, Env: synth.Envelope{Attack: 0.002, Decay: 0.035, Release: 0.01}, Volume: 0.16, Smooth: 0.5, Repeat: 1, Gap: 0.12, Step: 0.85},
}

// bell is a bell's note.
func bell(freq float64) synth.Effect {
	return synth.Effect{Wave: synth.Triangle, Freq: freq, Env: synth.Envelope{Attack: 0.002, Decay: 0.5, Sustain: 0.25, Hold: 0.15, Release: 0.7}, Volume: 0.34}
}

// jingles are short tunes played once, by name (rendered from songs).
var jingles = map[string]synth.Song{
	// A fight won: a rising fanfare.
	"victory": {BPM: 150, StepsPerBeat: 4, Voices: []synth.Voice{
		{Wave: synth.Square, Duty: 0.25, Volume: 0.16, Env: synth.Envelope{Attack: 0.005, Decay: 0.08, Sustain: 0.6, Release: 0.2},
			Notes: "C5 . E5 . G5 . C6 - - - G5 . C6 - - - - - - - . . . ."},
		{Wave: synth.Triangle, Volume: 0.3, Env: synth.Envelope{Attack: 0.005, Decay: 0.05, Sustain: 0.8, Release: 0.15},
			Notes: "C3 . . . G3 . . . C4 - - - - - - - - - - - . . . ."},
	}},
	// A fight lost: falling, slow.
	"defeat": {BPM: 80, StepsPerBeat: 2, Voices: []synth.Voice{
		{Wave: synth.Triangle, Volume: 0.3, Env: synth.Envelope{Attack: 0.02, Decay: 0.2, Sustain: 0.6, Release: 0.4},
			Notes: "E4 - D4 - C4 - B3 - - - . ."},
		{Wave: synth.Square, Duty: 0.5, Volume: 0.06, Env: synth.Envelope{Attack: 0.05, Decay: 0.2, Sustain: 0.7, Release: 0.4},
			Notes: "A2 - - - F2 - - - E2 - . ."},
	}},
	// A level gained, or quest news.
	"fanfare": {BPM: 180, StepsPerBeat: 4, Voices: []synth.Voice{
		{Wave: synth.Square, Duty: 0.25, Volume: 0.13, Env: synth.Envelope{Attack: 0.003, Decay: 0.06, Sustain: 0.5, Release: 0.15},
			Notes: "G5 . A5 . B5 . D6 - - - . . . . . ."},
		{Wave: synth.Triangle, Volume: 0.25, Env: synth.Envelope{Attack: 0.003, Decay: 0.05, Sustain: 0.7, Release: 0.1},
			Notes: "G3 . . . D4 . . . G4 - - - . . . ."},
	}},
}
