package sim

import (
	"slices"
	"testing"
)

// skimWorld returns the solar test world with Mars replaced by a surveyed
// gas giant holding helium-3 at access 4, and a skimmer at Earth.
func skimWorld(t *testing.T) (*World, *Ship) {
	t.Helper()
	w := solarWorld()
	w.Logistics.Mode = Manual
	w.Research.Known[TechGasGiantHarvesting] = true
	w.Research.Known[TechFusionDrive] = true
	g := &w.Bodies[2]
	g.Name, g.Kind = "Giant", KindGasGiant
	g.Deposits = []Deposit{{Resource: Helium3, Amount: 1e6, Access: 4}}
	w.Surveys[2].Level = OrbitalSurvey
	i := slices.IndexFunc(w.Classes, func(c ShipClass) bool { return c.Name == "Scoop helium-3 skimmer" })
	if i < 0 {
		t.Fatal("no skimmer class")
	}
	w.launch(&w.Colonies[0], &w.Classes[i], w.Classes[i].Stats())
	return w, &w.Ships[len(w.Ships)-1]
}

func TestSkimLoop(t *testing.T) {
	w, s := skimWorld(t)
	home := &w.Colonies[0]
	he0 := home.Stock[Helium3]
	runDays(w, 1)
	if s.Task.Kind != TaskSkim || s.Trip == nil || s.Trip.Target != 2 {
		t.Fatalf("did not leave for the giant: task %v, trip %+v", s.Task, s.Trip)
	}
	for end := s.Trip.Arrive; w.Time < end; {
		w.Tick()
	}
	// At the giant: 2 skimmers × 50 t/day ÷ access 4 = 25 t a day.
	arrived := w.Time
	for s.Trip == nil && w.Time < arrived+Year {
		w.Tick()
	}
	if s.Task.Kind != TaskSkimReturn || s.Trip == nil || s.Trip.Target != 1 {
		t.Fatalf("did not head home: task %v, trip %+v", s.Task, s.Trip)
	}
	load := s.Cargo[Helium3]
	days := float64(s.Trip.Depart-arrived) / float64(Day)
	if load < 100 || load > s.Stats.Cargo/tonne || days < load/25-1 || days > load/25+2 {
		t.Errorf("scooped %.0f t in %.1f days, want 25 t/day", load, days)
	}
	if got := w.Bodies[2].Deposits[0].Amount; !near(got, 1e6-load) {
		t.Errorf("deposit %g, want %g", got, 1e6-load)
	}
	for end := s.Trip.Arrive + Day; w.Time < end; {
		w.Tick()
	}
	if got := home.Stock[Helium3] - he0; got < load-1 {
		t.Errorf("home got %.0f t of helium-3, want %.0f", got, load)
	}
	// Unloaded, serviced and off again.
	if s.Load() != 0 || s.Task.Kind != TaskSkim || s.Trip == nil || s.Trip.Target != 2 {
		t.Errorf("did not start the next round: load %g, task %v, trip %+v", s.Load(), s.Task, s.Trip)
	}
}

func TestSkimNeeds(t *testing.T) {
	cases := []struct {
		name string
		set  func(w *World, s *Ship)
	}{
		{"manual", func(w *World, s *Ship) { s.Manual = true }},
		{"giant unsurveyed", func(w *World, s *Ship) { w.Surveys[2].Level = Observed }},
		{"no helium-3 left", func(w *World, s *Ship) { w.Bodies[2].Deposits[0].Amount = 0 }},
		{"no spaceport", func(w *World, s *Ship) { w.Colonies[0].Facilities = nil }},
	}
	for _, c := range cases {
		w, s := skimWorld(t)
		c.set(w, s)
		w.skimStep()
		if s.Trip != nil || s.Task.Kind != TaskNone {
			t.Errorf("%s: skimmer left: task %v", c.name, s.Task)
		}
	}
}

// TestSkimmerNotFreighter checks that logistics leaves skimmers alone.
func TestSkimmerNotFreighter(t *testing.T) {
	_, s := skimWorld(t)
	if s.idleFreighter(s.Body) {
		t.Error("skimmer counts as an idle freighter")
	}
}

