package scene

import (
	"fmt"

	"github.com/noxer/worlds/internal/dialog"
	"github.com/noxer/worlds/internal/entity"
	"github.com/noxer/worlds/internal/geom"
	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/world"
)

// Points of interest in the country (infra's layouts, painted by the
// generator): farms, bandit camps and ruins. The game adds, while the
// party is near: a farm's farmer (who warns of the camps and ruins round
// about, and spares some food once), and a camp's or ruin's guards (a group
// like those in the wild, back a day after being beaten) and its chest
// (taken once, for good). The guards and the loot are tougher the farther
// from the start, like the wild groups.

const poiReach = 40 // tiles: points of interest this close are filled in

// poiKey names a point of interest.
func poiKey(p *infra.POILayout) string { return fmt.Sprintf("poi:%d,%d", p.S.ID.CX, p.S.ID.CY) }

// poiTier is how tough a place is, by its distance from the start (the
// wild groups' tiers, 0 nearest).
func (e *Explore) poiTier(x, y int64) int {
	dx, dy := geom.WrapDelta(e.home.X, x, e.w.W), geom.WrapDelta(e.home.Y, y, e.w.H)
	d := geom.Isqrt(dx*dx + dy*dy)
	t := 0
	for i, tr := range wildTiers {
		if d >= tr.from {
			t = i
		}
	}
	return t
}

var (
	campGuards = [][]string{{"bandit", "bandit"}, {"bandit", "bandit", "bandit_archer"}, {"bandit", "bandit", "bandit_archer"}, {"raider", "raider", "raider_archer"}}
	ruinGuards = [][]string{{"wisp", "wisp"}, {"cave_spider", "wisp"}, {"cave_spider", "cave_spider", "bat"}, {"raider", "cave_spider", "cave_spider"}}
	campLoot   = []struct {
		coins int
		item  string
	}{{12, "herb_tonic"}, {20, "herb_tonic"}, {30, "antidote"}, {45, "smelling_salts"}}
	ruinLoot = []struct {
		coins int
		item  string
	}{{15, "smelling_salts"}, {25, "smelling_salts"}, {40, "leather_vest"}, {60, "mail_shirt"}}
)

// poiGroup is the guards of a camp or ruin, as a wild group.
func (e *Explore) poiGroup(p *infra.POILayout) (wildGroup, bool) {
	t := e.poiTier(p.S.X, p.S.Y)
	var kinds []string
	switch p.Kind {
	case infra.POICamp:
		kinds = campGuards[t]
	case infra.POIRuin:
		kinds = ruinGuards[t]
	default:
		return wildGroup{}, false
	}
	n := min(len(kinds), len(p.Spots))
	if n == 0 {
		return wildGroup{}, false
	}
	var spots []world.Pos
	for _, s := range p.Spots[:n] {
		spots = append(spots, world.Pos{Map: world.Main, X: s.X, Y: s.Y})
	}
	return wildGroup{key: poiKey(p), spots: spots, kinds: kinds[:n]}, true
}

// nearPOIs returns the points of interest within reach of p.
func (e *Explore) nearPOIs(p world.Pos, reach int64) []*infra.POILayout {
	if e.infra == nil || !p.Map.IsMain() {
		return nil
	}
	var out []*infra.POILayout
	for _, q := range e.infra.POIsIn(p.X-reach, p.Y-reach, 2*reach, 2*reach) {
		dx, dy, _ := e.w.Delta(p, world.Pos{Map: world.Main, X: q.S.X, Y: q.S.Y})
		if max(geom.Abs(dx), geom.Abs(dy)) <= reach {
			out = append(out, q)
		}
	}
	return out
}

// updatePOIs fills in the points of interest near the party: farmers and
// chests (the guards come with the wild groups, see updateWild).
func (e *Explore) updatePOIs() {
	l := e.party.Leader()
	for _, p := range e.nearPOIs(l.Pos, poiReach) {
		key := poiKey(p)
		switch p.Kind {
		case infra.POIFarm:
			if len(p.Spots) > 0 && !e.hasNPC("farmer_"+key) {
				e.addFarmer(p)
			}
		case infra.POICamp, infra.POIRuin:
			if p.HasChest && e.pickupByKey(key) == nil {
				e.addPOIChest(p)
			}
		}
	}
}

