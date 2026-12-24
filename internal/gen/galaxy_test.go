package gen

import (
	"bytes"
	"math"
	"math/rand/v2"
	"reflect"
	"slices"
	"testing"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

func TestLayout(t *testing.T) {
	for shape := range sim.NumShapes {
		for d := range sim.NumDensities {
			opt := Options{Systems: 300, Shape: shape, Density: d}
			ps := layout(rand.New(rand.NewPCG(1, galaxyStream)), opt)
			if len(ps) != 300 {
				t.Fatalf("%v %v: %d systems", shape, d, len(ps))
			}
			nn := make([]float64, len(ps))
			for i, p := range ps {
				nn[i] = math.Inf(1)
				for j, q := range ps {
					if i != j {
						nn[i] = min(nn[i], math.Hypot(p[0]-q[0], p[1]-q[1]))
					}
				}
				if nn[i] < minSystemDistance {
					t.Fatalf("%v %v: systems %.2f ly apart", shape, d, nn[i])
				}
			}
			slices.Sort(nn)
			// Clumpy shapes are denser in places; the median stays within a
			// factor of two of the setting.
			if med, want := nn[len(nn)/2], d.Spacing(); med < want/2 || med > want*2 {
				t.Errorf("%v %v: median nearest neighbor %.1f ly, want about %g", shape, d, med, want)
			}
		}
	}
	a, _, _ := galaxy(3, DefaultOptions())
	b, _, _ := galaxy(3, DefaultOptions())
	if !reflect.DeepEqual(a, b) {
		t.Error("same seed, different galaxy")
	}
}

func TestCompanions(t *testing.T) {
	n, close, wide, withPlanets := 0, 0, 0, 0
	const total = 4000
	for i := range total {
		s := GenerateStar(7, i, sim.Era{})
		c, sep := companion(7, i, &s)
		if c == nil {
			continue
		}
		n++
		if s.Stage != sim.MainSequence || c.Mass > s.Mass || c.Mass < 0.08 || sep < 0.05 || sep > 5000 {
			t.Fatalf("system %d: companion %g M☉ at %g AU of a %g M☉ star", i, c.Mass, sep, s.Mass)
		}
		sys := generate(7, i, false, false, sim.RareLife, 0, sim.Era{}, HomeEarthlike)
		for _, p := range sys.planets {
			if (sep < 5 && p.a <= 3*sep) || (sep >= 5 && p.a >= sep/3) {
				t.Fatalf("system %d: planet at %g AU with a companion at %g AU", i, p.a, sep)
			}
		}
		if len(sys.planets) > 0 {
			withPlanets++
		}
		if sep < 5 {
			close++
		} else {
			wide++
		}
	}
	// About 1 in 3 systems; M dwarfs (25%) dominate.
	if share := float64(n) / total; share < 0.22 || share > 0.36 {
		t.Errorf("companion share %.2f", share)
	}
	if close == 0 || wide == 0 || withPlanets == 0 {
		t.Errorf("close %d, wide %d, with planets %d", close, wide, withPlanets)
	}
}

func TestLazySystems(t *testing.T) {
	gen := func(order []sim.SystemID) *sim.World {
		w := NewWorld(4, DefaultOptions())
		for _, id := range order {
			if err := w.EnsureSystem(id); err != nil {
				t.Fatal(err)
			}
		}
		return w
	}
	home := NewWorld(4, DefaultOptions()).HomeSystem()
	var ids []sim.SystemID
	for i := sim.SystemID(0); len(ids) < 2; i++ {
		if i != home {
			ids = append(ids, i)
		}
	}
	a := gen([]sim.SystemID{ids[0], ids[1]})
	b := gen([]sim.SystemID{ids[1], ids[0]})
	for _, id := range ids {
		sa, sb := a.Systems[id], b.Systems[id]
		ba := slices.Clone(a.Bodies[sa.FirstBody : int(sa.FirstBody)+sa.NumBodies])
		bb := slices.Clone(b.Bodies[sb.FirstBody : int(sb.FirstBody)+sb.NumBodies])
		for i := range ba {
			if ba[i].Parent != sim.NoBody {
				ba[i].Parent -= sa.FirstBody
				bb[i].Parent -= sb.FirstBody
			}
			ba[i].ID, bb[i].ID = 0, 0
		}
		if len(ba) == 0 || !reflect.DeepEqual(ba, bb) {
			t.Errorf("system %d differs by generation order", id)
		}
		if a.Bodies[sa.FirstBody].System != id || a.Bodies[sa.FirstBody].Kind != sim.KindStar {
			t.Errorf("system %d: first body is not its star", id)
		}
	}

	var buf bytes.Buffer
	if err := a.Save(&buf); err != nil {
		t.Fatal(err)
	}
	l, err := sim.Load(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(l.Bodies, a.Bodies) || !reflect.DeepEqual(l.Systems, a.Systems) {
		t.Error("save round trip lost generated systems")
	}
}

func TestStartObservation(t *testing.T) {
	w := NewWorld(2, DefaultOptions())
	home := w.HomeSystem()
	if !w.Systems[home].Detected || !w.Systems[home].Visited {
		t.Error("home system not known")
	}
	detected := 0
	for _, s := range w.Systems {
		if s.Detected {
			detected++
		}
	}
	// Bright stars are seen across the map; far red dwarfs are not.
	if detected < len(w.Systems)/3 || detected == len(w.Systems) {
		t.Errorf("%d of %d systems detected at the start", detected, len(w.Systems))
	}
}

func TestFTLToGeneratedSystem(t *testing.T) {
	w := NewWorld(5, DefaultOptions())
	home := w.HomeSystem()
	near, nearD := sim.SystemID(-1), math.Inf(1)
	for _, s := range w.Systems {
		if d := w.SystemDistance(home, s.ID); s.ID != home && d < nearD {
			near, nearD = s.ID, d
		}
	}
	const wayfarer = 2
	if err := w.Apply(sim.AddShipOrder{Colony: 0, Class: wayfarer}); err == nil {
		t.Error("Wayfarer ordered without the warp drive")
	}
	for i := range w.Research.Known {
		w.Research.Known[i] = true
	}
	if err := w.Apply(sim.AddShipOrder{Colony: 0, Class: wayfarer}); err != nil {
		t.Fatal(err)
	}
	w.SurveyAuto.Mode = sim.Manual
	for len(w.Ships) == 0 || w.Ships[len(w.Ships)-1].Class != w.Classes[wayfarer].Name {
		w.Tick()
		if w.Time > 3*sim.Year {
			t.Fatal("Wayfarer not built in 3 years")
		}
	}
	s := &w.Ships[len(w.Ships)-1]
	if s.WarpFuel != 0 || s.Propellant != s.Stats.Propellant {
		t.Errorf("launched with %g t of helium-3 and %g kg of propellant", s.WarpFuel, s.Propellant)
	}
	// Helium-3 comes from a giant; the home system always has one.
	giant := slices.IndexFunc(w.Bodies, func(b sim.Body) bool { return b.System == w.HomeSystem() && b.Kind.IsGiant() })
	if err := w.Apply(sim.MoveShip{Ship: s.ID, Target: sim.BodyID(giant)}); err != nil {
		t.Fatal(err)
	}
	for start := w.Time; w.Ship(s.ID).WarpFuel < s.Stats.WarpFuel; w.Tick() {
		if w.Time > start+5*sim.Year {
			t.Fatal("no helium-3 after 5 years")
		}
	}
	s = w.Ship(s.ID)
	if err := w.Apply(sim.SendToSystem{Ship: s.ID, System: near}); err != nil {
		t.Fatalf("send %.1f ly: %v", nearD, err)
	}
	id := s.ID
	for w.Ship(id).Trip != nil {
		w.Tick()
	}
	if w.SystemOf(w.Ship(id).Body) != near || !w.Systems[near].Visited {
		t.Error("scout did not reach the nearest system")
	}
}
