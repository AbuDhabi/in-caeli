package sim

import (
	"math"
	"testing"
)

func TestUnrestDifficulty(t *testing.T) {
	w, _ := warWorld()
	c := &w.Colonies[0]
	c.Share[JobLifeSupport] = 0
	normal := w.StabilityBreakdown(c)
	for _, tt := range []struct {
		d      Difficulty
		factor float64
	}{{DifficultyLow, 0.5}, {DifficultyHigh, 1.5}} {
		w.Unrest = tt.d
		for i, p := range w.StabilityBreakdown(c) {
			want := normal[i].Value
			if want < 0 && p.Name != "unmet needs" { // living conditions do not depend on it
				want *= tt.factor
			}
			if math.Abs(p.Value-want) > 1e-9 {
				t.Errorf("%s: %s %g, want %g", UnrestNames[tt.d], p.Name, p.Value, want)
			}
		}
	}
}

func TestAlienDifficulty(t *testing.T) {
	declared := func(d Difficulty) int {
		n := 0
		for seed := range uint64(400) {
			w, p := civWorld(7)
			w.Seed, w.rng = seed, nil
			w.Aliens = d
			p.Contact, p.Attitude = Contacted, Hostile
			w.warStep()
			if p.War {
				n++
			}
		}
		return n
	}
	if n := declared(DifficultyLow); n != 0 {
		t.Errorf("passive aliens declared %d wars", n)
	}
	if lo, hi := declared(DifficultyNormal), declared(DifficultyHigh); hi <= lo || lo == 0 {
		t.Errorf("wars declared: %d normal, %d aggressive", lo, hi)
	}

	w, p := warWorld()
	p.Population, p.Relation = 1e9, -100
	w.Aliens = DifficultyHigh
	w.warStep()
	if want := fleetPerBillion * 1.5; math.Abs(p.Reserve-want) > 1e-9 {
		t.Errorf("aggressive reserve %g, want %g", p.Reserve, want)
	}
}
