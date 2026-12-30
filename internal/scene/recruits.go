package scene

import (
	"github.com/noxer/worlds/internal/entity"
	"strings"
)

// Recruits: people who join the party along the way, by a dialog's action
// "join <name>". They join at the party's level (the leader's experience),
// and the save keeps them (the party by name). Their NPC goes away by its
// property "hide_if", a story flag the joining dialog sets.

// recruits are those who can join, and how they look (entity.Walker).
var recruits = map[string]string{
	"Wil": "wil",
}

// recruit adds someone to the party, if they can join and aren't in it.
func (e *Explore) recruit(name string) {
	e.join(name, false)
	for id := range e.story.Items() {
		e.tryOn(id) // what the party kept for them
	}
}

func (e *Explore) join(name string, quiet bool) {
	look, ok := recruits[name]
	if !ok {
		return
	}
	for _, m := range e.party.Members {
		if m.Name == name {
			return
		}
	}
	l := e.party.Leader()
	sprite, _ := entity.Walker(e.w.Tilesets(), look) // TestPeopleLookLikePeople checks it is there
	a := &entity.Actor{Name: name, Sprite: sprite}
	if err := e.party.Add(a); err != nil {
		e.say(name + " can't join: the party is full.")
		return
	}
	a.Place(l.Pos, l.Facing)
	if e.xp == nil {
		e.xp = map[string]int{}
	}
	e.xp[name] = e.xp[l.Name]
	if !quiet {
		e.toasts = append(e.toasts, toast{name + " joins the party", ""})
		e.sfx("fanfare")
	}
}

// updateHidden sends away the NPCs whose "hide_if" holds: any of its story
// flags is set, or, with a "!", isn't yet. An enemy beaten stays gone.
func (e *Explore) updateHidden() {
	e.updateNight()
	for _, n := range e.npcs {
		if n.hideIf != "" && n.schedule == nil {
			n.active = !n.defeated
			for _, f := range strings.Split(n.hideIf, ",") {
				name, not := strings.CutPrefix(f, "!")
				if e.story.Flag(name) != not {
					n.active = false
				}
			}
		}
	}
}

// restoreRecruits makes the party's members match a save's: recruits in
// it join, recruits not in it leave.
func (e *Explore) restoreRecruits(names []string) {
	in := map[string]bool{}
	for _, n := range names {
		in[n] = true
		e.join(n, true)
	}
	kept := e.party.Members[:0]
	for _, m := range e.party.Members {
		if _, isRecruit := recruits[m.Name]; isRecruit && !in[m.Name] {
			continue
		}
		kept = append(kept, m)
	}
	e.party.Members = kept
}
