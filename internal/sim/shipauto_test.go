package sim

import "testing"

func TestSurveyAutomation(t *testing.T) {
	for _, mode := range []AutoMode{Manual, Advised, Automatic} {
		w := solarWorld()
		w.SurveyAuto.Mode = mode
		w.launch(&w.Colonies[0], &w.Classes[0], w.Classes[0].Stats())
		w.launch(&w.Colonies[0], &w.Classes[0], w.Classes[0].Stats())
		runDays(w, 1)
		a, b := &w.Ships[0], &w.Ships[1]
		switch mode {
		case Manual:
			if a.Trip != nil || len(w.SurveyAuto.Proposals) != 0 {
				t.Error("manual: ship moved")
			}
		case Advised:
			if a.Trip != nil || len(w.SurveyAuto.Proposals) != 1 {
				t.Errorf("advised: proposals %v", w.SurveyAuto.Proposals)
			}
			w.Apply(AcceptSurveyProposals{})
			if a.Trip == nil || a.Trip.Target != 2 {
				t.Error("accepted proposal not sent")
			}
		case Automatic:
			// Mars is the only unsurveyed body: one ship goes, the other stays.
			if a.Trip == nil || a.Trip.Target != 2 || b.Trip != nil {
				t.Errorf("automatic: trips %v %v", a.Trip, b.Trip)
			}
		}
	}
}

func TestFreighterBringsSurplus(t *testing.T) {
	w := marsColony(t, Automatic)
	w.Colonies[1].Stock[Metals] = 50
	runDays(w, 1)
	f := &w.Ships[0]
	arrive := f.Trip.Arrive
	for w.Time < arrive+Day {
		w.Tick()
	}
	if f.Task.Kind != TaskReturn || f.Cargo[Metals] <= 0 || w.Colonies[1].Stock[Metals] >= 50 {
		t.Errorf("freighter returns with %v, Mars keeps %g metals", f.Cargo, w.Colonies[1].Stock[Metals])
	}
}

func TestSurveyAutomationSupplies(t *testing.T) {
	w := solarWorld()
	w.SurveyAuto.Mode = Automatic
	w.launch(&w.Colonies[0], &w.Classes[0], w.Classes[0].Stats())
	s := &w.Ships[0]

	// Too few supplies for Mars and back: the ship stays home.
	s.Supplies = 100 * float64(s.Crew)
	w.surveyAutomation()
	if s.Trip != nil {
		t.Fatal("left without supplies for the round trip")
	}

	// Away from home with too few supplies: it returns to restock.
	s.Body = 2
	w.Surveys[2].Level = OrbitalSurvey
	w.Bodies = append(w.Bodies, Body{ID: 3, Name: "Ceres", Kind: KindDwarfPlanet, Parent: 0, Orbit: Orbit{A: 2.77 * AU, GM: SolarGM}})
	w.Surveys = append(w.Surveys, Survey{Level: Observed})
	w.surveyAutomation()
	if s.Trip == nil || s.Trip.Target != 1 {
		t.Fatalf("did not return home: %+v", s.Trip)
	}

	// With full supplies it surveys.
	s.Trip, s.Body, s.Supplies, s.Propellant = nil, 1, s.Stats.Supplies, s.Stats.Propellant
	w.surveyAutomation()
	if s.Trip == nil || s.Trip.Target != 3 {
		t.Errorf("did not go to survey: %+v", s.Trip)
	}
}

