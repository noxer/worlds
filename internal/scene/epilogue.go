package scene

import (
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/noxer/worlds/internal/gfx"
	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/world"
)

// The pages of a story, its first and its last: text on black, a page at a time, then the
// party wakes where its last scene is played. A dialog's action "epilogue
// <ending>" opens it; the pages are the lines of the dialog "<ending>"'s
// first node, under its speaker as the title.

const (
	epilogueSong = "epilogue"
	pageFade     = 45 // ticks a page takes to come up
)

// epilogueSpawn is where the party stands afterwards.
var epilogueSpawn = struct {
	m    world.MapID
	name string
}{"hollow_isle", "dawn"}

// Epilogue shows an ending's pages.
type Epilogue struct {
	title string
	pages []string
	page  int
	age   int // ticks the page has been up
	w, h  int
}

// epilogue opens an ending's pages; the party is moved behind them.
func (e *Explore) epilogue(ctx *Context, ending string) {
	d := e.dialogs[ending]
	if d == nil {
		return
	}
	if sp, ok := e.w.Spawn(epilogueSpawn.m, epilogueSpawn.name); ok {
		e.warpToSpawn(sp, 0)
		e.fade = 1 // black already
	}
	// The choice may have let water go, and wards out.
	e.restoreWater()
	e.lookWards()
	e.settleFog()
	e.notice = nil
	n := d.Nodes[d.Start]
	e.tune(epilogueSong)
	ctx.Push(&Epilogue{title: n.Speaker, pages: n.Lines})
}

// Update implements Scene.
func (p *Epilogue) Update(ctx *Context) {
	p.w, p.h = ctx.W, ctx.H
	p.age++
	if !ctx.Input.Pressed(input.Confirm) && !tapped(ctx.Input) {
		return
	}
	if p.age < pageFade {
		p.age = pageFade
		return
	}
	ctx.Play("talk")
	p.page, p.age = p.page+1, 0
	if p.page >= len(p.pages) {
		ctx.Pop()
	}
}

// Draw implements Scene.
func (p *Epilogue) Draw(dst *ebiten.Image) {
	dst.Fill(color.Black)
	if p.w == 0 || p.page >= len(p.pages) {
		return
	}
	centred := func(s string, y int, c color.Color) { gfx.Text(dst, s, (p.w-gfx.TextWidth(s))/2, y, c) }
	centred(p.title, 2*gfx.LineHeight, color.NRGBA{0xe8, 0xc4, 0x58, 0xff})
	rows := gfx.Wrap(p.pages[p.page], min(p.w-24, 260))
	v := uint8(255 * min(p.age, pageFade) / pageFade)
	y := (p.h - len(rows)*gfx.LineHeight) / 2
	for i, r := range rows {
		centred(r, y+i*gfx.LineHeight, color.NRGBA{0xff, 0xff, 0xff, v})
	}
	if p.age >= pageFade {
		centred("...", p.h-2*gfx.LineHeight, color.NRGBA{0x90, 0x90, 0x98, 0xff})
	}
}
