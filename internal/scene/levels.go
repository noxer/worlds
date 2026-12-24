package scene

import (
	"fmt"
	"slices"
	"strings"

	"github.com/noxer/worlds/internal/combat"
)

// Experience and levels. Beating enemies is worth experience and coins
// (their "xp" and "coins" in combat.yaml). Every member of the party gets
// the whole of the experience of a fight won, those who went down too: the
// party grows together, and nobody is left behind for having had a bad
// fight. Levels follow from experience (combat.LevelAt) and raise the
// stats by themselves: hit points by the member's growth, power (damage on
// every hit) every second level. Levels are never stored: only the
// experience is, so a change to the curve or the growth applies to old
// saves.

// level returns a member's level.
func (e *Explore) level(name string) int { return combat.LevelAt(e.xp[name]) }

// member returns a party member as a combatant at full health, with its
// level (and, see equipment.go, what it wears) applied.
func (e *Explore) member(name string) combat.Combatant {
	c := e.combat.Combatant(name, name, combat.Party)
	return e.applyGear(name, e.combat.AtLevel(c, e.level(name)))
}

// reward gives the party what beating enemies of the given kinds is worth
// (experience, coins and the items they leave);
// it returns a line saying so, and queues a banner for each level gained.
func (e *Explore) reward(kinds []string) string {
	if e.combat == nil {
		return ""
	}
	xp, coins := 0, 0
	var found []string
	for _, k := range kinds {
		s := e.combat.Combatants[k]
		xp, coins = xp+s.XP, coins+s.Coins
		for _, item := range s.Drops {
			e.story.Give(item, 1)
			found = append(found, e.itemName(item))
		}
	}
	if coins > 0 {
		e.story.Give("coin", coins)
	}
	e.rewardXP(xp)
	var got []string
	if xp > 0 {
		got = append(got, fmt.Sprintf("%d XP", xp))
	}
	if coins > 0 {
		got = append(got, plural(coins, "coin"))
	}
	got = append(got, found...)
	if len(got) == 0 {
		return ""
	}
	return strings.Join(got, ", ")
}

// rewardXP gives every member experience. Those who reach a level share a
// banner (they mostly do so together), and those who learn something by it
// are named in it.
func (e *Explore) rewardXP(xp int) {
	reached := map[int][]string{}
	var levels []int
	learned := map[int][]string{}
	for _, m := range e.party.Members {
		before := e.member(m.Name)
		was := e.level(m.Name)
		if xp > 0 {
			if e.xp == nil {
				e.xp = map[string]int{}
			}
			e.xp[m.Name] += xp
		}
		if now := e.level(m.Name); now > was {
			if reached[now] == nil {
				levels = append(levels, now)
			}
			reached[now] = append(reached[now], m.Name)
			for _, id := range e.member(m.Name).Abilities {
				if slices.Contains(before.Abilities, id) {
					continue
				}
				text := m.Name + " learns " + e.combat.Abilities[id].Name
				if old := e.combat.Abilities[id].Replaces; slices.Contains(before.Abilities, old) {
					text += " (for " + e.combat.Abilities[old].Name + ")"
				}
				learned[now] = append(learned[now], text+".")
			}
		}
	}
	for _, l := range levels {
		title := "Everyone reaches"
		if who := reached[l]; len(who) == 1 {
			title = who[0] + " reaches"
		} else if len(who) < len(e.party.Members) {
			title = strings.Join(who[:len(who)-1], ", ") + " and " + who[len(who)-1] + " reach"
		}
		text := strings.Join(learned[l], " ")
		if text == "" {
			text = "Tougher, and hitting harder."
			if l%2 == 1 {
				text = "Tougher."
			}
		}
		e.toasts = append(e.toasts, toast{fmt.Sprintf("%s level %d", title, l), text})
		e.sfx("fanfare")
	}
}

// plural counts things: "1 coin", "2 coins".
func plural(n int, thing string) string {
	if n != 1 {
		thing += "s"
	}
	return fmt.Sprintf("%d %s", n, thing)
}