// refineWorld returns the solar test world with Mars replaced by a surveyed
// gas giant with volatiles at access 2, a surveyed moon of it, and a
// Prospector at the moon with a fifth of its propellant.
func refineWorld(t *testing.T) (*World, *Ship) {
	t.Helper()
	w, _ := skimWorld(t)
	w.Ships = nil
	g := &w.Bodies[2]
	g.Deposits = append(g.Deposits, Deposit{Resource: Volatiles, Amount: 1e6, Access: 2})
	w.Bodies = append(w.Bodies, Body{ID: 3, Name: "Moon", Kind: KindIcyWorld, Parent: 2, System: g.System,
		Orbit: Orbit{A: 1e9, GM: 1.27e17}})
	w.Surveys = append(w.Surveys, Survey{Level: OrbitalSurvey})
	i := slices.IndexFunc(w.Classes, func(c ShipClass) bool { return c.Name == "Prospector survey ship" })
	w.launch(&w.Colonies[0], &w.Classes[i], w.Classes[i].Stats())
	s := &w.Ships[0]
	s.Body, s.Propellant = 3, s.Stats.Propellant/5
	w.SurveyAuto.Mode = Automatic
	return w, s
}

func TestRefine(t *testing.T) {
	w, s := refineWorld(t)
	s.Body = 2
	p0 := s.Propellant
	w.supplyShips()
	// One refinery: 20 t/day ÷ access 2.
	if got := (s.Propellant - p0) / tonne; !near(got, 10) {
		t.Errorf("refined %g t, want 10", got)
	}
	if got := w.Bodies[2].Deposits[1].Amount; !near(got, 1e6-10) {
		t.Errorf("volatiles left %g", got)
	}
}

func TestSurveyRefuelsAtGiant(t *testing.T) {
	w, s := refineWorld(t)
	w.surveyAutomation()
	if s.Trip == nil || s.Trip.Target != 2 {
		t.Fatalf("did not go to the giant to refine: %+v", s.Trip)
	}
	for end := s.Trip.Arrive + Day; w.Time < end; {
		w.Tick()
	}
	// It stays until the tanks are full, then gets on with surveying.
	before := s.Propellant
	for s.Trip == nil && w.Time < Year {
		before = s.Propellant
		w.Tick()
	}
	if s.Trip == nil || before < s.Stats.Propellant-10*tonne { // the last day refines up to 10 t
		t.Errorf("left with %.0f of %.0f kg propellant", before, s.Stats.Propellant)
	}

	// With supplies too short to refine and get home, it goes home: a ship
	// may always fly to a spaceport to restock.
	w, s = refineWorld(t)
	s.Supplies = float64(s.Crew) * 5
	w.surveyAutomation()
	if s.Trip == nil || s.Trip.Target != 1 {
		t.Errorf("short of supplies, did not go home: %+v", s.Trip)
	}
}

func TestSurveyRefuelsWithoutSpaceport(t *testing.T) {
	w, s := refineWorld(t)
	w.Colonies[0].Facilities = slices.DeleteFunc(w.Colonies[0].Facilities,
		func(f Facility) bool { return f.Type == Spaceport })
	s.Crew, s.Supplies, s.Stats.Automated = 0, 0, true
	if w.restockColony(s) != nil {
		t.Fatal("colony still has a spaceport")
	}
	if !lowFuel(s) {
		t.Fatal("a fifth of a tank is not low")
	}
	// An unsurveyed second moon, to survey again after refuelling.
	w.Bodies = append(w.Bodies, Body{ID: 4, Name: "Moon2", Kind: KindIcyWorld, Parent: 2,
		System: w.Bodies[2].System, Orbit: Orbit{A: 2e9, GM: 1.27e17}})
	w.Surveys = append(w.Surveys, Survey{Level: Observed})
	w.surveyAutomation()
	if s.Trip == nil || s.Trip.Target != 2 {
		t.Fatalf("did not go to the giant to refine: %+v", s.Trip)
	}
	for end := s.Trip.Arrive + Day; w.Time < end; {
		w.Tick()
	}
	// It stays until the tanks are full, then leaves to survey again.
	before := s.Propellant
	for s.Trip == nil && w.Time < Year {
		before = s.Propellant
		w.Tick()
	}
	if s.Trip == nil || s.Trip.Target != 4 {
		t.Errorf("did not leave to survey Moon2: %+v", s.Trip)
	}
	if before < s.Stats.Propellant-10*tonne { // the last day refines up to 10 t
		t.Errorf("left with %.0f of %.0f kg propellant", before, s.Stats.Propellant)
	}
}

