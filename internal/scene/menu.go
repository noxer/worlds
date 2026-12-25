package scene

import (
	"fmt"
	"image"
	"image/color"
	"log"
	"runtime"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/noxer/worlds/internal/gfx"
	"github.com/noxer/worlds/internal/input"
	"github.com/noxer/worlds/internal/save"
	"github.com/noxer/worlds/internal/story"
)

// Menu is the pause menu, opened with Menu (or Cancel) while exploring:
// Resume, Map (the world map), Party, Gear, Quests (the journal), Items, Camp, Save,
// Load and, on desktop, Quit. The world stands still while
// it is open. Save and Load list the slots with where and when.
type Menu struct {
	e       *Explore
	store   save.Store
	cursor  int
	page    menuPage
	slots   []*save.State // the slot list, read when a slot page opens
	using   string        // menuUse: the id of the item
	confirm int           // menuQuests: the job (k+1) to give up on the next press
	who     string        // menuGearSlot, menuGearPick: the member
	slot    string        // menuGearPick: the slot
	msg     string        // a message under the menu (an error)
	w, h    int
}

type menuPage int

const (
	menuMain menuPage = iota
	menuSave
	menuLoad
	menuItems
	menuQuests
	menuDone     // the quests completed
	menuUse      // an item from the Items page: on whom
	menuGear     // whose equipment
	menuGearSlot // a member's slots
	menuGearPick // what to wear in a slot
)

type menuItem struct {
	text  string
	do    func(m *Menu, ctx *Context)
	off   bool   // shown greyed out, can't be chosen
	about string // shown under the menu while the cursor is on it
}

// NewMenu creates the pause menu over the exploration scene.
func NewMenu(e *Explore, store save.Store) *Menu { return &Menu{e: e, store: store} }

