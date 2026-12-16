package sim

import (
	"math"
	"testing"
)

func relNear(got, want, tol float64) bool {
	return math.Abs(got-want) <= tol*math.Abs(want)
}

func TestEarthPeriod(t *testing.T) {
	o := Orbit{A: AU, GM: SolarGM}
	days := o.Period() / 86400
	if !relNear(days, 365.256, 1e-4) {
		t.Errorf("Earth period = %.4f days, want 365.256", days)
	}
}

func TestPeriapsisApoapsis(t *testing.T) {
	o := Orbit{A: AU, E: 0.5, ArgPeriapsis: math.Pi / 2, GM: SolarGM}
	x, y := o.Position(0) // mean anomaly 0: periapsis
	if math.Abs(x) > 1e-6*AU || !relNear(y, 0.5*AU, 1e-9) {
		t.Errorf("periapsis at (%g, %g), want (0, %g)", x, y, 0.5*AU)
	}
	x, y = o.Position(Time(o.Period() / 2)) // half a period: apoapsis
	if math.Abs(x) > 1e-5*AU || !relNear(y, -1.5*AU, 1e-6) {
		t.Errorf("apoapsis at (%g, %g), want (0, %g)", x, y, -1.5*AU)
	}
}

func TestCircularOrbitReturns(t *testing.T) {
	// Period of exactly 100 days.
	a := math.Cbrt(SolarGM * math.Pow(100*86400/(2*math.Pi), 2))
	o := Orbit{A: a, MeanAnomaly0: 1, GM: SolarGM}
	x0, y0 := o.Position(0)
	x1, y1 := o.Position(100 * Day)
	if math.Hypot(x1-x0, y1-y0) > 1e-9*a {
		t.Errorf("after one period moved %g m", math.Hypot(x1-x0, y1-y0))
	}
	if r := math.Hypot(x0, y0); !relNear(r, a, 1e-12) {
		t.Errorf("circular radius %g, want %g", r, a)
	}
}

func TestKeplerConvergesAtHighEccentricity(t *testing.T) {
	const ecc = 0.95
	for i := range 1000 {
		m := 2 * math.Pi * float64(i) / 1000
		e := eccentricAnomaly(m, ecc)
		if res := e - ecc*math.Sin(e) - m; math.Abs(res) > 1e-10 {
			t.Fatalf("M = %g: residual %g", m, res)
		}
	}
}
