package scene

import (
	"fmt"
	"image"
	"image/color"
	"math"
	"sort"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/noxer/worlds/internal/geom"
	"github.com/noxer/worlds/internal/gfx"
	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/world"
)

// WorldMap is the map of the world: land and sea, settlements with their
// names, paths, roads and railways, and where the party is. It marks no
// goals. Finding them is up to the player, with the words of the quest log:
// a line at the top says what the spot under the cross is in the same words
// ("800 m north of Marbridge"), and the quests' texts can be laid over the
// map.
//
// It moves with the arrows held or by dragging. Two fingers zoom it freely,
// what is under them staying under them; keys, buttons, the wheel and a
// double tap glide it closer or wider. A tap puts the cross on a spot. The
// terrain is drawn in squares, a few a frame, from the generator's cheap
// preview (maptiles.go); the ways come from the background (infra.Chart).
type WorldMap struct {
	e      *Explore
	mpp    float64     // the scale: tiles (metres) per pixel
	glide  float64     // the scale it is gliding to, 0 if it isn't
	about  image.Point // the pixel that stays where it is meanwhile
	cx, cy int64       // the tile at the centre of the view
	w, h   int

	tiles mapTiles
	chart *infra.Chart
	lines mapLines

	places   []mapPlace // around the view, with their labels
	placesOf mapRegion

	picked bool  // the cross is on a spot picked by a tap, not the centre
	px, py int64 // that spot

	pressing bool        // the pointer went down on the map
	moved    bool        // and has moved since: a drag, not a tap
	down     image.Point // where
	last     []image.Point
	spread   float64     // two fingers: their distance the tick before, 0 if there weren't two
	tapped   int64       // the tick of the last tap, for a second one; 0: none
	tapAt    image.Point // where it was
	ticks    int64
}

// mapZooms are the levels of detail, as tiles (metres) per pixel, widest
// first: the terrain is drawn at them and scaled to what the view needs, and
// they say which places and ways are shown. The widest shows the whole
// world, but not twice.
var mapZooms = []int64{2048, 1024, 512, 256, 128, 64, 32, 16, 8}

// mapStart is the level the map opens at the first time: the country round
// the party, some 20 km of it.
const mapStart = 5

const (
	mapPan     = 3   // pixels a tick with an arrow held
	mapSnap    = 7   // pixels: a spot this close to a place's dot is the place
	mapDragMin = 4   // pixels the pointer moves before it is a drag
	wheelZoom  = 0.5 // levels a notch of the wheel zooms
	mapGlide   = 0.3 // the share of the way a glide goes each tick
	doubleTap  = 20  // ticks between the two taps of a double tap
	mapMargin  = 96  // pixels round the view whose places are laid out too
)

// lowestTier is the smallest kind of place shown at a scale.
func lowestTier(scale int64) infra.Tier {
	switch {
	case scale <= 128:
		return infra.Village
	case scale <= 512:
		return infra.Town
	case scale <= 1024:
		return infra.City
	}
	return infra.Metropolis
}

// mapNets are the networks drawn at a scale.
func mapNets(scale int64) []infra.Network {
	switch {
	case scale <= 128:
		return []infra.Network{infra.Path, infra.Road, infra.Rail}
	case scale <= 512:
		return []infra.Network{infra.Road, infra.Rail}
	case scale <= 1024:
		return []infra.Network{infra.Rail}
	}
	return nil
}

// mapPlace is a settlement on the map.
type mapPlace struct {
	s       infra.Settlement
	name    string
	visited bool
	label   image.Rectangle // relative to its dot; empty if there is no room
}

// mapRegion is a view with some margin: what the places are laid out for.
type mapRegion struct {
	mpp    float64
	cx, cy int64
	w, h   int
	ok     bool
}

// NewWorldMap opens the map centred on the party, at the zoom it had last.
func NewWorldMap(e *Explore) *WorldMap {
	p := e.partyOnMain()
	m := &WorldMap{e: e, mpp: float64(mapZooms[mapStart]), cx: p.X, cy: p.Y}
	if e.mapZoom > 0 {
		m.mpp = e.mapZoom
	}
	if e.infra != nil {
		m.chart = e.infra.NewChart()
	}
	return m
}

