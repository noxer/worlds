package scene

import (
	"fmt"

	"github.com/noxer/worlds/internal/world"
)

// sceneTiles are the tiles the scene puts down itself (generated pickups,
// caves, the sea-ward), looked up once by NewExplore so that a missing one
// fails there instead of quietly leaving a hole later.
type sceneTiles struct {
	chest, bundle world.Tile // generated pickups (see pickup.go)

	// caves (see caves.go), drawn like the Greyfell Deep
	caveRock, caveFace, caveRubble, caveFloor, caveFloor2, caveStones, caveWater world.Tile

	ward [2][4]world.Tile // the sea-ward, broken and mended: its 2×2 tiles

	// fog and lights (see fog.go)
	fog, wisps world.Tile
	lamp       [2]world.Tile // cold, lit
	mirror     [2]world.Tile // "\", "/"
	beacon     [4]world.Tile // by the way it faces
}

// Tiny Dungeon tiles of the generated pickups and caves.
const (
	chestTile  = 89 // a chest (a camp's, a ruin's, a cave's)
	bundleTile = 91 // a bundle (a fetch job's)
)

// resolveTiles looks the scene's own tiles up. The wards' and the fog's are
// needed only if the world has any; a world without the "cave water" tile has
// caves with dry floor instead.
func (e *Explore) resolveTiles() error {
	ts := e.w.Tilesets()
	var err error
	dg := func(t *world.Tile, i int) {
		if err == nil {
			*t, err = ts.Tile("tinydungeon", i)
		}
	}
	t := &e.tiles
	dg(&t.chest, chestTile)
	dg(&t.bundle, bundleTile)
	dg(&t.caveRock, 0)
	dg(&t.caveFace, 12)
	dg(&t.caveRubble, 24)
	dg(&t.caveStones, 42)
	dg(&t.caveFloor, 48)
	dg(&t.caveFloor2, 49)
	if err != nil {
		return err
	}
	if t.caveWater, err = ts.Named("worlds", "cave water"); err != nil {
		t.caveWater = t.caveFloor
	}
	if len(e.banks)+len(e.lamps)+len(e.beacons)+len(e.mirrors) > 0 {
		for name, to := range map[string]*world.Tile{"fog": &t.fog, "fog wisps": &t.wisps,
			"fog lamp": &t.lamp[0], "fog lamp lit": &t.lamp[1], "mirror \\": &t.mirror[0], "mirror /": &t.mirror[1],
			"beacon down": &t.beacon[world.Down], "beacon left": &t.beacon[world.Left],
			"beacon right": &t.beacon[world.Right], "beacon up": &t.beacon[world.Up]} {
			if *to, err = ts.Named("worlds", name); err != nil {
				return fmt.Errorf("the fog: %w", err)
			}
		}
	}
	if len(e.wards) == 0 {
		return nil
	}
	for k, name := range []string{"ward broken", "ward mended"} {
		top, err := ts.Named("worlds", name)
		if err != nil {
			return fmt.Errorf("the sea-ward: %w", err)
		}
		for i, d := range []int{0, 1, 16, 17} {
			if t.ward[k][i], err = ts.Tile("worlds", top.Index()+d); err != nil {
				return fmt.Errorf("the sea-ward: %w", err)
			}
		}
	}
	return nil
}
