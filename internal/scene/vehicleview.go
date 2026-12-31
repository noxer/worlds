package scene

import (
	"image"
	"image/color"
	"math"
	"sort"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/noxer/worlds/internal/sim"
	"github.com/noxer/worlds/internal/world"
)

// The world passing outside a vehicle: all round it and in its windows;
// through the windows only from a plane, where at cruise there is the sky
// above the clouds. The vehicle's inside never moves, and it always
// heads to the right: the world turns round it.

// How far before and after the vehicle (in tiles of track) the view evens
// out the line's bends: the vehicle takes them in an arc, and begins to turn
// a little before it.
const (
	viewArc  = 4.0
	viewTurn = 12.0
	viewFade = 40 // ticks the view takes to change to the real place
)

// viewAt is where the vehicle is at track distance s in the view, in tiles
// of the main map (its middle, not normalised), and the angle it heads in
// (0 to the right, growing clockwise). Both change smoothly with s: the
// place is the middle of the track around s, the angle that from the track
// behind to the track ahead. Beyond the ends the track goes straight on.
func (e *Explore) viewAt(s, heading float64) (x, y, angle float64) {
	line := e.ride.line
	ox, oy, d := line.Pos(s)
	at := func(s float64) (float64, float64) { // relative to (ox, oy)
		sc := min(max(s, 0), line.Length)
		x, y, d := line.Pos(sc)
		ax, ay := dirVec(d)
		return wrapDelta(x-ox, float64(e.w.W)) + ax*(s-sc), wrapDelta(y-oy, float64(e.w.H)) + ay*(s-sc)
	}
	mean := func(from, to float64) (x, y float64) {
		const n = 24
		for k := range n {
			px, py := at(from + (to-from)*(float64(k)+0.5)/n)
			x, y = x+px/n, y+py/n
		}
		return x, y
	}
	// Close to the ends less, so that it stands right at the stop.
	near := max(min(s, line.Length-s), 0)
	arc, turn := min(viewArc, near), min(viewTurn, near+1)
	x, y = mean(s-arc, s+arc)
	bx, by := mean(s-turn, s)
	fx, fy := mean(s, s+turn)
	dx, dy := (fx-bx)*heading, (fy-by)*heading
	if math.Hypot(dx, dy) < 1e-6 { // a line that turns right back
		dx, dy = dirVec(d)
		dx, dy = dx*heading, dy*heading
	}
	return ox + x, oy + y, math.Atan2(dy, dx)
}

// wrapDelta is a difference d of coordinates the short way round a map of
// size n.
func wrapDelta(d, n float64) float64 { return d - n*math.Round(d/n) }

// drawOutside draws the world outside the vehicle the party rides in onto
// the screen, for the map's tiles to be drawn over (with the camera at
// (cx, cy), scaled by scale and offset like them). The vehicle stands still
// and always heads to the right; the world turns and passes under it.
func (e *Explore) drawOutside(screen *ebiten.Image, id world.MapID, scale, offX, offY, cx, cy, alpha float64) {
	v, ok := vehicleByMap(id)
	if !ok {
		return
	}
	s, heading, ok := e.viewTrack(alpha)
	if !ok {
		return
	}
	mw, mh, _ := e.w.Size(world.Detail(id))
	mx, my := float64(mw/2)*tile+tile/2, float64(mh/2)*tile+tile/2 // the vehicle's middle
	// What shows of it, relative to that: all, or what a plane's windows can.
	r := viewRect{cx - mx, cy - my, cx - mx + float64(e.viewW), cy - my + float64(e.viewH)}
	if v.sky {
		r = viewRect{max(r.x0, -mx), max(r.y0, -my), min(r.x1, float64(mw*tile)-mx), min(r.y1, float64(mh*tile)-my)}
	}
	if r.x0 >= r.x1 || r.y0 >= r.y1 {
		return
	}
	place := ebiten.GeoM{} // from pixels relative to the vehicle's middle to the screen's
	place.Scale(scale, scale)
	place.Translate(offX+math.Round((mx-cx)*scale), offY+math.Round((my-cy)*scale))
	if e.aboveClouds(alpha) {
		return // drawn into the windows
	}
	if old, mix, ok := e.viewLeft(alpha); ok {
		e.drawTurned(screen, r, place, old, heading, 1)
		e.drawTurned(screen, r, place, s, heading, float32(mix))
		return
	}
	e.drawTurned(screen, r, place, s, heading, 1)
}

