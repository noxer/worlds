package combat

import (
	"fmt"
	"slices"

	"go.yaml.in/yaml/v3"
)

// AbilityID names an ability in the rules.
type AbilityID string

// Ability is something a combatant can do on its turn, as data.
type Ability struct {
	Name   string `yaml:"name"`
	About  string `yaml:"about"`  // what it does, for the player who picks it
	AP     int    `yaml:"ap"`     // action points it costs
	Range  [2]int `yaml:"range"`  // nearest and farthest target, in steps
	Sight  bool   `yaml:"sight"`  // needs a line of sight
	Damage [2]int `yaml:"damage"` // least and most
	// Push moves the target that many tiles straight away; the damage
	// then only applies if it can't move at all.
	Push int `yaml:"push"`
	// Pull drags the target that many tiles towards the user (it is hurt
	// as well).
	Pull int `yaml:"pull"`
	// Expose: until the user's next turn every hit on the target does
	// that much more.
	Expose int `yaml:"expose"`
	// Poison: a hit poisons the target for that many of its turns (it
	// loses PoisonDamage hit points as each begins).
	Poison int `yaml:"poison"`
	// Stun: the target loses its next turn (and can't be stunned again
	// until it has had one).
	Stun bool `yaml:"stun"`
	// Area: the hit also lands on the target's side within that many
	// steps of the target (each rolls its own damage).
	Area int `yaml:"area"`
	// Ally: it is used on the user's own side (range 0: on oneself), and
	// Heal is what it gives back (least and most).
	Ally bool   `yaml:"ally"`
	Heal [2]int `yaml:"heal"`
	// Cure: it ends poison, too.
	Cure bool `yaml:"cure"`
	// Shield: until the user's next turn every hit on the friend does that
	// much less (at least 1 lands).
	Shield int `yaml:"shield"`
	// Quicken: action points more on the friend's next turn.
	Quicken int `yaml:"quicken"`
	// Replaces: learning it takes that ability's place (it does all that
	// one did).
	Replaces AbilityID `yaml:"replaces"`
}

// Stats are a combatant's numbers.
type Stats struct {
	HP        int         `yaml:"hp"`
	Move      int         `yaml:"move"`
	AP        int         `yaml:"ap"`
	Init      int         `yaml:"init"`
	Abilities []AbilityID `yaml:"abilities"`
	// Guard is taken off the damage of every hit on it (at least 1 lands).
	Guard int `yaml:"guard"`
	// Boss: a fight with it plays the boss music.
	Boss bool `yaml:"boss"`
	// What beating it is worth (enemies): experience, coins found, and
	// items it leaves (item ids).
	XP    int      `yaml:"xp"`
	Coins int      `yaml:"coins"`
	Drops []string `yaml:"drops"`
	// Growth is what a level more adds (party members): hit points.
	Growth struct {
		HP int `yaml:"hp"`
	} `yaml:"growth"`
	// Learn: the abilities a party member learns at a level.
	Learn map[int][]AbilityID `yaml:"learn"`
}

// XPFor returns the experience a level takes in all: none for level 1,
// then 10, 30, 60, 100, ... (each level 10 more than the one before).
func XPFor(level int) int { return 5 * level * (level - 1) }

// LevelAt returns the level that an amount of experience reaches.
func LevelAt(xp int) int {
	l := 1
	for XPFor(l+1) <= xp {
		l++
	}
	return l
}

// AtLevel returns a combatant of a kind grown to a level: its growth in
// hit points for each level past the first, and 1 power (damage on every
// hit) for every two levels.
func (r *Rules) AtLevel(c Combatant, level int) Combatant {
	s, ok := r.Combatants[c.Kind]
	if !ok {
		s = r.Default
	}
	c.MaxHP += (level - 1) * s.Growth.HP
	c.HP = c.MaxHP
	c.Power += level / 2
	c.Abilities = append([]AbilityID(nil), c.Abilities...)
	for l := 2; l <= level; l++ {
		for _, id := range s.Learn[l] {
			if i := slices.Index(c.Abilities, r.Abilities[id].Replaces); i >= 0 {
				c.Abilities[i] = id
			} else {
				c.Abilities = append(c.Abilities, id)
			}
		}
	}
	return c
}

