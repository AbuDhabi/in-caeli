package gen

import (
	"bytes"
	"math"
	"reflect"
	"testing"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

// checkSystem tests the invariants of docs/design/galaxy.md on one system.
func checkSystem(t *testing.T, label string, sys *system) {
	t.Helper()
	s := &sys.star
	z := s.zones()
	ps := sys.planets
	for i := range ps {
		p := &ps[i]
		if i+1 < len(ps) && !clearOf(p, &ps[i+1]) {
			t.Errorf("%s: planets %d and %d cross: a=%g e=%g, a=%g e=%g", label, i, i+1, p.a, p.e, ps[i+1].a, ps[i+1].e)
		}
		if s.Stage != sim.MainSequence {
			continue // stage effects move planets out of the formation zones
		}
		if p.a < z.inner || p.a > z.outer {
			t.Errorf("%s: planet %d at %g AU, outside %g..%g", label, i, p.a, z.inner, z.outer)
		}
		if p.kind == sim.KindGasGiant && p.a < z.frost && p.a > 0.1 {
			t.Errorf("%s: gas giant at %g AU inside frost line %g", label, p.a, z.frost)
		}
	}
	for i := range sys.moons {
		m := &sys.moons[i]
		p := &ps[m.parent]
		if lim := hillLimit(p, s.Mass); m.a*(1+m.e) > lim {
			t.Errorf("%s: moon %d at %g AU (e %g) beyond Hill limit %g", label, i, m.a, m.e, lim)
		}
	}
	for _, b := range sys.belts {
		lo, hi := b.a-b.beltWidth/2, b.a+b.beltWidth/2
		for i := range ps {
			if p := &ps[i]; p.a*(1+p.e) >= lo && p.a*(1-p.e) <= hi {
				t.Errorf("%s: %v %g..%g AU crosses planet %d at %g AU", label, b.kind, lo, hi, i, p.a)
			}
		}
	}
}

func TestSystemInvariants(t *testing.T) {
	for i := range 1000 {
		sys := generate(1, i, false, false, sim.RareLife, 0, sim.Era{}, HomeEarthlike)
		checkSystem(t, "system "+sys.star.Class.String(), &sys)
	}
}

func TestHabitableZoneShare(t *testing.T) {
	n, hits := 0, 0
	for i := 0; n < 1000; i++ {
		if s := GenerateStar(3, i, sim.Era{}); s.Stage != sim.MainSequence || s.Class != sim.ClassG {
			continue
		}
		sys := generate(3, i, false, false, sim.RareLife, 0, sim.Era{}, HomeEarthlike)
		n++
		z := sys.star.zones()
		for _, p := range sys.planets {
			if p.a >= z.hzIn && p.a <= z.hzOut {
				hits++
				break
			}
		}
	}
	if share := float64(hits) / float64(n); share < 0.12 || share > 0.28 {
		t.Errorf("G systems with a habitable-zone planet: %.3f, want 0.12..0.28", share)
	}
}

func TestSystemDeterministic(t *testing.T) {
	for i := range 50 {
		a, b := generate(5, i, false, false, sim.RareLife, 0, sim.Era{}, HomeEarthlike), generate(5, i, false, false, sim.RareLife, 0, sim.Era{}, HomeEarthlike)
		if !reflect.DeepEqual(a.bodies(5, i), b.bodies(5, i)) {
			t.Fatalf("system %d differs between runs", i)
		}
	}
	if reflect.DeepEqual(NewWorld(5, DefaultOptions()).Bodies, NewWorld(6, DefaultOptions()).Bodies) {
		t.Error("different seeds give the same home system")
	}
}

func TestHomeSystem(t *testing.T) {
	opt := DefaultOptions()
	opt.Systems = 100
	forcedCount := 0
	for seed := range uint64(100) {
		systems, home, forced := galaxy(seed, opt)
		if forced {
			forcedCount++
		}
		sys := generate(seed, home, true, forced, sim.RareLife, 0, sim.Era{}, HomeEarthlike)
		s := &sys.star
		if !qualifiesAsHome(s, sys.companion, sys.sep) {
			t.Errorf("seed %d: home system does not qualify", seed)
		}
		edge := 0.0
		for _, o := range systems {
			edge = max(edge, math.Hypot(o.X, o.Y))
		}
		if rad := math.Hypot(systems[home].X, systems[home].Y) / edge; !forced && (rad < 1.0/3 || rad > 2.0/3) {
			t.Errorf("seed %d: home at %.2f of the radius", seed, rad)
		}
		if s.Stage != sim.MainSequence || (s.Class != sim.ClassG && s.Class != sim.ClassK) || s.Age < 3 || s.Age > 8 {
			t.Errorf("seed %d: home star %v%d stage %d age %g", seed, s.Class, s.Subclass, s.Stage, s.Age)
		}
		checkSystem(t, "home", &sys)

		w := NewWorld(seed, opt)
		if w.HomeSystem() != sim.SystemID(home) || w.Systems[home].Star.Mass != s.Mass*sim.SolarMass {
			t.Errorf("seed %d: world home system differs", seed)
		}
		if w.Home == sim.NoBody {
			t.Fatalf("seed %d: no home world", seed)
		}
		h := w.Bodies[w.Home]
		if h.Richness != 1 {
			t.Errorf("seed %d: home richness %g", seed, h.Richness)
		}
		z := s.zones()
		a := h.Orbit.A / sim.AU
		mass := h.Mass / sim.EarthMass
		atm := h.Pressure / sim.StandardAtmosphere
		switch {
		case a < z.hzIn || a > z.hzOut:
			t.Errorf("seed %d: home at %g AU, outside habitable zone %g..%g", seed, a, z.hzIn, z.hzOut)
		case mass < 0.7 || mass > 1.5:
			t.Errorf("seed %d: home mass %g M⊕", seed, mass)
		case atm < 0.7 || atm > 1.5 || h.Composition != "N₂-O₂":
			t.Errorf("seed %d: home air %g atm %s", seed, atm, h.Composition)
		case h.Hydrosphere != sim.HydroOceans || h.Water < 0.5 || h.Water > 0.8:
			t.Errorf("seed %d: home oceans %v %g", seed, h.Hydrosphere, h.Water)
		case h.Habitability < 85:
			t.Errorf("seed %d: home habitability %d", seed, h.Habitability)
		case h.Biosphere != 3:
			t.Errorf("seed %d: home biosphere %d", seed, h.Biosphere)
		}
	}
	if forcedCount > 25 { // 100-system galaxies have few G and K stars in the band
		t.Errorf("home star forced in %d of 100 galaxies", forcedCount)
	}
}

// TestSurfaces checks what the climate makes of generated bodies, and their
// richness.
func TestSurfaces(t *testing.T) {
	liquid, habitable := 0, 0
	for i := range 2000 {
		sys := generate(4, i, false, false, sim.RareLife, 0, sim.Era{}, HomeEarthlike)
		bs := sys.bodies(4, i)
		addRichness(4, i, bs, sim.NoBody)
		for _, b := range bs {
			if b.Kind == sim.KindStar {
				continue
			}
			if typ := b.Kind.TypicalRichness(); b.Richness < 0.8*typ || b.Richness > 1.25*typ {
				t.Fatalf("%s: richness %g, typical is %g", b.Name, b.Richness, typ)
			}
			if b.Hydrosphere == sim.HydroOceans {
				if liquid++; b.Temperature < 273 || b.Temperature > 373 || b.Water < 0.05 || b.Pressure < 0.01*sim.StandardAtmosphere {
					t.Fatalf("%s: oceans over %g at %g K, %g Pa", b.Name, b.Water, b.Temperature, b.Pressure)
				}
			}
			if b.Habitability > 0 {
				if habitable++; !b.Kind.IsSolid() || b.Pressure < 0.1*sim.StandardAtmosphere || b.Pressure > 5*sim.StandardAtmosphere {
					t.Fatalf("%s: habitability %d", b.Name, b.Habitability)
				}
			}
		}
	}
	if liquid == 0 || habitable == 0 {
		t.Errorf("%d bodies with oceans, %d habitable", liquid, habitable)
	}
	t.Logf("%d bodies with oceans, %d habitable in 2000 systems", liquid, habitable)
}

func TestGeneratedWorldSaves(t *testing.T) {
	for seed := range uint64(50) {
		w := NewWorld(seed, DefaultOptions())
		var b bytes.Buffer
		if err := w.Save(&b); err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		got, err := sim.Load(&b)
		if err != nil {
			t.Fatalf("seed %d: %v", seed, err)
		}
		if !reflect.DeepEqual(got.Bodies, w.Bodies) || !reflect.DeepEqual(got.Colonies, w.Colonies) {
			t.Fatalf("seed %d: loaded world differs", seed)
		}
	}
}

func TestHomeSystemHasGiant(t *testing.T) {
	for i := 0; i < 300; i++ {
		sys := generate(9, i, true, false, sim.RareLife, 0, sim.Era{}, HomeEarthlike)
		if len(sys.planets) == 0 {
			continue
		}
		giants := 0
		forced := 0
		for j, p := range sys.planets {
			if p.kind.IsGiant() {
				giants++
			}
			if p.forced {
				forced++
			}
			if j > 0 && sys.planets[j-1].a > p.a {
				t.Errorf("i=%d: planets not sorted by a: %v before %v", i, sys.planets[j-1].a, p.a)
			}
		}
		if giants == 0 {
			t.Errorf("i=%d: system has no giant planet", i)
		}
		if forced != 1 {
			t.Errorf("i=%d: %d forced planets, want exactly 1", i, forced)
		}
	}
	noGiant := 0
	for i := 0; i < 300; i++ {
		sys := generate(9, i, false, false, sim.RareLife, 0, sim.Era{}, HomeEarthlike)
		hasGiant := false
		for _, p := range sys.planets {
			if p.kind.IsGiant() {
				hasGiant = true
				break
			}
		}
		if !hasGiant {
			noGiant++
		}
	}
	if noGiant == 0 {
		t.Error("control: every system has a giant anyway, test proves nothing")
	}
}

// TestHomePowered checks that the home world's starting mix of solar,
// renewable and nuclear plants covers its demand, whatever its star, air
// and oceans.
func TestHomePowered(t *testing.T) {
	for q := range NumHomeQualities {
		for seed := range uint64(20) {
			opt := DefaultOptions()
			opt.Home, opt.Sol = q, seed == 0
			w := NewWorld(seed, opt)
			for range 24 {
				w.Tick()
			}
			c := &w.Colonies[0]
			if c.PowerMet() < 1 {
				b := &w.Bodies[c.Body]
				t.Errorf("%v seed %d: %.0f of %.0f MW (starlight %.2f, %.2f atm, ocean %.2f)", q, seed,
					c.PowerSupply, c.PowerDemand, w.Starlight(c.Body), b.Pressure/sim.StandardAtmosphere, b.Water)
			}
		}
	}
}
