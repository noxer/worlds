package scene

import (
	"fmt"

	"github.com/noxer/worlds/internal/sim"
	"github.com/noxer/worlds/internal/world"
)

// Night, for the story: the flag "night" is set from 20:00 to 06:00, so
// that dialogs, quests and "hide_if" can ask for it. Some people and things
// are only there by night (the miller's ghost, the Moot Stone awake). The
// dialog action "wait_night" waits until it is dark.
//
// A windmill's sails (an object "sails" on its tower's top left tile) turn
// by the story, too: by night while the old miller grinds, by day once he
// rests and the mill works again.

const (
	nightFlag = "night"
	nightFrom = 20 // o'clock
	nightTo   = 6
	darkHour  = 21 // when waiting for the night is over

	millRest  = "harrow_rest" // the old miller has stopped
	sailTicks = 10            // between two steps of the sails
	sailSteps = 4             // to a quarter turn, after which they look the same
	sailSize  = 5             // tiles each way
	sailX     = -16           // from the tower's corner to the sails', in pixels
	sailY     = -22
)

func (e *Explore) isNight() bool {
	h := e.clock.Minutes() % sim.MinutesPerDay / 60
	return h >= nightFrom || h < nightTo
}

// updateNight keeps the flag by the clock.
func (e *Explore) updateNight() {
	if n := e.isNight(); n != e.story.Flag(nightFlag) {
		e.story.SetFlag(nightFlag, n)
	}
}

func (e *Explore) waitForNight() {
	if e.isNight() {
		return
	}
	e.clock.AdvanceTicks(ticksTo(e.clock, darkHour))
	e.updateHidden()
	e.say("You wait until it is dark.")
}

// sailsTurn reports whether the mill's sails go round now.
func (e *Explore) sailsTurn() bool { return e.isNight() != e.story.Flag(millRest) }

// sailDrawables are the sails in view on map m.
func (e *Explore) sailDrawables(m world.MapRef, alpha float64) []drawable {
	cx, cy := e.cameraAt(alpha)
	var out []drawable
	for _, p := range e.sails {
		if p.Map != m {
			continue
		}
		step := int64(0)
		if e.sailsTurn() {
			step = e.clock.Ticks() / sailTicks % sailSteps
		}
		x0, y0 := e.screenAt(m, float64(p.X*tile+sailX), float64(p.Y*tile+sailY), cx, cy)
		for i := range sailSize * sailSize {
			c, r := i%sailSize, i/sailSize
			x, y := x0+float64(c*tile), y0+float64(r*tile)
			if e.offscreen(x, y) {
				continue
			}
			if t, err := e.w.Tilesets().Named("country", fmt.Sprintf("sails %d %d,%d", step, c, r)); err == nil {
				out = append(out, drawable{img: e.sheets.Tile("country", t.Index()), x: x, y: y})
			}
		}
	}
	return out
}
