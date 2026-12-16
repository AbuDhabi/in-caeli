package game

import (
	"math"
	"testing"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

func near(got, want, scale float64) bool {
	return math.Abs(got-want) <= 1e-9*scale
}

func TestCameraRoundTrip(t *testing.T) {
	c := Camera{X: 3 * sim.AU, Y: -2 * sim.AU, Zoom: 1e9, CX: 640, CY: 360}
	for _, p := range [][2]float64{{0, 0}, {sim.AU, sim.AU}, {-7e12, 4e11}} {
		sx, sy := c.WorldToScreen(p[0], p[1])
		x, y := c.ScreenToWorld(sx, sy)
		if !near(x, p[0], 1e13) || !near(y, p[1], 1e13) {
			t.Errorf("round trip %v gave (%g, %g)", p, x, y)
		}
	}
}

func TestCameraOrigin(t *testing.T) {
	c := Camera{Zoom: 1e9, CX: 640, CY: 360}
	sx, sy := c.WorldToScreen(0, 1e11)
	if sx != 640 || sy != 260 {
		t.Errorf("world (0, 1e11) at screen (%g, %g), want (640, 260): y must point up", sx, sy)
	}
}

func TestCameraZoomAtKeepsAnchor(t *testing.T) {
	for _, factor := range []float64{0.5, 1.2, 1 / 1.2, 1000} {
		c := Camera{X: sim.AU, Zoom: 1e9, CX: 640, CY: 360}
		sx, sy := 100.0, 600.0
		wx, wy := c.ScreenToWorld(sx, sy)
		c.ZoomAt(sx, sy, factor)
		gx, gy := c.WorldToScreen(wx, wy)
		if !near(gx, sx, 1000) || !near(gy, sy, 1000) {
			t.Errorf("factor %g: anchor moved to (%g, %g), want (%g, %g)", factor, gx, gy, sx, sy)
		}
	}
}

func TestCameraZoomClamped(t *testing.T) {
	c := Camera{Zoom: 2, CX: 50, CY: 50}
	c.ZoomAt(50, 50, 1e-6)
	if c.Zoom != minZoom {
		t.Errorf("Zoom = %g, want %g", c.Zoom, minZoom)
	}
	c.ZoomAt(50, 50, 1e30)
	if c.Zoom != maxZoom {
		t.Errorf("Zoom = %g, want %g", c.Zoom, maxZoom)
	}
	g := Camera{Zoom: 0.4, Min: minGalaxyZoom, Max: maxGalaxyZoom}
	g.ZoomAt(0, 0, 0.5)
	if g.Zoom != 0.2 {
		t.Errorf("galaxy zoom in: %g, want 0.2", g.Zoom)
	}
	g.ZoomAt(0, 0, 1e-9)
	if g.Zoom != minGalaxyZoom {
		t.Errorf("galaxy zoom %g, want %g", g.Zoom, minGalaxyZoom)
	}
}
