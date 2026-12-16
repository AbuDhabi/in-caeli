package sim

import (
	"math"
	"testing"
)

func TestTick(t *testing.T) {
	var w World
	for range 24 {
		w.Tick()
	}
	if w.Time != 86400 {
		t.Errorf("after 24 ticks Time = %d s, want 86400", w.Time)
	}
}

func TestMoonPosition(t *testing.T) {
	const moonA = 3.844e8 // m
	w := World{Bodies: []Body{
		{ID: 0, Name: "Sun", Parent: NoBody, Mass: SolarMass},
		{ID: 1, Name: "Earth", Parent: 0, Mass: EarthMass, Orbit: Orbit{A: AU, E: 0.0167, GM: SolarGM}},
		{ID: 2, Name: "Moon", Parent: 1, Orbit: Orbit{A: moonA, MeanAnomaly0: 2, GM: G * EarthMass}},
	}}
	for _, tm := range []Time{0, 10 * Day, 200 * Day} {
		ex, ey := w.BodyPosition(1, tm)
		mx, my := w.BodyPosition(2, tm)
		if d := math.Hypot(mx-ex, my-ey); !relNear(d, moonA, 0.01) {
			t.Errorf("t=%v: Moon %g m from Earth, want %g", tm, d, moonA)
		}
		if d := math.Hypot(ex, ey); !relNear(d, AU, 0.02) {
			t.Errorf("t=%v: Earth %g m from Sun", tm, d)
		}
	}
}
