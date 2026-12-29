package scene

import (
	"fmt"
	"slices"
	"strings"

	"github.com/noxer/worlds/internal/world"
)

// Bells and echoes (the Hollow Isle's chapter). Doors that open to a tune:
//
//   - "bell": confirm rings it. Its "tone" is one of bellTones, which has a
//     sound, a colour and a name, so that a tune can be heard, seen and read.
//   - "peal": a stone with small bells carved on it (a puzzle piece, see
//     puzzle.go). It wakes for good once the bells of its map have been rung
//     in the order of its "tune" (tones, comma-separated), and opens the
//     doors in its "target". One without a target needs a "flag", a story
//     flag it sets.
//   - "echo": a shell in the wall that still holds a tune: confirm plays
//     that of the peal "of" (on the same map), "how" it is told: "straight",
//     "back" (last note first), or only its "first" or "second" half.
//
// A peal listens to the last bells rung, however many came before, so a
// wrong bell costs nothing and nothing can get stuck. What was rung is
// forgotten on leaving the map; a peal awake is the flag "peal.<key>".

// bellTones are the tones, from the lowest to the highest.
var bellTones = []string{"night", "salt", "hearth", "tide", "dawn"}

const (
	bellSwing = 48 // ticks a bell swings
	echoStep  = 40 // ticks from note to note of an echo
)

type bell struct {
	pos  world.Pos
	tone string
	rung int64 // the tick it was last rung (0: not yet)
}

type echo struct {
	pos  world.Pos
	of   string // the peal's key
	how  string
	peal *piece
}

// bellState is the bells, the echoes, and what sounds.
type bellState struct {
	bells  []*bell
	echoes []*echo
	rung   []string // the tones rung on this map lately, oldest first

	playing *echo // the echo that sounds now
	since   int64 // from which tick
	from    world.Pos
	note    int // how many of its notes have sounded
}

// readTune splits a tune into its tones.
func readTune(s string) ([]string, error) {
	var out []string
	for _, t := range strings.Split(s, ",") {
		if t = strings.TrimSpace(t); !slices.Contains(bellTones, t) {
			return nil, fmt.Errorf("unknown tone %q", t)
		}
		out = append(out, t)
	}
	return out, nil
}

// tuneText names a tune's bells: "Night, Tide, Dawn".
func tuneText(tones []string) string {
	names := make([]string, len(tones))
	for i, t := range tones {
		names[i] = strings.ToUpper(t[:1]) + t[1:]
	}
	return strings.Join(names, ", ")
}

// addBell reads a bell or an echo; false if o is neither.
func (e *Explore) addBell(o world.Object) (bool, error) {
	switch o.Type {
	case "bell":
		b := &bell{pos: o.Pos, tone: o.Props.String("tone")}
		if !slices.Contains(bellTones, b.tone) {
			return true, fmt.Errorf("%v: bell %q: unknown tone %q", o.Pos, o.Name, b.tone)
		}
		e.bells = append(e.bells, b)
	case "echo":
		k := &echo{pos: o.Pos, of: string(o.Pos.Map.Template) + "/" + o.Props.String("of"), how: o.Props.String("how")}
		if !slices.Contains([]string{"straight", "back", "first", "second"}, k.how) {
			return true, fmt.Errorf("%v: echo %q: unknown how %q", o.Pos, o.Name, k.how)
		}
		e.echoes = append(e.echoes, k)
	default:
		return false, nil
	}
	e.w.SetBlocked(o.Pos, true)
	return true, nil
}

// wireBells finds the echoes' peals, once every object has been read.
func (e *Explore) wireBells() error {
	for _, k := range e.echoes {
		p, ok := e.puzzle.byKey[k.of]
		if !ok || p.kind != pzPeal {
			return fmt.Errorf("%v: an echo of %q, which is no peal", k.pos, k.of)
		}
		k.peal = p
	}
	return nil
}

// tones are the notes an echo plays.
func (k *echo) tones() []string {
	t := slices.Clone(k.peal.tune)
	half := (len(t) + 1) / 2
	switch k.how {
	case "back":
		slices.Reverse(t)
	case "first":
		t = t[:half]
	case "second":
		t = t[half:]
	}
	return t
}

func (e *Explore) bellAt(p world.Pos) *bell {
	for _, b := range e.bells {
		if b.pos == p {
			return b
		}
	}
	return nil
}

func (e *Explore) echoAt(p world.Pos) *echo {
	for _, k := range e.echoes {
		if k.pos == p {
			return k
		}
	}
	return nil
}

