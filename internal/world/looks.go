package world

import (
	"fmt"

	"github.com/noxer/worlds/internal/geom"
)

// Looks chooses how the main map's ground is drawn. The map holds plain
// tiles (a cobble, bare earth, a crag, grass), from the generator, prefabs
// and hand-made patches alike; drawn, they join up with what lies beside
// them, across all of those and across chunks, with the tiles of edges.py.
// It is only looks: what a tile is, solid or not, stays with the map's.
type Looks struct {
	kind    map[Tile]groundKind
	cobbles [256]Tile
	earth   [256]Tile
	meadow  [256]Tile
	crag    [256]Tile
	mouth   Tile                  // a crag's dark opening, over the crag
	plain   map[groundKind][]Tile // more looks for ground with nothing round it
	flowers Tile                  // on a meadow
}

type groundKind uint8

const (
	groundOther groundKind = iota
	groundGrass
	groundFlowers
	groundCobbles
	groundEarth
	groundCrag
	groundMouth
	groundShore // the sea's, with its grassy banks
)

// NewLooks looks the tiles up; it returns nil, drawing the map as it is, for
// a world without the tilesets.
func NewLooks(ts *Tilesets) (*Looks, error) {
	if _, ok := ts.byName["edges"]; !ok {
		return nil, nil
	}
	if _, ok := ts.byName["tinytown"]; !ok {
		return nil, nil
	}
	l := &Looks{kind: map[Tile]groundKind{}, plain: map[groundKind][]Tile{}}
	for k, tiles := range map[groundKind][]int{
		groundGrass: {0, 1}, groundFlowers: {2}, groundCobbles: {43},
		groundEarth: {12, 13, 14, 24, 25, 26, 36, 37, 38, 39, 40, 41, 42},
	} {
		for _, i := range tiles {
			t, err := ts.Tile("tinytown", i)
			if err != nil {
				return nil, err
			}
			l.kind[t] = k
		}
	}
	for n, k := range map[string]groundKind{"crag": groundCrag, "cave_mouth": groundMouth} {
		t, err := ts.Named("worlds", n)
		if err != nil {
			return nil, err
		}
		l.kind[t] = k
	}
	var err error
	for name, set := range map[string]*[256]Tile{"cobbles": &l.cobbles, "earth": &l.earth, "meadow": &l.meadow, "crag": &l.crag} {
		if *set, err = EdgeSet(ts, name); err != nil {
			return nil, err
		}
	}
	for name, k := range map[string]groundKind{"earth plain": groundEarth, "meadow plain": groundGrass} {
		for i := range 4 {
			t, err := ts.Named("edges", fmt.Sprintf("%s %d", name, i))
			if err != nil {
				return nil, err
			}
			l.plain[k] = append(l.plain[k], t)
		}
	}
	if l.flowers, err = ts.Named("edges", "meadow flowers"); err != nil {
		return nil, err
	}
	l.mouth, err = ts.Named("edges", "crag mouth")
	return l, err
}

// At returns the tile to draw for a layer at p, and one to draw over it
// (usually empty).
func (l *Looks) At(w *World, p Pos, layer int) (tile, over Tile) {
	t := w.Tile(p, layer)
	if l == nil || p.Map != Main || layer == LayerOverhead || t.Empty() {
		return t, 0
	}
	k := l.kind[t]
	if k == groundOther {
		return t, 0
	}
	beside := func(layer int, is func(groundKind) bool) int {
		return EdgeMask(func(dx, dy int64) bool {
			return is(l.kindOf(w, w.Tile(Pos{Map: p.Map, X: p.X + dx, Y: p.Y + dy}, layer)))
		})
	}
	green := func(k groundKind) bool { return k == groundGrass || k == groundFlowers || k == groundShore }
	look := geom.Hash(0x6c6f6f6b, p.X, p.Y)
	switch k {
	case groundCobbles:
		return l.cobbles[beside(layer, green)], 0
	case groundEarth:
		m := beside(layer, green)
		if m == 0 {
			return l.plain[k][look%4], 0
		}
		return l.earth[m], 0
	case groundCrag, groundMouth:
		rock := l.crag[beside(layer, func(k groundKind) bool { return k != groundCrag && k != groundMouth })]
		if k == groundMouth {
			return rock, l.mouth
		}
		return rock, 0
	}
	// Grass: here and there it stands higher, as a meadow.
	if !w.lush(p) {
		return t, 0
	}
	m := EdgeMask(func(dx, dy int64) bool { return !w.lush(Pos{Map: p.Map, X: p.X + dx, Y: p.Y + dy}) })
	switch {
	case m != 0:
		return l.meadow[m], 0
	case k == groundFlowers:
		return l.flowers, 0
	}
	return l.plain[groundGrass][look%4], 0
}

func (l *Looks) kindOf(w *World, t Tile) groundKind {
	if k, ok := l.kind[t]; ok || t.Empty() {
		return k
	}
	if w.tilesets.Get(t.Set()).Name == "water" {
		return groundShore
	}
	return groundOther
}

// lushCell is the size of the noise's cells: meadows are about this wide.
const lushCell = 16

// lush reports whether the grass at a main-map position is a meadow's.
func (w *World) lush(p Pos) bool {
	p, ok := w.Normalize(p)
	if !ok {
		return false
	}
	// Smooth noise that goes on over the world's seam.
	nx := max(1, w.W/lushCell)
	at := func(i, j int64) int64 { return int64(geom.Hash(0x6c757368, geom.Mod(i, nx), j) % 256) }
	i, j := geom.FloorDiv(p.X, lushCell), geom.FloorDiv(p.Y, lushCell)
	u, v := p.X-i*lushCell, p.Y-j*lushCell
	top := at(i, j)*(lushCell-u) + at(i+1, j)*u
	bottom := at(i, j+1)*(lushCell-u) + at(i+1, j+1)*u
	h := (top*(lushCell-v) + bottom*v) / (lushCell * lushCell)
	// A little roughness, two tiles at a time.
	h += int64(geom.Hash(0x726f7567, geom.FloorDiv(p.X, 2), geom.FloorDiv(p.Y, 2))%24) - 12
	return h > 158
}
