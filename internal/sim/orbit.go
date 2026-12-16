package sim

import "math"

// Orbit is a Keplerian orbit in the plane, on rails: position is a pure
// function of time.
type Orbit struct {
	A            float64 // semi-major axis, m; 0 means "at the parent's position"
	E            float64 // eccentricity, 0 <= E < 1
	ArgPeriapsis float64 // argument of periapsis, rad
	MeanAnomaly0 float64 // mean anomaly at Time 0, rad
	GM           float64 // parent's gravitational parameter, m³/s²
}

// Period returns the orbital period in seconds.
func (o Orbit) Period() float64 {
	return 2 * math.Pi * math.Sqrt(o.A*o.A*o.A/o.GM)
}

// Position returns the position relative to the parent at time t, in m.
func (o Orbit) Position(t Time) (x, y float64) {
	if o.A == 0 {
		return 0, 0
	}
	n := 2 * math.Pi / o.Period() // mean motion, rad/s
	m := math.Mod(o.MeanAnomaly0+n*float64(t), 2*math.Pi)
	e := eccentricAnomaly(m, o.E)
	px := o.A * (math.Cos(e) - o.E)
	py := o.A * math.Sqrt(1-o.E*o.E) * math.Sin(e)
	s, c := math.Sincos(o.ArgPeriapsis)
	return px*c - py*s, px*s + py*c
}

// eccentricAnomaly solves Kepler's equation M = E - e·sin(E) for E with
// Newton's method.
func eccentricAnomaly(m, ecc float64) float64 {
	e := m
	for range 10 {
		d := (e - ecc*math.Sin(e) - m) / (1 - ecc*math.Cos(e))
		e -= d
		if math.Abs(d) < 1e-12 {
			break
		}
	}
	return e
}
