package sim

import (
	"slices"
	"testing"
)

// refineWorld returns the solar test world with Mars replaced by a surveyed
// gas giant of richness 0.5, a surveyed moon of it, and a
// Prospector at the moon with a fifth of its propellant.
func refineWorld(t *testing.T) (*World, *Ship) {
	t.Helper()
	w := solarWorld()
	w.Research.Known[TechGasGiantHarvesting] = true
	w.Research.Known[TechFusionDrive] = true
	g := &w.Bodies[2]
	g.Name, g.Kind = "Giant", KindGasGiant
	w.Surveys[2].Level = OrbitalSurvey
	g.Richness = 0.5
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
	// One refinery: 20 t/day × richness 0.5.
	if got := (s.Propellant - p0) / tonne; !near(got, 10) {
		t.Errorf("refined %g t, want 10", got)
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
	// may always fly to a colony to restock.
	w, s = refineWorld(t)
	s.Supplies = float64(s.Crew) * 5
	w.surveyAutomation()
	if s.Trip == nil || s.Trip.Target != 1 {
		t.Errorf("short of supplies, did not go home: %+v", s.Trip)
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

// TestHarvest checks that refineries and skimmers fill the
// ship's tanks and stop when they are full.
func TestHarvest(t *testing.T) {
	w, _ := refineWorld(t) // giant of richness 0.5
	cl := ShipClass{Name: "both", Parts: []Part{{CompHull, 1}, {CompFusionDrive, 1}, {CompTank, 1},
		{CompRefinery, 1}, {CompSkimmer, 1}, {CompWarpTank, 1}, {CompAutomationCore, 1}, {CompFusionReactor, 1}}}
	st := cl.Stats()
	s := Ship{Stats: st, Body: 2, Propellant: st.Propellant - 5*tonne, WarpFuel: st.WarpFuel - 2.5}
	w.harvest(&s, false)
	if !near(s.Propellant, st.Propellant) || !near(s.WarpFuel, st.WarpFuel) {
		t.Errorf("tanks %g/%g kg, %g/%g t", s.Propellant, st.Propellant, s.WarpFuel, st.WarpFuel)
	}
	// Refinery 20 × 0.5 = 10 t a day, skimmer 50 × 0.5 = 25 t.
	s.Propellant, s.WarpFuel = 0, 0
	w.harvest(&s, false)
	if !near(s.Propellant, 10*tonne) || !near(s.WarpFuel, min(25, st.WarpFuel)) {
		t.Errorf("from empty: propellant %g kg, warp fuel %g t", s.Propellant, s.WarpFuel)
	}
	s.Body, s.Propellant = 1, 0
	if w.harvest(&s, false); s.Propellant != 0 {
		t.Error("harvested a rocky world")
	}
}
