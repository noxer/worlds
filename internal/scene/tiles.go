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
	caveRock, caveLake     [256]world.Tile // by which neighbours are open, and are dry
	caveFace               [8]world.Tile   // 1: ends at the left, 2: at the right; two looks
	caveFloor              [6]world.Tile   // the plain ones first
	caveShade              world.Tile      // floor right under a wall
	caveRubble, caveStones world.Tile

	ward [2][4]world.Tile // the sea-ward, broken and mended: its 2×2 tiles

	// fog and lights (see fog.go)
	fog     world.Tile
	fogEdge [256]world.Tile // over clear ground, by which neighbours are in fog
	lamp    [2]world.Tile   // cold, lit
	mirror  [2]world.Tile   // "\", "/"
	beacon  [4]world.Tile   // by the way it faces
}

// Tiny Dungeon tiles of the generated pickups and caves.
const (
	chestTile  = 89 // a chest (a camp's, a ruin's, a cave's)
	bundleTile = 91 // a bundle (a fetch job's)
)

// resolveTiles looks the scene's own tiles up. The wards' and the fog's are
// needed only if the world has any, and the caves' only if it has caves.
func (e *Explore) resolveTiles() error {
	ts := e.w.Tilesets()
	var err error
	if e.looks, err = world.NewLooks(ts); err != nil {
		return err
	}
	dg := func(t *world.Tile, i int) {
		if err == nil {
			*t, err = ts.Tile("tinydungeon", i)
		}
	}
	t := &e.tiles
	dg(&t.chest, chestTile)
	dg(&t.bundle, bundleTile)
	dg(&t.caveStones, 42)
	if err != nil {
		return err
	}
	if _, ok := e.w.Spawn(caveMap, "entrance"); ok {
		if err := t.resolveCaves(ts); err != nil {
			return fmt.Errorf("the caves: %w", err)
		}
	}
	if len(e.banks)+len(e.lamps)+len(e.beacons)+len(e.mirrors) > 0 {
		for name, to := range map[string]*world.Tile{"fog": &t.fog,
			"fog lamp": &t.lamp[0], "fog lamp lit": &t.lamp[1], "mirror \\": &t.mirror[0], "mirror /": &t.mirror[1],
			"beacon down": &t.beacon[world.Down], "beacon left": &t.beacon[world.Left],
			"beacon right": &t.beacon[world.Right], "beacon up": &t.beacon[world.Up]} {
			if *to, err = ts.Named("worlds", name); err != nil {
				return fmt.Errorf("the fog: %w", err)
			}
		}
		if t.fogEdge, err = world.EdgeSet(ts, "fog"); err != nil {
			return fmt.Errorf("the fog: %w", err)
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

// resolveCaves looks up the tiles of the generated caves.
func (t *sceneTiles) resolveCaves(ts *world.Tilesets) error {
	var err error
	if t.caveRock, err = world.EdgeSet(ts, "mine top"); err != nil {
		return err
	}
	if t.caveLake, err = world.EdgeSet(ts, "lake"); err != nil {
		return err
	}
	for k := range t.caveFace {
		if t.caveFace[k], err = ts.Named("edges", fmt.Sprintf("mine face %d", k)); err != nil {
			return err
		}
	}
	for k := range t.caveFloor {
		if t.caveFloor[k], err = ts.Named("edges", fmt.Sprintf("dirt %d", k)); err != nil {
			return err
		}
	}
	if t.caveRubble, err = ts.Named("worlds", "rubble"); err != nil {
		return err
	}
	t.caveShade, err = ts.Named("edges", "dirt under wall")
	return err
}