func (m *Menu) items() []menuItem {
	switch m.page {
	case menuQuests:
		var out []menuItem
		done := 0
		for _, q := range m.e.quests.Journal(m.e.story) {
			if q.Done || q.Stage == nil {
				done++
				continue
			}
			name := q.Quest.Name
			out = append(out, menuItem{text: name, about: q.Stage.Text, do: func(m *Menu, ctx *Context) {
				m.e.mapNote = name // to read it over the map
				ctx.Pop()
				ctx.Push(NewWorldMap(m.e))
			}})
		}
		names, texts := m.e.jobEntries()
		for i := range names {
			k := i
			out = append(out, menuItem{text: names[i], about: texts[i] + " (Press to give it up.)", do: func(m *Menu, ctx *Context) {
				if m.confirm != k+1 {
					m.confirm = k + 1
					m.msg = "Press again to give this job up."
					return
				}
				m.confirm = 0
				m.e.giveUpJob(k)
				m.open(menuQuests)
				m.msg = "Job given up."
			}})
		}
		if len(out) == 0 {
			out = append(out, menuItem{text: "- none now -", off: true})
		}
		if done > 0 {
			out = append(out, menuItem{text: fmt.Sprintf("Completed (%d)", done), do: func(m *Menu, ctx *Context) { m.open(menuDone) }})
		}
		return append(out, menuItem{text: "Back", do: func(m *Menu, ctx *Context) { m.open(menuMain) }})
	case menuDone:
		var out []menuItem
		for _, q := range m.e.quests.Journal(m.e.story) {
			if q.Done || q.Stage == nil {
				out = append(out, menuItem{text: q.Quest.Name})
			}
		}
		return append(out, menuItem{text: "Back", do: func(m *Menu, ctx *Context) { m.open(menuQuests) }})
	case menuItems:
		var out []menuItem
		for _, it := range m.e.itemList() {
			text, about := it.name, it.text
			if it.n > 1 {
				text = fmt.Sprintf("%s x%d", it.name, it.n)
			}
			if q := m.e.items[it.id].Equip; q != nil {
				about += " (" + equipText(q) + "; worn through Gear)"
			}
			mi := menuItem{text: text, about: about}
			if u := m.e.items[it.id].Use; u != nil {
				id := it.id
				mi.do = func(m *Menu, ctx *Context) {
					if u.Revive || u.Heal == 0 {
						m.msg = "Only in a fight."
						return
					}
					m.open(menuUse)
					m.using = id
				}
			}
			out = append(out, mi)
		}
		if len(out) == 0 {
			out = append(out, menuItem{text: "- nothing -", off: true})
		}
		return append(out, menuItem{text: "Back", do: func(m *Menu, ctx *Context) { m.open(menuMain) }})
	case menuUse:
		var out []menuItem
		for _, mem := range m.e.party.Members {
			name := mem.Name
			cur, mx := m.e.hp(name)
			out = append(out, menuItem{text: fmt.Sprintf("%-6s HP %d/%d", name, cur, mx), do: func(m *Menu, ctx *Context) {
				msg, used := m.e.useItem(m.using, name)
				if used && m.e.story.Count(m.using) == 0 {
					m.open(menuItems) // none left
				}
				m.msg = msg
			}})
		}
		return append(out, menuItem{text: "Back", do: func(m *Menu, ctx *Context) { m.open(menuItems) }})
	case menuGear:
		var out []menuItem
		for _, mem := range m.e.party.Members {
			name := mem.Name
			c := m.e.member(name)
			var abs []string
			for _, id := range c.Abilities {
				abs = append(abs, m.e.combat.Abilities[id].Name)
			}
			out = append(out, menuItem{text: name, about: fmt.Sprintf("Power %d, guard %d, max HP %d. %s.", c.Power, c.Guard, c.MaxHP, strings.Join(abs, ", ")),
				do: func(m *Menu, ctx *Context) { m.open(menuGearSlot); m.who = name }})
		}
		return append(out, menuItem{text: "Back", do: func(m *Menu, ctx *Context) { m.open(menuMain) }})
	case menuGearSlot:
		var out []menuItem
		for _, slot := range story.Slots {
			text, about := capitalize(slot)+": -", "Nothing."
			if id := m.e.worn(m.who, slot); id != "" {
				it := m.e.items[id]
				text, about = capitalize(slot)+": "+it.Name, it.Text
			}
			out = append(out, menuItem{text: text, about: about, do: func(m *Menu, ctx *Context) {
				who := m.who
				m.open(menuGearPick)
				m.who, m.slot = who, slot
			}})
		}
		return append(out, menuItem{text: "Back", do: func(m *Menu, ctx *Context) { m.open(menuGear) }})
	case menuGearPick:
		out := []menuItem{{text: "(nothing)", about: "Take it off.", do: func(m *Menu, ctx *Context) { m.pickGear("") }}}
		for _, it := range m.e.wardrobe(m.who, m.slot) {
			id := it.id
			q := m.e.items[id].Equip
			out = append(out, menuItem{text: it.name, about: it.text + " (" + equipText(q) + ")",
				do: func(m *Menu, ctx *Context) { m.pickGear(id) }})
		}
		return append(out, menuItem{text: "Back", do: func(m *Menu, ctx *Context) { m.backToSlots() }})
	case menuSave, menuLoad:
		var out []menuItem
		for k, s := range m.slots {
			if k == save.AutoSlot && (m.page == menuSave || s == nil) {
				continue // the game's own
			}
			text := fmt.Sprintf("%d  - empty -", k+1)
			if s != nil {
				text = saveText(k, s)
			}
			if m.page == menuSave {
				out = append(out, menuItem{text: text, do: func(m *Menu, ctx *Context) { m.saveTo(ctx, k) }})
			} else {
				out = append(out, menuItem{text: text, off: s == nil, do: func(m *Menu, ctx *Context) { m.loadFrom(ctx, k) }})
			}
		}
		return append(out, menuItem{text: "Back", do: func(m *Menu, ctx *Context) { m.open(menuMain) }})
	}
	out := []menuItem{
		{text: "Resume", do: func(m *Menu, ctx *Context) { ctx.Pop() }},
		{text: "Map", do: func(m *Menu, ctx *Context) { ctx.Pop(); ctx.Push(NewWorldMap(m.e)) }},
		{text: "Party", do: func(m *Menu, ctx *Context) { ctx.Pop(); ctx.Push(NewPartyScreen(m.e)) }},
		{text: "Gear", off: m.e.combat == nil, about: "What everyone wields and wears.", do: func(m *Menu, ctx *Context) { m.open(menuGear) }},
		{text: "Quests", do: func(m *Menu, ctx *Context) { m.open(menuQuests) }},
		{text: "Items", do: func(m *Menu, ctx *Context) { m.open(menuItems) }},
		{text: "Camp", about: fmt.Sprintf("Rest for %d hours: everyone gets back to at least half their hit points.", campHours),
			do: func(m *Menu, ctx *Context) {
				if ok, why := m.e.canCamp(); !ok {
					m.msg = why
					return
				}
				ctx.Pop()
				m.e.camp()
			}},
		m.soundItem(),
		{text: "Save", off: m.store == nil, do: func(m *Menu, ctx *Context) { m.open(menuSave) }},
		{text: "Load", off: m.store == nil, do: func(m *Menu, ctx *Context) { m.open(menuLoad) }},
	}
	if runtime.GOOS != "js" { // a browser tab is closed, not quit
		out = append(out, menuItem{text: "Quit", do: func(m *Menu, ctx *Context) { ctx.Quit() }})
	}
	return out
}