// viewRect is a part of the view, in game pixels.
type viewRect struct{ x0, y0, x1, y1 float64 }

// upright is something of the world outside that stays upright while the
// world turns: a tree, a lamp, a sign.
type upright struct {
	x, y   float64 // its foot's tile's middle, from the vehicle's
	lx, ly float64 // the same on the main map, in pixels, for its light
	pos    world.Pos
	top    bool // with a tile above
}

// drawTurned draws the world round the vehicle at track distance s, turned
// so that it heads to the right: the ground and what is built on it in one
// piece, then, upright, what stands on it.
func (e *Explore) drawTurned(screen *ebiten.Image, r viewRect, place ebiten.GeoM, s, heading float64, opacity float32) {
	wx, wy, angle := e.viewAt(s, heading)
	sin, cos := math.Sincos(-angle)
	reach := math.Hypot(max(-r.x0, r.x1), max(-r.y0, r.y1))
	n := int(math.Ceil(reach/tile)) + 1 // tiles each way
	if e.viewImg != nil {
		n = max(n, e.viewImg.Bounds().Dx()/tile/2) // it only grows
	}
	e.viewImg = ensureImage(e.viewImg, (2*n+1)*tile, (2*n+1)*tile)
	e.viewImg.Clear()
	x0, y0 := int64(math.Round(wx)), int64(math.Round(wy)) // the tile in the picture's middle
	sets, ms := e.w.Tilesets(), animationClock()
	var up []upright
	for l := range world.NumLayers {
		for ty := -n; ty <= n; ty++ {
			for tx := -n; tx <= n; tx++ {
				dx, dy := (float64(x0)+float64(tx)-wx)*tile, (float64(y0)+float64(ty)-wy)*tile
				px, py := dx*cos-dy*sin, dx*sin+dy*cos
				if px < r.x0-2*tile || px > r.x1+2*tile || py < r.y0-2*tile || py > r.y1+2*tile {
					continue
				}
				p, ok := e.w.Normalize(world.Pos{Map: world.Main, X: x0 + int64(tx), Y: y0 + int64(ty)})
				if !ok {
					continue
				}
				t := e.w.Tile(p, l)
				if t.Empty() {
					continue
				}
				if l == world.LayerDeco {
					if stands, top := e.standsUp(p); stands {
						up = append(up, upright{px, py, float64((x0+int64(tx))*tile + tile/2), float64((y0+int64(ty))*tile + tile/2), p, top})
						continue
					}
				}
				if l == world.LayerOverhead {
					below, _ := e.w.Offset(p, 0, 1)
					if stands, top := e.standsUp(below); stands && top {
						continue // drawn with its foot
					}
				}
				t, over := e.looks.At(e.w, p, l)
				for _, t := range [2]world.Tile{t, over} {
					if t = sets.Frame(t, ms, p.X, p.Y); !t.Empty() {
						e.drawTile(e.viewImg, e.sheets.Tile(sets.Get(t.Set()).Name, t.Index()),
							(tx+n)*tile, (ty+n)*tile, t.FlipH(), t.FlipV())
					}
				}
			}
		}
	}
	// The vehicle is lit; outside it is as dark as the hour.
	amb := e.outdoorLight()
	var spots []lightSpot
	camX, camY := (x0-int64(n))*tile, (y0-int64(n))*tile
	if amb != sim.Daylight {
		side := int64(2*n+1) * tile
		spots = e.lightsInView(world.Main, camX, camY, side, side)
		e.viewLight = ensureImage(e.viewLight, int(side), int(side))
		e.fillLight(e.viewLight, amb, spots)
		e.viewImg.DrawImage(e.viewLight, &ebiten.DrawImageOptions{Blend: multiply})
	}
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterPixelated}
	mid := float64(n)*tile + tile/2
	op.GeoM.Translate(-mid+(float64(x0)-wx)*tile, -mid+(float64(y0)-wy)*tile)
	op.GeoM.Rotate(-angle)
	op.GeoM.Concat(place)
	op.ColorScale.ScaleAlpha(opacity)
	screen.DrawImage(e.viewImg, op)

	sort.SliceStable(up, func(i, j int) bool { return up[i].y < up[j].y })
	for _, u := range up {
		lr, lg, lb := lightAt(amb, spots, u.lx-float64(camX), u.ly-float64(camY))
		draw := func(t world.Tile, y float64) {
			if t = sets.Frame(t, ms, u.pos.X, u.pos.Y); t.Empty() {
				return
			}
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(u.x-tile/2, y-tile/2)
			op.GeoM.Concat(place)
			op.ColorScale.Scale(lr, lg, lb, 1)
			op.ColorScale.ScaleAlpha(opacity)
			screen.DrawImage(e.sheets.Tile(sets.Get(t.Set()).Name, t.Index()), op)
		}
		foot := e.w.Tile(u.pos, world.LayerDeco)
		if u.top {
			above, _ := sets.Above(foot)
			draw(above, u.y-tile)
		}
		draw(foot, u.y)
	}
}

