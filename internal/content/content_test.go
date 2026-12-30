package content

import (
	"io/fs"
	"strings"
	"testing"

	"github.com/noxer/worlds/assets"
)

// TestGeneratedContent: wild.yaml, villages.yaml and debug.yaml load, and
// mistakes in them are load errors.
func TestGeneratedContent(t *testing.T) {
	c, err := Load(assets.FS)
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Wild.Tiers) == 0 || len(c.Villages.KeeperNames) == 0 || c.Debug["archive"].Level == 0 {
		t.Fatalf("missing content: %d tiers, %d keeper names, %d presets", len(c.Wild.Tiers), len(c.Villages.KeeperNames), len(c.Debug))
	}
	read := func(name string) string {
		b, err := fs.ReadFile(assets.FS, name)
		if err != nil {
			t.Fatal(err)
		}
		return string(b)
	}
	sets := c.World.Tilesets()
	wild, villages, debug, roads := read("wild.yaml"), read("villages.yaml"), read("debug.yaml"), read("roads.yaml")
	for _, tc := range []struct {
		file, old, new, want string
	}{
		{"wild", "[[slime], [slime, slime]", "[[slime], [slime, slim]", `"slim" is not a combatant`},
		{"wild", "  slime:         {sheet: tinydungeon, index: 108}\n", "", `"slime" has no sprite`},
		{"wild", "index: 108", "index: 100000", "has no tile 100000"},
		{"wild", "{sheet: tinybattle,", "{sheet: tinybattel,", `unknown sheet "tinybattel"`},
		{"wild", "{coins: 12, item: herb_tonic}", "{coins: 12, item: herb_tea}", `unknown item "herb_tea"`},
		{"wild", "from: 1500", "from: 200", "go outwards"},
		{"wild", "kind: ogre", "kind: ogra", `"ogra" is not a combatant`},
		{"villages", "always: [honey_cake, herb_tonic]", "always: [honey_cake, coin]", `"coin" isn't an item with a price`},
		{"villages", "dialog: maren,", "dialog: marne,", `unknown dialog "marne"`},
		{"villages", "keeper_looks: [84,", "keeper_looks: [99999,", "has no tile 99999"},
		{"villages", "inn_cost: 5", "inn_cost: 0", "inn_cost"},
		{"villages", "  shop:\n    start: main", "  shops:\n    start: main", `no "shop"`},
		{"villages", `"take coin {cost}"`, `"take coins {cost}"`, `unknown item "coins"`},
		{"villages", "next: broke", "next: brok", `unknown node "brok"`},
		{"villages", "Welcome to {shop}.", "Welcome to {shopp}.", "unknown {placeholder}"},
		{"villages", "a camp {dir} of", "a camp {way} of", "unknown {placeholder}"},
		{"roads", "always: [honey_cake,", "always: [honey_pie,", `"honey_pie" isn't an item with a price`},
		{"roads", "  milestone:\n    start: main", "  milestones:\n    start: main", `no "milestone"`},
		{"roads", "carter_looks: [85,", "carter_looks: [99999,", "has no tile 99999"},
		{"roads", "for {to}, {todir}. There's", "for {too}, {todir}. There's", "unknown {placeholder}"},
		{"debug", "coin: 150", "coins: 150", `give 150 "coins"`},
		{"debug", "Ari: [iron_sword, lakeshell_mail]", "Ari: [iron_sword, herb_tonic]", `"herb_tonic" isn't worn`},
		{"debug", "Wil: [fathers_pick, leather_vest]\n\n", "Will: [fathers_pick, leather_vest]\n\n", `unknown member "Will"`},
		{"debug", "level: 6", "level: 0", "level 0"},
	} {
		var src string
		switch tc.file {
		case "wild":
			src = wild
		case "villages":
			src = villages
		case "roads":
			src = roads
		default:
			src = debug
		}
		if !strings.Contains(src, tc.old) {
			t.Fatalf("%s.yaml has no %q", tc.file, tc.old)
		}
		data := []byte(strings.Replace(src, tc.old, tc.new, 1))
		switch tc.file {
		case "wild":
			_, err = loadWild(data, c.Combat, c.Items, sets)
		case "villages":
			_, err = loadVillages(data, c.Items, c.Dialogs, sets)
		case "roads":
			_, err = loadRoads(data, c.Items, sets)
		default:
			_, err = loadDebug(data, c.Items, c.Combat)
		}
		if err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%s.yaml with %q: got %v, want %q", tc.file, tc.new, err, tc.want)
		}
	}
}
