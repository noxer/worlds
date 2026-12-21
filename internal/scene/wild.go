package scene

import (
	"fmt"
	"sort"

	"github.com/noxer/worlds/internal/entity"
	"github.com/noxer/worlds/internal/geom"
	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/sim"
	"github.com/noxer/worlds/internal/world"
)

// Enemies in the wild: groups out in the open country of the main map,
// away from villages, towns, roads and paths. Where they are follows from
// the world's seed: the main map is divided into cells of wildCell tiles,
// and some cells hold a group, on a spot chosen by the seed. What kind of
// group depends on how far it is from where the game starts: slimes and
// wisps near Brookhaven, bandits further out, then the creatures of the
// deep places, then raiders. A group exists as NPCs only while the party is
// near; one beaten comes back after a day (its cell is remembered, and
// saved, until then). They stand their ground and fight whoever comes in
// sight, like the hand-placed enemies.

const (
	wildCell   = 64                                     // tiles: the grid of possible groups
	wildChance = 4                                      // one cell in this many has a group
	wildReach  = 40                                     // tiles: groups this close to the party are placed
	wildDrop   = 72                                     // tiles: groups further than this are taken away
	wildSafe   = 300                                    // tiles: no groups this close to the start
	wildBack   = sim.MinutesPerDay * sim.TicksPerMinute // ticks until a beaten group is back
)

// wildTier is what the country holds from a distance from the start: the
// wild groups, and the guards and loot of the points of interest, the
// caves and the named beasts (see pois.go, caves.go, jobs.go). All of a
// tier's content is in one place, so no table can fall short.
type wildTier struct {
	from  int64      // tiles from the start
	kinds [][]string // the groups it may hold

	campGuards, ruinGuards []string
	campLoot, ruinLoot     tierLoot
	caveKinds              [][]string // a cave's groups
	caveLoot               tierLoot   // a cave's chest
	beast, beastWhat       string     // a named beast's kind, and the words for it
}

// tierLoot is what a chest holds.
type tierLoot struct {
	coins int
	item  string
}

var wildTiers = []wildTier{
	{
		from: wildSafe, kinds: [][]string{{"slime"}, {"slime", "slime"}, {"wisp"}, {"slime", "wisp"}},
		campGuards: []string{"bandit", "bandit"}, ruinGuards: []string{"wisp", "wisp"},
		campLoot: tierLoot{12, "herb_tonic"}, ruinLoot: tierLoot{15, "smelling_salts"},
		caveKinds: [][]string{{"bat", "bat"}, {"tunnel_rat", "bat"}, {"slime", "slime"}},
		caveLoot:  tierLoot{25, "smelling_salts"},
		beast:     "dread_bat", beastWhat: "a dread bat",
	},
	{
		from: 1500, kinds: [][]string{{"bandit", "bandit"}, {"bandit", "bandit_archer"}, {"wisp", "wisp", "slime"}},
		campGuards: []string{"bandit", "bandit", "bandit_archer"}, ruinGuards: []string{"cave_spider", "wisp"},
		campLoot: tierLoot{20, "herb_tonic"}, ruinLoot: tierLoot{25, "smelling_salts"},
		caveKinds: [][]string{{"tunnel_rat", "tunnel_rat", "bat"}, {"cave_spider", "bat"}, {"bat", "bat", "bat"}},
		caveLoot:  tierLoot{40, "leather_vest"},
		beast:     "dread_bat", beastWhat: "a dread bat",
	},
	{
		from: 4000, kinds: [][]string{{"cave_spider", "cave_spider"}, {"tunnel_rat", "tunnel_rat", "bat"}, {"bandit", "bandit", "bandit_archer"}},
		campGuards: []string{"bandit", "bandit", "bandit_archer"}, ruinGuards: []string{"cave_spider", "cave_spider", "bat"},
		campLoot: tierLoot{30, "antidote"}, ruinLoot: tierLoot{40, "leather_vest"},
		caveKinds: [][]string{{"cave_spider", "cave_spider", "bat"}, {"cave_spider", "tunnel_rat", "tunnel_rat"}},
		caveLoot:  tierLoot{60, "mail_shirt"},
		beast:     "broodmother", beastWhat: "a broodmother spider",
	},
	{
		from: 9000, kinds: [][]string{{"raider", "raider", "raider_archer"}, {"raider", "cave_spider", "cave_spider"}, {"raider", "raider", "raider"}},
		campGuards: []string{"raider", "raider", "raider_archer"}, ruinGuards: []string{"raider", "cave_spider", "cave_spider"},
		campLoot: tierLoot{45, "smelling_salts"}, ruinLoot: tierLoot{60, "mail_shirt"},
		caveKinds: [][]string{{"cave_spider", "cave_spider", "cave_spider"}, {"raider", "cave_spider", "cave_spider"}},
		caveLoot:  tierLoot{90, "mail_shirt"},
		beast:     "ogre", beastWhat: "an ogre",
	},
}