// TestSurveyRefuel checks that survey automation sends a ship low on
// propellant to restock and keeps uncrewed ships off very long trips.
func TestSurveyRefuel(t *testing.T) {
	setup := func(body BodyID, share float64) (*World, *Ship) {
		w := solarWorld()
		w.Bodies = append(w.Bodies, Body{ID: 3, Name: "Deimos", Kind: KindRocky, Parent: 2, Orbit: Orbit{A: 2.35e7, GM: 4.28e13}})
		w.startSurveys()
		w.Surveys[2].Level = OrbitalSurvey
		w.SurveyAuto.Mode = Automatic
		if w.Colonies[0].Count(Spaceport, 0) == 0 {
			w.Colonies[0].addFacilities(Spaceport, 0, 1)
		}
		w.launch(&w.Colonies[0], &w.Classes[0], w.Classes[0].Stats())
		s := &w.Ships[0]
		s.Crew, s.Supplies, s.Stats.Automated = 0, 0, true
		s.Body, s.Propellant = body, share*s.Stats.Propellant
		return w, s
	}
	w, s := setup(2, 0.1)
	if !lowFuel(s) {
		t.Fatal("10% of a tank is not low")
	}
	w.surveyAutomation()
	if s.Trip == nil || s.Trip.Target != 1 {
		t.Errorf("low ship at Mars: trip %+v, want home", s.Trip)
	}
	w, s = setup(2, 0.9)
	w.surveyAutomation()
	if s.Trip == nil || s.Trip.Target != 3 {
		t.Errorf("fuelled ship at Mars: trip %+v, want Deimos", s.Trip)
	}
	w, s = setup(1, 1e-6)
	w.surveyAutomation()
	if s.Trip != nil {
		t.Errorf("uncrewed ship sent on a %v trip", s.Trip.Arrive-s.Trip.Depart)
	}
}

// ftlWorld is twoSystems with Mars surveyed, Far detected, and a full
// Wayfarer at Earth. The home system has nothing left to survey, so the
// automation looks across systems.
func ftlWorld(t testing.TB, mode AutoMode) (*World, *Ship) {
	t.Helper()
	w := twoSystems()
	w.Surveys[2].Level = OrbitalSurvey
	w.Systems[1].Detected = true
	w.SurveyAuto.Mode = mode
	s := scout(w)
	s.Supplies, s.Propellant = s.Stats.Supplies, s.Stats.Propellant
	return w, s
}

func TestSurveyFTL(t *testing.T) {
	w, s := ftlWorld(t, Automatic)
	w.surveyAutomation()
	if s.Trip == nil || s.Trip.FTL == nil || s.Trip.Target != w.Systems[1].FirstBody+1 {
		t.Fatalf("automatic: trip %+v, generated %v", s.Trip, w.Systems[1].Generated)
	}
	if !w.Systems[1].Generated {
		t.Error("target system not generated on dispatch")
	}
	// Landed, with warp fuel spent on the way out: it comes home.
	s.Trip, s.Body = nil, w.Systems[1].FirstBody+1
	w.Surveys[s.Body].Level = OrbitalSurvey
	w.surveyAutomation()
	if s.Trip == nil || s.Trip.FTL == nil || s.Trip.Target != 1 {
		t.Fatalf("did not return home: %+v", s.Trip)
	}

	w, s = ftlWorld(t, Advised)
	w.surveyAutomation()
	if s.Trip != nil || len(w.SurveyAuto.Proposals) != 1 || w.SurveyAuto.Proposals[0].Target != w.Systems[1].FirstBody+1 {
		t.Fatalf("advised: trip %v, proposals %v", s.Trip, w.SurveyAuto.Proposals)
	}
	w.Apply(AcceptSurveyProposals{})
	if s.Trip == nil || s.Trip.FTL == nil {
		t.Fatalf("accepted proposal not sent: %+v", s.Trip)
	}

	w, s = ftlWorld(t, Manual)
	w.surveyAutomation()
	if s.Trip != nil || len(w.SurveyAuto.Proposals) != 0 || w.Systems[1].Generated {
		t.Error("manual: ship moved or system generated")
	}
}

