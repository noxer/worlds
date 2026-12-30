package scene

import (
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/noxer/worlds/internal/geom"
	"github.com/noxer/worlds/internal/gfx"
	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/world"
)

// Played with fingers, everything to be tapped is at least a finger wide:
// rows of lists, buttons, choices. Lists that don't fit get buttons to page
// through them, and what a first tap on something to buy or wear says is
// read before a second one does it. With a mouse or keys all is as small as
// its text.

// touchSize is how many game pixels a finger needs; 0: no touch screen.
var touchSize int

// SetTouch sets how many game pixels a finger needs (0: no touch screen).
func SetTouch(px int) { touchSize = px }

// rowHeight is the height of a row that can be tapped.
func rowHeight() int { return max(gfx.LineHeight, touchSize) }

// buttonSize is the size of a button on the screen, buttonStep from one to
// the next.
func buttonSize() int { return max(buttonMin, touchSize) }
func buttonStep() int { return buttonSize() + buttonMargin }

// rowTextY is where the text of a row starts.
func rowTextY(r image.Rectangle) int { return r.Min.Y - 1 + (r.Dy()-gfx.LineHeight)/2 }

// nearest returns the tile whose middle is closest to a tap at p, among
// those a finger could have meant.
func nearest(p image.Point, tiles []world.Pos, rect func(world.Pos) image.Rectangle) (world.Pos, bool) {
	var best world.Pos
	found, bestD := false, 0
	for _, t := range tiles {
		r := rect(t)
		if grow := (touchSize - r.Dx() + 1) / 2; grow > 0 {
			r = r.Inset(-grow)
		}
		c := r.Min.Add(r.Max).Div(2).Sub(p)
		if d := c.X*c.X + c.Y*c.Y; p.In(r) && (!found || d < bestD) {
			best, bestD, found = t, d, true
		}
	}
	return best, found
}

// --- Lists -----------------------------------------------------------------

// listView lays out a panel with a heading and rows under it, of which only
// some may be on the screen.
type listView struct{ from int }

type listLayout struct {
	box      image.Rectangle
	rows     []image.Rectangle // empty for those out of sight
	from, to int
	up, down image.Rectangle // buttons to page, empty without
}

// lay lays out n rows, wide pixels wide, on a screen of w x h (h 0: not
// known yet). about is how many lines are said about a row; cols is how many
// columns there may be when one doesn't fit.
func (v *listView) lay(n, cursor, wide, about, w, h, cols int) listLayout {
	rowH := rowHeight()
	fit, perCol := n, n
	if h > 0 {
		room := h - 2*boxMargin - 2*boxPad - 4 - gfx.LineHeight
		if about > 0 && (touchSize == 0 || w < h*3/2) { // else it goes beside the list
			room -= about*gfx.LineHeight + 2*boxPad + 2
		}
		fit = max(room/rowH, 3)
	}
	var l listLayout
	if cols > 1 && fit < n && touchSize > 0 {
		perCol = (n + cols - 1) / cols
		fit = n
	} else {
		cols = 1
	}
	if fit >= n {
		v.from = 0
		l.to = n
	} else {
		v.from = min(max(v.from, cursor-fit+1, 0), cursor, n-fit)
		l.from, l.to = v.from, v.from+fit
	}
	per := min(perCol, l.to-l.from)
	l.box = image.Rect(boxMargin, boxMargin, boxMargin+cols*wide, boxMargin+gfx.LineHeight+per*rowH+2*boxPad+4)
	for i := range n {
		if i < l.from || i >= l.to {
			l.rows = append(l.rows, image.Rectangle{})
			continue
		}
		k := i - l.from
		x, y := l.box.Min.X+k/per*wide, l.box.Min.Y+boxPad+gfx.LineHeight+4+k%per*rowH
		l.rows = append(l.rows, image.Rect(x, y, x+wide, y+rowH))
	}
	if touchSize > 0 && fit < n {
		x, s := min(l.box.Max.X+2, w-buttonSize()-2), buttonSize()
		l.up = image.Rect(x, l.box.Min.Y, x+s, l.box.Min.Y+s)
		l.down = image.Rect(x, l.box.Max.Y-s, x+s, l.box.Max.Y)
	}
	return l
}

// page returns the cursor after a tap on one of the paging buttons.
func (l listLayout) page(p image.Point, cursor int) (int, bool) {
	n := l.to - l.from
	switch {
	case p.In(l.up):
		return max(l.from-n, 0), true
	case p.In(l.down):
		return min(l.to+n, len(l.rows)) - 1, true
	}
	return cursor, false
}

