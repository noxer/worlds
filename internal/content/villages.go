package content

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/noxer/worlds/internal/dialog"
	"github.com/noxer/worlds/internal/entity"
	"github.com/noxer/worlds/internal/story"
	"github.com/noxer/worlds/internal/world"
)

// Villages is the format of villages.yaml: what the generated villages,
// towns and cities, and the farms, are made of (package scene picks from
// it by the world's seed).
type Villages struct {
	KeeperNames []string `yaml:"keeper_names"` // keepers' and farmers'
	KeeperLooks []int    `yaml:"keeper_looks"` // village keepers': Tiny Dungeon characters
	FarmerLooks []int    `yaml:"farmer_looks"`
	InnNames    struct {
		First  []string `yaml:"first"`
		Second []string `yaml:"second"`
	} `yaml:"inn_names"`
	InnCost   int `yaml:"inn_cost"` // coins a night
	ShopNames struct {
		Village string `yaml:"village"` // with {place}
		Town    string `yaml:"town"`
	} `yaml:"shop_names"`
	Stock struct {
		Always    []string `yaml:"always"`
		Sometimes []string `yaml:"sometimes"` // each in about half the shops
	} `yaml:"stock"`
	Visitors []Visitor `yaml:"visitors"`
	// Dialogs are the generated people's: "inn" and "shop" (the keepers')
	// and "farmer", with {placeholders} (see DialogVars).
	Dialogs  map[string]*dialog.Dialog `yaml:"dialogs"`
	Warnings struct {
		Quiet string `yaml:"quiet"`
		Camp  string `yaml:"camp"` // with {dir}
		Ruin  string `yaml:"ruin"`
		Cave  string `yaml:"cave"`
	} `yaml:"farmer_warnings"`
}

// Visitor is a story character who sits in a generated place's inn.
type Visitor struct {
	Place  string `yaml:"place"` // by its name
	Name   string `yaml:"name"`
	Dialog string `yaml:"dialog"`
	Look   string `yaml:"look"` // one of the people sheet, by name
}

// DialogVars are the placeholders the generated dialogs may use: what the
// game fills in.
var DialogVars = []string{"{name}", "{inn}", "{place}", "{cost}", "{shop}", "{shop_id}", "{gift}", "{warning}"}

// villageDialogs are the dialogs villages.yaml must have.
var villageDialogs = []string{"inn", "shop", "farmer"}

// loadVillages reads and checks villages.yaml.
func loadVillages(data []byte, items map[string]story.Item, lib dialog.Library, sets *world.Tilesets) (Villages, error) {
	var v Villages
	if err := yaml.Unmarshal(data, &v); err != nil {
		return Villages{}, err
	}
	var errs []error
	for what, l := range map[string]int{"keeper_names": len(v.KeeperNames), "keeper_looks": len(v.KeeperLooks),
		"farmer_looks": len(v.FarmerLooks), "inn_names first": len(v.InnNames.First), "inn_names second": len(v.InnNames.Second)} {
		if l == 0 {
			errs = append(errs, fmt.Errorf("%s: none", what))
		}
	}
	look := func(what string, i int) {
		errs = append(errs, checkSprite(what, entity.Sprite{Sheet: "tinydungeon", Index: i}, sets))
	}
	for _, i := range v.KeeperLooks {
		look("keeper_looks", i)
	}
	for _, i := range v.FarmerLooks {
		look("farmer_looks", i)
	}
	if v.InnCost <= 0 {
		errs = append(errs, fmt.Errorf("inn_cost: %d", v.InnCost))
	}
	if v.ShopNames.Village == "" || v.ShopNames.Town == "" {
		errs = append(errs, errors.New("shop_names: needs village and town"))
	}
	for _, it := range append(append([]string{}, v.Stock.Always...), v.Stock.Sometimes...) {
		if items[it].Price <= 0 {
			errs = append(errs, fmt.Errorf("stock: %q isn't an item with a price", it))
		}
	}
	for _, vi := range v.Visitors {
		if vi.Place == "" || vi.Name == "" {
			errs = append(errs, fmt.Errorf("visitor %+v: needs a place and a name", vi))
		}
		if lib[vi.Dialog] == nil {
			errs = append(errs, fmt.Errorf("visitor %q: unknown dialog %q", vi.Name, vi.Dialog))
		}
		if sets != nil {
			if _, err := entity.Walker(sets, vi.Look); err != nil {
				errs = append(errs, fmt.Errorf("visitor %q: %w", vi.Name, err))
			}
		}
	}
	if v.Warnings.Quiet == "" || v.Warnings.Camp == "" || v.Warnings.Ruin == "" || v.Warnings.Cave == "" {
		errs = append(errs, errors.New("farmer_warnings: needs quiet, camp, ruin and cave"))
	}
	for _, w := range []string{v.Warnings.Quiet, v.Warnings.Camp, v.Warnings.Ruin, v.Warnings.Cave} {
		if strings.Contains(strings.ReplaceAll(w, "{dir}", ""), "{") {
			errs = append(errs, fmt.Errorf("farmer_warnings: %q: an unknown {placeholder}", w))
		}
	}
	// The dialogs, filled in with made-up values, must be good dialogs.
	sample := []string{"Name", "the Inn", "Place", strconv.Itoa(v.InnCost), "Place Stores", "village_1", "farm.poi:0,0", "Quiet."}
	var pairs []string
	for i, k := range DialogVars {
		pairs = append(pairs, k, sample[i])
	}
	fill := strings.NewReplacer(pairs...)
	for _, id := range villageDialogs {
		if v.Dialogs[id] == nil {
			errs = append(errs, fmt.Errorf("dialogs: no %q", id))
		}
	}
	for id, d := range v.Dialogs {
		d.ID = id
		x := d.Expand(fill)
		x.ID = "dialogs: " + id
		if err := x.Validate(); err != nil {
			errs = append(errs, err)
		}
		if err := checkStory(dialog.Library{x.ID: x}, items); err != nil {
			errs = append(errs, err)
		}
		if s := x.Strings(); strings.Contains(strings.Join(s, "\n"), "{") {
			errs = append(errs, fmt.Errorf("dialogs: %s: an unknown {placeholder}", id))
		}
	}
	return v, errors.Join(errs...)
}