// switchable is sound that can be turned off.
type switchable interface {
	On() bool
	SetOn(bool)
}

// soundItem is the menu's Sound entry: on or off.
func (m *Menu) soundItem() menuItem {
	sw, ok := m.e.sounds.(switchable)
	if !ok {
		return menuItem{text: "Sound: none", off: true}
	}
	text := map[bool]string{true: "Sound: on", false: "Sound: off"}[sw.On()]
	return menuItem{text: text, about: "Music and sound effects.", do: func(m *Menu, ctx *Context) {
		sw.SetOn(!sw.On())
		// Remembered for next time; if it can't be, only for now.
		if err := save.SaveSettings(m.store, save.Settings{SoundOff: !sw.On()}); err != nil {
			log.Printf("settings not saved: %v", err)
		}
	}}
}

// open switches to a page.
func (m *Menu) open(p menuPage) {
	m.page, m.cursor, m.msg = p, 0, ""
	if p == menuUse || p == menuGear || p == menuGearSlot || p == menuGearPick {
		return
	}
	if p == menuDone {
		return
	}
	if p == menuItems || p == menuQuests {
		if its := m.items(); its[0].off {
			m.cursor = 1 // nothing to list: on Back
		}
		return
	}
	if p != menuMain {
		m.slots = save.List(m.store)
		if p == menuLoad {
			m.cursor = max(save.Newest(m.slots), 0)
		}
	}
}

// pickGear puts an item on (or "" off) and goes back to the member's
// slots.
func (m *Menu) pickGear(id string) {
	m.e.wear(m.who, m.slot, id)
	m.backToSlots()
	c := m.e.member(m.who)
	m.msg = fmt.Sprintf("%s: power %d, guard %d, max HP %d.", m.who, c.Power, c.Guard, c.MaxHP)
}

func (m *Menu) backToSlots() {
	who := m.who
	m.open(menuGearSlot)
	m.who = who
}

func (m *Menu) saveTo(ctx *Context, slot int) {
	if err := m.e.saveSlot(m.store, slot); err != nil {
		m.msg = capitalize(err.Error()) + "."
		return
	}
	ctx.Pop()
	m.e.say(fmt.Sprintf("Saved in slot %d.", slot+1))
}

func (m *Menu) loadFrom(ctx *Context, slot int) {
	if err := m.e.loadSlot(m.store, slot); err != nil {
		m.msg = capitalize(err.Error()) + "."
		return
	}
	ctx.Pop()
	m.e.pendingNotice = fmt.Sprintf("Loaded slot %d.", slot+1)
	if slot == save.AutoSlot {
		m.e.pendingNotice = "Loaded the game's own save."
	}
}

func capitalize(s string) string {
	if s == "" || s[0] < 'a' || s[0] > 'z' {
		return s
	}
	return string(s[0]-'a'+'A') + s[1:]
}

// title is the heading of the page.
func (m *Menu) title() string {
	return map[menuPage]string{menuMain: "Menu", menuSave: "Save to", menuLoad: "Load from", menuItems: "Items", menuQuests: "Quests", menuDone: "Completed",
		menuUse: "Use " + m.e.itemName(m.using) + " on", menuGear: "Gear", menuGearSlot: m.who + "'s gear",
		menuGearPick: capitalize(m.slot) + " for " + m.who}[m.page]
}

// window returns which of the entries are on the screen: all, if there is
// room for them and for what is said about them underneath, else those
// round the cursor.
func (m *Menu) window(its []menuItem) (from, to int) {
	if m.page == menuMain || m.h == 0 {
		return 0, len(its)
	}
	room := m.h - 2*boxMargin - 2*boxPad - 4
	about := 0
	for _, it := range its {
		if it.about != "" {
			about = max(about, len(gfx.Wrap(it.about, m.w-2*boxMargin-2*boxPad)))
		}
	}
	if about > 0 {
		room -= about*gfx.LineHeight + 2*boxPad + 2
	}
	n := max(room/gfx.LineHeight-1, 3)
	if n >= len(its) {
		return 0, len(its)
	}
	from = min(max(m.cursor-n/2, 0), len(its)-n)
	return from, from + n
}

// rects returns the menu's box and its rows (empty for entries scrolled
// out of sight).
func (m *Menu) rects() (box image.Rectangle, rows []image.Rectangle) {
	its := m.items()
	w := gfx.TextWidth(m.title())
	for _, it := range its {
		w = max(w, gfx.TextWidth(it.text))
	}
	w += 2*boxPad + 8
	from, to := m.window(its)
	h := (to-from+1)*gfx.LineHeight + 2*boxPad + 4
	box = image.Rect(boxMargin, boxMargin, boxMargin+w, boxMargin+h)
	for i := range its {
		if i < from || i >= to {
			rows = append(rows, image.Rectangle{})
			continue
		}
		y := box.Min.Y + boxPad + gfx.LineHeight + 4 + (i-from)*gfx.LineHeight
		rows = append(rows, image.Rect(box.Min.X, y, box.Max.X, y+gfx.LineHeight))
	}
	return box, rows
}