// useBell rings the bell or wakes the echo at p; it reports whether there
// was one.
func (e *Explore) useBell(p world.Pos) bool {
	if b := e.bellAt(p); b != nil {
		e.ringBell(b)
		return true
	}
	if k := e.echoAt(p); k != nil {
		e.playing, e.since, e.note, e.from = k, e.clock.Ticks(), 0, e.party.Leader().Pos
		e.updateBells()
		return true
	}
	return false
}

func (e *Explore) ringBell(b *bell) {
	e.playing = nil
	b.rung = max(1, e.clock.Ticks())
	e.sfx("bell_" + b.tone)
	e.rung = append(e.rung, b.tone)
	longest := 1
	var woken *piece
	for _, p := range e.puzzle.all {
		if p.kind != pzPeal || p.pos.Map != b.pos.Map {
			continue
		}
		longest = max(longest, len(p.tune))
		n := len(e.rung) - len(p.tune)
		if !p.on && n >= 0 && slices.Equal(e.rung[n:], p.tune) {
			woken = p
		}
	}
	e.rung = e.rung[max(0, len(e.rung)-longest):]
	e.say(tuneText(e.rung) + ".")
	if woken == nil {
		return
	}
	woken.on = true
	e.story.SetFlag(pealFlag(woken), true)
	if woken.flag != "" {
		e.story.SetFlag(woken.flag, true)
	}
	e.updatePuzzles()
	if woken.flag != "" { // water and fog may have waited for it
		e.restoreWater()
		e.settleFog()
	}
	e.updateQuests()
	e.sfx("unlock")
	text := tuneText(woken.tune) + ". The carved bells answer, and stone grinds aside."
	if woken.text != "" {
		text = woken.text
	}
	e.rung = nil
	e.say(text)
}

// updateBells sounds the next note of an echo when its time has come. It
// falls silent when the party walks off.
func (e *Explore) updateBells() {
	if e.playing == nil {
		return
	}
	if e.party.Leader().Pos != e.from {
		e.playing = nil
		return
	}
	tones := e.playing.tones()
	if e.clock.Ticks()-e.since < int64(e.note*echoStep) {
		return
	}
	if e.note == len(tones) {
		e.playing = nil
		return
	}
	e.sfx("bell_" + tones[e.note])
	e.note++
	lead, tail := "", "..."
	switch e.playing.how {
	case "second":
		lead = "..."
	}
	if e.note == len(tones) && e.playing.how != "first" {
		tail = "."
	}
	e.say("The shell hums: " + lead + tuneText(tones[:e.note]) + tail)
}

func pealFlag(p *piece) string { return "peal." + p.key }

// bellBump says what a bell or an echo is when the party walks into it.
func (e *Explore) bellBump(p world.Pos) bool {
	if b := e.bellAt(p); b != nil {
		e.say("The " + tuneText([]string{b.tone}) + " bell. Press to ring it.")
		return true
	}
	if e.echoAt(p) != nil {
		e.say("A great shell set in the stone. Something hums in it. Press to listen.")
		return true
	}
	return false
}

// bellDrawables are the bells and echoes on map m, a bell swinging when it
// was just rung, and the note an echo sounds floating up from it.
func (e *Explore) bellDrawables(m world.MapRef, alpha float64) []drawable {
	cx, cy := e.cameraAt(alpha)
	now := e.clock.Ticks()
	var out []drawable
	add := func(p world.Pos, name string, dx, dy float64, priority int) {
		x, y := e.screenAt(m, float64(p.X*tile), float64(p.Y*tile), cx, cy)
		if img, ok := e.vehicleTile(name); ok && !e.offscreen(x, y) {
			out = append(out, drawable{img: img, x: x + dx, y: y + dy, priority: priority})
		}
	}
	for _, b := range e.bells {
		if b.pos.Map != m {
			continue
		}
		dx := 0.0
		if t := now - b.rung; b.rung > 0 && t >= 0 && t < bellSwing {
			dx = []float64{1, 0, -1, 0}[t/4%4]
		}
		add(b.pos, "bell "+b.tone, dx, 0, 0)
	}
	for _, k := range e.echoes {
		if k.pos.Map != m {
			continue
		}
		add(k.pos, "echo", 0, 0, 0)
		if k == e.playing && e.note > 0 {
			up := float64(now-e.since-int64((e.note-1)*echoStep)) / echoStep
			add(k.pos, "bell "+k.tones()[e.note-1], 0, -10-6*up, 1000)
		}
	}
	return out
}