// partyOnMain is where the party is on the main map (inside, the last
// place it was outside).
func (e *Explore) partyOnMain() world.Pos {
	if l := e.party.Leader(); l.Pos.Map.IsMain() {
		return l.Pos
	}
	if e.lastMain.Map.IsMain() && e.lastMain != (world.Pos{}) {
		return e.lastMain
	}
	return e.home
}

// offMap reports whether the party is somewhere the map of the world
// doesn't show: on a coast or an island that only a boat finds.
func (e *Explore) offMap() bool {
	l := e.party.Leader()
	return !l.Pos.Map.IsMain() && e.w.TemplateProps(l.Pos.Map.Template).Bool("offmap")
}

// level is the level of detail closest to the scale (an index into mapZooms).
func (m *WorldMap) level() int {
	l := math.Round(math.Log2(float64(mapZooms[0]) / m.mpp))
	return min(max(int(l), 0), len(mapZooms)-1)
}

// detail is that level's tiles per pixel.
func (m *WorldMap) detail() int64 { return mapZooms[m.level()] }

// toPx is the pixel a coordinate falls on, counted from the world's edge, so
// that all that is drawn moves together.
func (m *WorldMap) toPx(v int64) int { return int(math.Floor(float64(v) / m.mpp)) }

// span is a length in pixels as one in tiles.
func (m *WorldMap) span(px int) int64 { return int64(math.Round(float64(px) * m.mpp)) }

// worldAt returns the tile under pixel (px, py).
func (m *WorldMap) worldAt(px, py int) (int64, int64) {
	at := func(c int64, d int) int64 { return int64((float64(m.toPx(c)+d) + 0.5) * m.mpp) }
	return geom.Mod(at(m.cx, px-m.w/2), m.e.w.W), geom.Mod(at(m.cy, py-m.h/2), m.e.w.H)
}

// pixelOf returns the pixel of tile (x, y), the shortest way round.
func (m *WorldMap) pixelOf(x, y int64) (int, int) {
	dx, dy := geom.WrapDelta(m.cx, x, m.e.w.W), geom.WrapDelta(m.cy, y, m.e.w.H)
	return m.w/2 + m.toPx(m.cx+dx) - m.toPx(m.cx), m.h/2 + m.toPx(m.cy+dy) - m.toPx(m.cy)
}

// cross is the spot the line at the top speaks of: the one picked, else
// the centre.
func (m *WorldMap) cross() (int64, int64) {
	if m.picked {
		return m.px, m.py
	}
	return m.cx, m.cy
}

// pan moves the view by pixels.
func (m *WorldMap) pan(dx, dy int) {
	m.cx = geom.Mod(m.cx+m.span(dx), m.e.w.W)
	m.cy = geom.Mod(m.cy+m.span(dy), m.e.w.H)
	m.picked = false
}

// widest is the widest scale: the first of mapZooms, or on a big screen the
// closer one at which the world just isn't shown twice.
func (m *WorldMap) widest() float64 {
	z := float64(mapZooms[0])
	if m.w > 0 && m.h > 0 {
		z = min(z, float64(m.e.w.W)/float64(m.w), float64(m.e.w.H)/float64(m.h))
	}
	return z
}

func (m *WorldMap) clamp(mpp float64) float64 {
	return min(max(mpp, float64(mapZooms[len(mapZooms)-1])), m.widest())
}

// zoomTo sets the scale, keeping what is under pixel p there.
func (m *WorldMap) zoomTo(mpp float64, p image.Point) {
	was := m.mpp
	m.mpp = m.clamp(mpp)
	m.e.mapZoom = m.mpp
	shift := func(d int) int64 { return int64(math.Round(float64(d) * (was - m.mpp))) }
	m.cx = geom.Mod(m.cx+shift(p.X-m.w/2), m.e.w.W)
	m.cy = geom.Mod(m.cy+shift(p.Y-m.h/2), m.e.w.H)
}

// zoomBy starts a glide by so many levels (in: positive) about pixel p.
func (m *WorldMap) zoomBy(levels float64, p image.Point) {
	from := m.mpp
	if m.glide > 0 {
		from = m.glide
	}
	m.glide, m.about = m.clamp(from*math.Exp2(-levels)), p
}