// drawMore draws what tells of rows out of sight.
func (l listLayout) drawMore(dst *ebiten.Image) {
	if !l.up.Empty() {
		for _, b := range []struct {
			r    image.Rectangle
			icon buttonIcon
			on   bool
		}{{l.up, iconUp, l.from > 0}, {l.down, iconDown, l.to < len(l.rows)}} {
			if b.on {
				gfx.FillRect(dst, b.r, gfx.ColorPaper)
				drawButton(dst, b.r, b.icon)
			}
		}
		return
	}
	x := l.box.Max.X - boxPad - gfx.TextWidth("^")
	if l.from > 0 {
		gfx.Text(dst, "^", x, rowTextY(l.rows[l.from]), gfx.ColorMuted)
	}
	if l.to < len(l.rows) {
		gfx.Text(dst, "v", x, rowTextY(l.rows[l.to-1]), gfx.ColorMuted)
	}
}

// drawAbout draws a text under the panel, or beside it if there is no room.
func (l listLayout) drawAbout(dst *ebiten.Image, msg string, col color.Color) {
	if msg == "" {
		return
	}
	x, y := l.box.Min.X, l.box.Max.Y+2
	lines := gfx.Wrap(msg, dst.Bounds().Dx()-2*boxMargin-2*boxPad)
	if y+len(lines)*gfx.LineHeight+2*boxPad-2 > dst.Bounds().Dy() {
		x, y = l.box.Max.X+2, l.box.Min.Y
		if !l.up.Empty() {
			x = l.up.Max.X + 2
		}
		lines = gfx.Wrap(msg, dst.Bounds().Dx()-x-boxMargin-2*boxPad)
	}
	w := 0
	for _, s := range lines {
		w = max(w, gfx.TextWidth(s))
	}
	r := image.Rect(x, y, x+w+2*boxPad, y+len(lines)*gfx.LineHeight+2*boxPad-2)
	gfx.Box(dst, r)
	for i, s := range lines {
		gfx.Text(dst, s, r.Min.X+boxPad, r.Min.Y+boxPad-2+i*gfx.LineHeight, col)
	}
}

// aboutLines is how many lines the longest of some texts takes under a list.
func aboutLines(w int, texts []string) int {
	n := 0
	for _, s := range texts {
		if s != "" {
			n = max(n, len(gfx.Wrap(s, w-2*boxMargin-2*boxPad)))
		}
	}
	return n
}

// --- Exploring ---------------------------------------------------------------

// followEvery is how often, in ticks, a party led by a finger held down
// looks where the finger is.
const followEvery = 15

// followFinger leads the party after a finger (or a mouse button) that
// stays down after a tap: to the tile under it, which moves on with the
// party. Only over open ground: people and things are tapped.
func (e *Explore) followFinger(in *input.State) {
	pts := in.Points()
	if e.holding == 0 || len(pts) != 1 {
		e.holding = 0
		return
	}
	if e.holding++; e.holding%followEvery != 0 || e.interact != nil {
		return
	}
	l := e.party.Leader()
	target, ok := e.w.Normalize(world.Pos{Map: l.Pos.Map,
		X: geom.FloorDiv(e.camX+int64(pts[0].X), tile), Y: geom.FloorDiv(e.camY+int64(pts[0].Y), tile)})
	if !ok || target == l.Pos || e.hasGoal && target == e.goal || !e.canArrive(target) || e.w.WarpAt(target) != nil {
		return
	}
	if e.tryGoTo(target) {
		e.path = nil
	}
}

// nearTap returns the person or thing a finger at p meant, if it missed its
// tile narrowly.
func (e *Explore) nearTap(p image.Point, target world.Pos) world.Pos {
	if touchSize <= tile || !e.canArrive(target) {
		return target
	}
	var near []world.Pos
	for dy := int64(-1); dy <= 1; dy++ {
		for dx := int64(-1); dx <= 1; dx++ {
			if q, ok := e.w.Offset(target, dx, dy); ok && (e.npcAt(q) != nil || e.pickupAt(q) != nil) {
				near = append(near, q)
			}
		}
	}
	if q, ok := nearest(p, near, func(q world.Pos) image.Rectangle {
		x, y := e.screen(q.Map, q.X*tile, q.Y*tile)
		return image.Rect(x, y, x+tile, y+tile)
	}); ok {
		return q
	}
	return target
}

// Leave saves the game when the player goes away (a phone may close a page
// left in the background), if it can be saved now.
func (s *Stack) Leave() {
	if e, ok := s.top().(*Explore); ok && !e.atTitle && e.ride == nil && e.fade == 0 && e.warp == nil && e.pendingBattle == nil {
		e.autosave()
	}
}