// standsUp reports whether what is on the ground at main-map tile p stands
// by itself (a tree, a lamp, a sign), so that it can be drawn upright on
// turned ground, and whether it has a top on the tile above. What has
// something other than such trees and lamps beside it (a house's wall, a
// fence, a row of crops) doesn't.
func (e *Explore) standsUp(p world.Pos) (stands, top bool) {
	sets := e.w.Tilesets()
	tall := func(p world.Pos) bool {
		above, ok := sets.Above(e.w.Tile(p, world.LayerDeco))
		if !ok {
			return false
		}
		q, ok := e.w.Offset(p, 0, -1)
		return ok && e.w.Tile(q, world.LayerOverhead) == above
	}
	t := e.w.Tile(p, world.LayerDeco)
	switch {
	case t.Empty():
		return false, false
	case tall(p):
		return true, true
	case e.isBush(t):
		return true, false
	case !e.w.Tile(p, world.LayerOverhead).Empty():
		return false, false
	}
	for _, d := range world.Dirs {
		q, ok := e.w.Neighbor(p, d)
		if !ok {
			continue
		}
		if t := e.w.Tile(q, world.LayerDeco); !t.Empty() && !e.isBush(t) && !tall(q) {
			return false, false
		}
	}
	return true, false
}

// isBush reports whether a tile is one of Tiny Town's bushes and small
// trees, which stand anywhere, side by side too.
func (e *Explore) isBush(t world.Tile) bool {
	if e.w.Tilesets().Get(t.Set()).Name != "tinytown" {
		return false
	}
	i := t.Index()
	return i == 5 || i == 27 || i == 28
}

// aboveClouds reports whether the party flies above the clouds: in a plane
// at cruise (the view no longer at its real place).
func (e *Explore) aboveClouds(alpha float64) bool {
	s, _, ok := e.viewTrack(alpha)
	if !ok || !vehicles[e.ride.line.Kind].sky {
		return false
	}
	st := e.ride.line.At(e.vehicleTick(alpha))
	return st.Moving && math.Abs(st.Front-s) > 2
}

// viewTrack is where along the track the window looks out (track distance
// from A's buffer stop) and which way the train heads (+1 for B, -1 for A):
// the train's real place near stations; at speed, the real place would be
// a blur, so the track passes at a calm pace instead, cutting back to the
// real place as the train slows into the station.
func (e *Explore) viewTrack(alpha float64) (s, heading float64, ok bool) {
	if e.ride == nil {
		return 0, 0, false
	}
	s, heading, _ = e.viewTrackAt(e.vehicleTick(alpha), false)
	return s, heading, true
}

// viewLeft is, for a moment after the view has cut back to the train's real
// place, where it would have gone on to, and how far it has changed over
// (from 0 to 1).
func (e *Explore) viewLeft(alpha float64) (s, mix float64, ok bool) {
	t := e.vehicleTick(alpha)
	_, _, calm := e.viewTrackAt(t, false)
	_, _, before := e.viewTrackAt(t-viewFade, false)
	if e.ride == nil || calm || !before {
		return 0, 0, false
	}
	lo, hi := t-viewFade, t // calm at lo, no more at hi
	for range 12 {
		if _, _, c := e.viewTrackAt((lo+hi)/2, false); c {
			lo = (lo + hi) / 2
		} else {
			hi = (lo + hi) / 2
		}
	}
	s, _, _ = e.viewTrackAt(t, true)
	return s, (t - hi) / viewFade, true
}

