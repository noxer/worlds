package gen

// Generated caves: small dungeons behind the cave mouths in the country.
// A cave is grown by a cellular automaton (random rock, smoothed a few
// times), joined to its entrance, and trimmed to what can be reached from
// it; then come a few pools and fallen stones that never cut a way off, the
// places for its groups of creatures, and its chest, the farthest point
// from the entrance.

// Cave cells.
const (
	CaveRock   = iota // solid rock
	CaveFloor         // walkable floor
	CaveStones        // loose stones on the floor (walkable)
	CaveRubble        // a heap of fallen rock (solid)
	CaveWater         // a pool (deep water)
)

// CavePoint is a cell of a cave.
type CavePoint struct{ X, Y int }

// CavePlan is a generated cave.
type CavePlan struct {
	W, H   int
	Cells  []uint8       // W*H, row by row
	Groups [][]CavePoint // where each group of creatures stands, nearest the entrance first
	Chest  CavePoint
}

// At returns the cell at (x, y); outside is rock.
func (c *CavePlan) At(x, y int) uint8 {
	if x < 0 || y < 0 || x >= c.W || y >= c.H {
		return CaveRock
	}
	return c.Cells[y*c.W+x]
}

// Walkable reports whether a cell can be walked on.
func (c *CavePlan) Walkable(x, y int) bool {
	k := c.At(x, y)
	return k == CaveFloor || k == CaveStones
}

type caveRand struct{ s uint64 }

func (r *caveRand) next() uint64 {
	r.s += 0x9e3779b97f4a7c15
	z := r.s
	z = (z ^ z>>30) * 0xbf58476d1ce4e5b9
	z = (z ^ z>>27) * 0x94d049bb133111eb
	return z ^ z>>31
}

func (r *caveRand) intn(n int) int { return int(r.next() % uint64(n)) }

// Cave grows a cave of w x h cells for a seed, with its entrance at (ex,
// ey) (the cell where the party arrives; the cells below it, to the edge,
// are left as they are for the way out), and room for groups groups of up
// to size creatures each.
func Cave(seed uint64, w, h, ex, ey, groups, size int) *CavePlan {
	r := &caveRand{s: seed}
	for try := 0; ; try++ {
		c := growCave(r, w, h, ex, ey)
		if c.reach(ex, ey, nil) >= w*h/4 || try >= 20 {
			c.decorate(r, ex, ey)
			c.place(ex, ey, groups, size)
			return c
		}
	}
}

func growCave(r *caveRand, w, h, ex, ey int) *CavePlan {
	c := &CavePlan{W: w, H: h, Cells: make([]uint8, w*h)}
	inside := func(x, y int) bool { return x >= 1 && y >= 1 && x < w-1 && y < h-1 }
	for y := range h {
		for x := range w {
			if inside(x, y) && r.intn(100) >= 47 {
				c.Cells[y*w+x] = CaveFloor
			}
		}
	}
	// Smooth: a cell becomes rock among 5 or more rock neighbours, floor
	// among 3 or fewer, and stays as it is among 4.
	for range 4 {
		next := make([]uint8, len(c.Cells))
		for y := range h {
			for x := range w {
				n := 0
				for dy := -1; dy <= 1; dy++ {
					for dx := -1; dx <= 1; dx++ {
						if (dx != 0 || dy != 0) && c.At(x+dx, y+dy) == CaveRock {
							n++
						}
					}
				}
				switch {
				case !inside(x, y) || n >= 5:
				case n <= 3:
					next[y*w+x] = CaveFloor
				default:
					next[y*w+x] = c.Cells[y*w+x]
				}
			}
		}
		c.Cells = next
	}
	// The entrance hall: a few cells round the entrance, and a winding
	// passage up from it into the middle, so the entrance joins the cave.
	for dy := -2; dy <= 0; dy++ {
		for dx := -2; dx <= 2; dx++ {
			if inside(ex+dx, ey+dy) {
				c.Cells[(ey+dy)*w+ex+dx] = CaveFloor
			}
		}
	}
	if inside(ex, ey+1) {
		c.Cells[(ey+1)*w+ex] = CaveFloor // the way out
	}
	x, y := ex, ey
	for y > h/2 {
		switch r.intn(4) {
		case 0:
			x--
		case 1:
			x++
		default:
			y--
		}
		x = max(2, min(w-3, x))
		for dx := 0; dx <= 1; dx++ {
			if inside(x+dx, y) {
				c.Cells[y*w+x+dx] = CaveFloor
			}
		}
	}
	// Only what can be reached stays open.
	seen := make([]bool, w*h)
	c.reach(ex, ey, seen)
	for i := range c.Cells {
		if !seen[i] {
			c.Cells[i] = CaveRock
		}
	}
	return c
}

// reach counts the walkable cells reachable from (x, y), marking them in
// seen (if not nil).
func (c *CavePlan) reach(x, y int, seen []bool) int {
	if seen == nil {
		seen = make([]bool, c.W*c.H)
	}
	if !c.Walkable(x, y) {
		return 0
	}
	stack := []CavePoint{{x, y}}
	seen[y*c.W+x] = true
	n := 0
	for len(stack) > 0 {
		p := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		n++
		for _, d := range [4]CavePoint{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			q := CavePoint{p.X + d.X, p.Y + d.Y}
			if c.Walkable(q.X, q.Y) && !seen[q.Y*c.W+q.X] {
				seen[q.Y*c.W+q.X] = true
				stack = append(stack, q)
			}
		}
	}
	return n
}

