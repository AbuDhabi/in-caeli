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
				if h.mass < 0.7 || h.mass > 1.5 || h.water < 0.5 || h.water > 0.8 || h.atm != sim.AtmEarthlike {
					t.Fatalf("earthlike seed %d: %+v", seed, h)
				}
			case HomeMarginal:
				if h.mass < 0.5 || h.mass > 2.5 || h.water < 0.2 || h.water > 0.5 || (h.pressure > 0.65 && h.pressure < 1.8) {
					t.Fatalf("marginal seed %d: %+v", seed, h)
				}
			case HomeHarsh:
				if (h.mass < 1.5 && h.e < 0.2) || h.water < 0.05 || h.water > 0.2 {
					t.Fatalf("harsh seed %d: g %g, %+v", seed, g, h)
				}
			}
			// Placed where its temperature follows from the star.
			if k, _ := sim.SurfaceClimate(sun.Luminosity/(h.a*h.a), h.pressure, 1, 0, h.water, false); math.Abs(k-h.temperature) > 1e-6*k {
				t.Fatalf("%v seed %d: %g K at %g AU", q, seed, h.temperature, h.a)
			}
		}
	}
}

// TestHomeWorlds checks the home world of whole generated worlds.
func TestHomeWorlds(t *testing.T) {
	for q := range NumHomeQualities {
		opt := DefaultOptions()
		opt.Home = q
		for seed := range uint64(200) {
			w := NewWorld(seed, opt)
			if h := w.Bodies[w.Home]; h.Habitability < homeHab[q][0] || h.Habitability > homeHab[q][1] || h.Richness != 1 {
				t.Errorf("%v seed %d: %s has habitability %d, richness %g", q, seed, h.Name, h.Habitability, h.Richness)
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
	// Close to the real ones; Venus and Titan are the odd ones out, with
	// air unlike Earth's.
	for name, k := range map[string]float64{"Earth": 288, "Mars": 212, "Moon": 254, "Europa": 110} {
		if b := byName[name]; math.Abs(b.Temperature-k) > 15 {
			t.Errorf("%s: %.0f K, want about %g", name, b.Temperature, k)
		}
	}
	if e.Richness != 1 {
		t.Errorf("Earth's richness %g", e.Richness)
	}
	if byName["Venus"].Atmosphere != sim.AtmCrushing || byName["Titan"].Atmosphere != sim.AtmEarthlike {
		t.Errorf("Venus %v, Titan %v", byName["Venus"].Atmosphere, byName["Titan"].Atmosphere)
	}
}
