package infra

import "github.com/noxer/worlds/internal/geom"

// Points of interest: the smallest settlements, out in the country, each a
// farm, a bandit camp, a ruin or a cave's mouth. Their layouts are small and fixed in shape,
// placed round the centre; the generator paints them (Marks, Buildings) and
// the game puts in the people, the enemies and the chest (Spots, Chest).

// Kinds of points of interest.
const (
	POIFarm = "farm"
	POICamp = "camp"
	POIRuin = "ruin"
	POICave = "cave" // a cave's mouth in a crag; the cave is generated when entered
)

// Mark is something painted at a point of interest, by what it is:
//
//	field, crop      tilled soil, and soil with a crop on it
//	fence_l, fence, fence_r  a fence along a field (its left end, middle, right end)
//	clearing         bare earth
//	tent, logs, barrel
//	floor_<edge>     old flagstones (edge: the sides that are the floor's border, n/e/s/w)
//	wall             a broken stone wall
//	campfire, column, rubble
//	crag, cave_mouth a rocky outcrop, and the way into the cave in it
type Mark struct {
	X, Y int64 // normalised
	What string
}

// POILayout is a point of interest's layout.
type POILayout struct {
	S         Settlement
	Kind      string
	Buildings []Building // a farm's farmhouse
	Marks     []Mark
	Spots     []Point // where its people (farm) or guards (camp, ruin) stand
	Chest     Point   // camps and ruins
	HasChest  bool
}

// POIOf returns a point of interest's layout (s must be of tier POI).
func (in *Infra) POIOf(s Settlement) *POILayout {
	in.mu.Lock()
	if p, ok := in.pois[s.ID]; ok {
		in.mu.Unlock()
		return p
	}
	in.mu.Unlock()
	p := in.layoutPOI(s)
	in.mu.Lock()
	if len(in.pois) >= siteCacheLimit {
		clear(in.pois)
	}
	in.pois[s.ID] = p
	in.mu.Unlock()
	return p
}

// POIsIn returns the points of interest whose layouts may reach into the
// rectangle (x, y, w, h).
func (in *Infra) POIsIn(x, y, w, h int64) []*POILayout {
	const reach = 16
	var out []*POILayout
	for _, s := range in.InRect(x-reach, y-reach, w+2*reach, h+2*reach, POI) {
		if s.ID.Tier == POI && s.Fixed == "" {
			out = append(out, in.POIOf(s))
		}
	}
	return out
}