func TestSurveyFTLRefused(t *testing.T) {
	// Warp fuel for the way out only: the round trip is refused before
	// the system is even generated.
	w, s := ftlWorld(t, Automatic)
	s.WarpFuel = 3.5
	w.surveyAutomation()
	if s.Trip != nil || w.Systems[1].Generated {
		t.Fatalf("sent on warp fuel for one leg: trip %v, generated %v", s.Trip, w.Systems[1].Generated)
	}

	// Supplies for the warp legs only, with the margin: also refused.
	w, s = ftlWorld(t, Automatic)
	s.Supplies = 50 * float64(s.Crew)
	w.surveyAutomation()
	if s.Trip != nil {
		t.Fatalf("sent without supplies for the round trip: %+v", s.Trip)
	}

	// Uncrewed, with a warp so slow that the warp alone takes more than
	// maxUncrewedSurvey: refused before the system is generated.
	w, s = ftlWorld(t, Automatic)
	s.Crew, s.Stats.Automated = 0, true
	s.Stats.WarpSpeed = w.SystemDistance(0, 1) / 400
	w.surveyAutomation()
	if s.Trip != nil || w.Systems[1].Generated {
		t.Fatalf("uncrewed ship sent on a warp over a year: trip %v, generated %v", s.Trip, w.Systems[1].Generated)
	}

	// Direct checks: a full ship can survey and get back; a ship with
	// enough warp fuel for one leg cannot.
	w, s = ftlWorld(t, Automatic)
	if err := w.EnsureSystem(1); err != nil {
		t.Fatal(err)
	}
	base := w.surveyBase(s)
	if base == nil {
		t.Fatal("no base")
	}
	target := w.Systems[1].FirstBody + 1
	if !w.canSurveyFTL(s, target, base) {
		t.Error("full ship cannot survey and return")
	}
	s.WarpFuel = 3.5
	if w.canSurveyFTL(s, target, base) {
		t.Error("ship with one leg of warp fuel can survey")
	}
}

// TestSurveyAbroadReturnsHome checks that a Wayfarer that has surveyed a
// foreign body flies back to the home spaceport when it is short of warp
// fuel or propellant, instead of waiting abroad.
func TestSurveyAbroadReturnsHome(t *testing.T) {
	setup := func(warpFuel, propellantShare float64) (*World, *Ship) {
		w, s := ftlWorld(t, Automatic)
		if err := w.EnsureSystem(1); err != nil {
			t.Fatal(err)
		}
		s.Body = w.Systems[1].FirstBody + 1
		w.Surveys[s.Body].Level = OrbitalSurvey
		s.WarpFuel, s.Propellant = warpFuel, propellantShare*s.Stats.Propellant
		return w, s
	}
	w, s := setup(5, 1)
	w.surveyAutomation()
	if s.Trip == nil || s.Trip.FTL == nil || s.Trip.Target != 1 {
		t.Fatalf("short of warp fuel: trip %+v, want FTL home", s.Trip)
	}
	w, s = setup(s.Stats.WarpFuel, 0.1)
	w.surveyAutomation()
	if s.Trip == nil || s.Trip.FTL == nil || s.Trip.Target != 1 {
		t.Fatalf("low on propellant: trip %+v, want FTL home", s.Trip)
	}
}

// farGiantWorld is twoSystems with Far holding a surveyed rocky body at
// 1 AU and a surveyed gas giant at 5 AU with volatiles (access 2) and
// helium-3 (access 4).
func farGiantWorld(t *testing.T) *World {
	t.Helper()
	w := solarWorld()
	sun := StarSummary{Mass: SolarMass, Luminosity: SolarLuminosity}
	w.Systems = []System{
		{ID: 0, Name: "Sol", Star: sun, Generated: true, NumBodies: len(w.Bodies), Visited: true, Detected: true},
		{ID: 1, Name: "Far", X: 5, Star: sun, Detected: true},
	}
	GenerateSystem = func(w *World, id SystemID) []Body {
		return []Body{
			{ID: 0, Name: "Far", Kind: KindStar, Parent: NoBody, Mass: SolarMass},
			{ID: 1, Name: "Far b", Kind: KindRocky, Parent: 0, Orbit: Orbit{A: AU, GM: SolarGM}},
			{ID: 2, Name: "Far Giant", Kind: KindGasGiant, Parent: 0, Orbit: Orbit{A: 5 * AU, GM: SolarGM},
				Deposits: []Deposit{
					{Resource: Volatiles, Amount: 1e6, Access: 2},
					{Resource: Helium3, Amount: 1e6, Access: 4},
				}},
		}
	}
	if err := w.EnsureSystem(1); err != nil {
		t.Fatal(err)
	}
	w.Surveys[w.Systems[1].FirstBody+1].Level = OrbitalSurvey
	w.Surveys[w.Systems[1].FirstBody+2].Level = OrbitalSurvey
	w.SurveyAuto.Mode = Automatic
	return w
}

