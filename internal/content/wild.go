package content

import (
	"errors"
	"fmt"

	"go.yaml.in/yaml/v3"

	"github.com/noxer/worlds/internal/combat"
	"github.com/noxer/worlds/internal/entity"
	"github.com/noxer/worlds/internal/story"
	"github.com/noxer/worlds/internal/world"
)

// Wild is the format of wild.yaml: what the open country holds, by the
// distance from the start (package scene places it).
type Wild struct {
	Tiers      []WildTier               `yaml:"tiers"`
	Great      []GreatBeast             `yaml:"great"`   // the great beasts, hunted once the story is over
	Sprites    map[string]entity.Sprite `yaml:"sprites"` // every kind's look
	BeastNames struct {
		First []string `yaml:"first"`
		Title []string `yaml:"title"`
	} `yaml:"beast_names"`
}

// WildTier is what the country holds from a distance from the start: the
// wild groups, the guards and loot of the camps and ruins, the caves and
// the named beasts.
type WildTier struct {
	From   int64      `yaml:"from"`   // tiles from the start
	Groups [][]string `yaml:"groups"` // the wild groups it may hold
	Camp   Lair       `yaml:"camp"`
	Ruin   Lair       `yaml:"ruin"`
	Cave   struct {
		Groups [][]string `yaml:"groups"`
		Loot   Loot       `yaml:"loot"`
	} `yaml:"cave"`
	Beast struct {
		Kind string `yaml:"kind"`
		What string `yaml:"what"` // the words for it ("a dread bat")
	} `yaml:"beast"`
}

// GreatBeast is a beast for a strong party, and the company it keeps.
type GreatBeast struct {
	Kind string   `yaml:"kind"`
	What string   `yaml:"what"`
	With []string `yaml:"with"`
}

// Lair is a camp's or ruin's guards and chest.
type Lair struct {
	Guards []string `yaml:"guards"`
	Loot   Loot     `yaml:"loot"`
}

// Loot is what a chest holds.
type Loot struct {
	Coins int    `yaml:"coins"`
	Item  string `yaml:"item"`
}

// loadWild reads and checks wild.yaml: the tiers go outwards, every kind
// fights (if there are rules) and has a look on a known sheet, and the
// loot is made of known items.
func loadWild(data []byte, rules *combat.Rules, items map[string]story.Item, sets *world.Tilesets) (Wild, error) {
	var w Wild
	if err := yaml.Unmarshal(data, &w); err != nil {
		return Wild{}, err
	}
	var errs []error
	kind := func(what, k string) {
		if rules != nil {
			if _, ok := rules.Combatants[k]; !ok {
				errs = append(errs, fmt.Errorf("%s: %q is not a combatant", what, k))
			}
		}
		if _, ok := w.Sprites[k]; !ok {
			errs = append(errs, fmt.Errorf("%s: %q has no sprite", what, k))
		}
	}
	groups := func(what string, gs [][]string) {
		if len(gs) == 0 {
			errs = append(errs, fmt.Errorf("%s: no groups", what))
		}
		for _, g := range gs {
			if len(g) == 0 {
				errs = append(errs, fmt.Errorf("%s: an empty group", what))
			}
			for _, k := range g {
				kind(what, k)
			}
		}
	}
	loot := func(what string, l Loot) {
		if l.Coins < 0 {
			errs = append(errs, fmt.Errorf("%s: negative coins", what))
		}
		if _, ok := items[l.Item]; l.Item != "" && !ok {
			errs = append(errs, fmt.Errorf("%s: unknown item %q", what, l.Item))
		}
	}
	if len(w.Tiers) == 0 {
		errs = append(errs, errors.New("no tiers"))
	}
	for i, t := range w.Tiers {
		what := fmt.Sprintf("tier %d", i)
		if t.From <= 0 || (i > 0 && t.From <= w.Tiers[i-1].From) {
			errs = append(errs, fmt.Errorf("%s: from %d: the tiers must start past 0 and go outwards", what, t.From))
		}
		groups(what, t.Groups)
		groups(what+" cave", t.Cave.Groups)
		groups(what+" camp", [][]string{t.Camp.Guards})
		groups(what+" ruin", [][]string{t.Ruin.Guards})
		loot(what+" camp", t.Camp.Loot)
		loot(what+" ruin", t.Ruin.Loot)
		loot(what+" cave", t.Cave.Loot)
		kind(what+" beast", t.Beast.Kind)
		if t.Beast.What == "" {
			errs = append(errs, fmt.Errorf("%s: the beast has no words", what))
		}
	}
	for _, g := range w.Great {
		groups("great beast", [][]string{append([]string{g.Kind}, g.With...)})
		if g.What == "" {
			errs = append(errs, fmt.Errorf("great beast %s has no words", g.Kind))
		}
	}
	for k, s := range w.Sprites {
		errs = append(errs, checkSprite("sprite "+k, s, sets))
	}
	if len(w.BeastNames.First) == 0 || len(w.BeastNames.Title) == 0 {
		errs = append(errs, errors.New("beast_names: needs first names and titles"))
	}
	return w, errors.Join(errs...)
}

// checkSprite checks that a sprite is a tile of a known sheet.
func checkSprite(what string, s entity.Sprite, sets *world.Tilesets) error {
	if sets == nil {
		return nil
	}
	for _, ts := range sets.All() {
		if ts.Name == s.Sheet {
			if s.Index < 0 || s.Index >= ts.TileCount {
				return fmt.Errorf("%s: %s has no tile %d", what, s.Sheet, s.Index)
			}
			return nil
		}
	}
	return fmt.Errorf("%s: unknown sheet %q", what, s.Sheet)
}
