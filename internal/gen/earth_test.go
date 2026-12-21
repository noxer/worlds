package gen_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/noxer/worlds/assets"
	"github.com/noxer/worlds/internal/content"
	"github.com/noxer/worlds/internal/gen"
	"github.com/noxer/worlds/internal/geom"
	"github.com/noxer/worlds/internal/infra"
	"github.com/noxer/worlds/internal/world"
)

func loadWorld(t testing.TB) *world.World {
	t.Helper()
	c, err := content.Load(assets.FS)
	if err != nil {
		t.Fatal(err)
	}
	return c.World
}

// coastalSample returns the top-left corners of 64x64 tile windows along
// coasts in different parts of the world (found with the elevation
// preview), plus the start area.
func coastalSample(t testing.TB, w *world.World, n int) []world.Pos {
	var out []world.Pos
	out = append(out, world.Pos{Map: world.Main, X: 0, Y: 193760})
	for i := int64(0); len(out) < n && i < 4000; i++ {
		x := gen.Hash(7, i, 0) % uint64(w.W)
		y := gen.Hash(7, i, 1) % uint64(w.H)
		a, _ := w.Preview(int64(x), int64(y))
		b, _ := w.Preview(int64(x)+48, int64(y)+48)
		if (a == world.Land) != (b == world.Land) {
			out = append(out, world.Pos{Map: world.Main, X: int64(x), Y: int64(y)})
		}
	}
	return out
}

// TestCoastRules checks the generated terrain: deep water never touches land
// (not even diagonally), and generated water and land cells come in 2x2
// blocks, so the coastline art always fits.
func TestCoastRules(t *testing.T) {
	w := loadWorld(t)
	at := func(p world.Pos, dx, dy int64) world.Terrain {
		q, _ := w.Offset(p, dx, dy)
		return w.Terrain(q)
	}
	water := 0
	for _, o := range coastalSample(t, w, 12) {
		for y := int64(1); y < 63; y++ {
			for x := int64(1); x < 63; x++ {
				p, _ := w.Offset(o, x, y)
				tr := w.Terrain(p)
				if tr == world.Deep {
					for dy := int64(-1); dy <= 1; dy++ {
						for dx := int64(-1); dx <= 1; dx++ {
							if at(p, dx, dy) == world.Land {
								t.Fatalf("%v: deep water next to land", p)
							}
						}
					}
				}
				if tr.IsWater() {
					water++
				}
				isWater := tr.IsWater()
				inBlock := false
				for _, d := range [4][2]int64{{-1, -1}, {0, -1}, {-1, 0}, {0, 0}} {
					all := true
					for _, c := range [4][2]int64{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
						if at(p, d[0]+c[0], d[1]+c[1]).IsWater() != isWater {
							all = false
						}
					}
					if all {
						inBlock = true
					}
				}
				if !inBlock {
					t.Errorf("%v: %v cell not part of a 2x2 block", p, tr)
				}
			}
		}
	}
	if water < 1000 {
		t.Fatalf("sample has too little water (%d cells)", water)
	}
}

// TestAutotilerFallbacks counts water cells without an exact tile for their
// neighbourhood. A few odd corners are acceptable; more means the cleanup
// rules and the tile set don't match.
func TestAutotilerFallbacks(t *testing.T) {
	w := loadWorld(t)
	before := gen.Fallbacks()
	cells := 0
	for _, o := range coastalSample(t, w, 40) {
		for y := int64(0); y < 64; y += 32 {
			for x := int64(0); x < 64; x += 32 {
				p, _ := w.Offset(o, x, y)
				w.Terrain(p) // generates the chunk
				cells += world.ChunkSize * world.ChunkSize
			}
		}
	}
	n := gen.Fallbacks() - before
	t.Logf("%d fallbacks in about %d cells", n, cells)
	if float64(n) > 0.001*float64(cells) {
		t.Errorf("%d fallbacks in %d cells is too many", n, cells)
	}
}

// TestChunksAreDeterministic regenerates chunks after eviction and compares.
func TestChunksAreDeterministic(t *testing.T) {
	read := func(w *world.World, o world.Pos) []world.Tile {
		var ts []world.Tile
		for y := int64(0); y < 64; y++ {
			for x := int64(0); x < 64; x++ {
				p, _ := w.Offset(o, x, y)
				for l := 0; l < world.NumLayers; l++ {
					ts = append(ts, w.Tile(p, l))
				}
			}
		}
		return ts
	}
	w1, w2 := loadWorld(t), loadWorld(t)
	for _, o := range coastalSample(t, w1, 6) {
		// Generate in different orders: w2 starts from the far corner.
		far, _ := w2.Offset(o, 40, 40)
		w2.Terrain(far)
		a, b := read(w1, o), read(w2, o)
		for i := range a {
			if a[i] != b[i] {
				t.Fatalf("window at %v differs at %d", o, i)
			}
		}
	}
}

