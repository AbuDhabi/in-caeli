package game

import "math"

// Zoom limits of the system map, in meters per pixel: from a few km across
// the screen to many light-years.
const (
	minZoom = 1.0
	maxZoom = 1e16
)

// Zoom limits of the galaxy map, in light-years per pixel: from about
// 1/1000 ly (60 AU) per pixel, so stars 1 ly apart are 1000 px apart, to
// far beyond the largest galaxy.
const (
	minGalaxyZoom = 1e-3
	maxGalaxyZoom = 100
)

// Camera maps world coordinates (m) to screen pixels. World y points up,
// screen y points down.
type Camera struct {
	X, Y   float64 // world point at the viewport center, m
	Zoom   float64 // m per pixel
	CX, CY float64 // screen position of the viewport center, px
	// Min and Max are the zoom limits in world units per pixel; zero means
	// the system map's minZoom and maxZoom.
	Min, Max float64
}

// WorldToScreen converts a world point (m) to screen pixels.
func (c *Camera) WorldToScreen(x, y float64) (sx, sy float64) {
	return (x-c.X)/c.Zoom + c.CX, (c.Y-y)/c.Zoom + c.CY
}

// ScreenToWorld converts screen pixels to a world point (m).
func (c *Camera) ScreenToWorld(sx, sy float64) (x, y float64) {
	return c.X + (sx-c.CX)*c.Zoom, c.Y - (sy-c.CY)*c.Zoom
}

// ZoomAt multiplies the zoom by factor (clamped to the zoom limits) and keeps
// the world point under screen point (sx, sy) fixed.
func (c *Camera) ZoomAt(sx, sy, factor float64) {
	x, y := c.ScreenToWorld(sx, sy)
	lo, hi := c.Min, c.Max
	if lo == 0 {
		lo, hi = minZoom, maxZoom
	}
	c.Zoom = math.Min(math.Max(c.Zoom*factor, lo), hi)
	c.X = x - (sx-c.CX)*c.Zoom
	c.Y = y + (sy-c.CY)*c.Zoom
}

// Pan moves the view by (dx, dy) screen pixels; the world follows the
// pointer, as when dragging.
func (c *Camera) Pan(dx, dy float64) {
	c.X -= dx * c.Zoom
	c.Y += dy * c.Zoom
}
