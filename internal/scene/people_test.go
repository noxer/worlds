package scene

import (
	"testing"

	"github.com/noxer/worlds/internal/entity"
)

// TestPeopleLookLikePeople: nobody one can talk to, and nobody in the
// party, is drawn with a creature's or a thing's tile. (Wil was a crab for
// a while.)
func TestPeopleLookLikePeople(t *testing.T) {
	people := map[int]bool{84: true, 85: true, 86: true, 87: true, 88: true, 96: true, 97: true, 98: true, 99: true, 100: true,
		111: true, 112: true}
	check := func(who string, s entity.Sprite) {
		if s.Sheet == "tinydungeon" && !people[s.Index] {
			t.Errorf("%s: tile %d isn't a person", who, s.Index)
		}
	}
	h := newBattleHarness(t)
	for _, n := range h.e.npcs {
		if n.enemy == "" {
			check(n.Name, n.Sprite)
		}
	}
	for _, m := range h.e.party.Members {
		check(m.Name, m.Sprite)
	}
	for name, look := range recruits {
		if _, err := entity.Walker(h.e.w.Tilesets(), look); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	for _, i := range h.e.villages.KeeperLooks {
		check("an innkeeper", entity.Sprite{Sheet: "tinydungeon", Index: i})
	}
	for _, i := range h.e.villages.FarmerLooks {
		check("a farmer", entity.Sprite{Sheet: "tinydungeon", Index: i})
	}
}