// Rules are the abilities and the stats of everyone who can fight, by kind
// (a party member's name, an enemy's kind).
type Rules struct {
	Abilities  map[AbilityID]Ability `yaml:"abilities"`
	Combatants map[string]Stats      `yaml:"combatants"`
	Default    Stats                 `yaml:"default"` // for kinds not listed
}

// LoadRules reads and checks rules from YAML.
func LoadRules(data []byte) (*Rules, error) {
	var r Rules
	if err := yaml.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("combat rules: %w", err)
	}
	for id, a := range r.Abilities {
		switch {
		case a.Name == "":
			return nil, fmt.Errorf("combat rules: ability %q has no name", id)
		case a.AP < 1:
			return nil, fmt.Errorf("combat rules: ability %q costs %d action points", id, a.AP)
		case a.Range[0] < 0 || (a.Range[0] < 1 && !a.Ally) || a.Range[1] < a.Range[0]:
			return nil, fmt.Errorf("combat rules: ability %q has range %v", id, a.Range)
		case a.Damage[0] < 0 || a.Damage[1] < a.Damage[0]:
			return nil, fmt.Errorf("combat rules: ability %q has damage %v", id, a.Damage)
		case a.Poison < 0 || a.Area < 0:
			return nil, fmt.Errorf("combat rules: ability %q has poison %d, area %d", id, a.Poison, a.Area)
		case a.Heal[0] < 0 || a.Heal[1] < a.Heal[0] || (a.Ally && a.Heal[1] == 0 && a.Shield == 0 && a.Quicken == 0):
			return nil, fmt.Errorf("combat rules: ability %q has heal %v", id, a.Heal)
		case a.Pull < 0 || a.Expose < 0 || a.Shield < 0 || a.Quicken < 0 || (a.Pull > 0 && a.Push > 0):
			return nil, fmt.Errorf("combat rules: ability %q has pull %d, expose %d, shield %d, quicken %d", id, a.Pull, a.Expose, a.Shield, a.Quicken)
		case !a.Ally && (a.Heal[1] > 0 || a.Shield > 0 || a.Quicken > 0 || a.Cure), a.Ally && (a.Damage[1] > 0 || a.Expose > 0 || a.Pull > 0):
			return nil, fmt.Errorf("combat rules: ability %q does to the wrong side", id)
		}
		if _, ok := r.Abilities[a.Replaces]; a.Replaces != "" && !ok {
			return nil, fmt.Errorf("combat rules: ability %q replaces the unknown %q", id, a.Replaces)
		}
	}
	check := func(name string, s Stats) error {
		if s.XP < 0 || s.Coins < 0 || s.Growth.HP < 0 {
			return fmt.Errorf("combat rules: %s has xp %d, coins %d, growth %d", name, s.XP, s.Coins, s.Growth.HP)
		}
		if s.HP < 1 || s.Move < 0 || s.AP < 1 {
			return fmt.Errorf("combat rules: %s has hp %d, move %d, ap %d", name, s.HP, s.Move, s.AP)
		}
		ids := append([]AbilityID(nil), s.Abilities...)
		for _, l := range s.Learn {
			ids = append(ids, l...)
		}
		for _, id := range ids {
			if _, ok := r.Abilities[id]; !ok {
				return fmt.Errorf("combat rules: %s has unknown ability %q", name, id)
			}
		}
		return nil
	}
	if err := check("the default", r.Default); err != nil {
		return nil, err
	}
	for name, s := range r.Combatants {
		if err := check(name, s); err != nil {
			return nil, err
		}
	}
	return &r, nil
}

// Combatant makes a combatant of a kind (the default stats if the kind
// isn't listed), at full health.
func (r *Rules) Combatant(kind, name string, team Team) Combatant {
	s, ok := r.Combatants[kind]
	if !ok {
		s = r.Default
	}
	return Combatant{Name: name, Kind: kind, Team: team, HP: s.HP, MaxHP: s.HP, Move: s.Move, AP: s.AP,
		Init: s.Init, Guard: s.Guard, Abilities: append([]AbilityID(nil), s.Abilities...)}
}