// TestPoolIslands checks that pool islands are placed in open sea only,
// keep their shape, and get shores generated around them.
func TestPoolIslands(t *testing.T) {
	w := loadWorld(t)
	found := 0
	for i := int64(0); i < 400 && found < 5; i++ {
		x := int64(gen.Hash(11, i, 0) % uint64(w.W))
		y := int64(gen.Hash(11, i, 1) % uint64(w.H))
		for _, pl := range w.PoolIn(world.Pos{Map: world.Main, X: x, Y: y}) {
			found++
			// The centre is the islet's land, the ring 2 tiles outside its
			// rectangle is water.
			c, _ := w.Offset(pl.Origin, pl.W/2, pl.H/2)
			if w.Terrain(c) != world.Land {
				t.Errorf("%s at %v: centre is %v", pl.Name, pl.Origin, w.Terrain(c))
			}
			for dx := int64(-2); dx < pl.W+2; dx++ {
				for _, dy := range []int64{-2, pl.H + 1} {
					p, _ := w.Offset(pl.Origin, dx, dy)
					if !w.Terrain(p).IsWater() {
						t.Errorf("%s at %v: land at %v next to the islet", pl.Name, pl.Origin, p)
					}
				}
			}
		}
	}
	if found == 0 {
		t.Fatal("no pool islands placed in 400 areas")
	}
}

// TestGenerationSpeed keeps chunk generation fast enough to stream.
func TestGenerationSpeed(t *testing.T) {
	if testing.Short() || raceEnabled {
		t.Skip("timing only: not with -short or the race detector")
	}
	w := loadWorld(t)
	o := world.Pos{Map: world.Main, X: 0, Y: 193760}
	start := time.Now()
	n := 0
	for cy := int64(0); cy < 8; cy++ {
		for cx := int64(0); cx < 8; cx++ {
			p, _ := w.Offset(o, cx*world.ChunkSize, cy*world.ChunkSize)
			w.Terrain(p)
			n++
		}
	}
	per := time.Since(start) / time.Duration(n)
	t.Logf("%v per chunk", per)
	if per > 20*time.Millisecond {
		t.Errorf("generating a chunk takes %v", per)
	}
}

// TestPathsFromBrookhaven: dirt paths leave the town through both gates,
// with Tiny Town's dirt tiles, walkable and connected for at least 60
// tiles away from the gate.
func TestPathsFromBrookhaven(t *testing.T) {
	w := loadWorld(t)
	town, _ := w.PatchOrigin("town")
	dirt := map[world.Tile]bool{}
	for _, i := range []int{12, 13, 14, 24, 25, 26, 36, 37, 38, 39, 40, 41, 42} {
		dirt[w.Tilesets().MustTile("tinytown", i)] = true
	}
	for _, gate := range []struct {
		name string
		x, y int64 // the gate tile in the patch
		dy   int64 // outwards
	}{{"north", 14, 0, -1}, {"south", 14, 19, 1}} {
		g, _ := w.Offset(town, gate.x, gate.y)
		start, _ := w.Offset(g, 0, gate.dy)
		if !dirt[w.Tile(start, world.LayerGround)] {
			t.Errorf("%s gate: no path right outside (tile %v)", gate.name, w.Tile(start, world.LayerGround))
			continue
		}
		// Flood along dirt from the gate.
		seen := map[world.Pos]bool{start: true}
		queue := []world.Pos{start}
		far := int64(0)
		for len(queue) > 0 && far < 60 {
			p := queue[0]
			queue = queue[1:]
			if w.Solid(p) {
				t.Fatalf("%s path: solid dirt at %v", gate.name, p)
			}
			dx, dy, _ := w.Delta(g, p)
			far = max(far, max(geom.Abs(dx), geom.Abs(dy)))
			for _, d := range world.Dirs {
				q, ok := w.Neighbor(p, d)
				if ok && !seen[q] && dirt[w.Tile(q, world.LayerGround)] {
					seen[q] = true
					queue = append(queue, q)
				}
			}
		}
		if far < 60 {
			t.Errorf("%s gate: the path ends %d tiles out", gate.name, far)
		}
	}
}

