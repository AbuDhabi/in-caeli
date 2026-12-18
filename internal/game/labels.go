package game

import "math"

// rect is a screen rectangle in pixels.
type rect struct{ x, y, w, h float64 }

func (a rect) overlaps(b rect) bool {
	return a.x < b.x+b.w && b.x < a.x+a.w && a.y < b.y+b.h && b.y < a.y+a.h
}

// placeLabels decides which labels to show. Candidates come in priority
// order; each is kept if it overlaps no label kept before it.
// ponytail: O(n²) scan; use a grid if label counts reach the thousands.
func placeLabels(rs []rect) []bool {
	keep := make([]bool, len(rs))
	for i, r := range rs {
		keep[i] = true
		for j := range i {
			if keep[j] && r.overlaps(rs[j]) {
				keep[i] = false
				break
			}
		}
	}
	return keep
}

// target is a clickable circle on screen.
type target struct{ x, y, r float64 }

// hitTest returns the index of the target nearest to (x, y) among those
// whose radius plus slop contains the point, or -1 if none does.
func hitTest(ts []target, x, y, slop float64) int {
	best, bestD := -1, math.Inf(1)
	for i, t := range ts {
		d := math.Hypot(x-t.x, y-t.y)
		if d <= t.r+slop && d < bestD {
			best, bestD = i, d
		}
	}
	return best
}

// ring is a clickable annulus on screen: center, middle radius and half
// width, px.
type ring struct{ x, y, r, half float64 }

// ringHit returns the index of the ring whose band, widened by slop on both
// sides, contains (x, y) and whose middle circle is nearest to it, or -1.
func ringHit(rs []ring, x, y, slop float64) int {
	best, bestD := -1, math.Inf(1)
	for i, r := range rs {
		d := math.Abs(math.Hypot(x-r.x, y-r.y) - r.r)
		if d <= r.half+slop && d < bestD {
			best, bestD = i, d
		}
	}
	return best
}