// distances returns the steps from (x, y) to every walkable cell (-1:
// unreachable).
func (c *CavePlan) distances(x, y int) []int {
	d := make([]int, c.W*c.H)
	for i := range d {
		d[i] = -1
	}
	d[y*c.W+x] = 0
	queue := []CavePoint{{x, y}}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, s := range [4]CavePoint{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			q := CavePoint{p.X + s.X, p.Y + s.Y}
			if c.Walkable(q.X, q.Y) && d[q.Y*c.W+q.X] < 0 {
				d[q.Y*c.W+q.X] = d[p.Y*c.W+p.X] + 1
				queue = append(queue, q)
			}
		}
	}
	return d
}

// decorate adds pools, fallen rock and loose stones, keeping every open
// cell reachable from the entrance.
func (c *CavePlan) decorate(r *caveRand, ex, ey int) {
	open := c.reach(ex, ey, nil)
	near := func(x, y int) bool { return iabs(x-ex) <= 3 && iabs(y-ey) <= 3 }
	// Try something on a cell; undo it if a way is cut off.
	try := func(cells []CavePoint, k uint8) bool {
		var old []uint8
		for _, p := range cells {
			old = append(old, c.Cells[p.Y*c.W+p.X])
			c.Cells[p.Y*c.W+p.X] = k
		}
		if c.reach(ex, ey, nil) == open-len(cells) {
			open -= len(cells)
			return true
		}
		for i, p := range cells {
			c.Cells[p.Y*c.W+p.X] = old[i]
		}
		return false
	}
	// Pools: a blob grown from a floor cell, a few cells at a time.
	for range 1 + r.intn(2) {
		x, y := 1+r.intn(c.W-2), 1+r.intn(c.H-2)
		if !c.Walkable(x, y) || near(x, y) {
			continue
		}
		blob := []CavePoint{{x, y}}
		for range 4 + r.intn(8) {
			p := blob[r.intn(len(blob))]
			q := []CavePoint{{p.X + 1, p.Y}, {p.X - 1, p.Y}, {p.X, p.Y + 1}, {p.X, p.Y - 1}}[r.intn(4)]
			if c.Walkable(q.X, q.Y) && !near(q.X, q.Y) {
				dup := false
				for _, b := range blob {
					dup = dup || b == q
				}
				if !dup {
					blob = append(blob, q)
				}
			}
		}
		for _, p := range blob {
			try([]CavePoint{p}, CaveWater)
		}
	}
	// Fallen rock against the walls, and loose stones anywhere.
	for y := 1; y < c.H-1; y++ {
		for x := 1; x < c.W-1; x++ {
			if !c.Walkable(x, y) || near(x, y) {
				continue
			}
			rock := 0
			for _, d := range [4]CavePoint{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
				if c.At(x+d.X, y+d.Y) == CaveRock {
					rock++
				}
			}
			switch {
			case rock >= 2 && r.intn(12) == 0:
				try([]CavePoint{{x, y}}, CaveRubble)
			case r.intn(14) == 0:
				c.Cells[y*c.W+x] = CaveStones
			}
		}
	}
}

// place picks the groups' spots and the chest: the chest at the farthest
// cell; groups spread out, none too near the entrance, the chest or each
// other, the deepest guarding the chest.
func (c *CavePlan) place(ex, ey, groups, size int) {
	d := c.distances(ex, ey)
	far, best := CavePoint{ex, ey}, 0
	for i, v := range d {
		if v > best {
			far, best = CavePoint{i % c.W, i / c.W}, v
		}
	}
	c.Chest = far
	taken := map[CavePoint]bool{far: true}
	var centres []CavePoint
	ok := func(p CavePoint, min int) bool {
		for _, q := range centres {
			if iabs(p.X-q.X)+iabs(p.Y-q.Y) < min {
				return false
			}
		}
		return true
	}
	// The cells by distance, deepest first; a group goes on the first that
	// fits, starting with one by the chest.
	order := make([]CavePoint, 0, len(d))
	for i, v := range d {
		if v >= 8 {
			order = append(order, CavePoint{i % c.W, i / c.W})
		}
	}
	sortBy(order, func(p CavePoint) int { return -d[p.Y*c.W+p.X]*1000 - p.Y*c.W - p.X })
	minSep := max(6, best/3)
	for _, p := range order {
		if len(centres) == groups {
			break
		}
		if taken[p] || !ok(p, minSep) || iabs(p.X-far.X)+iabs(p.Y-far.Y) < 2 && len(centres) > 0 {
			continue
		}
		spots := []CavePoint{p}
		for _, s := range [8]CavePoint{{1, 0}, {-1, 0}, {0, 1}, {0, -1}, {1, 1}, {-1, 1}, {1, -1}, {-1, -1}} {
			q := CavePoint{p.X + s.X, p.Y + s.Y}
			if len(spots) < size && c.Walkable(q.X, q.Y) && !taken[q] {
				spots = append(spots, q)
			}
		}
		if len(spots) < size {
			continue
		}
		for _, s := range spots {
			taken[s] = true
		}
		centres = append(centres, p)
		c.Groups = append(c.Groups, spots)
	}
	// Nearest the entrance first.
	sortBy(c.Groups, func(g []CavePoint) int { return d[g[0].Y*c.W+g[0].X] })
}

func iabs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// sortBy sorts s by a key, stably (insertion sort: the lists are short).
func sortBy[T any](s []T, key func(T) int) {
	for i := 1; i < len(s); i++ {
		for j := i; j > 0 && key(s[j]) < key(s[j-1]); j-- {
			s[j], s[j-1] = s[j-1], s[j]
		}
	}
}
