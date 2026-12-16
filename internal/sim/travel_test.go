package sim

import (
	"math"
	"testing"
)

// solarWorld has a Sun, Earth at 1 AU (home, with a colony) and Mars at 1.52 AU.
func solarWorld() *World {
	w := testWorld()
	earth := w.Bodies[0]
	earth.ID, earth.Parent = 1, 0
	earth.Orbit = Orbit{A: AU, GM: SolarGM}
	w.Bodies = []Body{
		{ID: 0, Name: "Sun", Kind: KindStar, Parent: NoBody, Mass: SolarMass},
		earth,
		{ID: 2, Name: "Mars", Kind: KindRocky, Parent: 0, Orbit: Orbit{A: 1.524 * AU, GM: SolarGM, MeanAnomaly0: 2}},
	}
	w.Home = 1
	w.Colonies[0].Body = 1
	w.startSurveys()
	w.SurveyAuto.Mode = Manual // tests that need it turn it on
	return w
}

func TestProfile(t *testing.T) {
	d, a := 1e10, 0.01
	dur, dv, _ := profile(d, a, 1e9)
	if !near(dur, 2*math.Sqrt(d/a)) || !near(dv, 2*math.Sqrt(d*a)) {
		t.Errorf("uncapped: %g s, %g m/s", dur, dv)
	}
	// Capped: accelerate to 5 km/s, coast, decelerate.
	dur, dv, v := profile(d, a, 10000)
	ta := 5000 / a
	want := 2*ta + (d-a*ta*ta)/5000
	if !near(dur, want) || dv != 10000 || v != 5000 {
		t.Errorf("capped: %g s (want %g), %g m/s, cruise %g", dur, want, dv, v)
	}
}

func TestTripDistance(t *testing.T) {
	d, a := 1e10, 0.01
	for _, dvCap := range []float64{1e9, 10000} {
		dur, _, v := profile(d, a, dvCap)
		tr := Trip{ToX: d, Arrive: Time(dur), Accel: a, Cruise: v}
		if got := tr.distanceAt(dur / 2); !near(got, d/2) && math.Abs(got-d/2) > 1e-3*d {
			t.Errorf("cap %g: midpoint at %g, want %g", dvCap, got, d/2)
		}
		if tr.distanceAt(0) != 0 || math.Abs(tr.distanceAt(dur)-d) > 1e-6*d {
			t.Errorf("cap %g: ends %g, %g", dvCap, tr.distanceAt(0), tr.distanceAt(dur))
		}
		prev := -1.0
		for i := range 101 {
			x := tr.distanceAt(dur * float64(i) / 100)
			if x < prev {
				t.Fatalf("cap %g: moves backward at %d%%", dvCap, i)
			}
			prev = x
		}
	}
}

func TestTripToMovingTarget(t *testing.T) {
	w := solarWorld()
	w.Classes = StartingClasses()
	c := &w.Colonies[0]
	w.launch(c, &w.Classes[0], w.Classes[0].Stats())
	s := &w.Ships[0]
	full := s.Propellant
	if err := w.Apply(MoveShip{Ship: s.ID, Target: 2}); err != nil {
		t.Fatal(err)
	}
	tr := s.Trip
	tx, ty := w.BodyPosition(2, tr.Arrive)
	length := math.Hypot(tr.ToX-tr.FromX, tr.ToY-tr.FromY)
	if miss := math.Hypot(tx-tr.ToX, ty-tr.ToY); miss > 1e-3*length {
		t.Errorf("misses Mars by %.3g m on a %.3g m trip", miss, length)
	}
	days := float64(tr.Arrive-tr.Depart) / float64(Day)
	if days < 30 || days > 700 {
		t.Errorf("trip to Mars takes %.0f days", days)
	}
	// Half the delta-v, so the burn leaves this much propellant.
	stats := s.Stats
	used := full - s.Propellant
	if want := stats.PropellantFor(0.5*stats.DeltaV(full, 0), full, 0); !near(used, want) {
		t.Errorf("propellant used %g, want %g", used, want)
	}
	for w.Time < tr.Arrive {
		w.Tick()
	}
	if s.Body != 2 || s.Trip != nil {
		t.Errorf("not at Mars: body %d", s.Body)
	}
	sx, sy := w.ShipPosition(s, w.Time)
	mx, my := w.BodyPosition(2, w.Time)
	if sx != mx || sy != my {
		t.Error("ship in orbit is not at the body")
	}
}

func TestTripRefused(t *testing.T) {
	w := solarWorld()
	w.Classes = StartingClasses()
	w.launch(&w.Colonies[0], &w.Classes[0], w.Classes[0].Stats())
	s := &w.Ships[0]
	s.Supplies = 10 * float64(s.Crew) // ten days
	if w.Apply(MoveShip{Ship: s.ID, Target: 2}) == nil {
		t.Error("trip longer than the supplies accepted")
	}
	s.Supplies, s.Propellant = 1e6, 0
	if w.Apply(MoveShip{Ship: s.ID, Target: 2}) == nil {
		t.Error("trip without propellant accepted")
	}
	if w.Apply(MoveShip{Ship: s.ID, Target: 1}) == nil || w.Apply(MoveShip{Ship: 99, Target: 2}) == nil {
		t.Error("bad trip accepted")
	}
}
