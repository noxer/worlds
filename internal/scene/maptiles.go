package scene

import (
	"image"
	"image/color"
	"sort"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/noxer/worlds/internal/geom"
	"github.com/noxer/worlds/internal/gfx"
	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/world"
)

// The ground of the world map: squares of terrain, kept while the map is
// open, and the ways over them.

const (
	mapSquare  = 32   // pixels: the edge of a square
	mapSquares = 1500 // kept at most (6 MB)
)

var (
	mapDeep    = color.RGBA{46, 96, 168, 255}
	mapShallow = color.RGBA{92, 160, 214, 255}
	mapLand    = color.RGBA{118, 170, 92, 255}
	mapUnknown = color.RGBA{27, 27, 40, 255}

	mapPath = color.RGBA{190, 170, 108, 255}
	mapRoad = color.RGBA{236, 222, 184, 255}
	mapRail = color.RGBA{70, 56, 66, 255}
)

// squareKey is a square: its zoom level and place in the world, both in
// squares from the origin.
type squareKey struct {
	zoom int
	x, y int64
}

type mapTiles struct {
	m   map[squareKey]*ebiten.Image
	pix []byte
}

// norm wraps a square round the world.
func (m *WorldMap) norm(k squareKey) squareKey {
	n := mapSquare * mapZooms[k.zoom]
	k.x, k.y = geom.Mod(k.x, m.e.w.W/n), geom.Mod(k.y, m.e.w.H/n)
	return k
}

// inView calls f for every square in view with the pixel of its corner.
func (m *WorldMap) inView(f func(k squareKey, x, y int)) {
	z := m.scale()
	left, top := geom.FloorDiv(m.cx, z)-int64(m.w/2), geom.FloorDiv(m.cy, z)-int64(m.h/2)
	for ty := geom.FloorDiv(top, mapSquare); ty*mapSquare < top+int64(m.h); ty++ {
		for tx := geom.FloorDiv(left, mapSquare); tx*mapSquare < left+int64(m.w); tx++ {
			f(m.norm(squareKey{m.zoom, tx, ty}), int(tx*mapSquare-left), int(ty*mapSquare-top))
		}
	}
}

// render draws squares that are missing, from the middle out, until the
// frame's budget is spent.
func (t *mapTiles) render(m *WorldMap) {
	if t.m == nil {
		t.m = map[squareKey]*ebiten.Image{}
		t.pix = make([]byte, 4*mapSquare*mapSquare)
	}
	type want struct {
		k squareKey
		d int
	}
	var ws []want
	m.inView(func(k squareKey, x, y int) {
		if t.m[k] == nil {
			dx, dy := x+mapSquare/2-m.w/2, y+mapSquare/2-m.h/2
			ws = append(ws, want{k, dx*dx + dy*dy})
		}
	})
	if len(ws) == 0 {
		return
	}
	if len(t.m) > mapSquares {
		t.clear()
		t.m = map[squareKey]*ebiten.Image{}
	}
	sort.SliceStable(ws, func(i, j int) bool { return ws[i].d < ws[j].d })
	t0 := time.Now()
	for _, w := range ws {
		if t.m[w.k] == nil { // the same square can be in view twice
			t.m[w.k] = t.square(m, w.k)
		}
		if time.Since(t0) >= mapBudget {
			return
		}
	}
}

// square draws a square.
func (t *mapTiles) square(m *WorldMap, k squareKey) *ebiten.Image {
	z := mapZooms[k.zoom]
	for py := range int64(mapSquare) {
		for px := range int64(mapSquare) {
			c := mapUnknown
			if t, ok := m.e.w.Preview((k.x*mapSquare+px)*z+z/2, (k.y*mapSquare+py)*z+z/2); ok {
				switch t {
				case world.Deep:
					c = mapDeep
				case world.Shallow:
					c = mapShallow
				default:
					c = mapLand
				}
			}
			copy(t.pix[4*(py*mapSquare+px):], []byte{c.R, c.G, c.B, 255})
		}
	}
	img := ebiten.NewImage(mapSquare, mapSquare)
	img.WritePixels(t.pix)
	return img
}