// gliding moves a glide on.
func (m *WorldMap) gliding() {
	if m.glide == 0 {
		return
	}
	next := m.mpp * math.Pow(m.glide/m.mpp, mapGlide)
	if r := next / m.glide; r > 0.99 && r < 1.01 {
		next = m.glide
	}
	m.zoomTo(next, m.about)
	if next == m.glide {
		m.glide = 0
	}
}

// toParty goes back to where the party is.
func (m *WorldMap) toParty() {
	p := m.e.partyOnMain()
	m.cx, m.cy, m.picked = p.X, p.Y, false
}

// The buttons, from the corner down.
const (
	mapClose = iota
	mapIn
	mapOut
	mapHome
	mapNotes
	mapButtons
)

func mapButton(w, k int) image.Rectangle {
	return cornerButton(w, 0).Add(image.Pt(0, k*buttonStep()))
}

// Update implements Scene.
func (m *WorldMap) Update(ctx *Context) {
	in := ctx.Input
	m.w, m.h = ctx.W, ctx.H
	centre := image.Pt(m.w/2, m.h/2)
	if in.Pressed(input.Menu) || in.Pressed(input.Cancel) || in.Pressed(input.Map) {
		ctx.Play("back")
		m.close(ctx)
		return
	}
	switch {
	case in.Pressed(input.ZoomIn):
		m.zoomBy(1, centre)
	case in.Pressed(input.ZoomOut):
		m.zoomBy(-1, centre)
	case in.Pressed(input.Confirm):
		m.nextNote()
	case in.Pressed(input.Ride):
		m.toParty()
	}
	for _, d := range []struct {
		a      input.Action
		dx, dy int
	}{{input.Left, -mapPan, 0}, {input.Right, mapPan, 0}, {input.Up, 0, -mapPan}, {input.Down, 0, mapPan}} {
		if in.Held(d.a) {
			m.pan(d.dx, d.dy)
		}
	}
	m.ticks++
	if p, turned := in.Wheel(); turned != 0 { // browsers differ in how much a notch is
		m.zoomBy(wheelZoom*min(max(turned, -1), 1), p)
	}
	if m.pointer(ctx) {
		return
	}
	m.gliding()
	m.layout()
	m.tiles.render(m)
	if m.chart != nil {
		m.lines.update(m)
	}
}

func (m *WorldMap) close(ctx *Context) {
	if m.chart != nil {
		m.chart.Stop()
	}
	m.tiles.clear()
	ctx.Pop()
}

// pointer handles the mouse and fingers: buttons, dragging, two fingers
// and taps. It reports whether the map was closed.
func (m *WorldMap) pointer(ctx *Context) bool {
	in := ctx.Input
	if p, ok := in.Tap(); ok && !m.pressing {
		for k := range mapButtons {
			if !p.In(mapButton(m.w, k)) {
				continue
			}
			centre := image.Pt(m.w/2, m.h/2)
			switch k {
			case mapClose:
				m.close(ctx)
				return true
			case mapIn:
				m.zoomBy(1, centre)
			case mapOut:
				m.zoomBy(-1, centre)
			case mapHome:
				m.toParty()
			case mapNotes:
				m.nextNote()
			}
			return false
		}
		if r, _ := m.noteBox(); p.In(r) {
			m.nextNote()
			return false
		}
		m.pressing, m.moved, m.down, m.last, m.spread = true, false, p, []image.Point{p}, 0
		m.glide = 0 // a finger holds it
	}
	if !m.pressing {
		return false
	}
	pts := in.Points()
	if len(pts) == 0 { // let go
		m.pressing = false
		if !m.moved {
			if m.tapped > 0 && m.ticks-m.tapped < doubleTap && near(m.down, m.tapAt) {
				m.tapped = 0
				m.zoomBy(1, m.down)
				return false
			}
			m.tapped, m.tapAt = m.ticks, m.down
			m.pick(m.down)
		}
		return false
	}
	mid := pts[0]
	if len(pts) > 1 {
		m.moved = true
		mid = pts[0].Add(pts[1]).Div(2)
		dist := math.Hypot(float64(pts[0].X-pts[1].X), float64(pts[0].Y-pts[1].Y))
		dist = max(dist, 1)
		if m.spread > 0 && len(m.last) == len(pts) {
			// About where the middle was: the drag below takes it along.
			m.zoomTo(m.mpp*m.spread/dist, m.last[0].Add(m.last[1]).Div(2))
		}
		m.spread = dist
	} else {
		m.spread = 0
		if d := mid.Sub(m.down); max(d.X, -d.X, d.Y, -d.Y) >= mapDragMin {
			m.moved = true
		}
	}
	if len(pts) != len(m.last) { // a finger came or went: go on from here
		m.last = append(m.last[:0], pts...)
		return false
	}
	was := m.last[0]
	if len(m.last) > 1 {
		was = m.last[0].Add(m.last[1]).Div(2)
	}
	if m.moved && mid != was {
		m.pan(was.X-mid.X, was.Y-mid.Y)
	}
	if m.moved {
		m.last = append(m.last[:0], pts...)
	}
	return false
}

