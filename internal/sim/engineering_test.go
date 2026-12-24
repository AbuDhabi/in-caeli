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

func TestConstructionModule(t *testing.T) {
	w := solarWorld()
	c := &w.Colonies[0]
	own := w.IndustryPoints(c)
	if got := w.BuildPoints(c); got != own {
		t.Fatalf("%g points without modules, want %g", got, own)
	}
	w.launch(c, &w.Classes[0], w.Classes[0].Stats())
	w.Ships[0].Stats.Build = 4
	if got := w.BuildPoints(c); !near(got, own+4) {
		t.Errorf("%g points with two modules in orbit, want %g", got, own+4)
	}
	w.learn(TechSwarmRobotics)
	if got := w.BuildPoints(c); !near(got, own+8) {
		t.Errorf("%g points with swarm robotics, want %g", got, own+8)
	}
	w.Ships[0].Body = 2
	if got := w.BuildPoints(c); !near(got, own) {
		t.Errorf("%g points with the ship elsewhere, want %g", got, own)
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
