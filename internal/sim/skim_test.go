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

// depotWorld returns refineWorld with a refinery habitat of ours at the giant
// and, in place of the scout, a full ship of class name at Earth without
// helium-3. All ship automation is on.
func depotWorld(t *testing.T, name string) (*World, *Ship) {
	t.Helper()
	w, s := refineWorld(t)
	w.Colonies = append(w.Colonies, Colony{ID: 1, Name: "Depot", Body: 2, Type: StandardHabitat, Pops: []Pop{{Species: "human", Size: 1e5}}})
	w.Colonies[1].Facilities[Refinery] = true
	for _, cl := range StartingClasses() {
		if cl.Name == name {
			s.Stats = cl.Stats()
		}
	}
	s.Body, s.Crew, s.HP = 1, s.Stats.Crew, s.Stats.HP
	s.Supplies, s.Propellant, s.WarpFuel = s.Stats.Supplies, s.Stats.Propellant, 0
	for _, a := range []*ShipAutomation{&w.SurveyAuto, &w.DefenseAuto, &w.TowingAuto, &w.Resettlement, &w.TradeAuto} {
		a.Mode = Automatic
	}
	return w, s
}

func (w *World) shipAutomations() {
	w.surveyAutomation()
	w.defenseAutomation()
	w.towingAutomation()
	w.resettlement(false)
	w.tradeAutomation(false)
	w.refuelIdle()
}

// An automatic ship of any kind with nothing better to do fetches helium-3
// from a colony in its system, and stays there once its tanks are full.
func TestIdleShipsTopUp(t *testing.T) {
	const scout, colony, gunship, troops = "Wayfarer warp scout", "Exodus warp colony ship", "Lancer warp gunship", "Legion warp troop ship"
	depot := func(w *World) *Colony { return &w.Colonies[1] }
	for _, tt := range []struct {
		name, class string
		change      func(w *World, s *Ship)
		want        bool
	}{
		{"scout", scout, nil, true},
		{"colony ship", colony, nil, true},
		{"gunship", gunship, nil, true},
		{"troop ship", troops, nil, true},
		{"liner", colony, func(w *World, s *Ship) { s.Stats.Passengers, s.Stats.Colonists = 1000, 0 }, true},
		{"tug", colony, func(w *World, s *Ship) { s.Stats.Tow, w.Research.Known[TechAsteroidCapture] = true, true }, true},
		{"tug before asteroid capture", colony, func(w *World, s *Ship) { s.Stats.Tow = true }, true},
		{"full tanks", colony, func(w *World, s *Ship) { s.WarpFuel = s.Stats.WarpFuel }, false},
		{"no tanks", colony, func(w *World, s *Ship) { s.Stats.WarpFuel = 0 }, false},
		{"manual", colony, func(w *World, s *Ship) { s.Manual = true }, false},
		{"defense automation off", gunship, func(w *World, s *Ship) { w.DefenseAuto.Mode = Manual }, false},
		{"no refinery", colony, func(w *World, s *Ship) { depot(w).Facilities[Refinery] = false }, false},
		{"blockaded depot", colony, func(w *World, s *Ship) { depot(w).Blockaded = true }, false},
		{"depot of others", colony, func(w *World, s *Ship) { depot(w).Owner = 1 }, false},
		{"depot in another system", colony, func(w *World, s *Ship) { w.Bodies[2].System = 1 }, false},
		{"no propellant", colony, func(w *World, s *Ship) { s.Propellant = 0 }, false},
		{"few supplies", colony, func(w *World, s *Ship) { s.Supplies = float64(s.Crew) }, false},
		{"too many mouths", colony, func(w *World, s *Ship) { s.Colonists, s.Supplies = 10000, 10000*100 }, false},
		{"colonists asleep", colony, func(w *World, s *Ship) { s.Colonists, s.Stats.Asleep = 10000, 10000 }, true},
		{"colonists over a new world", colony, func(w *World, s *Ship) { s.Body, s.Colonists, s.Stats.Asleep = 3, 10000, 10000 }, false},
		{"soldiers aboard", troops, func(w *World, s *Ship) { s.Marines = 100 }, false},
		{"building", colony, func(w *World, s *Ship) { s.Queue = []BuildItem{{Habitat: StandardHabitat}} }, false},
		{"over a foreign colony", gunship, func(w *World, s *Ship) {
			s.Body = 3
			w.Colonies = append(w.Colonies, Colony{ID: 2, Body: 3, Owner: 1})
		}, false},
	} {
		w, s := depotWorld(t, tt.class)
		if tt.change != nil {
			tt.change(w, s)
		}
		w.shipAutomations()
		if got := s.Trip != nil && s.Trip.Target == 2; got != tt.want || !got && s.Trip != nil {
			t.Errorf("%s: sent %v, want %v: %+v", tt.name, got, tt.want, s.Trip)
		}
	}

	w, s := depotWorld(t, colony)
	w.shipAutomations()
	s.Trip, s.Body = nil, 2
	w.supplyShips()
	if w.shipAutomations(); s.Trip != nil || s.WarpFuel != s.Stats.WarpFuel {
		t.Errorf("at the depot: %g t of helium-3, trip %+v", s.WarpFuel, s.Trip)
	}

	// Advised automation asks first.
	w, s = depotWorld(t, gunship)
	w.DefenseAuto.Mode = Advised
	if w.shipAutomations(); s.Trip != nil || len(w.DefenseAuto.Proposals) != 1 {
		t.Fatalf("advised: trip %+v, proposals %v", s.Trip, w.DefenseAuto.Proposals)
	}
	if err := applyNow(w, AcceptDefenseProposals{}); err != nil || s.Trip == nil || s.Trip.Target != 2 {
		t.Errorf("accepted: %v, trip %+v", err, s.Trip)
	}
}