// nearestVillage returns the layout of the generated village nearest
// Brookhaven.
func nearestVillage(t *testing.T) (*world.World, *infra.Infra, *infra.Site) {
	t.Helper()
	c, err := content.Load(assets.FS)
	if err != nil {
		t.Fatal(err)
	}
	town, _ := c.World.PatchOrigin("town")
	var best *infra.Site
	bestD := int64(-1)
	for _, s := range c.Infra.SitesIn(town.X-6000, town.Y-6000, 12000, 12000) {
		dx, dy, _ := c.World.Delta(town, world.Pos{Map: world.Main, X: s.S.X, Y: s.S.Y})
		if d := dx*dx + dy*dy; bestD < 0 || d < bestD {
			best, bestD = s, d
		}
	}
	if best == nil {
		t.Fatal("no generated village near Brookhaven")
	}
	return c.World, c.Infra, best
}

// TestVillageTiles: in the generated village nearest Brookhaven, every
// house door is locked (solid, with a bump message) and its front step
// can be reached on foot from the square.
func TestVillageTiles(t *testing.T) {
	w, _, site := nearestVillage(t)
	walkable := func(p world.Pos) bool { return !w.Solid(p) && w.Terrain(p) == world.Land }
	// Flood from the square's corner (next to the well) through the village.
	sq := world.Pos{Map: world.Main, X: site.S.X - 2, Y: site.S.Y - 2}
	if !walkable(sq) {
		t.Fatalf("the square at %v is not walkable", sq)
	}
	reach := map[world.Pos]bool{sq: true}
	queue := []world.Pos{sq}
	for len(queue) > 0 && len(reach) < 200000 {
		p := queue[0]
		queue = queue[1:]
		dx, dy, _ := w.Delta(sq, p)
		if max(geom.Abs(dx), geom.Abs(dy)) > site.N {
			continue
		}
		for _, d := range world.Dirs {
			if q, ok := w.Neighbor(p, d); ok && !reach[q] && walkable(q) {
				reach[q] = true
				queue = append(queue, q)
			}
		}
	}
	houses := 0
	roles := map[string]int{}
	for _, b := range site.Buildings {
		pf := w.Prefabs()[b.Prefab]
		for _, o := range pf.Objects {
			if o.Type != "door" {
				continue
			}
			houses++
			door := world.Pos{Map: world.Main, X: b.X + o.Pos.X, Y: b.Y + o.Pos.Y}
			door, _ = w.Normalize(door)
			if !w.Solid(door) {
				t.Errorf("%s at %v: the door is not solid", pf.Name, door)
			}
			want := "house_locked"
			if b.Role != "" {
				want = "village_" + b.Role // the inn's and the shop's open
				roles[b.Role]++
				sign := false
				for _, dx := range []int64{-1, 1} {
					q, _ := w.Offset(door, dx, 1)
					if id, ok := w.Bump(q); ok && id == "village_"+b.Role+"_sign" {
						sign = true
					}
				}
				if !sign {
					t.Errorf("the %s at %v has no signpost", b.Role, door)
				}
			}
			if id, ok := w.Bump(door); !ok || id != want {
				t.Errorf("%s at %v: door bump %q, want %q", pf.Name, door, id, want)
			}
			step, _ := w.Neighbor(door, world.Down)
			if !reach[step] {
				t.Errorf("%s at %v: the front step can't be reached from the square", pf.Name, step)
			}
		}
	}
	if houses < 4 {
		t.Errorf("only %d houses", houses)
	}
	if roles["inn"] != 1 || roles["shop"] != 1 {
		t.Errorf("roles %v, want an inn and a shop", roles)
	}
	if !site.HasBoard {
		t.Error("no notice board")
	} else if id, ok := w.Bump(world.Pos{Map: world.Main, X: site.Board.X, Y: site.Board.Y}); !ok || id != "notice_board" {
		t.Errorf("the notice board's bump: %q", id)
	}
}