// tierAt is the wild tier at (x, y), by its distance from the start: the
// farthest it is past, or -1 nearer than wildSafe.
func (e *Explore) tierAt(x, y int64) int {
	dx, dy := geom.WrapDelta(e.home.X, x, e.w.W), geom.WrapDelta(e.home.Y, y, e.w.H)
	d := geom.Isqrt(dx*dx + dy*dy)
	tier := -1
	for i, t := range wildTiers {
		if d >= t.from {
			tier = i
		}
	}
	return tier
}

// poiTier is the tier of the places that are there however near the start
// (points of interest, caves, beasts): as tierAt, but the first nearer
// than wildSafe.
func (e *Explore) poiTier(x, y int64) int { return max(e.tierAt(x, y), 0) }

// wildSprites are the enemies' looks.
var wildSprites = map[string]entity.Sprite{
	"slime":         {Sheet: "tinydungeon", Index: 108},
	"wisp":          {Sheet: "tinydungeon", Index: 121},
	"bandit":        {Sheet: "tinydungeon", Index: 111},
	"bandit_archer": {Sheet: "tinydungeon", Index: 86},
	"bat":           {Sheet: "tinydungeon", Index: 120},
	"tunnel_rat":    {Sheet: "tinydungeon", Index: 124},
	"cave_spider":   {Sheet: "tinydungeon", Index: 122},
	"raider":        {Sheet: "tinybattle", Index: 160},
	"raider_archer": {Sheet: "tinybattle", Index: 161},
}

// wildGroup is a group's place in the world.
type wildGroup struct {
	key   string // "<cx>,<cy>": its cell
	spots []world.Pos
	kinds []string
}

// seedSalt separates the scene's random choices from the terrain's and
// infra's. It is "wild" because the wild groups were the first to use it;
// the world and saved games depend on it, so it stays.
const seedSalt = 0x77696c64 // "wild"

// seedHash mixes a seed and values into 64 bits (geom.Hash, salted), for
// the scene's own choices: wild groups, villages, caves, farmers and jobs.
func seedHash(seed uint64, vals ...int64) uint64 { return geom.Hash(seed^seedSalt, vals...) }

// wildAt returns the group of a cell, if it has one.
func (e *Explore) wildAt(cx, cy int64) (wildGroup, bool) {
	h := seedHash(e.w.Seed, cx, cy)
	if h%wildChance != 0 {
		return wildGroup{}, false
	}
	// Its tier, by the distance of the cell's middle from the start.
	tier := e.tierAt(cx*wildCell+wildCell/2, cy*wildCell+wildCell/2)
	if tier < 0 {
		return wildGroup{}, false
	}
	kinds := wildTiers[tier].kinds[(h>>8)%uint64(len(wildTiers[tier].kinds))]
	for k := int64(0); k < 6; k++ {
		hk := seedHash(e.w.Seed, cx, cy, k)
		x := geom.Mod(cx*wildCell+8+int64(hk%(wildCell-16)), e.w.W)
		y := geom.Mod(cy*wildCell+8+int64((hk>>32)%(wildCell-16)), e.w.H)
		if spots, ok := e.wildSpots(x, y, len(kinds)); ok {
			return wildGroup{key: fmt.Sprintf("%d,%d", cx, cy), spots: spots, kinds: kinds}, true
		}
	}
	return wildGroup{}, false
}

// wildSpots finds n free tiles round (x, y) in open country: dry land, off
// the roads and paths, away from settlements and hand-made places.
func (e *Explore) wildSpots(x, y int64, n int) ([]world.Pos, bool) {
	if e.infra != nil {
		for _, s := range e.infra.Near(x, y, 1200, infra.POI) {
			dx, dy := geom.WrapDelta(s.X, x, e.w.W), geom.WrapDelta(s.Y, y, e.w.H)
			if r := s.Radius + 40; dx*dx+dy*dy < r*r {
				return nil, false
			}
		}
		onWay := false
		e.infra.Paint(x-3, y-3, 7, func(int, infra.Network) { onWay = true })
		if onWay {
			return nil, false
		}
	}
	for _, p := range e.w.Patches() {
		dx, dy := geom.WrapDelta(p.X, x, e.w.W), geom.WrapDelta(p.Y, y, e.w.H)
		if dx >= -20 && dx < p.W+20 && dy >= -20 && dy < p.H+20 {
			return nil, false
		}
	}
	at := world.Pos{Map: world.Main, X: x, Y: y}
	var out []world.Pos
	for _, o := range [][2]int64{{0, 0}, {1, 0}, {0, 1}, {-1, 0}, {0, -1}, {1, 1}, {-1, 1}, {1, -1}, {-1, -1}} {
		p, ok := e.w.Offset(at, o[0], o[1])
		if ok && !e.w.Solid(p) && e.w.Terrain(p) == world.Land {
			out = append(out, p)
			if len(out) == n {
				return out, true
			}
		}
	}
	return nil, false
}