// warpRefiner launches a warp-capable survey ship with a refinery (and a
// skimmer if skim) at Far b with a fifth of its propellant and no warp fuel.
func warpRefiner(t *testing.T, w *World, skim bool) *Ship {
	t.Helper()
	parts := []Part{{CompHull, 2}, {CompFusionDrive, 1}, {CompTank, 12},
		{CompWarpDrive, 1}, {CompWarpTank, 4}, {CompSurveySensors, 1}, {CompRefinery, 1}, {CompAutomationCore, 1}, {CompFusionReactor, 1}}
	if skim {
		parts = append(parts, Part{CompSkimmer, 1})
	}
	cl := ShipClass{Name: "warp refiner", Parts: parts}
	w.Colonies[0].Stock[Propellant] = 1e5
	w.launch(&w.Colonies[0], &cl, cl.Stats())
	s := &w.Ships[len(w.Ships)-1]
	s.Body, s.Propellant, s.WarpFuel = w.Systems[1].FirstBody+1, s.Stats.Propellant/5, 0
	return s
}

// TestSurveyRefuelsAbroad checks that a low-propellant warp survey ship in
// a foreign system refines at the local giant and stays until its tanks
// (propellant and, with a skimmer, warp fuel) are full, even though its
// only spaceport is an FTL leg away.
func TestSurveyRefuelsAbroad(t *testing.T) {
	w := farGiantWorld(t)
	s := warpRefiner(t, w, true)
	giant := w.Systems[1].FirstBody + 2
	w.surveyAutomation()
	if s.Trip == nil || s.Trip.Target != giant {
		t.Fatalf("did not go to the giant to refine: %+v", s.Trip)
	}
	for end := s.Trip.Arrive + Day; w.Time < end; {
		w.Tick()
	}
	base := w.surveyBase(s)
	if !w.refuelling(s, base) {
		t.Fatalf("left the giant before its tanks are full: propellant %g, warp fuel %g", s.Propellant, s.WarpFuel)
	}
	for days := 0; w.refuelling(s, base) && days < 100; days++ {
		runDays(w, 1)
	}
	if s.Propellant < s.Stats.Propellant-10*tonne || s.WarpFuel < s.Stats.WarpFuel-0.1 {
		t.Errorf("left with propellant %g of %g and warp fuel %g of %g", s.Propellant, s.Stats.Propellant, s.WarpFuel, s.Stats.WarpFuel)
	}
}

// TestRefuelGiantAbroadNeedsWarpFuel checks the warp-fuel half of that
// return check: a refinery-only ship with empty warp tanks cannot plan
// the FTL leg home on a full propellant tank, so it stays put instead of
// refining and stranding itself.
func TestRefuelGiantAbroadNeedsWarpFuel(t *testing.T) {
	w := farGiantWorld(t)
	s := warpRefiner(t, w, false)
	w.surveyAutomation()
	if s.Trip != nil {
		t.Errorf("refinery-only ship with no warp fuel left: %+v", s.Trip)
	}
	if _, ok := w.refuelGiant(s, w.surveyBase(s)); ok {
		t.Error("refuelGiant offered a giant the ship cannot fly home from")
	}
}

// BenchmarkSurveyFTLIdle is a day's survey automation with 20 idle
// Wayfarers at the base whose supplies pass the cheap warp check but not
// the planned round trip, so none is sent and each looks at every body.
func BenchmarkSurveyFTLIdle(b *testing.B) {
	w, _ := ftlWorld(b, Automatic)
	for range 19 {
		scout(w)
	}
	for i := range w.Ships {
		s := &w.Ships[i]
		s.Propellant, s.Supplies = s.Stats.Propellant, 300*float64(s.Crew)
	}
	w.surveyAutomation()
	for b.Loop() {
		w.surveyAutomation()
	}
	for i := range w.Ships {
		if w.Ships[i].Trip != nil {
			b.Fatal("a ship was sent")
		}
	}
}
