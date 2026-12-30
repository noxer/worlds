package scene

import (
	"image"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/noxer/worlds/internal/gfx"
	"github.com/noxer/worlds/internal/quest"
)

// Quests in the scene: the book (package quest) is moved on whenever the
// story may have changed; its news is shown as banners at the top of the
// screen for a few seconds each, whatever the party does meanwhile; the
// pause menu's Quests page is the journal.

const (
	toastTicks  = 240 // how long a banner stays at least (4 seconds)
	questsEvery = 30  // ticks between looks at the quests while exploring
)

// toast is a banner: a title and a line or two under it.
type toast struct {
	title, text string
}

// ticks is how long the banner stays: longer for a long text, at an easy
// reader's twenty letters a second.
func (t toast) ticks() int {
	return max(toastTicks, 60+3*(len(t.title)+len(t.text)))
}

// updateQuests moves the quests on and queues their news.
func (e *Explore) updateQuests() {
	for _, ev := range e.quests.Update(e.story) {
		var t toast
		switch ev.Kind {
		case quest.Started:
			t = toast{"New quest: " + ev.Quest.Name, ev.Stage.Text}
		case quest.Advanced:
			t = toast{ev.Quest.Name, ev.Stage.Text}
		case quest.Completed:
			t = toast{"Quest completed: " + ev.Quest.Name, ""}
		}
		if got := e.changesText(ev.Changes); got != "" {
			if t.text != "" {
				// What the stage gave comes first, as its own banner.
				e.toasts = append(e.toasts, toast{ev.Quest.Name, got})
			} else {
				t.text = got
			}
		}
		e.toasts = append(e.toasts, t)
		e.saveSoon = true
		e.sfx("fanfare")
	}
}

// tickToasts shows each banner for its time.
func (e *Explore) tickToasts() {
	if len(e.toasts) == 0 {
		return
	}
	if e.toastAge++; e.toastAge >= e.toasts[0].ticks() {
		e.toasts, e.toastAge = e.toasts[1:], 0
	}
}

// layoutToast lays the banner on show out on a screen of w x h: its lines,
// how many of them are its title's, and its box.
func (e *Explore) layoutToast(w, h int) (lines []string, nTitle int, r image.Rectangle) {
	t := e.toasts[0]
	maxW, top := w-4*buttonStep(), boxMargin // clear of the corner buttons, both sides alike
	if touchSize > 0 && w < h {
		maxW, top = w-2*boxMargin, buttonStep()+boxMargin // upright: under them
	}
	lines = gfx.Wrap(t.title, maxW-2*boxPad)
	nTitle = len(lines)
	if t.text != "" {
		lines = append(lines, gfx.Wrap(t.text, maxW-2*boxPad)...)
	}
	bw := 0
	for _, l := range lines {
		bw = max(bw, gfx.TextWidth(l))
	}
	bw += 2 * boxPad
	return lines, nTitle, image.Rect((w-bw)/2, top, (w+bw)/2, top+len(lines)*gfx.LineHeight+2*boxPad-4)
}

// tapToast puts the banner away if a tap is on it.
func (e *Explore) tapToast(p image.Point, w, h int) bool {
	if len(e.toasts) == 0 {
		return false
	}
	if _, _, r := e.layoutToast(w, h); !p.In(r) {
		return false
	}
	e.toasts, e.toastAge = e.toasts[1:], 0
	return true
}

// drawToast draws the banner on show, centred at the top;
// not under a dialog, a menu or a fight, where it would only stand still in
// front of whoever is talking.
func (e *Explore) drawToast(dst *ebiten.Image) {
	if len(e.toasts) == 0 || e.stack != nil && e.stack.top() != Scene(e) {
		return
	}
	lines, nTitle, r := e.layoutToast(dst.Bounds().Dx(), dst.Bounds().Dy())
	gfx.Box(dst, r)
	for i, l := range lines {
		col := gfx.ColorInk
		if i < nTitle {
			col = gfx.ColorAccent
		}
		gfx.Text(dst, l, r.Min.X+boxPad, r.Min.Y+boxPad-3+i*gfx.LineHeight, col)
	}
}
