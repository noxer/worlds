package assets_test

import (
	"strings"
	"testing"

	"github.com/noxer/worlds/internal/entity"
)

// TestPeopleHaveTheirOwnLooks: everyone the maps give a name to is on the
// people sheet, and nobody looks like somebody else.
func TestPeopleHaveTheirOwnLooks(t *testing.T) {
	c := load(t)
	ts := c.World.Tilesets()
	who := map[int]string{}
	for _, name := range []string{"Ari", "Bryn", "Cato", "Dagny"} {
		look, err := ts.Named("people", strings.ToLower(name))
		if err != nil {
			t.Fatal(err)
		}
		who[look.Index()] = name
		if _, err := entity.Walker(ts, strings.ToLower(name)); err != nil {
			t.Error(err)
		}
	}
	for _, o := range c.World.Objects() {
		id, _ := o.Props["dialog"].(string)
		d := c.Dialogs[id]
		if o.Type != "npc" || d == nil {
			continue
		}
		speaker := d.Nodes[d.Start].Speaker
		if speaker == "Passenger" || o.Name == "reckoner" {
			continue // nobody in particular; no person at all
		}
		sheet := ts.Get(o.Tile.Set()).Name
		if sheet == "country" {
			continue // a bear, or a stone
		}
		if sheet != "people" {
			t.Errorf("%s (%s) is on the sheet %s", o.Name, speaker, sheet)
			continue
		}
		if s, err := entity.SpriteOf(ts, o.Tile); err != nil || s.Walk == nil {
			t.Errorf("%s (%s) can't walk: %v", o.Name, speaker, err)
		}
		if other, ok := who[o.Tile.Index()]; ok && other != speaker {
			t.Errorf("%s (%s) looks like %s", o.Name, speaker, other)
		}
		who[o.Tile.Index()] = speaker
	}
	if len(who) < 25 {
		t.Errorf("only %d people", len(who))
	}
}
