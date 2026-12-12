package world_test

import (
	"testing"

	"github.com/noxer/worlds/internal/world"
	"github.com/noxer/worlds/internal/world/worldtest"
)

// TestCarve: a carved instance has its own tiles (and passability); the
// default instance and others keep the template's; the oldest carvings
// are forgotten.
func TestCarve(t *testing.T) {
	w := worldtest.Load(t, spec())
	floor := w.Tile(pos("hut", 1, 1), world.LayerGround)
	wall := w.Tile(pos("hut", 0, 0), world.LayerGround)
	ref := func(i uint64) world.MapRef { return world.MapRef{Template: "hut", Instance: i} }
	at := func(i uint64, x, y int64) world.Pos { return world.Pos{Map: ref(i), X: x, Y: y} }
	v := w.Version()
	w.Carve(ref(7), func(x, y int64, ls *[world.NumLayers]world.Tile) {
		if x == 0 && y == 1 {
			ls[world.LayerGround] = floor // a way west
		}
		if x == 1 && y == 2 {
			ls[world.LayerGround] = wall
		}
	})
	if !w.Carved(ref(7)) || w.Carved(ref(8)) || w.Version() == v {
		t.Fatal("Carved or Version wrong")
	}
	if w.Solid(at(7, 0, 1)) || !w.Solid(at(7, 1, 2)) || w.Solid(at(7, 1, 1)) {
		t.Error("the carved instance's tiles")
	}
	if !w.Solid(at(0, 0, 1)) || !w.Solid(at(8, 0, 1)) || w.Solid(at(8, 1, 2)) {
		t.Error("other instances changed")
	}
	if w.WarpAt(at(7, 1, 2)) == nil {
		t.Error("the template's warps are gone")
	}
	for i := uint64(100); i < 108; i++ {
		w.Carve(ref(i), func(int64, int64, *[world.NumLayers]world.Tile) {})
	}
	if w.Carved(ref(7)) || !w.Carved(ref(107)) {
		t.Error("the oldest carving isn't forgotten")
	}
	w.Carve(ref(0), func(int64, int64, *[world.NumLayers]world.Tile) {})
	if w.Carved(ref(0)) {
		t.Error("the default instance carved")
	}
}

// TestSetTile: a detail map's tile changes while the game runs, with its
// passability; the main map's don't.
func TestSetTile(t *testing.T) {
	w := worldtest.Load(t, spec())
	floor := w.Tile(pos("hut", 1, 1), world.LayerGround)
	wall := w.Tile(pos("hut", 0, 0), world.LayerGround)
	v := w.Version()
	w.SetTile(pos("hut", 1, 1), world.LayerGround, wall)
	if !w.Solid(pos("hut", 1, 1)) || w.Version() == v {
		t.Error("the tile didn't change")
	}
	w.SetTile(pos("hut", 1, 1), world.LayerGround, floor)
	if w.Solid(pos("hut", 1, 1)) {
		t.Error("the tile didn't change back")
	}
	before := w.Tile(pos("main", 62, 11), world.LayerGround)
	w.SetTile(pos("main", 62, 11), world.LayerGround, wall)
	if w.Tile(pos("main", 62, 11), world.LayerGround) != before {
		t.Error("the main map changed")
	}
}
