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
		{ID: 0, Name: "Sun", Kind: KindStar, Parent: NoBody, Mass: SolarMass, Star: &Star{Luminosity: SolarLuminosity}},
		earth,
		{ID: 2, Name: "Mars", Kind: KindRocky, Parent: 0, Mass: 0.107 * EarthMass, Radius: 0.532 * EarthRadius, Richness: 1, Orbit: Orbit{A: 1.524 * AU, GM: SolarGM, MeanAnomaly0: 2}},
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

func TestMoonTripInPlanetFrame(t *testing.T) {
	w := solarWorld()
	w.Bodies = append(w.Bodies, Body{ID: 3, Name: "Moon", Kind: KindRocky, Parent: 1,
		Orbit: Orbit{A: 3.844e8, GM: 3.986e14}})
	w.Surveys = append(w.Surveys, Survey{Level: Observed})
	w.launch(&w.Colonies[0], &w.Classes[1], w.Classes[1].Stats()) // a slow freighter
	s := &w.Ships[0]
	if err := applyNow(w, MoveShip{Ship: s.ID, Target: 3}); err != nil {
		t.Fatal(err)
	}
	tr := s.Trip
	if tr.Frame != 1 {
		t.Errorf("frame %d, want Earth", tr.Frame)
	}
	if days := float64(tr.Arrive-tr.Depart) / float64(Day); days > 10 {
		t.Errorf("Earth to Moon takes %.1f days", days)
	}
	// Halfway, the ship is near Earth, not left behind on Earth's orbit.
	mid := tr.Depart + (tr.Arrive-tr.Depart)/2
	x, y := w.ShipPosition(s, mid)
	ex, ey := w.BodyPosition(1, mid)
	if d := math.Hypot(x-ex, y-ey); d > 4e8 {
		t.Errorf("halfway the ship is %.3g m from Earth", d)
	}
	// It arrives where the Moon is.
	x, y = w.ShipPosition(s, tr.Arrive)
	mx, my := w.BodyPosition(3, tr.Arrive)
	if d := math.Hypot(x-mx, y-my); d > 1e6 {
		t.Errorf("arrives %.3g m from the Moon", d)
	}
	// Planet to planet stays in the system frame.
	if f := w.commonFrame(1, 2); f != NoBody {
		t.Errorf("Earth to Mars frame %d", f)
	}
	if f := w.commonFrame(3, 1); f != 1 {
		t.Errorf("Moon to Earth frame %d", f)
	}
}
