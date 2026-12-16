package game

import (
	"math"

	"github.com/AbuDhabi/in-caeli/internal/ui"
)

const (
	orbitStartSegments = 16 // initial split of the curve before refining
	orbitMaxDepth      = 40 // refinement limit; deep zoom needs about 20
)

// curveSegments approximates the closed curve E -> at(E), E from 0 to 2π,
// by line segments in screen pixels. Inside view the segments stay within
// tol pixels of the curve; parts away from view are left out. A fixed
// number of segments fails when zoomed in: the chord between two samples
// can lie thousands of pixels off the true orbit, and the bodies seem to
// leave their orbits.
//
// Segments are also split until shorter than the view's size, which keeps
// their endpoints near the screen, where float32 drawing is exact enough.
func curveSegments(at func(e float64) (x, y float64), view ui.Rect, tol float64) [][4]float64 {
	var out [][4]float64
	maxLen := view.W + view.H
	var refine func(e0, e1, x0, y0, x1, y1 float64, depth int)
	refine = func(e0, e1, x0, y0, x1, y1 float64, depth int) {
		em := (e0 + e1) / 2
		xm, ym := at(em)
		dev := math.Hypot(xm-(x0+x1)/2, ym-(y0+y1)/2)
		// The arc stays within about dev of the chord through its
		// endpoints and midpoint; twice that is a safe margin.
		margin := 2*dev + tol
		minX, maxX := min(x0, x1, xm)-margin, max(x0, x1, xm)+margin
		minY, maxY := min(y0, y1, ym)-margin, max(y0, y1, ym)+margin
		if maxX < view.X || minX > view.X+view.W || maxY < view.Y || minY > view.Y+view.H {
			return
		}
		if depth >= orbitMaxDepth || (dev <= tol && math.Hypot(x1-x0, y1-y0) <= maxLen) {
			out = append(out, [4]float64{x0, y0, x1, y1})
			return
		}
		refine(e0, em, x0, y0, xm, ym, depth+1)
		refine(em, e1, xm, ym, x1, y1, depth+1)
	}
	x0, y0 := at(0)
	for i := range orbitStartSegments {
		e1 := 2 * math.Pi * float64(i+1) / orbitStartSegments
		x1, y1 := at(e1)
		refine(2*math.Pi*float64(i)/orbitStartSegments, e1, x0, y0, x1, y1, 0)
		x0, y0 = x1, y1
	}
	return out
}