// draw draws the squares in view; for one that isn't there yet, what there
// is of the next wider or closer zoom.
func (t *mapTiles) draw(m *WorldMap, dst *ebiten.Image) {
	gfx.FillRect(dst, dst.Bounds(), mapUnknown)
	m.inView(func(k squareKey, x, y int) {
		at := func(img *ebiten.Image, scale float64, x, y int) {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Scale(scale, scale)
			op.GeoM.Translate(float64(x), float64(y))
			dst.DrawImage(img, op)
		}
		if img := t.m[k]; img != nil {
			at(img, 1, x, y)
			return
		}
		if k.zoom > 0 {
			if img := t.m[squareKey{k.zoom - 1, k.x / 2, k.y / 2}]; img != nil {
				o := image.Pt(int(k.x%2), int(k.y%2)).Mul(mapSquare / 2)
				at(img.SubImage(image.Rectangle{o, o.Add(image.Pt(mapSquare/2, mapSquare/2))}).(*ebiten.Image), 2, x, y)
				return
			}
		}
		if k.zoom+1 < len(mapZooms) {
			for q := range int64(4) {
				if img := t.m[squareKey{k.zoom + 1, 2*k.x + q%2, 2*k.y + q/2}]; img != nil {
					at(img, 0.5, x+int(q%2)*mapSquare/2, y+int(q/2)*mapSquare/2)
				}
			}
		}
	})
}

func (t *mapTiles) clear() {
	for _, img := range t.m {
		img.Deallocate()
	}
	t.m = nil
}

// mapLines are the ways in view, drawn again whenever the view or what is
// known of them changes.
type mapLines struct {
	img   *ebiten.Image
	pix   []byte
	of    mapRegion
	ways  int
	dirty bool
}

func (l *mapLines) update(m *WorldMap) {
	ways := m.chart.Ways()
	view := mapRegion{zoom: m.zoom, cx: m.cx, cy: m.cy, w: m.w, h: m.h, ok: true}
	if view == l.of && len(ways) == l.ways {
		return
	}
	if len(l.pix) != 4*m.w*m.h {
		l.pix = make([]byte, 4*m.w*m.h)
	}
	clear(l.pix)
	l.of, l.ways, l.dirty = view, len(ways), true
	for _, n := range mapNets(m.scale()) {
		for _, w := range ways {
			if w.Net == n {
				l.way(m, w)
			}
		}
	}
}

// way draws one way as a line of pixels.
func (l *mapLines) way(m *WorldMap, w *infra.Way) {
	z := m.scale()
	left, top := geom.FloorDiv(m.cx, z)-int64(m.w/2), geom.FloorDiv(m.cy, z)-int64(m.h/2)
	ox, oy := m.cx+geom.WrapDelta(m.cx, w.OX, m.e.w.W), m.cy+geom.WrapDelta(m.cy, w.OY, m.e.w.H)
	col, wide := mapPath, false
	switch w.Net {
	case infra.Road:
		col, wide = mapRoad, z <= 64
	case infra.Rail:
		col = mapRail
	}
	set := func(x, y int) {
		if x >= 0 && y >= 0 && x < m.w && y < m.h {
			copy(l.pix[4*(y*m.w+x):], []byte{col.R, col.G, col.B, 255})
		}
	}
	step := 0
	x0, y0 := 0, 0
	for i, p := range w.Pts {
		x, y := int(geom.FloorDiv(ox*16+p[0], 16*z)-left), int(geom.FloorDiv(oy*16+p[1], 16*z)-top)
		if i > 0 && (x != x0 || y != y0) && max(x, x0) >= 0 && max(y, y0) >= 0 && min(x, x0) < m.w && min(y, y0) < m.h {
			n := max(x-x0, x0-x, y-y0, y0-y)
			for k := 1; k <= n; k++ {
				step++
				qx, qy := x0+(x-x0)*k/n, y0+(y-y0)*k/n
				set(qx, qy)
				if wide {
					set(qx+1, qy)
					set(qx, qy+1)
				}
				if w.Net == infra.Rail && step%4 == 0 { // the sleepers
					set(qx+1, qy)
					set(qx-1, qy)
					set(qx, qy+1)
					set(qx, qy-1)
				}
			}
		}
		x0, y0 = x, y
	}
}

func (l *mapLines) draw(dst *ebiten.Image) {
	if l.of.w == 0 {
		return
	}
	if l.dirty {
		l.img = ensureImage(l.img, l.of.w, l.of.h)
		l.img.WritePixels(l.pix)
		l.dirty = false
	}
	dst.DrawImage(l.img, nil)
}
