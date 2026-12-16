package game

import (
	"math"
	"testing"

	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

// distToSegments returns the distance from (x, y) to the nearest segment.
func distToSegments(x, y float64, segs [][4]float64) float64 {
	best := math.Inf(1)
	for _, s := range segs {
		dx, dy := s[2]-s[0], s[3]-s[1]
		t := 0.0
		if l2 := dx*dx + dy*dy; l2 > 0 {
			t = max(0, min(1, ((x-s[0])*dx+(y-s[1])*dy)/l2))
		}
		best = min(best, math.Hypot(x-s[0]-t*dx, y-s[1]-t*dy))
	}
	return best
}

func TestCurveSegments(t *testing.T) {
	view := ui.Rect{X: 100, Y: 50, W: 1280, H: 720}
	const a, e = sim.AU, 0.3
	b := a * math.Sqrt(1-e*e)
	tests := []struct {
		name    string
		zoom    float64 // m per px
		focusE  float64 // eccentric anomaly of the point at the view center
		maxSegs int
	}{
		{"whole orbit", a / 200, 0, 400},
		{"zoomed in", 1e6, 1, 100},
		{"zoomed far in", 10, 2.5, 100},
	}
	for _, tt := range tests {
		fx, fy := a*(math.Cos(tt.focusE)-e), b*math.Sin(tt.focusE)
		c := Camera{X: fx, Y: fy, Zoom: tt.zoom, CX: view.X + view.W/2, CY: view.Y + view.H/2}
		at := func(E float64) (float64, float64) {
			return c.WorldToScreen(a*(math.Cos(E)-e), b*math.Sin(E))
		}
		segs := curveSegments(at, view, 0.5)
		if len(segs) == 0 || len(segs) > tt.maxSegs {
			t.Errorf("%s: %d segments, want 1..%d", tt.name, len(segs), tt.maxSegs)
		}
		// Every on-screen point of the true orbit lies near a segment.
		checked := 0
		for i := range 200000 {
			E := tt.focusE + (float64(i)/200000-0.5)*min(2*math.Pi, 1e7*tt.zoom/a)
			x, y := at(E)
			if !view.Contains(x, y) {
				continue
			}
			checked++
			if d := distToSegments(x, y, segs); d > 0.6 {
				t.Errorf("%s: orbit point at E=%g is %.2f px from the drawn line", tt.name, E, d)
				break
			}
		}
		if checked == 0 {
			t.Errorf("%s: no orbit points on screen", tt.name)
		}
		for _, s := range segs {
			for _, v := range s {
				if math.Abs(v) > 1e5 {
					t.Errorf("%s: segment endpoint %g px is far off screen", tt.name, v)
				}
			}
		}
	}
}
