package scene

import (
	"fmt"

	"github.com/noxer/worlds/internal/gen"
	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/world"
)

// Generated caves: behind each cave mouth in the country (a point of
// interest, see infra) lies a small cave, carved into its own instance of
// the template wild_cave when the party goes in (gen.Cave). Its creatures
// are wild groups, back a day after being beaten; its chest is taken once.
// Like the camps and ruins, the farther from the start, the tougher.

const (
	caveMap              world.MapID = "wild_cave"
	caveW, caveH                     = 40, 30 // the template's size
	caveEntX, caveEntY               = 20, 27 // its "entrance" spawn
	caveGroups, caveSize             = 3, 3
)

// caveInstance is the instance of wild_cave behind a cave mouth (never 0).
func (e *Explore) caveInstance(p *infra.POILayout) uint64 {
	return seedHash(e.w.Seed, 0x636176, p.S.ID.CX, p.S.ID.CY) | 1 // "cav"
}

// enterCave goes into the cave behind the mouth at p.
func (e *Explore) enterCave(mouth world.Pos) {
	for _, p := range e.nearPOIs(mouth, 4) {
		if p.Kind != infra.POICave {
			continue
		}
		sp, ok := e.w.Spawn(caveMap, "entrance")
		if !ok {
			return
		}
		m := sp.Pos.Map
		m.Instance = e.caveInstance(p)
		if !e.w.Carved(m) {
			e.carveCave(m, e.cavePlan(m))
		}
		e.enterFrom(mouth, sp, m.Instance)
		return
	}
}

// caveTier is how tough the cave the party is in is, by where its mouth is.
func (e *Explore) caveTier() int {
	if !e.hasBack {
		return 0
	}
	return e.poiTier(e.back.X, e.back.Y)
}

// cavePlan returns the plan of a cave instance (generated once, kept).
func (e *Explore) cavePlan(m world.MapRef) *gen.CavePlan {
	if e.cave != nil && e.caveRef == m {
		return e.cave
	}
	e.cave, e.caveRef = gen.Cave(m.Instance, caveW, caveH, caveEntX, caveEntY, caveGroups, caveSize), m
	return e.cave
}

// updateCave carves the cave the party is in, if it isn't yet (on going
// in, or after loading a game saved inside), and puts its chest down.
func (e *Explore) updateCave() {
	here := e.party.Leader().Pos.Map
	if here.Template != caveMap || here.Instance == 0 {
		return
	}
	plan := e.cavePlan(here)
	if !e.w.Carved(here) {
		e.carveCave(here, plan)
	}
	key := fmt.Sprintf("cave:%d", here.Instance)
	if e.pickupByKey(key) != nil {
		return
	}
	loot := e.wild.Tiers[e.caveTier()].Cave.Loot
	e.addLoot(&pickup{key: key, pos: world.Pos{Map: here, X: int64(plan.Chest.X), Y: int64(plan.Chest.Y)},
		item: loot.Item, count: 1, coins: loot.Coins, text: "A chest at the back of the cave, left by someone who never came back for it."}, e.tiles.chest)
}

// carveCave gives a cave instance its tiles, drawn like the Greyfell Deep.
func (e *Explore) carveCave(m world.MapRef, plan *gen.CavePlan) {
	t := &e.tiles
	at := func(x, y int64) uint8 { // past the rim it goes on as at it
		return plan.At(int(min(max(x, 0), int64(plan.W)-1)), int(min(max(y, 0), int64(plan.H)-1)))
	}
	rock := func(x, y int64) bool { return at(x, y) == gen.CaveRock }
	top := func(x, y int64) bool { return rock(x, y) && rock(x, y+1) }
	e.w.Carve(m, func(x, y int64, ls *[world.NumLayers]world.Tile) {
		cx, cy := int(x), int(y)
		look := seedHash(m.Instance, x, y)
		*ls = [world.NumLayers]world.Tile{}
		switch at(x, y) {
		case gen.CaveRock:
			if top(x, y) {
				ls[world.LayerGround] = t.caveRock[world.EdgeMask(func(dx, dy int64) bool { return !top(x+dx, y+dy) })]
			} else {
				ls[world.LayerGround] = t.caveFace[boolInt(!rock(x-1, y))+2*boolInt(!rock(x+1, y))+4*int64(look%2)]
			}
		case gen.CaveWater:
			ls[world.LayerGround] = t.caveLake[world.EdgeMask(func(dx, dy int64) bool {
				return !rock(x+dx, y+dy) && at(x+dx, y+dy) != gen.CaveWater
			})]
		default:
			switch {
			case rock(x, y-1):
				ls[world.LayerGround] = t.caveShade
			case look%3 == 0:
				ls[world.LayerGround] = t.caveFloor[look/3%uint64(len(t.caveFloor))]
			default:
				ls[world.LayerGround] = t.caveFloor[0]
			}
			switch plan.At(cx, cy) {
			case gen.CaveStones:
				ls[world.LayerDeco] = t.caveStones
			case gen.CaveRubble:
				ls[world.LayerDeco] = t.caveRubble
			}
		}
	})
}

// caveGroupsHere puts the creatures of the cave the party is in.
func (e *Explore) caveGroupsHere(placed map[string]bool) {
	here := e.party.Leader().Pos.Map
	if here.Template != caveMap || here.Instance == 0 {
		return
	}
	plan := e.cavePlan(here)
	kinds := e.wild.Tiers[e.caveTier()].Cave.Groups
	for i, spots := range plan.Groups {
		key := fmt.Sprintf("cave:%d:%d", here.Instance, i)
		if placed[key] {
			continue
		}
		if _, beaten := e.wildBeaten[key]; beaten {
			continue
		}
		k := kinds[seedHash(here.Instance, int64(i))%uint64(len(kinds))]
		g := wildGroup{key: key}
		for j, kind := range k {
			if j >= len(spots) {
				break
			}
			g.kinds = append(g.kinds, kind)
			g.spots = append(g.spots, world.Pos{Map: here, X: int64(spots[j].X), Y: int64(spots[j].Y)})
		}
		e.placeGroup(g)
		placed[key] = true
	}
}
