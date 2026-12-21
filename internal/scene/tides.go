package scene

import (
	"fmt"

	"github.com/noxer/worlds/internal/dialog"
	"github.com/noxer/worlds/internal/sim"
	"github.com/noxer/worlds/internal/world"
)

// Tides: the sea's basins ("tide" rectangles, see basins.go) follow the
// clock instead of a wheel. Twice a day the tide is out, from 02:00 to
// 06:00 and from 14:00 to 18:00: the tidal sand is dry and the rock pools
// stand out of the water; the rest of the time the sand is under deep
// water and the pools can be swum over. Whoever is out on the sand when
// the tide comes in is washed back to the map's "shore" spawn. A tide
// stone (an object "tide_stone") tells the tide and lets the party wait
// for it to turn; so does the dialog action "wait_tide".

const (
	tideCycle = 12 * 60 // minutes: two tides a day
	tideOut   = 2 * 60  // the tide goes out at 02:00 (and 14:00)
	tideIn    = 6 * 60  // and comes back in at 06:00 (and 18:00)
)

// lowTide reports whether the tide is out now.
func (e *Explore) lowTide() bool { return lowTideAt(e.clock.Minutes()) }

func lowTideAt(minutes int64) bool {
	m := minutes % tideCycle
	return m >= tideOut && m < tideIn
}

// tideTurns returns the minutes until the tide next turns.
func tideTurns(minutes int64) int {
	m := int(minutes % tideCycle)
	switch {
	case m < tideOut:
		return tideOut - m
	case m < tideIn:
		return tideIn - m
	}
	return tideCycle - m + tideOut
}

// clockText is a time of day, "14:00".
func clockText(minutes int64) string {
	m := minutes % sim.MinutesPerDay
	return fmt.Sprintf("%02d:%02d", m/60, m%60)
}

// tideText says how the tide stands and when it turns.
func (e *Explore) tideText() string {
	now := e.clock.Minutes()
	at := clockText(now + int64(tideTurns(now)))
	if lowTideAt(now) {
		return "The tide is out. It turns at " + at + "."
	}
	return "The tide is in. It goes out at " + at + "."
}

// tideTextAt says when the tide goes out, for a place under it.
func (e *Explore) tideTextAt(world.Pos) string {
	now := e.clock.Minutes()
	return "The tide goes out at " + clockText(now+int64(tideTurns(now))) + "."
}

// updateTides lets the sea in or out on the party's map when the tide
// turns, washing back whoever it catches out on the sand.
func (e *Explore) updateTides() {
	here := e.party.Leader().Pos.Map
	low := e.lowTide()
	for _, b := range e.basins {
		if !b.tidal || b.drained == low {
			continue
		}
		if b.walks == nil || b.walks[0].Map.Template != here.Template {
			e.setBasin(b, low) // elsewhere: nobody to catch
			continue
		}
		e.turnTide(b, low)
	}
}

// turnTide turns the tide of a basin on the party's map.
func (e *Explore) turnTide(b *basin, low bool) {
	caught := b.walks // under the sea as it comes in
	if low {
		caught = b.pits // the pools emptying under swimmers
	}
	on := func(p world.Pos) bool {
		for _, q := range caught {
			if q == p {
				return true
			}
		}
		return false
	}
	leader := e.party.Leader()
	switch {
	case on(leader.Pos):
		if sp, ok := e.w.Spawn(leader.Pos.Map.Template, "shore"); ok {
			to := sp.Pos
			to.Map = leader.Pos.Map
			e.cancelPath()
			e.party.PlaceAll(to, sp.Facing)
			e.setBasin(b, low)
			e.sfx("splash")
			e.say("The tide catches you out on the sand and washes you back to the shore, soaked.")
			return
		}
	default:
		for _, m := range e.party.Members {
			if on(m.Pos) {
				e.party.PlaceAll(leader.Pos, leader.Facing) // they catch up
				break
			}
		}
	}
	e.setBasin(b, low)
	if low {
		e.say("The tide is going out.")
	} else {
		e.say("The tide is coming in.")
	}
}

// hasTides reports whether the party's map has the sea's basins.
func (e *Explore) hasTides() bool {
	here := e.party.Leader().Pos.Map.Template
	for _, b := range e.basins {
		if b.tidal && len(b.walks)+len(b.pits) > 0 && append(b.walks, b.pits...)[0].Map.Template == here {
			return true
		}
	}
	return false
}

// waitForTide waits until the tide turns.
func (e *Explore) waitForTide() {
	e.clock.Advance(tideTurns(e.clock.Minutes()))
	e.updateTides()
	e.say("You wait for the tide to turn. " + e.tideText())
}

// tideStoneTalk: the tide stone tells the tide, and offers to wait.
func (e *Explore) tideStoneTalk(ctx *Context) {
	d := &dialog.Dialog{ID: "tide_stone", Start: "main", Nodes: map[string]*dialog.Node{
		"main": {Speaker: "The tide stone", Lines: []string{"Notches cut by generations of fishers. " + e.tideText()},
			Choices: []dialog.Choice{{Text: "Wait for the tide to turn.", Do: "wait_tide"}, {Text: "Leave it."}}},
	}}
	e.notice = nil
	e.converse(ctx, d)
}
