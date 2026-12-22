package content

import (
	"errors"
	"fmt"

	"go.yaml.in/yaml/v3"

	"github.com/noxer/worlds/internal/combat"
	"github.com/noxer/worlds/internal/story"
)

// DebugPreset is a chapter start of the debug keys (debug.yaml): the story
// flags set, the things given, everyone's level and gear.
type DebugPreset struct {
	Flags []string            `yaml:"flags"`
	Give  map[string]int      `yaml:"give"` // items, by id
	Level int                 `yaml:"level"`
	Gear  map[string][]string `yaml:"gear"` // by member
	// Swap: put the gear on over whatever is worn; otherwise only into
	// empty slots.
	Swap bool `yaml:"swap"`
}

// loadDebug reads and checks debug.yaml.
func loadDebug(data []byte, items map[string]story.Item, rules *combat.Rules) (map[string]DebugPreset, error) {
	var d map[string]DebugPreset
	if err := yaml.Unmarshal(data, &d); err != nil {
		return nil, err
	}
	var errs []error
	for id, p := range d {
		if p.Level < 1 {
			errs = append(errs, fmt.Errorf("%s: level %d", id, p.Level))
		}
		for it, n := range p.Give {
			if _, ok := items[it]; !ok || n <= 0 {
				errs = append(errs, fmt.Errorf("%s: give %d %q", id, n, it))
			}
		}
		for m, gear := range p.Gear {
			if rules != nil {
				if _, ok := rules.Combatants[m]; !ok {
					errs = append(errs, fmt.Errorf("%s: unknown member %q", id, m))
				}
			}
			for _, it := range gear {
				if items[it].Equip == nil {
					errs = append(errs, fmt.Errorf("%s: %s's %q isn't worn", id, m, it))
				}
			}
		}
	}
	return d, errors.Join(errs...)
}
