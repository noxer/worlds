package sound

import (
	"strings"

	"github.com/noxer/worlds/internal/synth"
)

// The music: a loop for each kind of place, and for fights. Each is eight
// bars of sixteen steps; the accompaniment is built from the chords by the
// helpers below, the tunes are written out.

// chord is a bar's harmony: its bass note and the notes to arpeggiate.
type chord struct {
	bass  string   // e.g. "C2"
	notes []string // e.g. C4 E4 G4
}

func ch(bass string, notes ...string) chord { return chord{bass, notes} }

// arp plays each bar's chord as sixteenths, by a pattern of indices into
// its notes ("." in the pattern: a rest).
func arp(chords []chord, pattern ...int) string {
	var out []string
	for _, c := range chords {
		for k := 0; k < 16; k++ {
			i := pattern[k%len(pattern)]
			if i < 0 {
				out = append(out, ".")
			} else {
				out = append(out, c.notes[i%len(c.notes)])
			}
		}
	}
	return strings.Join(out, " ")
}

// bass plays each bar's bass note by a rhythm: "o" the note, "8" an
// octave up, "-" holding, "." silence; sixteen steps.
func bass(chords []chord, rhythm string) string {
	r := strings.Fields(rhythm)
	var out []string
	for _, c := range chords {
		up := c.bass[:len(c.bass)-1] + string(c.bass[len(c.bass)-1]+1)
		for k := 0; k < 16; k++ {
			switch r[k%len(r)] {
			case "o":
				out = append(out, c.bass)
			case "8":
				out = append(out, up)
			default:
				out = append(out, r[k%len(r)])
			}
		}
	}
	return strings.Join(out, " ")
}

func bars(b ...string) string { return strings.Join(b, " ") }

var (
	lead   = synth.Envelope{Attack: 0.008, Decay: 0.12, Sustain: 0.55, Release: 0.18}
	pluck  = synth.Envelope{Attack: 0.003, Decay: 0.08, Sustain: 0.25, Release: 0.06}
	round  = synth.Envelope{Attack: 0.01, Decay: 0.06, Sustain: 0.85, Release: 0.06}
	hat    = synth.Envelope{Attack: 0.001, Decay: 0.03, Release: 0.01}
	snare  = synth.Envelope{Attack: 0.001, Decay: 0.12, Release: 0.04}
	kick   = synth.Envelope{Attack: 0.001, Decay: 0.14, Release: 0.03}
	drip   = synth.Envelope{Attack: 0.002, Decay: 0.25, Release: 0.3}
	drones = synth.Envelope{Attack: 0.6, Decay: 0.2, Sustain: 0.9, Release: 1.2}
)

var villageChords = []chord{
	ch("C2", "C4", "E4", "G4"), ch("A1", "A3", "C4", "E4"), ch("F1", "A3", "C4", "F4"), ch("G1", "G3", "B3", "D4"),
	ch("C2", "C4", "E4", "G4"), ch("A1", "A3", "C4", "E4"), ch("F1", "A3", "C4", "F4"), ch("G1", "G3", "B3", "D4"),
}

var countryChords = []chord{
	ch("G1", "G3", "B3", "D4"), ch("E2", "E3", "G3", "B3"), ch("C2", "G3", "C4", "E4"), ch("D2", "F#3", "A3", "D4"),
	ch("G1", "G3", "B3", "D4"), ch("E2", "E3", "G3", "B3"), ch("C2", "G3", "C4", "E4"), ch("D2", "F#3", "A3", "D4"),
}

var mineChords = []chord{
	ch("A1", "A3", "C4", "E4"), ch("A1", "A3", "C4", "E4"), ch("F1", "F3", "A3", "C4"), ch("E1", "E3", "G#3", "B3"),
}

var archiveChords = []chord{
	ch("D2", "D4", "F4", "A4"), ch("C2", "C4", "E4", "G4"), ch("G1", "B3", "D4", "G4"), ch("A1", "C4", "E4", "A4"),
	ch("D2", "D4", "F4", "A4"), ch("A#1", "A#3", "D4", "F4"), ch("G1", "B3", "D4", "G4"), ch("A1", "C#4", "E4", "A4"),
}