// TestRailTiles: along a real rail line, every track tile matches its
// neighbours: it connects exactly to the two track cells next to it.
func TestRailTiles(t *testing.T) {
	c, err := content.Load(assets.FS)
	if err != nil {
		t.Fatal(err)
	}
	w, in := c.World, c.Infra
	rails := map[world.Tile]int{}
	for m := range 16 {
		tile, err := w.Tilesets().Named("worlds", fmt.Sprintf("rail %d", m))
		if err != nil {
			t.Fatal(err)
		}
		rails[tile] = m
	}
	var route *infra.Route
	for _, s := range in.Near(0, 193770, 140000, infra.City) {
		if es := in.Edges(infra.Rail, s); len(es) > 0 {
			route = in.Route(es[0])
			break
		}
	}
	if route == nil {
		t.Fatal("no rail line found")
	}
	ballast, _ := w.Tilesets().Named("worlds", "ballast") // solid in towns
	// Follow the line's first 400 tiles from its start.
	start := route.Points[0]
	isRail := func(p world.Pos) (int, bool) {
		m, ok := rails[w.Tile(p, world.LayerDeco)]
		return m, ok
	}
	p := world.Pos{Map: world.Main, X: start.X, Y: start.Y}
	if _, ok := isRail(p); !ok {
		t.Fatalf("no track at the start of the line %v", p)
	}
	seen := map[world.Pos]bool{p: true}
	for steps := 0; steps < 400; steps++ {
		m, _ := isRail(p)
		var next []world.Pos
		for bit, d := range []world.Dir{world.Up, world.Right, world.Down, world.Left} {
			q, _ := w.Neighbor(p, d)
			_, rail := isRail(q)
			if rail != (m&(1<<bit) != 0) {
				t.Fatalf("track at %v (mask %d) doesn't match its neighbour %v", p, m, q)
			}
			if rail && !seen[q] {
				next = append(next, q)
			}
		}
		if w.Solid(p) && w.Tile(p, world.LayerGround) != ballast {
			t.Fatalf("track at %v is solid off the ballast", p)
		}
		if len(next) == 0 {
			break
		}
		p = next[0]
		seen[p] = true
	}
	if len(seen) < 100 {
		t.Errorf("followed only %d track tiles", len(seen))
	}
}

// TestHarbourPier: a harbour's pier can be walked from the shore to its
// end, and its sea lanes start off the end.
func TestHarbourPier(t *testing.T) {
	c, err := content.Load(assets.FS)
	if err != nil {
		t.Fatal(err)
	}
	w, in := c.World, c.Infra
	for _, s := range in.Near(0, 193770, 40000, infra.Town) {
		p, ok := in.Harbour(s)
		if !ok {
			continue
		}
		pos := func(pt infra.Point) world.Pos { return world.Pos{Map: world.Main, X: pt.X, Y: pt.Y} }
		if w.Solid(pos(p.Root)) || w.Terrain(pos(p.Root)) != world.Land {
			t.Errorf("harbour of %v: the pier's root %v is not walkable land", s.ID, p.Root)
		}
		for _, cell := range p.Cells {
			if w.Solid(pos(cell)) || w.Terrain(pos(cell)) != world.Land {
				t.Errorf("harbour of %v: pier cell %v can't be walked on", s.ID, cell)
			}
		}
		if w.Terrain(pos(p.Tip)) == world.Land {
			t.Errorf("harbour of %v: the tip %v is not on the water", s.ID, p.Tip)
		}
		lanes := in.Edges(infra.SeaLane, s)
		for _, e := range lanes {
			r := in.Route(e)
			if r.Points[0] != p.Tip && r.Points[len(r.Points)-1] != p.Tip {
				t.Errorf("sea lane %v-%v doesn't start at the pier", e.A.ID, e.B.ID)
			}
		}
		return
	}
	t.Fatal("no harbour found")
}

// TestCityTiles: near the centre of a real city, every door is locked with
// a message, and its front tile can be reached on foot from the plaza.
func TestCityTiles(t *testing.T) {
	c, err := content.Load(assets.FS)
	if err != nil {
		t.Fatal(err)
	}
	w, in := c.World, c.Infra
	var plans []*infra.CityPlan
	for _, s := range in.Near(0, 193770, 140000, infra.City) {
		for _, p := range in.CitiesIn(s.X, s.Y, 1, 1) {
			if p.S.ID == s.ID && len(plans) < 2 {
				plans = append(plans, p)
			}
		}
	}
	if len(plans) < 2 {
		t.Fatal("not enough cities")
	}
	for _, plan := range plans {
		checkCityDoors(t, w, plan)
	}
}