// near reports whether two taps are one finger's.
func near(a, b image.Point) bool {
	d, r := a.Sub(b), max(touchSize, 8)
	return max(d.X, -d.X, d.Y, -d.Y) <= r
}

// pick puts the cross on the spot at a pixel, on the place itself if its
// dot or name is there.
func (m *WorldMap) pick(p image.Point) {
	m.picked = true
	m.px, m.py = m.worldAt(p.X, p.Y)
	for _, pl := range m.places {
		x, y := m.pixelOf(pl.s.X, pl.s.Y)
		if p.In(pl.label.Add(image.Pt(x, y))) {
			m.px, m.py = pl.s.X, pl.s.Y
			return
		}
	}
	// A finger covers more than the point of a mouse.
	if pl := m.placeWithin(m.px, m.py, max(mapSnap, touchSize/2)); pl != nil {
		m.px, m.py = pl.s.X, pl.s.Y
	}
}

// placeNear returns the place whose dot is within mapSnap pixels.
func (m *WorldMap) placeNear(x, y int64) *mapPlace { return m.placeWithin(x, y, mapSnap) }

func (m *WorldMap) placeWithin(x, y int64, px int) *mapPlace {
	pl, d := m.nearest(x, y)
	if r := m.span(px); pl == nil || d > r*r {
		return nil
	}
	return pl
}

func (m *WorldMap) nearest(x, y int64) (best *mapPlace, d2 int64) {
	for k := range m.places {
		s := m.places[k].s
		dx, dy := geom.WrapDelta(x, s.X, m.e.w.W), geom.WrapDelta(y, s.Y, m.e.w.H)
		if d := dx*dx + dy*dy; best == nil || d < d2 {
			best, d2 = &m.places[k], d
		}
	}
	return best, d2
}