func (e *Explore) hasNPC(name string) bool {
	for _, n := range e.npcs {
		if n.Name == name {
			return true
		}
	}
	return false
}

func (e *Explore) pickupByKey(key string) *pickup {
	for _, p := range e.pickups {
		if p.key == key {
			return p
		}
	}
	return nil
}

// addPOIChest puts a camp's or ruin's chest down (unless taken before).
func (e *Explore) addPOIChest(p *infra.POILayout) {
	t := e.poiTier(p.S.X, p.S.Y)
	loot, text := campLoot[t], "The bandits' strongbox, forced open by you."
	if p.Kind == infra.POIRuin {
		loot, text = ruinLoot[t], "An old chest under the fallen stones, its lock rusted through."
	}
	img, err := e.w.Tilesets().Tile("tinydungeon", 89)
	if err != nil {
		return
	}
	pk := &pickup{key: poiKey(p), pos: world.Pos{Map: world.Main, X: p.Chest.X, Y: p.Chest.Y},
		item: loot.item, count: 1, coins: loot.coins, text: text, img: img}
	e.pickups = append(e.pickups, pk)
	if !e.story.Flag(takenFlag(pk)) {
		e.w.SetBlocked(pk.pos, true)
	}
}

// addFarmer puts a farm's farmer by the farmhouse.
func (e *Explore) addFarmer(p *infra.POILayout) {
	key := poiKey(p)
	h := wildHash(e.w.Seed, 0x666172, p.S.ID.CX, p.S.ID.CY) // "far"
	name := keeperNames[h%uint64(len(keeperNames))]
	id := "farmer_" + key
	n := &NPC{Dialog: id, active: true, local: true}
	n.Name = id
	look := []int{85, 88, 98, 99, 100}
	n.Sprite = spriteOf(look[(h>>8)%uint64(len(look))])
	n.Place(world.Pos{Map: world.Main, X: p.Spots[0].X, Y: p.Spots[0].Y}, world.Down)
	e.npcs = append(e.npcs, n)
	// What the farmer says: the farm, the danger round about, and food.
	warn := "Quiet round here, mostly. Long may it last."
	for _, q := range e.nearPOIs(n.Pos, 1500) {
		if q.Kind == infra.POICamp {
			warn = "Mind the bandits, though. They've a camp " + e.compass(p.S.X, p.S.Y, q.S.X, q.S.Y) + " of here."
			break
		}
		if q.Kind == infra.POIRuin {
			warn = "Keep clear of the old ruin " + e.compass(p.S.X, p.S.Y, q.S.X, q.S.Y) + " of here. Things move in it at night."
		}
		if q.Kind == infra.POICave && len(q.Marks) > 0 && warn == "Quiet round here, mostly. Long may it last." {
			warn = "There's a cave in the crags " + e.compass(p.S.X, p.S.Y, q.S.X, q.S.Y) + " of here. Something lives in it, and there's talk of a chest at the back."
		}
	}
	gift := "farm." + key
	e.dialogs[id] = &dialog.Dialog{ID: id, Start: "main", Nodes: map[string]*dialog.Node{
		"main": {Speaker: name, Lines: []string{"Good day to you! This is my farm, such as it is.", warn},
			Choices: []dialog.Choice{
				{Text: "Could you spare some food?", If: []string{"!flag " + gift}, Effects: []string{"set " + gift, "give honey_cake 2"}, Next: "gift"},
				{Text: "Good day."},
			}},
		"gift": {Speaker: name, Lines: []string{"Here, two of my honey cakes. Fresh this morning."}},
	}}
}

// spriteOf is a Tiny Dungeon character.
func spriteOf(index int) entity.Sprite { return entity.Sprite{Sheet: "tinydungeon", Index: index} }
