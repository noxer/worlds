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

var (
	caveKinds = [][][]string{
		{{"bat", "bat"}, {"tunnel_rat", "bat"}, {"slime", "slime"}},
		{{"tunnel_rat", "tunnel_rat", "bat"}, {"cave_spider", "bat"}, {"bat", "bat", "bat"}},
		{{"cave_spider", "cave_spider", "bat"}, {"cave_spider", "tunnel_rat", "tunnel_rat"}},
		{{"cave_spider", "cave_spider", "cave_spider"}, {"raider", "cave_spider", "cave_spider"}},
	}
	caveLoot = []struct {
		coins int
		item  string
	}{{25, "smelling_salts"}, {40, "leather_vest"}, {60, "mail_shirt"}, {90, "mail_shirt"}}
)

// caveInstance is the instance of wild_cave behind a cave mouth (never 0).
func (e *Explore) caveInstance(p *infra.POILayout) uint64 {
	return wildHash(e.w.Seed, 0x636176, p.S.ID.CX, p.S.ID.CY) | 1 // "cav"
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
		step, _ := e.w.Neighbor(mouth, world.Down)
		e.back, e.hasBack = step, true
		to := sp.Pos
		to.Map.Instance = e.caveInstance(p)
		if !e.w.Carved(to.Map) {
			e.carveCave(to.Map, e.cavePlan(to.Map))
		}
		e.warp = &world.Warp{To: to, Facing: sp.Facing, HasFacing: sp.HasFacing}
		e.sfx("door")
		e.fade = fadeTicks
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
	img, err := e.w.Tilesets().Tile("tinydungeon", 89)
	if err != nil {
		return
	}
	loot := caveLoot[e.caveTier()]
	pk := &pickup{key: key, pos: world.Pos{Map: here, X: int64(plan.Chest.X), Y: int64(plan.Chest.Y)},
		item: loot.item, count: 1, coins: loot.coins, text: "A chest at the back of the cave, left by someone who never came back for it.", img: img}
	e.pickups = append(e.pickups, pk)
	if !e.story.Flag(takenFlag(pk)) {
		e.w.SetBlocked(pk.pos, true)
	}
}

// carveCave gives a cave instance its tiles, drawn like the Greyfell Deep.
func (e *Explore) carveCave(m world.MapRef, plan *gen.CavePlan) {
	ts := e.w.Tilesets()
	dg := func(i int) world.Tile { t, _ := ts.Tile("tinydungeon", i); return t }
	const rock, face, rubble, floor, floor2, stones = 0, 12, 24, 48, 49, 42
	water, err := ts.Named("worlds", "cave water")
	if err != nil {
		water = dg(floor)
	}
	e.w.Carve(m, func(x, y int64, ls *[world.NumLayers]world.Tile) {
		cx, cy := int(x), int(y)
		*ls = [world.NumLayers]world.Tile{}
		switch plan.At(cx, cy) {
		case gen.CaveRock:
			ls[world.LayerGround] = dg(rock)
			if cy+1 < plan.H && plan.At(cx, cy+1) != gen.CaveRock {
				ls[world.LayerGround] = dg(face)
			}
		case gen.CaveWater:
			ls[world.LayerGround] = water
		default:
			ls[world.LayerGround] = dg(floor)
			if wildHash(m.Instance, x, y)%6 == 0 {
				ls[world.LayerGround] = dg(floor2)
			}
			switch plan.At(cx, cy) {
			case gen.CaveStones:
				ls[world.LayerDeco] = dg(stones)
			case gen.CaveRubble:
				ls[world.LayerDeco] = dg(rubble)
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
	kinds := caveKinds[e.caveTier()]
	for i, spots := range plan.Groups {
		key := fmt.Sprintf("cave:%d:%d", here.Instance, i)
		if placed[key] {
			continue
		}
		if _, beaten := e.wildBeaten[key]; beaten {
			continue
		}
		k := kinds[wildHash(here.Instance, int64(i))%uint64(len(kinds))]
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
