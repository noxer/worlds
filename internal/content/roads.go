package content

import (
	"errors"
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"

	"github.com/noxer/worlds/internal/dialog"
	"github.com/noxer/worlds/internal/entity"
	"github.com/noxer/worlds/internal/story"
	"github.com/noxer/worlds/internal/world"
)

// Roads is the format of roads.yaml: what the party comes across beside
// the roads and paths (scene/roadside.go).
type Roads struct {
	Travellers   []Traveller         `yaml:"travellers"`
	Wet          []string            `yaml:"wet"` // what they say in a storm
	CarterLooks  []int               `yaml:"carter_looks"`
	PeddlerLooks []int               `yaml:"peddler_looks"`
	CampLooks    []int               `yaml:"camp_looks"`
	Hails        map[string][]string `yaml:"hails"` // by the kind of encounter
	Rumours      []Rumour            `yaml:"rumours"`
	Tales        [][]string          `yaml:"tales"` // line by line
	Stock        struct {
		Always    []string `yaml:"always"`
		Sometimes []string `yaml:"sometimes"`
	} `yaml:"stock"`
	Dialogs map[string]*dialog.Dialog `yaml:"dialogs"` // with {placeholders}, see RoadVars
}

// Traveller is somebody on foot.
type Traveller struct {
	Look  int    `yaml:"look"` // a Tiny Dungeon character
	Hello string `yaml:"hello"`
}

// Rumour is told while its conditions hold.
type Rumour struct {
	If   []string `yaml:"if"`
	Text string   `yaml:"text"`
}

// RoadVars are the placeholders the roads' dialogs may use.
var RoadVars = []string{"{name}", "{hello}", "{wet}", "{news}", "{rumour}", "{tale}", "{a}", "{adir}", "{b}", "{bdir}",
	"{to}", "{todir}", "{key}", "{shop}"}

// roadDialogs are the dialogs roads.yaml must have.
var roadDialogs = []string{"traveller", "cart", "cart_fixed", "cart_lift", "robbed", "robbed_after", "robbed_done", "peddler", "camp",
	"camp_after", "parcel", "milestone"}

// loadRoads reads and checks roads.yaml.
func loadRoads(data []byte, items map[string]story.Item, sets *world.Tilesets) (Roads, error) {
	var r Roads
	if err := yaml.Unmarshal(data, &r); err != nil {
		return Roads{}, err
	}
	var errs []error
	for what, n := range map[string]int{"travellers": len(r.Travellers), "wet": len(r.Wet), "tales": len(r.Tales),
		"carter_looks": len(r.CarterLooks), "peddler_looks": len(r.PeddlerLooks), "camp_looks": len(r.CampLooks)} {
		if n == 0 {
			errs = append(errs, fmt.Errorf("%s: none", what))
		}
	}
	look := func(what string, i int) {
		errs = append(errs, checkSprite(what, entity.Sprite{Sheet: "tinydungeon", Index: i}, sets))
	}
	for _, t := range r.Travellers {
		look("travellers", t.Look)
	}
	for what, l := range map[string][]int{"carter_looks": r.CarterLooks, "peddler_looks": r.PeddlerLooks, "camp_looks": r.CampLooks} {
		for _, i := range l {
			look(what, i)
		}
	}
	always := false // a rumour for any time
	rumours := &dialog.Dialog{ID: "rumours", Start: "main", Nodes: map[string]*dialog.Node{"main": {Lines: []string{"."}}}}
	for _, u := range r.Rumours {
		always = always || len(u.If) == 0
		rumours.Starts = append(rumours.Starts, dialog.Start{If: u.If, Node: "main"})
		if u.Text == "" {
			errs = append(errs, errors.New("rumours: one has no text"))
		}
	}
	if !always {
		errs = append(errs, errors.New("rumours: none without conditions"))
	}
	if err := checkStory(dialog.Library{rumours.ID: rumours}, items); err != nil {
		errs = append(errs, err)
	}
	for _, it := range append(append([]string{}, r.Stock.Always...), r.Stock.Sometimes...) {
		if items[it].Price <= 0 {
			errs = append(errs, fmt.Errorf("stock: %q isn't an item with a price", it))
		}
	}
	var pairs []string
	for _, k := range RoadVars {
		pairs = append(pairs, k, "sample")
	}
	fill := strings.NewReplacer(pairs...)
	for _, id := range roadDialogs {
		if r.Dialogs[id] == nil {
			errs = append(errs, fmt.Errorf("dialogs: no %q", id))
		}
	}
	for id, d := range r.Dialogs {
		d.ID = id
		x := d.Expand(fill)
		x.ID = "dialogs: " + id
		errs = append(errs, x.Validate(), checkStory(dialog.Library{x.ID: x}, items))
		if strings.Contains(strings.Join(x.Strings(), "\n"), "{") {
			errs = append(errs, fmt.Errorf("dialogs: %s: an unknown {placeholder}", id))
		}
	}
	return r, errors.Join(errs...)
}
