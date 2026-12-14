package world

import "slices"

// carveKeep is how many carved instances a template keeps.
const carveKeep = 8

// Carve gives one instance of a detail-map template tiles of its own, for
// places generated at run time (caves): fill is called for every cell of
// the template and sets the tiles of its layers, starting from the
// template's. The template's objects (spawns, warps) stay as they are. A
// template keeps a few carved instances; carving another forgets the
// oldest, which then shows the template's tiles until carved again.
// Carving the default instance (0) does nothing.
func (w *World) Carve(m MapRef, fill func(x, y int64, layers *[NumLayers]Tile)) {
	t := w.templates[m.Template]
	if t == nil || m.Instance == 0 {
		return
	}
	if t.carved == nil {
		t.carved = map[uint64]map[[2]int64]*Chunk{}
	}
	if _, ok := t.carved[m.Instance]; ok {
		t.order = slices.DeleteFunc(t.order, func(i uint64) bool { return i == m.Instance })
	} else if len(t.order) >= carveKeep {
		delete(t.carved, t.order[0])
		t.order = t.order[1:]
	}
	cs := map[[2]int64]*Chunk{}
	for key, tc := range t.chunks {
		c := &Chunk{layers: tc.layers}
		for ly := int64(0); ly < ChunkSize; ly++ {
			for lx := int64(0); lx < ChunkSize; lx++ {
				x, y := key[0]*ChunkSize+lx, key[1]*ChunkSize+ly
				if x >= t.src.w || y >= t.src.h {
					continue
				}
				var ls [NumLayers]Tile
				for l := range ls {
					ls[l] = c.layers[l][ly*ChunkSize+lx]
				}
				fill(x, y, &ls)
				for l := range ls {
					c.layers[l][ly*ChunkSize+lx] = ls[l]
				}
			}
		}
		c.computeDerived(w.tilesets)
		cs[key] = c
	}
	t.carved[m.Instance] = cs
	t.order = append(t.order, m.Instance)
	w.version++
}

// Carved reports whether an instance has tiles of its own.
func (w *World) Carved(m MapRef) bool {
	t := w.templates[m.Template]
	return t != nil && m.Instance != 0 && t.carved[m.Instance] != nil
}

// SetTile changes a tile of a detail map while the game runs (a basin
// flooding): of the instance's own tiles if it is carved, otherwise of
// the template, and so of every instance not carved. Main-map tiles and
// positions outside the map are left alone.
func (w *World) SetTile(p Pos, layer int, tile Tile) {
	p, ok := w.Normalize(p)
	if !ok || p.Map.IsMain() {
		return
	}
	c, lx, ly := w.chunk(p)
	if c == nil {
		return
	}
	i := ly*ChunkSize + lx
	if c.layers[layer][i] == tile {
		return
	}
	c.layers[layer][i] = tile
	ts := w.tilesets
	c.solid[i] = ts.Solid(c.layers[LayerGround][i]) || ts.Solid(c.layers[LayerDeco][i]) || c.blocked[i]
	c.terrain[i] = ts.Terrain(c.layers[LayerGround][i])
	w.version++
}
