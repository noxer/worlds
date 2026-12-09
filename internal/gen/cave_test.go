package gen

import (
	"strings"
	"testing"
)

// TestCave: caves are reproducible; every open cell, group spot and the
// chest can be reached from the entrance; the groups don't overlap.
func TestCave(t *testing.T) {
	const w, h, ex, ey = 40, 30, 20, 27
	for seed := uint64(1); seed <= 200; seed++ {
		c := Cave(seed, w, h, ex, ey, 3, 3)
		if d := Cave(seed, w, h, ex, ey, 3, 3); string(d.Cells) != string(c.Cells) || d.Chest != c.Chest {
			t.Fatalf("seed %d: not reproducible", seed)
		}
		seen := make([]bool, w*h)
		open := c.reach(ex, ey, seen)
		if open < w*h/6 {
			t.Errorf("seed %d: only %d open cells", seed, open)
		}
		for i, k := range c.Cells {
			if (k == CaveFloor || k == CaveStones) && !seen[i] {
				t.Fatalf("seed %d: (%d,%d) can't be reached", seed, i%w, i/w)
			}
		}
		if !seen[c.Chest.Y*w+c.Chest.X] {
			t.Fatalf("seed %d: the chest can't be reached", seed)
		}
		if len(c.Groups) < 2 {
			t.Errorf("seed %d: %d groups", seed, len(c.Groups))
		}
		used := map[CavePoint]bool{c.Chest: true}
		for _, g := range c.Groups {
			for _, p := range g {
				if !seen[p.Y*w+p.X] || used[p] {
					t.Fatalf("seed %d: group spot %v", seed, p)
				}
				used[p] = true
			}
		}
		if seed <= 2 {
			t.Log("\n" + c.String())
		}
	}
}

func (c *CavePlan) String() string {
	var b strings.Builder
	for y := range c.H {
		for x := range c.W {
			ch := "#.:%~"[c.At(x, y)]
			if (CavePoint{x, y}) == c.Chest {
				ch = 'C'
			}
			for i, g := range c.Groups {
				for _, p := range g {
					if p.X == x && p.Y == y {
						ch = byte('1' + i)
					}
				}
			}
			b.WriteByte(ch)
		}
		b.WriteByte('\n')
	}
	return b.String()
}
