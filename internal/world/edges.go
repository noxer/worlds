package world

import "fmt"

// Edge tiles (tools/art/edges.py) come in sets, one tile for each way the
// neighbours can lie: "<set> <mask>", the mask saying which neighbours are
// the other kind of ground.

// edgeSteps are the eight neighbours, in the order of the mask's bits.
var edgeSteps = [8][2]int64{{0, -1}, {1, -1}, {1, 0}, {1, 1}, {0, 1}, {-1, 1}, {-1, 0}, {-1, -1}}

// EdgeMask returns the mask of the neighbours that are the other kind. A
// corner only counts if neither side next to it does.
func EdgeMask(other func(dx, dy int64) bool) int {
	m := 0
	for i, d := range edgeSteps {
		if other(d[0], d[1]) {
			m |= 1 << i
		}
	}
	return edgeCanon(m)
}

// edgeCanon drops the corners of a mask that a side next to them hides.
func edgeCanon(m int) int {
	for i := 1; i < 8; i += 2 {
		if m&(1<<(i-1)|1<<((i+1)%8)) != 0 {
			m &^= 1 << i
		}
	}
	return m
}

// EdgeSet returns a set's tiles by mask; those of masks that can't be are
// empty.
func EdgeSet(ts *Tilesets, name string) ([256]Tile, error) {
	var out [256]Tile
	for m := range out {
		if edgeCanon(m) != m {
			continue
		}
		t, err := ts.Named("edges", fmt.Sprintf("%s %d", name, m))
		if err != nil {
			return out, err
		}
		out[m] = t
	}
	return out, nil
}