// updateWild places the groups near the party and takes away those far
// from it, or beaten.
func (e *Explore) updateWild() {
	if e.combat == nil {
		return
	}
	now := e.clock.Ticks()
	for k, t := range e.wildBeaten {
		if now-t >= wildBack {
			delete(e.wildBeaten, k)
		}
	}
	l := e.party.Leader()
	// Away: beaten, or far from the party.
	placed := map[string]bool{}
	e.removeNPCs(func(n *NPC) bool {
		if n.local {
			if dx, dy, _ := e.w.Delta(l.Pos, n.Pos); !l.Pos.Map.IsMain() || max(geom.Abs(dx), geom.Abs(dy)) > wildDrop {
				return true
			}
		}
		if n.wild != "" && n != e.pendingBattle {
			far := n.Pos.Map != l.Pos.Map
			if !far {
				dx, dy, _ := e.w.Delta(l.Pos, n.Pos)
				far = max(geom.Abs(dx), geom.Abs(dy)) > wildDrop
			}
			if n.defeated || far {
				return true
			}
			placed[n.wild] = true
		}
		return false
	})
	if !l.Pos.Map.IsMain() {
		e.caveGroupsHere(placed)
		return
	}
	// The guards of the camps and ruins near the party.
	for _, p := range e.nearPOIs(l.Pos, wildReach) {
		if g, ok := e.poiGroup(p); ok && !placed[g.key] {
			if _, beaten := e.wildBeaten[g.key]; !beaten {
				e.placeGroup(g)
				placed[g.key] = true
			}
		}
	}
	// Near: the cells round the party.
	c0x, c0y := geom.FloorDiv(l.Pos.X-wildReach, wildCell), geom.FloorDiv(l.Pos.Y-wildReach, wildCell)
	c1x, c1y := geom.FloorDiv(l.Pos.X+wildReach, wildCell), geom.FloorDiv(l.Pos.Y+wildReach, wildCell)
	for cy := c0y; cy <= c1y; cy++ {
		for cx := c0x; cx <= c1x; cx++ {
			g, ok := e.wildAt(geom.Mod(cx, e.w.W/wildCell), geom.Mod(cy, e.w.H/wildCell))
			if !ok || placed[g.key] {
				continue
			}
			if _, beaten := e.wildBeaten[g.key]; beaten {
				continue
			}
			dx, dy, _ := e.w.Delta(l.Pos, g.spots[0])
			if max(geom.Abs(dx), geom.Abs(dy)) > wildReach {
				continue
			}
			e.placeGroup(g)
		}
	}
}

// placeGroup puts a group's enemies on the map.
func (e *Explore) placeGroup(g wildGroup) {
	for k, kind := range g.kinds {
		n := &NPC{enemy: kind, active: true, wild: g.key}
		n.Name = fmt.Sprintf("wild_%s_%d", g.key, k)
		n.Sprite = wildSprites[kind]
		n.Place(g.spots[k], world.Dirs[seedHash(e.w.Seed, int64(k), int64(len(g.key)))%4])
		n.home = g.spots[k]
		n.wait = int(seedHash(e.w.Seed, int64(k), 7) % wanderPause)
		e.npcs = append(e.npcs, n)
	}
}

// Wandering: the members of a group mill about, a step now and then,
// within wanderRadius tiles of their spots.
const (
	wanderRadius = 3
	wanderTicks  = 24  // a step: slower than the party walks
	wanderPause  = 150 // ticks between steps, up to
)

// updateWander moves the wild groups' members about.
func (e *Explore) updateWander() {
	now := e.clock.Ticks()
	for i, n := range e.npcs {
		if n.wild == "" || !n.active || n.defeated {
			continue
		}
		if n.Moving() {
			n.Update()
			continue
		}
		if n.wait > 0 {
			n.wait--
			continue
		}
		h := seedHash(e.w.Seed, now, int64(i))
		n.wait = wanderPause/3 + int(h%wanderPause)
		d := world.Dirs[(h>>16)%4]
		q, ok := e.w.Neighbor(n.Pos, d)
		if !ok {
			continue
		}
		dx, dy, _ := e.w.Delta(n.home, q)
		if max(geom.Abs(dx), geom.Abs(dy)) > wanderRadius || e.w.Solid(q) || e.w.Terrain(q) != world.Land ||
			e.npcAt(q) != nil || e.party.Occupies(q) || e.w.WarpAt(q) != nil {
			n.Facing = d // looks that way instead
			continue
		}
		n.BeginStep(d, q, wanderTicks)
	}
}

// wildBeat remembers a group beaten until it comes back.
func (e *Explore) wildBeat(n *NPC) {
	if e.wildBeaten == nil {
		e.wildBeaten = map[string]int64{}
	}
	e.wildBeaten[n.wild] = e.clock.Ticks()
	e.wildJobs(n.wild)
}

// wildSave returns the groups beaten, for the save (in a stable order).
func (e *Explore) wildSave() map[string]int64 {
	if len(e.wildBeaten) == 0 {
		return nil
	}
	keys := make([]string, 0, len(e.wildBeaten))
	for k := range e.wildBeaten {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make(map[string]int64, len(keys))
	for _, k := range keys {
		out[k] = e.wildBeaten[k]
	}
	return out
}
