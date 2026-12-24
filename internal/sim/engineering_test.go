package sim

import (
	"math"
	"strings"
	"testing"
)

// beltWorld is solarWorld with an asteroid belt, body 3, and a manned tug there.
func beltWorld() (*World, *Ship) {
	w := solarWorld()
	w.Bodies = append(w.Bodies, Body{ID: 3, Name: "Belt", Kind: KindAsteroidBelt, Parent: 0, Orbit: Orbit{A: 2.7 * AU, GM: SolarGM},
		Richness: 1})
	w.startSurveys()
	w.launch(&w.Colonies[0], &w.Classes[0], w.Classes[0].Stats())
	s := &w.Ships[0]
	s.Body, s.Stats.Tow, s.Supplies, s.Propellant = 3, true, 1e6, s.Stats.Propellant
	return w, s
}

func TestAsteroidCapture(t *testing.T) {
	w, s := beltWorld()
	if (CaptureAsteroid{Ship: s.ID}).apply(w) == nil {
		t.Fatal("captured without the technology")
	}
	w.learn(TechAsteroidCapture)
	plain, dv, err := w.PlanTrip(s, 2)
	if err != nil {
		t.Fatal(err)
	}
	if err := (CaptureAsteroid{Ship: s.ID}).apply(w); err != nil {
		t.Fatal(err)
	}
	if s.Asteroid != KindAsteroidBelt {
		t.Fatalf("rock from %v", s.Asteroid)
	}
	if (CaptureAsteroid{Ship: s.ID}).apply(w) == nil {
		t.Error("captured a second asteroid")
	}
	slow, dv2, err := w.PlanTrip(s, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !near(slow.Cruise, plain.Cruise/4) || !near(slow.Accel, plain.Accel/16) || math.Abs(dv2/dv-1) > 1e-6 {
		t.Errorf("with a rock: cruise %g, acceleration %g, delta-v %g; without: %g, %g, %g",
			slow.Cruise, slow.Accel, dv2, plain.Cruise, plain.Accel, dv)
	}
	if err := (MoveShip{Ship: s.ID, Target: 2}).apply(w); err != nil {
		t.Fatal(err)
	}
	w.Time = s.Trip.Arrive
	w.moveShips()
	if want := 0.005 / w.Bodies[2].area(); !near(w.Bodies[2].Water, want) || w.Bodies[2].Terraform == nil {
		t.Errorf("water after an asteroid: %g, want %g", w.Bodies[2].Water, want)
	}
	if s.Asteroid != 0 || s.Task.Kind != TaskNone {
		t.Error("the ship still pushes the rock")
	}
	s.Asteroid = KindCometBelt
	w.deliverAsteroid(s)
	if want := 0.025 / w.Bodies[2].area(); !near(w.Bodies[2].Water, want) {
		t.Errorf("water after a comet: %g, want %g", w.Bodies[2].Water, want)
	}
}

// dryWorld has an idle tug at home, a colony with a processor on dry Mars and
// an asteroid belt.
func dryWorld() (*World, *Ship) {
	w, s := beltWorld()
	w.learn(TechAsteroidCapture)
	w.Colonies = append(w.Colonies, Colony{ID: 1, Name: "Mars", Body: 2, Pops: []Pop{{Size: 1e6}}})
	w.Colonies[1].Facilities[Processor] = true
	w.TowingAuto.Mode = Automatic
	s.Body, s.Stats.Survey, s.Stats.Supplies = 1, 0, 1e6
	return w, s
}

func TestTowingAutomation(t *testing.T) {
	w, s := dryWorld()
	arrive := func() {
		w.Time = s.Trip.Arrive
		w.moveShips()
		s.Propellant, s.Supplies = s.Stats.Propellant, 1e6
	}
	w.towingAutomation()
	if s.Trip == nil || s.Trip.Target != 3 {
		t.Fatalf("trip %+v, want one to the belt", s.Trip)
	}
	arrive()
	w.towingAutomation()
	if s.Trip == nil || s.Trip.Target != 2 || s.Asteroid != KindAsteroidBelt {
		t.Fatalf("trip %+v with %v, want one to Mars with a rock", s.Trip, s.Asteroid)
	}
	water := w.Bodies[2].Water
	arrive()
	if got := w.Bodies[2].Water - water; !near(got, 0.005/w.Bodies[2].area()) || s.Asteroid != 0 {
		t.Errorf("brought %g water", got)
	}
	// A comet belt is better, even farther away.
	w.Bodies = append(w.Bodies, Body{ID: 4, Name: "Far belt", Kind: KindCometBelt, Parent: 0, Orbit: Orbit{A: 4 * AU, GM: SolarGM}})
	w.startSurveys()
	if w.towingAutomation(); s.Trip == nil || s.Trip.Target != 4 {
		t.Fatalf("trip %+v, want one to the comet belt", s.Trip)
	}
	arrive()

	// Advised: the trip is proposed, and taken with a rock when accepted.
	w.TowingAuto.Mode = Advised
	w.towingAutomation()
	if p := w.TowingAuto.Proposals; s.Trip != nil || len(p) != 1 || p[0] != (ShipProposal{Ship: s.ID, Target: 2, Rock: true}) {
		t.Fatalf("advised: trip %v, proposals %+v", s.Trip, p)
	}
	idle := *s
	if err := applyNow(w, AcceptTowingProposals{}); err != nil || s.Trip == nil || s.Asteroid != KindCometBelt || len(w.TowingAuto.Proposals) != 0 {
		t.Errorf("accepted: %v, trip %v with %v", err, s.Trip, s.Asteroid)
	}

	// Water on its way counts, and each reason to stay home.
	w.TowingAuto.Mode = Automatic
	mars := &w.Bodies[2]
	for _, tt := range []struct {
		name string
		edit func()
		goes bool
	}{
		{"dry", func() { mars.Water = 0.3 }, true},
		{"wet enough", func() { mars.Water = 0.4 }, false},
		{"the last comet is on its way", func() {
			mars.Water = 0.36
			w.Ships = append(w.Ships, Ship{ID: 99, Asteroid: KindCometBelt, Trip: &Trip{Target: 2}})
		}, false},
		{"no processor", func() { mars.Water = 0; w.Colonies[1].Facilities[Processor] = false }, false},
		{"blockaded", func() { w.Colonies[1].Facilities[Processor] = true; w.Colonies[1].Blockaded = true }, false},
		{"hungry", func() { w.Colonies[1].Blockaded = false; idle.Supplies, idle.Stats.Supplies = 1, 1 }, false},
	} {
		tt.edit()
		s = &w.Ships[0]
		*s = idle
		w.towingAutomation()
		if goes := s.Asteroid != 0 && s.Trip != nil; goes != tt.goes {
			t.Errorf("%s: trip %v with %v", tt.name, s.Trip, s.Asteroid)
		}
	}
	if applyNow(w, SetTowingMode{Mode: numAutoModes}) == nil {
		t.Error("unknown mode accepted")
	}
}

func TestReleaseAsteroid(t *testing.T) {
	w, s := beltWorld()
	w.learn(TechAsteroidCapture)
	_ = CaptureAsteroid{Ship: s.ID}.apply(w)
	if err := (ReleaseAsteroid{Ship: s.ID}).apply(w); err != nil {
		t.Fatal(err)
	}
	if s.Asteroid != 0 || s.Task.Kind != TaskNone {
		t.Errorf("still pushes %v, task %v", s.Asteroid, s.Task)
	}
}

func TestHulls(t *testing.T) {
	w := solarWorld()
	// 10 t rocket, 20 t reactor, 320 t tanks: 350 t.
	c := ShipClass{Name: "Hauler", Parts: []Part{{CompHull, 2}, {CompThermalRocket, 1}, {CompReactor, 1}, {CompTank, 16}}}
	if n := w.HullsNeeded(&c); n != 3 {
		t.Errorf("needs %d hulls, want 3", n)
	}
	w.learn(TechKilometerTrusses)
	if n := w.HullsNeeded(&c); n != 3 { // 2.1
		t.Errorf("with trusses needs %d hulls, want 3", n)
	}
	c.Set(CompTank, 15) // 330 t: 1.98
	if n := w.HullsNeeded(&c); n != 2 {
		t.Errorf("with trusses needs %d hulls, want 2", n)
	}
	c.Set(CompHull, 1)
	if err := c.validate(w); err == nil || !strings.Contains(err.Error(), "2 hulls") {
		t.Errorf("a class short of hulls: %v", err)
	}
}

// Hulls and automation carry each other: the numbers fit both rules, and
// one less of either does not.
func TestFitStructure(t *testing.T) {
	w := solarWorld()
	c := fitted(w, Part{CompColony, 1}, Part{CompTank, 100}, Part{CompThermalRocket, 8}, Part{CompReactor, 2}, Part{CompAutomation, 1})
	hulls, auto := c.Count(CompHull), c.Count(CompAutomation)
	// 12 120 t and a tonne for each automation module.
	if hulls != 98 || auto != 15 || !c.Stats().Automated || w.HullsNeeded(&c) != hulls {
		t.Errorf("%d hulls, %d automation modules", hulls, auto)
	}
	c.Set(CompAutomation, auto-1)
	if c.Stats().Automated {
		t.Error("one automation module less still does")
	}
	c.Set(CompAutomation, 0)
	c.Set(CompHull, 200)
	if w.FitStructure(&c, false, true); c.Count(CompHull) != 200 || c.Count(CompAutomation) != 0 {
		t.Error("changed hulls set by hand, or added automation nobody asked for")
	}
}

func TestSelfRepair(t *testing.T) {
	w := solarWorld()
	w.launch(&w.Colonies[0], &w.Classes[0], w.Classes[0].Stats())
	s := &w.Ships[0]
	s.Body, s.Stats.HP, s.HP = 2, 100, 50
	w.supplyShips()
	if s.HP != 50 {
		t.Errorf("%g points without a self-healing hull, want 50", s.HP)
	}
	s.Stats.Repair = ShipComponents[CompSelfHealingHull].Repair
	w.supplyShips()
	if !near(s.HP, 55) {
		t.Errorf("%g points after a day, want 55", s.HP)
	}
}

func TestMetallicHydrogen(t *testing.T) {
	w := solarWorld()
	st := w.Classes[0].Stats()
	w.learn(TechMetallicHydrogen)
	if d := w.DriveStats(&st); !near(d.ExhaustVelocity, 1.25*st.ExhaustVelocity) || d.Thrust != st.Thrust {
		t.Errorf("exhaust %g, thrust %g", d.ExhaustVelocity, d.Thrust)
	}
}

func TestArcologies(t *testing.T) {
	w, c := bareColony(1e9)
	before := w.Housing(c)
	w.learn(TechArcologies)
	if got := w.Housing(c); !near(got, 1.5*before) {
		t.Errorf("room for %g people, was %g", got, before)
	}
}
