package infra

import (
	"sort"
	"sync"

	"github.com/noxer/worlds/internal/geom"
)

// Chart collects the ways to draw on a map of a wide area. Finding routes
// takes a while, so it does that in the background, those nearest the
// middle first, and hands out what it has so far.
type Chart struct {
	in   *Infra
	mu   sync.Mutex
	want chartArea
	asks int // counts up with every Ask
	busy bool
	have map[edgeKey]bool
	ways []*Way
}

type chartArea struct {
	x, y, w, h int64
	nets       []Network
}

// NewChart returns an empty chart.
func (in *Infra) NewChart() *Chart { return &Chart{in: in, have: map[edgeKey]bool{}} }

// Ask wants the ways of the networks that may cross the rectangle of
// tiles. It replaces what was asked for before (what was found stays) and
// returns at once.
func (c *Chart) Ask(x, y, w, h int64, nets ...Network) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.want = chartArea{x, y, w, h, nets}
	c.asks++
	if !c.busy && len(nets) > 0 {
		c.busy = true
		go c.work()
	}
}

// Stop ends the search.
func (c *Chart) Stop() { c.Ask(0, 0, 0, 0) }

// Ways returns the ways found so far; the slice only ever grows.
func (c *Chart) Ways() []*Way {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.ways[:len(c.ways):len(c.ways)]
}

// Done reports whether all that was asked for is found.
func (c *Chart) Done() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return !c.busy
}

func (c *Chart) work() {
	yl := &yielder{}
	for {
		c.mu.Lock()
		a, ask := c.want, c.asks
		c.mu.Unlock()
		c.area(a, ask, yl)
		c.mu.Lock()
		if c.asks == ask {
			c.busy = false
			c.mu.Unlock()
			return
		}
		c.mu.Unlock()
	}
}

// area finds the ways of an area until something else is asked for.
func (c *Chart) area(a chartArea, ask int, yl *yielder) {
	in := c.in
	type cand struct {
		e Edge
		d int64
	}
	for _, n := range a.nets {
		var cands []cand
		for _, e := range in.edgesNear(n, a.x, a.y, a.w, a.h) {
			yl.maybeYield()
			// The box round the straight line, relative to the middle.
			ax, ay := in.delta(a.x+a.w/2, a.y+a.h/2, e.A.X, e.A.Y)
			dx, dy := in.delta(e.A.X, e.A.Y, e.B.X, e.B.Y)
			m := (geom.Abs(dx) + geom.Abs(dy)) / 8
			if min(ax, ax+dx)-m > a.w/2 || max(ax, ax+dx)+m < -a.w/2 ||
				min(ay, ay+dy)-m > a.h/2 || max(ay, ay+dy)+m < -a.h/2 {
				continue
			}
			mx, my := ax+dx/2, ay+dy/2
			cands = append(cands, cand{e, mx*mx + my*my})
		}
		sort.SliceStable(cands, func(i, j int) bool { return cands[i].d < cands[j].d })
		for _, cd := range cands {
			c.mu.Lock()
			stale, had := c.asks != ask, c.have[cd.e.key()]
			c.mu.Unlock()
			if stale {
				return
			}
			if had {
				continue
			}
			yl.maybeYield()
			w := in.way(cd.e, yl)
			c.mu.Lock()
			c.have[cd.e.key()] = true
			if w != nil {
				c.ways = append(c.ways, w)
			}
			c.mu.Unlock()
		}
	}
}