// viewTrackAt is viewTrack at a tick of the clock, and whether that is at
// the calm pace (on: go on with it when slowing down, too).
func (e *Explore) viewTrackAt(t float64, on bool) (s, heading float64, calm bool) {
	r := e.ride
	if r == nil {
		return 0, 0, false
	}
	st := r.line.At(t)
	s, heading = st.Front, 1 // the ride's direction, not the timetable's next one
	if !r.toB {
		heading = -1
	}
	if !st.Moving && st.AtA != r.toB {
		// Standing at the destination: where it stopped, not where the
		// locomotive will be for the way back.
		s = r.line.Length
		if !r.toB {
			s = 0
		}
	}
	if st.Moving && st.ToB == r.toB {
		start := float64(r.line.Cars - 1) // where the locomotive leaves from
		if !st.ToB {
			start = r.line.Length - float64(r.line.Cars-1)
		}
		run := math.Abs(s - start)
		left := r.line.Length - float64(r.line.Cars-1) - run
		if run > viewSlowTiles && (on || left > viewSlowTiles) {
			since := t - float64(st.Since) - r.line.TimeTo(viewSlowTiles)
			s = start + heading*(viewSlowTiles+viewSpeed*max(since, 0))
			s, calm = min(max(s, 0), r.line.Length), true
		}
	}
	return s, heading, calm
}

// viewPos is the world position the window looks out at, and which way it
// goes (for streaming).
func (e *Explore) viewPos(alpha float64) (x, y float64, d world.Dir, ok bool) {
	s, heading, ok := e.viewTrack(alpha)
	if !ok {
		return 0, 0, 0, false
	}
	x, y, d = e.ride.line.Pos(s)
	if heading < 0 {
		d = d.Opposite()
	}
	return x, y, d, true
}

// clearWindows makes room in dst (a vehicle's map's ground, before its
// tiles) for the world outside to show through: everywhere round it and
// in its windows, whose glass is transparent; for a plane, only in those,
// which above the clouds show the sky.
func (e *Explore) clearWindows(dst *ebiten.Image, id world.MapID, alpha float64) {
	v, ok := vehicleByMap(id)
	if !ok || e.ride == nil {
		return
	}
	if !v.sky {
		dst.Clear()
		return
	}
	win, err := e.w.Tilesets().Named("worlds", "train window")
	if err != nil {
		return
	}
	s, heading, _ := e.viewTrack(alpha)
	sky, amb := e.aboveClouds(alpha), sim.LightAt(e.clock.Minutes())
	if !sky {
		amb = e.outdoorLight()
	}
	mw, mh, _ := e.w.Size(world.Detail(id))
	for cy := range mh {
		for cx := range mw {
			if e.w.Tile(world.Pos{Map: world.Detail(id), X: cx, Y: cy}, world.LayerGround) != win {
				continue
			}
			x, y := int(cx*tile-e.camX), int(cy*tile-e.camY)
			pane, _ := dst.SubImage(image.Rect(x, y, x+tile, y+tile)).(*ebiten.Image)
			pane.Clear()
			if sky {
				v := heading*s + float64(cx-mw/2)
				t0 := math.Floor(v)
				e.skyImg = ensureImage(e.skyImg, tile, tile)
				drawSky(e.skyImg, t0, int((v-t0)*tile), cy)
				op := &ebiten.DrawImageOptions{}
				op.GeoM.Translate(float64(x), float64(y))
				op.ColorScale.Scale(amb.R, amb.G, amb.B, 1)
				dst.DrawImage(e.skyImg, op)
			}
		}
	}
}

// dirVec returns the unit step of a direction.
func dirVec(d world.Dir) (dx, dy float64) {
	switch d {
	case world.Right:
		return 1, 0
	case world.Left:
		return -1, 0
	case world.Down:
		return 0, 1
	}
	return 0, -1
}

// drawSky draws the sky over the clouds into a window tile: blue, with
// white clouds drifting by (by view distance t0, shifted by shift pixels).
func drawSky(dst *ebiten.Image, t0 float64, shift int, row int64) {
	dst.Fill(color.RGBA{136, 190, 236, 255})
	for k := 0; k < 2; k++ {
		h := uint64(int64(t0)+int64(k))*0x9e3779b97f4a7c15 ^ uint64(row)*0xbf58476d1ce4e5b9
		h ^= h >> 29
		if h%3 != 0 {
			continue
		}
		x := k*tile - shift + int(h>>8)%6
		y := 3 + int(h>>16)%6
		w := 7 + int(h>>24)%6
		vector.FillRect(dst, float32(x), float32(y), float32(w), 4, color.RGBA{250, 250, 252, 255}, false)
		vector.FillRect(dst, float32(x+2), float32(y-2), float32(w-4), 2, color.RGBA{250, 250, 252, 255}, false)
	}
}
