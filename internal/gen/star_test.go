package gen

import (
	"math"
	"testing"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

func relNear(got, want, tol float64) bool {
	return math.Abs(got-want) <= tol*math.Abs(want)
}

func TestSunLikeStar(t *testing.T) {
	s := mainSequence(1.0)
	if s.Class != sim.ClassG || s.Subclass != 2 {
		t.Errorf("class %v%d, want G2", s.Class, s.Subclass)
	}
	for _, c := range []struct {
		name      string
		got, want float64
	}{
		{"L", s.Luminosity, 1}, {"T", s.Temperature, 5772}, {"R", s.Radius, 1}, {"lifetime", s.Lifetime, 10},
	} {
		if !relNear(c.got, c.want, 1e-6) {
			t.Errorf("%s = %g, want %g", c.name, c.got, c.want)
		}
	}
}

func TestStarShares(t *testing.T) {
	const n = 10000
	var stages [6]int
	var ms [7]int
	nMS := 0
	for i := range n {
		s := GenerateStar(42, i)
		stages[s.Stage]++
		if s.Stage != sim.MainSequence {
			continue
		}
		nMS++
		ms[s.Class]++
		if c := classFromMass(s.Mass); c != s.Class {
			t.Errorf("star %d: mass %g gives class %v, temperature %g gives %v", i, s.Mass, c, s.Temperature, s.Class)
		}
		if s.Age <= 0 || s.Age > s.Lifetime || s.Age > 12 {
			t.Errorf("star %d: age %g Gyr, lifetime %g", i, s.Age, s.Lifetime)
		}
	}
	share := func(c, total int) float64 { return float64(c) / float64(total) }
	for _, c := range []struct {
		name   string
		got    float64
		lo, hi float64
	}{
		{"main sequence", share(stages[sim.MainSequence], n), 0.87, 0.90},
		{"white dwarf", share(stages[sim.WhiteDwarf], n), 0.05, 0.07},
		{"brown dwarf", share(stages[sim.BrownDwarf], n), 0.04, 0.06},
		{"giant", share(stages[sim.Giant], n), 0.002, 0.009},
		{"M of main sequence", share(ms[sim.ClassM], nMS), 0.70, 0.82},
		{"K of main sequence", share(ms[sim.ClassK], nMS), 0.10, 0.16},
		{"G of main sequence", share(ms[sim.ClassG], nMS), 0.055, 0.095},
		{"F of main sequence", share(ms[sim.ClassF], nMS), 0.02, 0.04},
	} {
		if c.got < c.lo || c.got > c.hi {
			t.Errorf("%s share = %.4f, want %g..%g", c.name, c.got, c.lo, c.hi)
		}
	}
}

func TestStarDeterministic(t *testing.T) {
	for i := range 100 {
		if a, b := GenerateStar(7, i), GenerateStar(7, i); a != b {
			t.Fatalf("star %d differs between runs: %+v vs %+v", i, a, b)
		}
	}
	same := 0
	for i := range 100 {
		if GenerateStar(7, i) == GenerateStar(8, i) {
			same++
		}
	}
	if same > 0 {
		t.Errorf("%d of 100 stars equal across seeds", same)
	}
}