// TestHarvestTanksFirst checks that refineries and skimmers fill the
// ship's tanks before its hold, and the hold only when it has no other job.
func TestHarvestTanksFirst(t *testing.T) {
	w, _ := refineWorld(t) // giant: volatiles at access 2, helium-3 at access 4
	cl := ShipClass{Name: "both", Parts: []Part{{CompHull, 1}, {CompFusionDrive, 1}, {CompTank, 1},
		{CompRefinery, 1}, {CompSkimmer, 1}, {CompWarpTank, 1}, {CompCargo, 1}, {CompAutomationCore, 1}, {CompFusionReactor, 1}}}
	st := cl.Stats()
	s := Ship{Stats: st, Body: 2, Propellant: st.Propellant - 5*tonne, WarpFuel: st.WarpFuel - 2.5}
	w.harvest(&s, false)
	// Refinery 20/2 = 10 t: 5 t to the tanks, 5 t to the hold. Skimmer
	// 50/4 = 12.5 t: 2.5 t to the tanks, 10 t to the hold.
	if !near(s.Propellant, st.Propellant) || !near(s.WarpFuel, st.WarpFuel) {
		t.Errorf("tanks %g/%g kg, %g/%g t", s.Propellant, st.Propellant, s.WarpFuel, st.WarpFuel)
	}
	if !near(s.Cargo[Propellant], 5) || !near(s.Cargo[Helium3], 10) {
		t.Errorf("hold %v", s.Cargo)
	}
	// On a delivery the hold stays as it is.
	s = Ship{Stats: st, Body: 2, Task: Task{Kind: TaskDeliver}}
	w.harvest(&s, false)
	if s.Load() != 0 || !near(s.Propellant, 10*tonne) || !near(s.WarpFuel, 12.5) {
		t.Errorf("delivering: hold %v, propellant %g kg, warp fuel %g t", s.Cargo, s.Propellant, s.WarpFuel)
	}
}

// TestSkimPlanPropellant checks that a round is planned with the propellant
// the flight out really leaves: supplies just too short for the slower way
// back keep the skimmer home.
func TestSkimPlanPropellant(t *testing.T) {
	w, s := skimWorld(t)
	home := &w.Colonies[0]
	out := *s
	out.Supplies = 1e9
	w.Ships = append(w.Ships, out)
	fly := &w.Ships[len(w.Ships)-1]
	fly.ID = 99
	if err := (MoveShip{Ship: 99, Target: 2}).apply(w); err != nil {
		t.Fatal(err)
	}
	fly.Cargo[Helium3] = 1 // the smallest load, so the shortest round
	back, err := w.tripFrom(fly, 2, fly.Trip.Arrive+Day, home.Body)
	if err != nil {
		t.Fatal(err)
	}
	w.Ships = w.Ships[:len(w.Ships)-1]
	s = &w.Ships[len(w.Ships)-1]
	days := float64(back.Arrive-w.Time) / float64(Day)
	s.Supplies = 0.99 * days * supplyMargin * float64(s.Crew)
	if _, ok := w.bestGiant(s, home); ok {
		t.Error("planned a round that outlasts the supplies")
	}
	s.Supplies *= 1.1
	if _, ok := w.bestGiant(s, home); !ok {
		t.Error("no round although the supplies last")
	}
}