var hollowChords = []chord{
	ch("C2", "C4", "D#4", "G4"), ch("G#1", "C4", "D#4", "G#4"), ch("F1", "C4", "F4", "G#4"), ch("G1", "B3", "D4", "G4"),
	ch("C2", "C4", "D#4", "G4"), ch("D#2", "A#3", "D#4", "G4"), ch("G#1", "C4", "D#4", "G#4"), ch("G1", "B3", "D4", "F4"),
}

var epilogueChords = []chord{
	ch("F1", "A3", "C4", "F4"), ch("C2", "G3", "C4", "E4"), ch("D2", "A3", "D4", "F4"), ch("A#1", "A#3", "D4", "F4"),
	ch("F1", "A3", "C4", "F4"), ch("A1", "A3", "C4", "E4"), ch("A#1", "A#3", "D4", "F4"), ch("C2", "G3", "C4", "E4"),
}

var fightChords = []chord{
	ch("D2", "D4", "F4", "A4"), ch("A#1", "D4", "F4", "A#4"), ch("C2", "E4", "G4", "C5"), ch("A1", "E4", "A4", "C#5"),
}

var bossChords = []chord{
	ch("E2", "E4", "G4", "B4"), ch("F2", "F4", "A4", "C5"), ch("E2", "E4", "G4", "B4"), ch("D2", "D4", "F#4", "A4"),
}