func (in *Infra) layoutPOI(s Settlement) *POILayout {
	r := &rng{s: geom.Hash(in.seed^salt, 0x706f69, s.ID.CX, s.ID.CY)} // "poi"
	p := &POILayout{S: s}
	switch k := r.intn(10); {
	case k < 4:
		p.Kind = POIFarm
	case k < 7:
		p.Kind = POICamp
	case k < 9:
		p.Kind = POIRuin
	default:
		p.Kind = POICave
	}
	// Nothing goes on a way (a path may cross) or in water.
	const half = 10
	way := map[Point]bool{}
	in.Paint(s.X-half, s.Y-half, 2*half+1, func(i int, _ Network) {
		way[Point{geom.Mod(s.X-half+int64(i%(2*half+1)), in.w), geom.Mod(s.Y-half+int64(i/(2*half+1)), in.h)}] = true
	})
	at := func(dx, dy int64) Point { return Point{geom.Mod(s.X+dx, in.w), geom.Mod(s.Y+dy, in.h)} }
	ok := func(q Point) bool { return !way[q] && in.elev(q.X, q.Y) >= in.sea+16 }
	mark := func(dx, dy int64, what string) {
		if q := at(dx, dy); ok(q) {
			p.Marks = append(p.Marks, Mark{q.X, q.Y, what})
		}
	}
	spot := func(dx, dy int64) {
		if q := at(dx, dy); ok(q) {
			p.Spots = append(p.Spots, q)
		}
	}
	switch p.Kind {
	case POIFarm:
		// The farmhouse west of the centre, its step on the centre row.
		if hi := in.pickHouse(r); hi >= 0 {
			pf := in.prefabs[hi]
			bx, by := s.X-3-pf.DoorX, s.Y-(pf.H-1)
			clear := true
			for y := by; y < by+pf.H; y++ {
				for x := bx; x < bx+pf.W; x++ {
					clear = clear && ok(Point{geom.Mod(x, in.w), geom.Mod(y, in.h)})
				}
			}
			if clear {
				p.Buildings = append(p.Buildings, Building{Prefab: hi, X: geom.Mod(bx, in.w), Y: geom.Mod(by, in.h)})
			}
		}
		// Two fields east of it, fenced along the top.
		for _, fy := range []int64{-4, 1} {
			for x := int64(1); x <= 6; x++ {
				f := "fence"
				switch x {
				case 1:
					f = "fence_l"
				case 6:
					f = "fence_r"
				}
				mark(x, fy-1, f)
				for y := fy; y < fy+3; y++ {
					if x%2 == 0 {
						mark(x, y, "crop")
					} else {
						mark(x, y, "field")
					}
				}
			}
		}
		mark(-6, 1, "barrel")
		spot(-1, 1) // the farmer
	case POICamp:
		for dy := int64(-3); dy <= 3; dy++ {
			for dx := int64(-3); dx <= 3; dx++ {
				if dx*dx+dy*dy <= 10 {
					mark(dx, dy, "clearing")
				}
			}
		}
		mark(-3, -1, "tent")
		mark(3, -1, "tent")
		mark(0, 3, "tent")
		mark(0, 0, "campfire")
		mark(1, 0, "logs")
		if q := at(0, -3); ok(q) {
			p.Chest, p.HasChest = q, true
		}
		spot(-2, 1)
		spot(2, 1)
		spot(0, -2)
	case POIRuin:
		const n = 3
		for dy := int64(-n); dy <= n; dy++ {
			for dx := int64(-n); dx <= n; dx++ {
				edge := ""
				if dy == -n {
					edge += "n"
				}
				if dx == n {
					edge += "e"
				}
				if dy == n {
					edge += "s"
				}
				if dx == -n {
					edge += "w"
				}
				mark(dx, dy, "floor_"+edge)
			}
		}
		for _, d := range [][2]int64{{-n - 1, -n - 1}, {n + 1, -n - 1}, {-n - 1, n + 1}, {n + 1, n + 1}} {
			mark(d[0], d[1], "column")
		}
		// The old walls round the flagstones, broken in places, and never
		// in the middle of a side: the ways in.
		for k := int64(-n); k <= n; k++ {
			for i, d := range [][2]int64{{k, -n - 1}, {k, n + 1}, {-n - 1, k}, {n + 1, k}} {
				if k != 0 && r.intn(3) > 0 {
					if (k+int64(i)+n)%4 == 0 {
						mark(d[0], d[1], "rubble") // where the wall fell
					} else {
						mark(d[0], d[1], "wall")
					}
				}
			}
		}
		if q := at(0, -1); ok(q) {
			p.Chest, p.HasChest = q, true
		}
		spot(-1, 1)
		spot(1, 1)
		spot(0, 2)
	case POICave:
		// A crag, rounded at the top, its mouth in the middle of the
		// bottom row, opening south onto bare earth. All of it or none:
		// a mouth without its rocks (or a way to it) would look odd.
		var rocks [][2]int64
		for dy := int64(-3); dy <= 0; dy++ {
			for dx := int64(-3); dx <= 3; dx++ {
				if dy == -3 && (dx < -1 || dx > 1) || dy == -2 && (dx < -2 || dx > 2) {
					continue
				}
				rocks = append(rocks, [2]int64{dx, dy})
			}
		}
		fits := ok(at(0, 1)) && ok(at(0, 2))
		for _, d := range rocks {
			fits = fits && ok(at(d[0], d[1]))
		}
		if !fits {
			break // nothing there: no cave
		}
		for _, d := range rocks {
			if d == [2]int64{0, 0} {
				mark(0, 0, "cave_mouth")
			} else {
				mark(d[0], d[1], "crag")
			}
		}
		for dx := int64(-1); dx <= 1; dx++ {
			mark(dx, 1, "clearing")
		}
		mark(0, 2, "clearing")
	}
	return p
}

// pickHouse picks a house prefab by weight, or -1.
func (in *Infra) pickHouse(r *rng) int {
	total := 0
	for _, p := range in.prefabs {
		if p.Kind == "house" {
			total += p.Weight
		}
	}
	if total == 0 {
		return -1
	}
	k := int(r.intn(int64(total)))
	for i, p := range in.prefabs {
		if p.Kind == "house" {
			if k < p.Weight {
				return i
			}
			k -= p.Weight
		}
	}
	return -1
}
