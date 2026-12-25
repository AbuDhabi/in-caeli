package sim

import "testing"

// refineWorld returns the solar test world with Mars replaced by a surveyed
// gas giant, a surveyed moon of it, and a
// Wayfarer at the moon with a fifth of its propellant and no warp fuel.
func refineWorld(t *testing.T) (*World, *Ship) {
	t.Helper()
	w := solarWorld()
	g := &w.Bodies[2]
	g.Name, g.Kind = "Giant", KindGasGiant
	w.Surveys[2].Level = OrbitalSurvey
	w.Bodies = append(w.Bodies, Body{ID: 3, Name: "Moon", Kind: KindIcyWorld, Parent: 2, System: g.System,
		Orbit: Orbit{A: 1e9, GM: 1.27e17}})
	w.Surveys = append(w.Surveys, Survey{Level: OrbitalSurvey})
	s := scout(w)
	s.Body, s.Propellant, s.WarpFuel = 3, s.Stats.Propellant/5, 0
	w.SurveyAuto.Mode = Automatic
	return w, s
}

// Each scoop module fills both kinds of tanks and stops when they are full.
func TestHarvest(t *testing.T) {
	w, s := refineWorld(t)
	s.Body, s.Propellant = 2, 0
	s.Stats.WarpFuel = 200
	w.harvest(s, false)
	if !near(s.Propellant, 50*tonne) || !near(s.WarpFuel, 50) {
		t.Errorf("from empty: propellant %g kg, warp fuel %g t", s.Propellant, s.WarpFuel)
	}
	s.Propellant, s.WarpFuel = s.Stats.Propellant-5*tonne, 197.5
	if got := w.harvest(s, true); !near(got, 7.5) || s.WarpFuel != 197.5 {
		t.Errorf("a dry run gives %g t, tanks at %g t", got, s.WarpFuel)
	}
	w.harvest(s, false)
	if s.Propellant != s.Stats.Propellant || s.WarpFuel != 200 {
		t.Errorf("tanks %g kg, %g t", s.Propellant, s.WarpFuel)
	}
	s.Body, s.Propellant = 1, 0
	if w.harvest(s, false); s.Propellant != 0 {
		t.Error("harvested a rocky world")
	}
}

func TestSurveyRefuelsAtGiant(t *testing.T) {
	w, s := refineWorld(t)
	w.surveyAutomation()
	if s.Trip == nil || s.Trip.Target != 2 {
		t.Fatalf("did not go to the giant to refuel: %+v", s.Trip)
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
	if s.Trip == nil || before < s.Stats.Propellant-50*tonne || s.WarpFuel != s.Stats.WarpFuel { // the last day scoops up to 50 t
		t.Errorf("left with %.0f of %.0f kg propellant, %g t of helium-3", before, s.Stats.Propellant, s.WarpFuel)
	}

	// With supplies too short to refuel and get home, it goes home: a ship
	// may always fly to a colony to restock.
	w, s = refineWorld(t)
	s.Supplies = float64(s.Crew) * 5
	w.surveyAutomation()
	if s.Trip == nil || s.Trip.Target != 1 {
		t.Errorf("short of supplies, did not go home: %+v", s.Trip)
	}
}

// A warp scout without scoops takes its helium-3 from a colony of ours at the
// giant, once that has a refinery.
func TestFuelStopAtDepot(t *testing.T) {
	w, s := refineWorld(t)
	s.Body, s.Stats.Scoop, s.Propellant = 1, 0, s.Stats.Propellant
	base := &w.Colonies[0]
	if b, ok := w.fuelStop(s, base, true, false); ok {
		t.Errorf("helium-3 at body %d without scoops or a depot", b)
	}
	w.Colonies = append(w.Colonies, Colony{ID: 1, Name: "Depot", Body: 2, Type: StandardHabitat})
	if _, ok := w.fuelStop(s, base, true, false); ok {
		t.Error("helium-3 at a colony without a refinery")
	}
	w.Colonies[1].Facilities[Refinery] = true
	if b, ok := w.fuelStop(s, base, true, false); !ok || b != 2 {
		t.Errorf("helium-3 at %d, %v, want the giant", b, ok)
	}
	s.Body = 3 // Earth's refinery has propellant, but the depot is nearer
	if b, _ := w.fuelStop(s, base, false, false); b != 2 {
		t.Errorf("propellant at %d, want the giant", b)
	}
	w.Colonies[1].Blockaded = true
	if b, _ := w.fuelStop(s, base, false, false); b != 1 {
		t.Errorf("propellant at %d, want Earth", b)
	}
}

func TestSurveyRefuelsWithoutColony(t *testing.T) {
	w, s := refineWorld(t)
	w.Colonies[0].Blockaded = true
	s.Crew, s.Supplies, s.Stats.Automated = 0, 0, true
	if w.restockColony(s) != nil {
		t.Fatal("a blockaded colony restocks ships")
	}
	if !w.lowFuel(s) {
		t.Fatal("a fifth of a tank is not low")
	}
	// An unsurveyed second moon, to survey again after refuelling.
	w.Bodies = append(w.Bodies, Body{ID: 4, Name: "Moon2", Kind: KindIcyWorld, Parent: 2,
		System: w.Bodies[2].System, Orbit: Orbit{A: 2e9, GM: 1.27e17}})
	w.Surveys = append(w.Surveys, Survey{Level: Observed})
	w.surveyAutomation()
	if s.Trip == nil || s.Trip.Target != 2 {
		t.Fatalf("did not go to the giant to refuel: %+v", s.Trip)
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
	if before < s.Stats.Propellant-50*tonne { // the last day scoops up to 50 t
		t.Errorf("left with %.0f of %.0f kg propellant", before, s.Stats.Propellant)
	}
}
