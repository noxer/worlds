//go:build race

package gen_test

// raceEnabled: the race detector slows everything down, so timings mean
// nothing.
const raceEnabled = true
