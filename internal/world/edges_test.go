package world

import "testing"

// TestEdgeMask: corners count only on their own.
func TestEdgeMask(t *testing.T) {
	seen := map[int]bool{}
	for m := range 256 {
		seen[edgeCanon(m)] = true
	}
	if len(seen) != 47 {
		t.Errorf("%d masks, want 47", len(seen))
	}
	if got := EdgeMask(func(dx, dy int64) bool { return dy == -1 }); got != 1 {
		t.Errorf("all along the north: mask %d, want 1", got)
	}
	if got := EdgeMask(func(dx, dy int64) bool { return dx == 1 && dy == 1 }); got != 8 {
		t.Errorf("only the south-east corner: mask %d, want 8", got)
	}
}
