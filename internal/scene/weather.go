package scene

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/noxer/worlds/internal/geom"
	"github.com/noxer/worlds/internal/gfx"
	"github.com/noxer/worlds/internal/sim"
)

// Storms: now and then one breaks over the main map, lasts a few minutes
// and is gone. It gets dark, it rains, and there is a flash and thunder.
// It changes nothing else, except what people by the road say (the story
// flag "storm"). When there is one follows from the world's seed and the
// clock, so there is nothing to save: time is divided into spans, and in
// about every second span there is a storm somewhere.

const (
	stormSpan   = 180 // game minutes: at most one storm in each
	stormLeast  = 22  // game minutes a storm lasts, at least
	stormMore   = 16  // and up to this many more
	stormRamp   = 2.0 // game minutes until it is at full strength, and to clear up
	stormFirst  = 12  // o'clock on the first day: none before
	stormFlag   = "storm"
	rainEvery   = 55       // ticks between the starts of the rain's sound
	boltSpan    = 60 * 14  // ticks: one bolt in each, somewhere
	boltTicks   = 14       // a flash
	thunderWait = 60       // ticks from the flash to the thunder
	rainSize    = 6 * tile // of the pattern the rain is made of, in pixels
)

// stormAt is how strong the storm is at a time in ticks: 0 (none) to 1.
func (e *Explore) stormAt(ticks int64) float64 {
	const minute = sim.TicksPerMinute
	if ticks < (sim.MinutesPerDay+stormFirst*60)*minute { // (the game begins on day 1)
		return 0
	}
	span := geom.FloorDiv(ticks, stormSpan*minute)
	h := seedHash(e.w.Seed, 0x73746f, span) // "sto"
	if h%2 != 0 {
		return 0
	}
	last := stormLeast + float64((h>>8)%stormMore)
	from := float64((h>>16)%uint64(stormSpan-stormLeast-stormMore)) + float64(span*stormSpan)
	t := float64(ticks)/minute - from
	return max(0, min(1, t/stormRamp, (last-t)/stormRamp))
}

// storm is the storm where the party is: on the main map, also when it
// looks at it out of a vehicle.
func (e *Explore) storm() float64 {
	if e.stormOff || !e.party.Leader().Pos.Map.IsMain() && e.ride == nil {
		return 0
	}
	return e.stormAt(e.clock.Ticks())
}

// updateWeather keeps the flag and makes the storm heard. Every tick.
func (e *Explore) updateWeather() {
	s := e.storm()
	if on := s > 0; on != e.story.Flag(stormFlag) {
		e.story.SetFlag(stormFlag, on)
		if on && e.story.Flag(openingFlag) && !e.story.Flag("hint.storm") {
			e.story.SetFlag("hint.storm", true)
			e.toasts = append(e.toasts, toast{"A storm", "Out of nowhere, and it will be gone as quickly. It's only water."})
		}
	}
	if s == 0 {
		return
	}
	now := e.clock.Ticks()
	if now%rainEvery == 0 && s > 0.3 {
		e.sfx("rain")
	}
	if e.boltAge(now-thunderWait) == 0 {
		e.sfx("thunder")
	}
}

// boltAge is how long ago, in ticks, the last bolt was; -1 if there was
// none in this span or the storm isn't at its height.
func (e *Explore) boltAge(ticks int64) int64 {
	span := geom.FloorDiv(ticks, boltSpan)
	at := span*boltSpan + int64(seedHash(e.w.Seed, 0x626f6c, span)%(boltSpan-boltTicks)) // "bol"
	if ticks < at || e.stormAt(at) < 1 {
		return -1
	}
	return ticks - at
}

// stormLight is the light under a storm: darker, and bluer.
func stormLight(a sim.Ambient, s float64) sim.Ambient {
	f := float32(s)
	return sim.Ambient{R: a.R * (1 - 0.42*f), G: a.G * (1 - 0.34*f), B: a.B * (1 - 0.2*f)}
}

// drawRain draws the rain, and the flash of a bolt, over the screen. It
// falls slantwise and stays with the world as the camera moves.
func (e *Explore) drawRain(screen *ebiten.Image, scale, offX, offY, cx, cy, alpha float64) {
	s := e.storm()
	if s == 0 {
		return
	}
	now := e.clock.Ticks()
	area := screen.Bounds()
	if e.rainImg == nil {
		e.rainImg = rainPattern()
	}
	t := float64(now) + alpha
	for k, speed := range []float64{5.2, 4.1} { // near and far
		x := geom.Mod(int64(-cx-t*speed*0.32)+int64(k*37), rainSize)
		y := geom.Mod(int64(-cy+t*speed)+int64(k*53), rainSize)
		for ty := float64(y - rainSize); ty < float64(e.viewH); ty += rainSize {
			for tx := float64(x - rainSize); tx < float64(e.viewW); tx += rainSize {
				op := &ebiten.DrawImageOptions{}
				op.GeoM.Scale(scale, scale)
				op.GeoM.Translate(offX+tx*scale, offY+ty*scale)
				op.ColorScale.ScaleAlpha(float32(s) * (0.55 - 0.2*float32(k)))
				screen.DrawImage(e.rainImg, op)
			}
		}
	}
	if a := e.boltAge(now); a >= 0 && a < boltTicks {
		// One soft flash that fades: never a flicker.
		gfx.FillRect(screen, area, color.NRGBA{0xe4, 0xec, 0xff, uint8(70 * (1 - float64(a)/boltTicks))})
	}
}

// rainPattern is a square of slanting drops that repeats without a seam.
func rainPattern() *ebiten.Image {
	pix := make([]byte, rainSize*rainSize*4)
	for k := range int64(34) {
		h := geom.Hash(0x7261696e, k) // "rain"
		x, y, long := int64(h%rainSize), int64((h>>16)%rainSize), 4+int64((h>>32)%4)
		for j := range long {
			px, py := geom.Mod(x-int64(math.Round(float64(j)*0.32)), rainSize), geom.Mod(y+j, rainSize)
			i := (py*rainSize + px) * 4
			pix[i], pix[i+1], pix[i+2], pix[i+3] = 0xb4, 0xcc, 0xe8, 0xe8
		}
	}
	img := ebiten.NewImage(rainSize, rainSize)
	img.WritePixels(pix)
	return img
}

// outdoorLight is the ambient light on the main map now.
func (e *Explore) outdoorLight() sim.Ambient {
	return stormLight(sim.LightAt(e.clock.Minutes()), e.storm())
}