func checkCityDoors(t *testing.T, w *world.World, plan *infra.CityPlan) {
	t.Helper()
	s := plan.S
	const half = 80
	walkable := func(p world.Pos) bool { return !w.Solid(p) && w.Terrain(p) == world.Land }
	start := world.Pos{Map: world.Main, X: s.X, Y: s.Y + 10} // on the plaza
	if !walkable(start) {
		t.Fatalf("the plaza at %v is not walkable", start)
	}
	reach := map[world.Pos]bool{start: true}
	queue := []world.Pos{start}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, d := range world.Dirs {
			q, ok := w.Neighbor(p, d)
			if !ok || reach[q] || !walkable(q) {
				continue
			}
			if dx, dy, _ := w.Delta(start, q); geom.Abs(dx) > half+20 || geom.Abs(dy) > half+20 {
				continue
			}
			reach[q] = true
			queue = append(queue, q)
		}
	}
	doors := 0
	for _, b := range plan.Buildings(geom.Mod(s.X-half, w.W), geom.Mod(s.Y-half, w.H), 2*half, 2*half) {
		pf := w.Prefabs()[b.Prefab]
		for _, o := range pf.Objects {
			door, _ := w.Normalize(world.Pos{Map: world.Main, X: b.X + o.Pos.X, Y: b.Y + o.Pos.Y})
			if o.Type != "door" {
				// A sign (the station's timetable): reachable from a side.
				ok := false
				for _, d := range world.Dirs {
					q, _ := w.Neighbor(door, d)
					ok = ok || reach[q]
				}
				if !ok {
					t.Errorf("%s: %s at %v can't be reached from the plaza", pf.Name, o.Name, door)
				}
				continue
			}
			if dx, dy, _ := w.Delta(start, door); geom.Abs(dx) > half || geom.Abs(dy) > half {
				continue
			}
			doors++
			if !w.Solid(door) {
				t.Errorf("%s: door %v is not solid", pf.Name, door)
			}
			if _, ok := w.Bump(door); !ok {
				t.Errorf("%s: door %v has no message", pf.Name, door)
			}
			front, _ := w.Neighbor(door, world.Down)
			if !reach[front] {
				t.Errorf("%s: the front of door %v can't be reached from the plaza", pf.Name, door)
			}
		}
	}
	if doors < 40 {
		t.Errorf("only %d doors near the centre", doors)
	}
}

// TestTrackIntoStation: rail lines end inside the station building, in its
// track bay, and in the city the track can't be walked onto.
func TestTrackIntoStation(t *testing.T) {
	c, err := content.Load(assets.FS)
	if err != nil {
		t.Fatal(err)
	}
	w, in := c.World, c.Infra
	n := 0
	for _, s := range in.Near(0, 193770, 140000, infra.City) {
		for _, e := range in.Edges(infra.Rail, s) {
			r := in.Route(e)
			end := r.Points[0]
			if e.B.ID == s.ID {
				end = r.Points[len(r.Points)-1]
			}
			front, ok := in.StationFront(s)
			if !ok {
				t.Fatalf("%v has no station", s.ID)
			}
			// The buffer stop is inside the building: above its front door
			// row, within its width.
			dx, dy, _ := w.Delta(world.Pos{Map: world.Main, X: front.X, Y: front.Y}, world.Pos{Map: world.Main, X: end.X, Y: end.Y})
			if dy >= 0 || dy < -8 || geom.Abs(dx) > 8 {
				t.Errorf("line %v-%v ends at %v, %d,%d from the station's door", e.A.ID, e.B.ID, end, dx, dy)
			}
			// The last 30 tiles of track (up from the buffer stop): no
			// walking on them, except across roads.
			p := world.Pos{Map: world.Main, X: end.X, Y: end.Y}
			for k := 0; k < 30; k++ {
				if !w.Solid(p) && w.Tile(p, world.LayerGround) == w.Tilesets().MustTile("worlds", 80) {
					t.Errorf("walkable ballast at %v", p)
				}
				q, _ := w.Neighbor(p, world.Up)
				if !isTrack(w, q) {
					break // the line turns off the straight approach
				}
				p = q
			}
			n++
		}
		if n >= 3 {
			break
		}
	}
	if n == 0 {
		t.Fatal("no rail line into a city")
	}
}

func isTrack(w *world.World, p world.Pos) bool {
	d := w.Tile(p, world.LayerDeco)
	return !d.Empty() && w.Tilesets().Get(d.Set()).Name == "worlds" && d.Index() >= 16 && d.Index() < 32
}
