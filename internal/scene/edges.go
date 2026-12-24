package scene

import (
	"fmt"

	"github.com/noxer/worlds/internal/world"
)

// Edge tiles (tools/art/edges.py) come in sets, one tile for each way the
// neighbours can lie: "<set> <mask>", the mask saying which neighbours are
// the other kind of ground. The maps are drawn with them; the game picks
// some itself, where the ground changes: the high water of basins, and the
// edge of the fog.

// floodSets are the sets of ground that floods, with the set that takes
// its place at high water, its neighbours being the same. Where the water
// is shallow then, the ground is a pit or a pool: solid at low water.
// "<set> plain" are more looks for ground with nothing round it.
var floodSets = []struct{ low, high string }{
	{"street", "quay"}, {"flat sand", "sea"}, {"flat surf", "sea"}, {"flat plain", "sea"}, {"paving", "sea"}, {"reef", "sea shallows"},
	{"sunken", "basin deep"}, {"sunken plain", "basin deep"}, {"pit", "basin"},
}

// seaDrop is the open sea's edge towards the shallows.
const seaDrop = "sea drop"

// floodTiles are the tiles of floodSets, read once.
type floodTiles struct {
	set  map[world.Tile]string // low-water tiles: their set at high water
	high map[string][256]world.Tile
}

func (e *Explore) floodTiles() (*floodTiles, error) {
	if e.floods != nil {
		return e.floods, nil
	}
	ts := e.w.Tilesets()
	f := &floodTiles{set: map[world.Tile]string{}, high: map[string][256]world.Tile{}}
	for _, s := range floodSets {
		for m := range 256 { // plain looks count from 0, too
			if t, err := ts.Named("edges", fmt.Sprintf("%s %d", s.low, m)); err == nil {
				f.set[t] = s.high
			}
		}
	}
	for _, name := range []string{"quay", "sea", "sea shallows", "basin deep", "basin", seaDrop} {
		set, err := world.EdgeSet(ts, name)
		if err != nil {
			return nil, err
		}
		f.high[name] = set
	}
	e.floods = f
	return f, nil
}

// highWater returns the tile of a basin's cell p at high water, set being
// its set: with a bank towards the land beside it, though not towards
// walls and rocks, which stand in the water.
func (e *Explore) highWater(p world.Pos, set string) world.Tile {
	ts := e.w.Tilesets()
	at := func(dx, dy int64) (world.Tile, string) {
		n := world.Pos{Map: p.Map, X: p.X + dx, Y: p.Y + dy}
		t := e.w.Tile(n, world.LayerGround)
		for _, b := range e.basins {
			if low, ok := b.low[n]; ok {
				return low, e.floods.set[low]
			}
		}
		return t, ""
	}
	mask := world.EdgeMask(func(dx, dy int64) bool {
		t, floods := at(dx, dy)
		if t.Empty() || floods != "" || ts.Terrain(t) != world.Land || ts.Solid(t) {
			return false
		}
		d := e.w.Tile(world.Pos{Map: p.Map, X: p.X + dx, Y: p.Y + dy}, world.LayerDeco)
		return d.Empty() || !ts.Solid(d) || ts.Get(d.Set()).Name != "edges"
	})
	if mask == 0 && set == "sea" {
		drop := world.EdgeMask(func(dx, dy int64) bool { _, floods := at(dx, dy); return floods == "sea shallows" })
		return e.floods.high[seaDrop][drop]
	}
	return e.floods.high[set][mask]
}
