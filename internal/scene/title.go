package scene

import (
	"fmt"
	"image"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/noxer/worlds/internal/gfx"
	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/save"
	"github.com/noxer/worlds/internal/sim"
	"github.com/noxer/worlds/internal/world"
)

// The title screen, over the square of Brookhaven: go on with the newest
// save, load another, or start a new game. A new game begins with its first
// pages (the dialog "opening", shown like an ending's, see epilogue.go) and
// a word on how to move.

const (
	titleName     = "WORLDS"
	titleSong     = "country"
	openingDialog = "opening"
	openingFlag   = "opening" // set by a new game; the first quest starts with it
	howToPlay     = "Walk with the arrow keys and talk with Enter, or tap where you want to go."
	howToTouch    = "Tap where you want to go, or hold your finger there to keep walking. Tap people and things to use them."
	howToMenu     = "M opens the map and Tab the menu, or the buttons in the corner."
	howToButtons  = "The map and the menu are in the corner."
)

// Title is the title screen.
type Title struct {
	e       *Explore
	loading bool // the list of saves is open
	saves   []*save.State
	cursor  int
	msg     string
	w, h    int
}

// NewTitle creates the title screen over the exploration scene.
func NewTitle(e *Explore) *Title {
	t := &Title{e: e}
	e.atTitle = true
	if e.saves != nil {
		t.saves = save.List(e.saves)
	}
	return t
}

type titleItem struct {
	text string
	do   func(ctx *Context)
}

func (t *Title) items() []titleItem {
	var out []titleItem
	if t.loading {
		for k, s := range t.saves {
			if s != nil {
				out = append(out, titleItem{saveText(k, s), func(ctx *Context) { t.load(ctx, k) }})
			}
		}
		return append(out, titleItem{"Back", func(*Context) { t.loading, t.cursor, t.msg = false, 0, "" }})
	}
	if k := save.Newest(t.saves); k >= 0 {
		out = append(out, titleItem{"Continue", func(ctx *Context) { t.load(ctx, k) }})
	}
	out = append(out, titleItem{"New game", func(ctx *Context) {
		ctx.Pop()
		t.e.begin(ctx)
	}})
	if save.Newest(t.saves) >= 0 {
		out = append(out, titleItem{"Load", func(*Context) { t.loading, t.cursor = true, 0 }})
	}
	return out
}

// saveText is a save's line in a list of them.
func saveText(slot int, s *save.State) string {
	name := fmt.Sprint(slot + 1)
	if slot == save.AutoSlot {
		name = "Auto"
	}
	return fmt.Sprintf("%s  %s  %s", name, sim.ClockAt(s.Ticks), s.Place)
}

func (t *Title) load(ctx *Context, slot int) {
	if err := t.e.loadSlot(t.e.saves, slot); err != nil {
		t.msg = capitalize(err.Error()) + "."
		return
	}
	t.e.atTitle = false
	ctx.Pop()
}

// begin starts a new game: its first pages, then the world.
func (e *Explore) begin(ctx *Context) {
	e.atTitle = false
	e.story.SetFlag(openingFlag, true)
	// The four of them side by side, not on one tile as after a door.
	at := e.party.Leader().Pos
	for _, m := range e.party.Members[1:] {
		if q, ok := e.w.Neighbor(at, world.Left); ok && e.walkable(q) {
			at = q
		}
		m.Place(at, world.Down)
	}
	// A banner, not a notice: that would go with the first step.
	walk, menu := howToPlay, howToMenu
	if touchSize > 0 {
		walk, menu = howToTouch, howToButtons
	}
	e.toasts = append(e.toasts, toast{"How to play", walk}, toast{"", menu})
	e.fade = -fadeTicks // out of the black of the pages
	if d := e.dialogs[openingDialog]; d != nil {
		n := d.Nodes[d.Start]
		ctx.Push(&Epilogue{title: n.Speaker, pages: n.Lines})
	}
}

func (t *Title) rows() (box image.Rectangle, rows []image.Rectangle) {
	its := t.items()
	w := 0
	for _, it := range its {
		w = max(w, gfx.TextWidth(it.text))
	}
	w += 2*boxPad + 12
	rowH := rowHeight()
	h := len(its)*rowH + 2*boxPad
	x, y := (t.w-w)/2, t.h*5/8
	box = image.Rect(x, y, x+w, y+h)
	for i := range its {
		rows = append(rows, image.Rect(x, y+boxPad+i*rowH, x+w, y+boxPad+(i+1)*rowH))
	}
	return box, rows
}

// Update implements Scene.
func (t *Title) Update(ctx *Context) {
	t.w, t.h = ctx.W, ctx.H
	t.e.updateCamera(ctx)
	t.e.tune(titleSong)
	in, its := ctx.Input, t.items()
	pick := func(i int) {
		ctx.Play("ok")
		its[i].do(ctx)
	}
	if p, ok := in.Tap(); ok {
		_, rows := t.rows()
		for i, r := range rows {
			if p.In(r) {
				pick(i)
				return
			}
		}
	}
	switch {
	case in.Pressed(input.Cancel) && t.loading:
		ctx.Play("back")
		t.loading, t.cursor, t.msg = false, 0, ""
	case in.Pressed(input.Up):
		ctx.Play("move")
		t.cursor = (t.cursor + len(its) - 1) % len(its)
	case in.Pressed(input.Down):
		ctx.Play("move")
		t.cursor = (t.cursor + 1) % len(its)
	case in.Pressed(input.Confirm):
		pick(t.cursor)
	}
}

// Draw implements Scene.
func (t *Title) Draw(dst *ebiten.Image) {
	if t.w == 0 {
		return
	}
	// The name, large, with an outline to stand off the grass.
	const scale = 4
	w := gfx.TextWidth(titleName)
	img := ebiten.NewImage(w+2, gfx.LineHeight+2)
	for _, o := range [][2]int{{0, 1}, {2, 1}, {1, 0}, {1, 2}, {0, 0}, {2, 2}, {0, 2}, {2, 0}} {
		gfx.Text(img, titleName, o[0], o[1], gfx.ColorInk)
	}
	gfx.Text(img, titleName, 1, 1, color.NRGBA{0xff, 0xe0, 0x80, 0xff})
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(scale, scale)
	op.GeoM.Translate(float64((t.w-(w+2)*scale)/2), float64(t.h/2-4-(gfx.LineHeight+4)*scale))
	dst.DrawImage(img, op)
	img.Deallocate()

	box, rows := t.rows()
	gfx.Box(dst, box)
	for i, it := range t.items() {
		r, col := rows[i], gfx.ColorInk
		if i == t.cursor {
			col = gfx.ColorAccent
			gfx.Text(dst, ">", r.Min.X+boxPad, rowTextY(r), col)
		}
		gfx.Text(dst, it.text, r.Min.X+boxPad+8, rowTextY(r), col)
	}
	if t.msg != "" {
		gfx.Text(dst, t.msg, (t.w-gfx.TextWidth(t.msg))/2, box.Max.Y+4, gfx.ColorAccent)
	}
}
