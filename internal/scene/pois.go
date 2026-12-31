package scene

import (
	"fmt"
	"strings"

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

// poiGroup is the guards of a camp or ruin, as a wild group.
func (e *Explore) poiGroup(p *infra.POILayout) (wildGroup, bool) {
	t := e.wild.Tiers[e.poiTier(p.S.X, p.S.Y)]
	var kinds []string
	switch p.Kind {
	case infra.POICamp:
		kinds = t.Camp.Guards
	case infra.POIRuin:
		kinds = t.Ruin.Guards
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

func (e *Explore) hasNPC(name string) bool { return e.npcByName(name) != nil }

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
	t := e.wild.Tiers[e.poiTier(p.S.X, p.S.Y)]
	loot, text := t.Camp.Loot, "The bandits' strongbox, forced open by you."
	if p.Kind == infra.POIRuin {
		loot, text = t.Ruin.Loot, "An old chest under the fallen stones, its lock rusted through."
	}
	e.addLoot(&pickup{key: poiKey(p), pos: world.Pos{Map: world.Main, X: p.Chest.X, Y: p.Chest.Y},
		item: loot.Item, count: 1, coins: loot.Coins, text: text}, e.tiles.chest)
}

// addFarmer puts a farm's farmer by the farmhouse.
func (e *Explore) addFarmer(p *infra.POILayout) {
	key := poiKey(p)
	h := seedHash(e.w.Seed, 0x666172, p.S.ID.CX, p.S.ID.CY) // "far"
	v := &e.villages
	name := v.KeeperNames[h%uint64(len(v.KeeperNames))]
	id := "farmer_" + key
	n := &NPC{Dialog: id, active: true, local: true}
	n.Name = id
	n.Sprite = spriteOf(v.FarmerLooks[(h>>8)%uint64(len(v.FarmerLooks))])
	n.Place(world.Pos{Map: world.Main, X: p.Spots[0].X, Y: p.Spots[0].Y}, world.Down)
	e.npcs = append(e.npcs, n)
	// What the farmer says: the farm, the danger round about, and food.
	e.dialogs[id] = e.villageDialog("farmer", id, "{name}", name, "{warning}", e.warning(n.Pos), "{gift}", "farm."+key)
}

// warning is what somebody at p knows of the danger round about.
func (e *Explore) warning(p world.Pos) string {
	v := &e.villages
	warn := v.Warnings.Quiet
	dir := func(w string, q *infra.POILayout) string {
		return strings.ReplaceAll(w, "{dir}", e.compass(p.X, p.Y, q.S.X, q.S.Y))
	}
	for _, q := range e.nearPOIs(p, 1500) {
		if q.Kind == infra.POICamp {
			warn = dir(v.Warnings.Camp, q)
			break
		}
		if q.Kind == infra.POIRuin {
			warn = dir(v.Warnings.Ruin, q)
		}
		if q.Kind == infra.POICave && len(q.Marks) > 0 && warn == v.Warnings.Quiet {
			warn = dir(v.Warnings.Cave, q)
		}
	}
	return warn
}

// spriteOf is a Tiny Dungeon character.
func spriteOf(index int) entity.Sprite { return entity.Sprite{Sheet: "tinydungeon", Index: index} }
