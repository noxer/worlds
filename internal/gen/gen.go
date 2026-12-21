// Package gen contains the procedural generators of the main map.
//
// Generators must be deterministic across platforms: they use only integer
// hashing of (seed, coordinates), never global randomness, map iteration
// order or floating point that could round differently on different CPUs.
package gen

import (
	"fmt"
	"sort"

	"github.com/noxer/worlds/internal/geom"
	"github.com/noxer/worlds/internal/world"
)

// Hash mixes a seed and coordinates into 64 well-distributed bits (see
// geom.Hash).
func Hash(seed uint64, vals ...int64) uint64 { return geom.Hash(seed, vals...) }

// Constructor creates a generator once tilesets are loaded.
type Constructor func(world.GenInfo) (world.Generator, error)

var registry = map[string]Constructor{
	"grassland": NewGrassland,
	"earth":     NewEarth,
}

// ByName returns a registered generator.
func ByName(name string) (Constructor, error) {
	c, ok := registry[name]
	if !ok {
		names := make([]string, 0, len(registry))
		for n := range registry {
			names = append(names, n)
		}
		sort.Strings(names)
		return nil, fmt.Errorf("unknown generator %q (have %v)", name, names)
	}
	return c, nil
}