// reading says what the cross is on and where that is from the party, in
// the words of the quest log.
func (m *WorldMap) reading() []string {
	x, y := m.cross()
	p := m.e.partyOnMain()
	dx, dy := geom.WrapDelta(p.X, x, m.e.w.W), geom.WrapDelta(p.Y, y, m.e.w.H)
	if r := m.span(2); dx*dx+dy*dy <= r*r {
		return m.youAre()
	}
	away := m.e.compass(p.X, p.Y, x, y) + " of you"
	if m.e.offMap() {
		away = ""
	}
	first := ""
	if pl := m.placeNear(x, y); pl != nil {
		first = pl.name + ", a " + pl.s.ID.Tier.String()
		if pl.visited {
			first += " you know"
		}
	} else if pl, _ := m.nearest(x, y); pl != nil {
		first = m.e.compass(pl.s.X, pl.s.Y, x, y) + " of " + pl.name
	}
	var out []string
	for _, l := range []string{first, away} {
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}

// youAre says where the party is.
func (m *WorldMap) youAre() []string {
	e := m.e
	l := e.party.Leader()
	title := ""
	if !l.Pos.Map.IsMain() {
		title = e.w.TemplateProps(l.Pos.Map.Template).String("title")
	}
	if e.offMap() {
		return []string{title + " is not on this map.", "You set out from here."}
	}
	p := e.partyOnMain()
	out := []string{"You are here."}
	if e.infra == nil {
		return out
	}
	var best infra.Settlement
	d := int64(-1)
	for _, r := range []int64{4000, 20000, 60000} {
		for _, s := range e.infra.Near(p.X, p.Y, r, infra.Village) {
			if d2 := e.dist2(p, mainPos(s.X, s.Y)); d < 0 || d2 < d {
				best, d = s, d2
			}
		}
		if d >= 0 {
			break
		}
	}
	switch r := best.Radius + visitedMargin; {
	case d < 0:
	case d <= r*r:
		out[0] = "You are in " + e.infra.Name(best) + "."
	default:
		out[0] = "You are " + e.compass(best.X, best.Y, p.X, p.Y) + " of " + e.infra.Name(best) + "."
	}
	return out
}

// mapNote is a quest's (or a job's) text for reading over the map.
type mapNote struct{ title, text string }

// notes are the quests and jobs under way.
func (e *Explore) notes() []mapNote {
	var out []mapNote
	for _, q := range e.quests.Journal(e.story) {
		if !q.Done && q.Stage != nil {
			out = append(out, mapNote{q.Quest.Name, q.Stage.Text})
		}
	}
	names, texts := e.jobEntries()
	for i := range names {
		out = append(out, mapNote{names[i], texts[i]})
	}
	return out
}

// nextNote shows the next quest's text; after the last, none.
func (m *WorldMap) nextNote() {
	ns := m.e.notes()
	for k, n := range ns {
		if n.title == m.e.mapNote {
			m.e.mapNote = ""
			if k+1 < len(ns) {
				m.e.mapNote = ns[k+1].title
			}
			return
		}
	}
	m.e.mapNote = ""
	if len(ns) > 0 {
		m.e.mapNote = ns[0].title
	}
}

// noteBox is the box of the quest text on show and its lines, the first of
// them the title; empty if none is.
func (m *WorldMap) noteBox() (image.Rectangle, []string) {
	ns := m.e.notes()
	for k, n := range ns {
		if n.title != m.e.mapNote {
			continue
		}
		lines := []string{n.title}
		if len(ns) > 1 {
			lines[0] = fmt.Sprintf("%s (%d/%d)", n.title, k+1, len(ns))
		}
		w := min(mapButton(m.w, 0).Min.X-2*boxMargin, 420) // clear of the buttons
		lines = append(lines, gfx.Wrap(n.text, w-2*boxPad)...)
		h := len(lines)*gfx.LineHeight + 2*boxPad - 4
		y := m.h - gfx.LineHeight - 4
		return image.Rect(boxMargin, y-h, boxMargin+w, y), lines
	}
	return image.Rectangle{}, nil
}

// layout finds the places in and round the view and room for their names,
// once for some distance round, so that names stay where they are while the
// map moves.
func (m *WorldMap) layout() {
	z := m.detail()
	r := m.placesOf
	// Zooming, the names stay as they are for as long as it goes on.
	same := r.mpp == m.mpp || (m.spread > 0 || m.glide > 0) && r.mpp/m.mpp < 1.3 && m.mpp/r.mpp < 1.3
	if r.ok && same && r.w == m.w && r.h == m.h &&
		geom.Abs(geom.WrapDelta(r.cx, m.cx, m.e.w.W)) < m.span(mapMargin)/2 &&
		geom.Abs(geom.WrapDelta(r.cy, m.cy, m.e.w.H)) < m.span(mapMargin)/2 {
		return
	}
	m.placesOf = mapRegion{mpp: m.mpp, cx: m.cx, cy: m.cy, w: m.w, h: m.h, ok: true}
	m.places = m.places[:0]
	in := m.e.infra
	if in == nil {
		return
	}
	vw, vh := min(m.span(m.w+2*mapMargin), m.e.w.W), min(m.span(m.h+2*mapMargin), m.e.w.H)
	x0, y0 := geom.Mod(m.cx-vw/2, m.e.w.W), geom.Mod(m.cy-vh/2, m.e.w.H)
	m.chart.Ask(x0, y0, vw, vh, mapNets(z)...)
	low := lowestTier(z)
	for _, s := range in.InRect(x0, y0, vw, vh, min(low, infra.Town)) {
		_, visited := m.e.visited[s.ID]
		if s.ID.Tier >= low || visited && z <= 512 {
			m.places = append(m.places, mapPlace{s: s, name: in.Name(s), visited: visited})
		}
	}
	// The places visited have their names first, then the biggest.
	sort.SliceStable(m.places, func(i, j int) bool {
		a, b := m.places[i], m.places[j]
		if a.visited != b.visited {
			return a.visited
		}
		return a.s.ID.Tier > b.s.ID.Tier
	})
	taken := make([]image.Rectangle, 0, 2*len(m.places))
	at := make([]image.Point, len(m.places))
	for k, pl := range m.places {
		x, y := m.pixelOf(pl.s.X, pl.s.Y)
		at[k] = image.Pt(x, y)
		taken = append(taken, dotOf(pl).Add(at[k]).Inset(-1))
	}
	for k := range m.places {
		w, h := gfx.TextWidth(m.places[k].name)+3, gfx.LineHeight-1
		for _, r := range []image.Rectangle{
			image.Rect(-w/2, 5, w-w/2, 5+h),   // under the dot
			image.Rect(-w/2, -4-h, w-w/2, -4), // over it
			image.Rect(6, -h/2, 6+w, h-h/2),   // right of it
			image.Rect(-5-w, -h/2, -5, h-h/2), // left of it
		} {
			if q := r.Add(at[k]); !overlaps(taken, q) {
				m.places[k].label = r
				taken = append(taken, q)
				break
			}
		}
	}
}

// dotOf is a place's dot, bigger for bigger places, round (0, 0).
func dotOf(pl mapPlace) image.Rectangle {
	r := 1
	switch pl.s.ID.Tier {
	case infra.Town, infra.City:
		r = 2
	case infra.Metropolis:
		r = 3
	}
	return image.Rect(-r, -r, r+1, r+1)
}

var (
	mapLabel = color.RGBA{0xf4, 0xe9, 0xd2, 0xd0}
	mapBar   = color.RGBA{0x1b, 0x1b, 0x28, 0xff}
)

// Draw implements Scene.
func (m *WorldMap) Draw(dst *ebiten.Image) {
	if m.w == 0 {
		return
	}
	m.tiles.draw(m, dst)
	m.lines.draw(dst)
	view := dst.Bounds()
	for _, pl := range m.places {
		x, y := m.pixelOf(pl.s.X, pl.s.Y)
		dot := dotOf(pl).Add(image.Pt(x, y))
		if !dot.Overlaps(view) {
			continue
		}
		gfx.FillRect(dst, dot.Inset(-1), gfx.ColorInk)
		col := color.Color(gfx.ColorPaper)
		if pl.visited {
			col = gfx.ColorAccent
		}
		gfx.FillRect(dst, dot, col)
	}
	for _, pl := range m.places {
		x, y := m.pixelOf(pl.s.X, pl.s.Y)
		r := pl.label.Add(image.Pt(x, y))
		if pl.label.Empty() || !r.Overlaps(view) {
			continue
		}
		gfx.FillRect(dst, r, mapLabel)
		col := gfx.ColorInk
		if pl.visited {
			col = gfx.ColorAccent
		}
		gfx.Text(dst, pl.name, r.Min.X+2, r.Min.Y-1, col)
	}
	m.drawParty(dst)
	m.drawCross(dst)
	m.drawReading(dst)
	m.drawBar(dst)
	if r, lines := m.noteBox(); len(lines) > 0 {
		gfx.Box(dst, r)
		for i, l := range lines {
			col := gfx.ColorInk
			if i == 0 {
				col = gfx.ColorAccent
			}
			gfx.Text(dst, l, r.Min.X+boxPad, r.Min.Y+boxPad-3+i*gfx.LineHeight, col)
		}
	}
	for k, icon := range [mapButtons]buttonIcon{iconClose, iconPlus, iconMinus, iconHome, iconLog} {
		gfx.FillRect(dst, mapButton(m.w, k), gfx.ColorPaper) // solid: names run under them
		drawButton(dst, mapButton(m.w, k), icon)
	}
}

// drawParty draws the party with a blinking ring.
func (m *WorldMap) drawParty(dst *ebiten.Image) {
	p := m.e.partyOnMain()
	px, py := m.pixelOf(p.X, p.Y)
	if (ebiten.Tick()/20)%2 == 0 {
		gfx.FillRect(dst, image.Rect(px-4, py-4, px+5, py+5), gfx.ColorPaper)
	}
	gfx.FillRect(dst, image.Rect(px-3, py-3, px+4, py+4), gfx.ColorInk)
	gfx.FillRect(dst, image.Rect(px-2, py-2, px+3, py+3), gfx.ColorAccent)
	gfx.FillRect(dst, image.Rect(px, py, px+1, py+1), gfx.ColorPaper)
}

// drawCross draws the cross on the spot the reading is of, unless that is
// the party's own.
func (m *WorldMap) drawCross(dst *ebiten.Image) {
	x, y := m.cross()
	px, py := m.pixelOf(x, y)
	p := m.e.partyOnMain()
	if ax, ay := m.pixelOf(p.X, p.Y); max(px-ax, ax-px, py-ay, ay-py) <= 2 {
		return
	}
	for _, c := range []struct {
		grow int
		col  color.Color
	}{{1, gfx.ColorInk}, {0, gfx.ColorPaper}} {
		for _, r := range []image.Rectangle{
			image.Rect(px-8, py, px-3, py+1), image.Rect(px+4, py, px+9, py+1),
			image.Rect(px, py-8, px+1, py-3), image.Rect(px, py+4, px+1, py+9),
		} {
			gfx.FillRect(dst, r.Inset(-c.grow), c.col)
		}
	}
}

func (m *WorldMap) drawReading(dst *ebiten.Image) {
	var lines []string
	for _, l := range m.reading() {
		lines = append(lines, gfx.Wrap(l, mapButton(m.w, 0).Min.X-2*boxMargin-2*boxPad)...)
	}
	if len(lines) == 0 {
		return
	}
	w := 0
	for _, l := range lines {
		w = max(w, gfx.TextWidth(l))
	}
	r := image.Rect(boxMargin, boxMargin, boxMargin+w+2*boxPad, boxMargin+len(lines)*gfx.LineHeight+2*boxPad-4)
	gfx.Box(dst, r)
	for i, l := range lines {
		gfx.Text(dst, l, r.Min.X+boxPad, r.Min.Y+boxPad-3+i*gfx.LineHeight, gfx.ColorInk)
	}
}

// drawBar draws the scale and the keys along the bottom.
func (m *WorldMap) drawBar(dst *ebiten.Image) {
	bar := image.Rect(0, m.h-gfx.LineHeight-2, m.w, m.h)
	gfx.FillRect(dst, bar, mapBar)
	length, px := scaleBar(m.mpp)
	y := bar.Min.Y + 9
	gfx.FillRect(dst, image.Rect(4, y, 4+px, y+1), gfx.ColorPaper)
	for _, x := range []int{4, 4 + px - 1} {
		gfx.FillRect(dst, image.Rect(x, y-4, x+1, y+1), gfx.ColorPaper)
	}
	gfx.Text(dst, mapDistance(length), 4+px+4, bar.Min.Y, gfx.ColorPaper)
	if touchSize > 0 {
		return // the buttons say it
	}
	const keys = "+ -  Enter quests  R you"
	gfx.Text(dst, keys, m.w-gfx.TextWidth(keys)-4, bar.Min.Y, gfx.ColorPaper)
}

// scaleBar picks a round length whose bar is 25 to 65 pixels long.
func scaleBar(scale float64) (length int64, px int) {
	for unit := int64(100); ; unit *= 10 {
		for _, k := range []int64{1, 2, 5} {
			if n := float64(k*unit) / scale; n >= 25 {
				return k * unit, int(n)
			}
		}
	}
}

func overlaps(rs []image.Rectangle, r image.Rectangle) bool {
	for _, o := range rs {
		if o.Overlaps(r) {
			return true
		}
	}
	return false
}

// mapDistance writes a round length in tiles (metres).
func mapDistance(tiles int64) string {
	if tiles >= 1000 {
		return fmt.Sprintf("%d km", tiles/1000)
	}
	return fmt.Sprintf("%d m", tiles)
}

// mapBudget is the time per frame spent drawing the terrain.
const mapBudget = 6 * time.Millisecond