// Update implements Scene.
func (m *Menu) Update(ctx *Context) {
	in := ctx.Input
	m.w, m.h = ctx.W, ctx.H
	its := m.items()
	if in.Pressed(input.Map) {
		ctx.Pop()
		ctx.Push(NewWorldMap(m.e))
		return
	}
	if in.Pressed(input.Cancel) || in.Pressed(input.Menu) {
		ctx.Play("back")
		switch m.page {
		case menuMain:
			ctx.Pop()
		case menuUse:
			m.open(menuItems)
		case menuDone:
			m.open(menuQuests)
		case menuGearSlot:
			m.open(menuGear)
		case menuGearPick:
			m.backToSlots()
		default:
			m.open(menuMain)
		}
		return
	}
	step := func(d int) {
		ctx.Play("move")
		for range its {
			m.cursor = (m.cursor + d + len(its)) % len(its)
			if !its[m.cursor].off {
				return
			}
		}
	}
	if in.Pressed(input.Up) {
		step(-1)
	}
	if in.Pressed(input.Down) {
		step(1)
	}
	if p, ok := in.Tap(); ok {
		box, rows := m.rects()
		for i, r := range rows {
			if p.In(r) && !its[i].off {
				m.cursor = i
				if its[i].do != nil {
					ctx.Play("ok")
					its[i].do(m, ctx)
				}
				return
			}
		}
		if !p.In(box) { // a tap beside the menu goes back, or closes it
			if m.page != menuMain {
				m.open(menuMain)
			} else {
				ctx.Pop()
			}
			return
		}
	}
	if in.Pressed(input.Confirm) && m.cursor < len(its) && !its[m.cursor].off && its[m.cursor].do != nil {
		ctx.Play("ok")
		its[m.cursor].do(m, ctx)
	}
}

// Draw implements Scene.
func (m *Menu) Draw(dst *ebiten.Image) {
	box, rows := m.rects()
	gfx.Box(dst, box)
	title := m.title()
	gfx.Text(dst, title, box.Min.X+boxPad, box.Min.Y+boxPad-1, gfx.ColorAccent)
	its := m.items()
	if from, to := m.window(its); to-from < len(its) { // arrows where there is more
		x := box.Max.X - boxPad - gfx.TextWidth("^")
		if from > 0 {
			gfx.Text(dst, "^", x, rows[from].Min.Y-1, gfx.ColorMuted)
		}
		if to < len(its) {
			gfx.Text(dst, "v", x, rows[to-1].Min.Y-1, gfx.ColorMuted)
		}
	}
	for i, it := range its {
		r := rows[i]
		if r.Empty() {
			continue
		}
		col := gfx.ColorInk
		switch {
		case it.off:
			col = gfx.ColorMuted
		case i == m.cursor:
			col = gfx.ColorAccent
			gfx.Text(dst, ">", r.Min.X+boxPad-2, r.Min.Y-1, col)
		}
		gfx.Text(dst, it.text, r.Min.X+boxPad+6, r.Min.Y-1, col)
	}
	// Under the menu (beside it, if there is no room): a message, or what
	// the entry under the cursor is.
	msg, col := m.msg, color.Color(gfx.ColorAccent)
	if msg == "" && m.cursor < len(its) {
		msg, col = its[m.cursor].about, gfx.ColorInk
	}
	if msg != "" {
		x, y := box.Min.X, box.Max.Y+2
		lines := gfx.Wrap(msg, dst.Bounds().Dx()-2*boxMargin-2*boxPad)
		if y+len(lines)*gfx.LineHeight+2*boxPad-2 > dst.Bounds().Dy() {
			x, y = box.Max.X+2, box.Min.Y
			lines = gfx.Wrap(msg, dst.Bounds().Dx()-x-boxMargin-2*boxPad)
		}
		w := 0
		for _, l := range lines {
			w = max(w, gfx.TextWidth(l))
		}
		r := image.Rect(x, y, x+w+2*boxPad, y+len(lines)*gfx.LineHeight+2*boxPad-2)
		gfx.Box(dst, r)
		for i, l := range lines {
			gfx.Text(dst, l, r.Min.X+boxPad, r.Min.Y+boxPad-2+i*gfx.LineHeight, col)
		}
	}
}
