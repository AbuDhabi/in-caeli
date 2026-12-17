package gen

import (
	"math"
	"testing"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

func TestHomeQualities(t *testing.T) {
	sun := mainSequence(1)
	for q := range NumHomeQualities {
		for seed := range uint64(200) {
			r := newRand(seed, 0, stepPlanets)
			var h *planet
			ps := forceHome(r, &sun, nil, q)
			for i := range ps {
				if ps[i].forced {
					h = &ps[i]
				}
			}
			g := h.mass / (h.radius * h.radius)
			if h.hab < homeHab[q][0] || h.hab > homeHab[q][1] || h.comp != "N₂-O₂" || h.hydro != sim.HydroOceans {
				t.Fatalf("%v seed %d: habitability %d, %s, %v", q, seed, h.hab, h.comp, h.hydro)
			}
			switch q {
			case HomeEarthlike:
				if h.mass < 0.7 || h.mass > 1.5 || h.ocean < 0.5 || h.ocean > 0.8 || h.atm != sim.AtmEarthlike {
					t.Fatalf("earthlike seed %d: %+v", seed, h)
				}
			case HomeMarginal:
				if h.mass < 0.5 || h.mass > 2.5 || h.ocean < 0.2 || h.ocean > 0.5 || (h.atm != sim.AtmThin && h.atm != sim.AtmThick) {
					t.Fatalf("marginal seed %d: %+v", seed, h)
				}
			case HomeHarsh:
				if (h.mass < 1.5 && h.e < 0.2) || h.ocean < 0.05 || h.ocean > 0.2 {
					t.Fatalf("harsh seed %d: g %g, %+v", seed, g, h)
				}
			}
			// Placed where its temperature follows from the star.
			teq := 278 * math.Pow(1-0.3, 0.25) / math.Sqrt(h.a)
			if math.Abs(teq+sim.Greenhouse[h.atm]-h.temperature) > 1e-6*h.temperature {
				t.Fatalf("%v seed %d: %g K at %g AU", q, seed, h.temperature, h.a)
			}
		}
	}
}

func TestSol(t *testing.T) {
	opt := DefaultOptions()
	opt.Sol = true
	w := NewWorld(5, opt)
	if w.Bodies[w.Home].Name != "Earth" || w.Systems[w.HomeSystem()].Name != "Sol" || w.Bodies[0].Name != "Sol" {
		t.Fatalf("home %s in %s", w.Bodies[w.Home].Name, w.Systems[w.HomeSystem()].Name)
	}
	byName := map[string]*sim.Body{}
	for i := range w.Bodies {
		byName[w.Bodies[i].Name] = &w.Bodies[i]
	}
	for _, tt := range []struct{ name, parent string }{
		{"Mars", "Sol"}, {"Moon", "Earth"}, {"Titan", "Saturn"}, {"Kuiper belt", "Sol"}, {"Phobos", "Mars"},
	} {
		b, p := byName[tt.name], byName[tt.parent]
		if b == nil || p == nil || b.Parent != p.ID {
			t.Errorf("%s does not orbit %s", tt.name, tt.parent)
		}
	}
	e := byName["Earth"]
	if math.Abs(e.Orbit.A-sim.AU) > 1e-9*sim.AU || e.Habitability < 85 || len(w.Colonies) != 1 {
		t.Errorf("Earth: a %g m, habitability %d, %d colonies", e.Orbit.A, e.Habitability, len(w.Colonies))
	}
	if byName["Venus"].Atmosphere != sim.AtmCrushing || byName["Titan"].Atmosphere != sim.AtmEarthlike {
		t.Errorf("Venus %v, Titan %v", byName["Venus"].Atmosphere, byName["Titan"].Atmosphere)
	}
}