// songs are the loops, by name.
var songs = map[string]synth.Song{
	// Villages and the inside of houses: light, in C.
	"village": {BPM: 108, StepsPerBeat: 4, Voices: []synth.Voice{
		{Wave: synth.Square, Duty: 0.25, Volume: 0.085, Pan: -0.15, Env: lead, Notes: bars(
			"E5 - - . G5 - C6 - B5 - G5 - E5 - - -",
			"A5 - - . C6 - A5 - G5 - E5 - C5 - - -",
			"F5 - - . A5 - C6 - A5 - F5 - A5 - - -",
			"G5 - - - B5 - D6 - B5 - G5 - D5 - - -",
			"E5 - G5 - C6 - - - D6 - C6 - B5 - G5 -",
			"A5 - - - E5 - A5 - C6 - B5 - A5 - - -",
			"F5 - A5 - C6 - A5 - G5 - F5 - E5 - D5 -",
			"D5 - - - G5 - - - C5 - - - - - . .")},
		{Wave: synth.Square, Duty: 0.5, Volume: 0.035, Pan: 0.3, Env: pluck, Notes: arp(villageChords, 0, 1, 2, 1)},
		{Wave: synth.Triangle, Volume: 0.22, Env: round, Notes: bass(villageChords, "o - . . 8 . . . o - . . 8 . o .")},
		{Wave: synth.Noise, Volume: 0.035, Freq: 6000, Env: hat, Notes: "x . x . X . x . x . x . X . x ."},
	}},
	// The open country: airy, wandering, in G.
	"country": {BPM: 92, StepsPerBeat: 4, Voices: []synth.Voice{
		{Wave: synth.Triangle, Volume: 0.2, Pan: -0.1, Env: lead, Notes: bars(
			"B4 - - - D5 - - - G5 - - - F#5 - E5 -",
			"E5 - - - - - D5 - B4 - - - G4 - - -",
			"C5 - - - E5 - G5 - E5 - - - C5 - - -",
			"D5 - - - - - - - A4 - B4 - C5 - D5 -",
			"B4 - - - D5 - G5 - - - A5 - G5 - - -",
			"E5 - - - G5 - - - F#5 - E5 - D5 - - -",
			"C5 - E5 - G5 - - - E5 - D5 - C5 - - -",
			"D5 - - - A4 - - - G4 - - - - - - -")},
		{Wave: synth.Square, Duty: 0.5, Volume: 0.03, Pan: 0.35, Env: pluck, Notes: arp(countryChords, 0, -1, 1, -1, 2, -1, 1, -1)},
		{Wave: synth.Triangle, Volume: 0.2, Env: round, Notes: bass(countryChords, "o - - - . . . . 8 - - - . . . .")},
	}},
	// The mine and the cave: slow, dark, dripping, in A minor.
	"mine": {BPM: 72, StepsPerBeat: 4, Voices: []synth.Voice{
		{Wave: synth.Triangle, Volume: 0.16, Pan: -0.2, Env: lead, Notes: bars(
			"A4 - - - - - - - C5 - - - B4 - - -",
			"A4 - - - - - - - - - - - . . . .",
			"F4 - - - - - - - A4 - - - G#4 - - -",
			"E4 - - - - - - - - - - - . . . .",
			"A4 - - - C5 - E5 - - - D5 - C5 - - -",
			"B4 - - - - - - - G#4 - - - - - - -",
			"A4 - - - - - - - F4 - - - E4 - - -",
			"E4 - - - - - - - - - - - . . . .")},
		{Wave: synth.Square, Duty: 0.5, Volume: 0.03, Pan: 0.2, Env: drones, Notes: arp(mineChords, 0, -2, -2, -2, -2, -2, -2, -2, 2, -2, -2, -2, -2, -2, -2, -2)},
		{Wave: synth.Triangle, Volume: 0.22, Env: drones, Notes: bass(mineChords, "o - - - - - - - - - - - - - - -")},
		{Wave: synth.Sine, Volume: 0.06, Pan: 0.5, Env: drip, Notes: bars(
			"E6 . . . . . . . . . . . . . . .",
			". . . . . . . . A5 . . . . . . .",
			". . . . . . . . . . . . . . . .",
			". . . . C6 . . . . . . . . . . .")},
	}},
	// The drowned archive: slow and watery, in D dorian; ripples over a
	// held bass, a lonely tune.
	"archive": {BPM: 66, StepsPerBeat: 4, Voices: []synth.Voice{
		{Wave: synth.Sine, Volume: 0.15, Pan: -0.2, Env: lead, Notes: bars(
			"A4 - - - - - D5 - - - E5 - F5 - - -",
			"E5 - - - - - - - C5 - - - - - . .",
			"D5 - - - B4 - - - - - G4 - - - . .",
			"A4 - - - - - - - - - - - . . . .",
			"F5 - - - E5 - D5 - - - A4 - - - - -",
			"A#4 - - - - - D5 - F5 - - - - - . .",
			"G5 - - - F5 - E5 - D5 - - - B4 - - -",
			"C#5 - - - - - - - - - - - . . . .")},
		{Wave: synth.Triangle, Volume: 0.05, Pan: 0.35, Env: pluck, Notes: arp(archiveChords, 0, 1, 2, 1, 2, 1, -1, -1, 0, 1, 2, 3, -1, -1, -1, -1)},
		{Wave: synth.Triangle, Volume: 0.2, Env: drones, Notes: bass(archiveChords, "o - - - - - - - 8 - - - - - - -")},
		{Wave: synth.Sine, Volume: 0.05, Pan: 0.55, Env: drip, Notes: bars(
			". . . . . . . . . . . . D6 . . .",
			". . . . . . A5 . . . . . . . . .",
			". . . . . . . . . . . . . . . .",
			". . F6 . . . . . . . . . . . . .")},
	}},
	// Drowned Hallow, under the Hollow Isle: a slow procession in C minor,
	// bells far off answering a low tune.
	"hollow": {BPM: 60, StepsPerBeat: 4, Voices: []synth.Voice{
		{Wave: synth.Triangle, Volume: 0.15, Pan: -0.15, Env: lead, Notes: bars(
			"G4 - - - - - C5 - - - D5 - D#5 - - -",
			"D5 - - - C5 - - - G#4 - - - - - . .",
			"F4 - - - G#4 - C5 - - - - - A#4 - G#4 -",
			"G4 - - - - - - - B4 - - - - - . .",
			"C5 - - - D#5 - - - G5 - - - F5 - D#5 -",
			"D5 - - - A#4 - - - D#5 - - - - - . .",
			"C5 - - - G#4 - - - C5 - D5 - D#5 - D5 -",
			"B4 - - - - - - - G4 - - - . . . .")},
		{Wave: synth.Sine, Volume: 0.09, Pan: 0.45, Env: drip, Notes: bars(
			"C6 . . . . . . . G5 . . . . . . .",
			". . . . . . . . D#6 . . . . . . .",
			"C6 . . . . . . . . . . . F5 . . .",
			". . . . D6 . . . . . . . . . . .")},
		{Wave: synth.Triangle, Volume: 0.04, Pan: 0.25, Env: pluck, Notes: arp(hollowChords, 0, -1, 1, -1, 2, -1, 1, -1)},
		{Wave: synth.Triangle, Volume: 0.22, Env: drones, Notes: bass(hollowChords, "o - - - - - - - - - - - - - - -")},
	}},
	// The last pages: quiet and warm, in F.
	"epilogue": {BPM: 70, StepsPerBeat: 4, Voices: []synth.Voice{
		{Wave: synth.Triangle, Volume: 0.18, Pan: -0.1, Env: lead, Notes: bars(
			"A4 - - - C5 - - - F5 - - - E5 - D5 -",
			"C5 - - - - - - - G4 - - - - - . .",
			"A4 - - - D5 - - - F5 - - - G5 - F5 -",
			"D5 - - - - - - - F5 - - - - - . .",
			"A5 - - - G5 - F5 - C5 - - - F5 - - -",
			"E5 - - - C5 - - - A4 - - - - - . .",
			"A#4 - - - D5 - F5 - A5 - - - G5 - F5 -",
			"G5 - - - E5 - - - F5 - - - - - - -")},
		{Wave: synth.Sine, Volume: 0.07, Pan: 0.3, Env: pluck, Notes: arp(epilogueChords, 0, -1, 1, -1, 2, -1, 1, -1)},
		{Wave: synth.Triangle, Volume: 0.18, Env: round, Notes: bass(epilogueChords, "o - - - - - - - 8 - - - - - - -")},
	}},
	// Fights: driving, in D minor.
	"fight": {BPM: 148, StepsPerBeat: 4, Voices: []synth.Voice{
		{Wave: synth.Square, Duty: 0.25, Volume: 0.08, Pan: -0.15, Env: lead, Notes: bars(
			"D5 - F5 - A5 - - - G5 - F5 - E5 - D5 -",
			"D5 - - - A#4 - - - F5 - - - D5 - - -",
			"E5 - G5 - C6 - - - A#5 - A5 - G5 - E5 -",
			"C#5 - - - E5 - - - A5 - - - - - . .",
			"A5 - - - F5 - A5 - D6 - - - C6 - A5 -",
			"A#5 - - - F5 - D5 - F5 - A#5 - A5 - G5 -",
			"G5 - - - E5 - G5 - C6 - - - E5 - G5 -",
			"A5 - - - - - - - E5 - C#5 - A4 - - -")},
		{Wave: synth.Square, Duty: 0.5, Volume: 0.03, Pan: 0.3, Env: pluck, Notes: arp(fightChords, 0, 1, 2, 1)},
		{Wave: synth.Triangle, Volume: 0.24, Env: pluck, Notes: bass(fightChords, "o . 8 . o . 8 . o . 8 . o . 8 .")},
		{Wave: synth.Sine, Volume: 0.35, Freq: 150, Drop: 0.3, Env: kick, Notes: "X . . . x . . . X . . . x . . ."},
		{Wave: synth.Noise, Volume: 0.08, Freq: 3000, Env: snare, Notes: ". . . . X . . . . . . . X . . ."},
		{Wave: synth.Noise, Volume: 0.025, Freq: 7000, Env: hat, Notes: "x x x x"},
	}},
	// The boss: faster, heavier, in E minor.
	"boss": {BPM: 160, StepsPerBeat: 4, Voices: []synth.Voice{
		{Wave: synth.Saw, Volume: 0.06, Pan: -0.15, Env: lead, Notes: bars(
			"E5 - - - G5 - - - B5 - - - A5 - G5 -",
			"F5 - - - A5 - - - C6 - - - B5 - A5 -",
			"G5 - B5 - E6 - - - D6 - B5 - G5 - E5 -",
			"F#5 - - - A5 - - - D6 - - - - - . .",
			"E6 - - - B5 - - - G5 - - - E5 - - -",
			"F5 - A5 - C6 - F6 - E6 - C6 - A5 - - -",
			"G5 - - - B5 - G5 - E5 - - - D5 - E5 -",
			"F#5 - - - - - - - D5 - - - E5 - - -")},
		{Wave: synth.Square, Duty: 0.25, Volume: 0.03, Pan: 0.3, Env: pluck, Notes: arp(bossChords, 0, 1, 2, 0, 1, 2, 0, 1)},
		{Wave: synth.Triangle, Volume: 0.25, Env: pluck, Notes: bass(bossChords, "o o . o 8 . o . o o . o 8 . o .")},
		{Wave: synth.Sine, Volume: 0.38, Freq: 140, Drop: 0.3, Env: kick, Notes: "X . X . x . X . X . X . x . X ."},
		{Wave: synth.Noise, Volume: 0.09, Freq: 2800, Env: snare, Notes: ". . . . X . . . . . . . X . . X"},
	}},
}
