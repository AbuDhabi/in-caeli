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

	// With supplies for so long a trip it surveys.
	s.Stats.Supplies *= 4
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
		w.launch(&w.Colonies[0], &w.Classes[0], w.Classes[0].Stats())
		s := &w.Ships[0]
		s.Crew, s.Supplies, s.Stats.Automated = 0, 0, true
		s.Body, s.Propellant = body, share*s.Stats.Propellant
		return w, s
	}
	w, s := setup(2, 0.1)
	if !w.lowFuel(s) {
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

// TestSurveyHeliumAbroad checks that a warp scout without the fuel for a
// survey, the way back and the way from there to more goes to a giant in another system, if it knows one
// and full tanks would let it survey again.
func TestSurveyHeliumAbroad(t *testing.T) {
	for _, tt := range []struct {
		name         string
		giant, rocky SurveyLevel
		fuel         float64 // t of helium-3
		want         bool
	}{
		{"known giant", Observed, Observed, 4, true},
		{"unknown giant", 0, Observed, 4, false},
		{"nothing left to survey", OrbitalSurvey, OrbitalSurvey, 4, false},
		{"out of reach", Observed, Observed, 3, false},
		{"a survey would leave too little to reach the giant from home", Observed, Observed, 9, true},
		{"enough for both", Observed, Observed, 11, false},
	} {
		w := farGiantWorld(t)
		w.Surveys[2].Level = OrbitalSurvey
		far := w.Systems[1].FirstBody
		w.Surveys[far+1].Level, w.Surveys[far+2].Level = tt.rocky, tt.giant
		s := scout(w)
		s.Supplies, s.Propellant, s.WarpFuel = s.Stats.Supplies, s.Stats.Propellant, tt.fuel
		w.surveyAutomation()
		if got := s.Trip != nil && s.Trip.Target == far+2; got != tt.want {
			t.Errorf("%s: trip %+v", tt.name, s.Trip)
		}
	}
}

// TestHavenLeavesHelium checks that a ship restocks at the nearest colony only
// if it can get helium-3 from there, and else where it can.
func TestHavenLeavesHelium(t *testing.T) {
	w := farGiantWorld(t)
	w.Systems = append(w.Systems, System{ID: 2, Name: "Mid", X: 2, Star: w.Systems[1].Star, Detected: true})
	if err := w.EnsureSystem(2); err != nil {
		t.Fatal(err)
	}
	w.Surveys[w.Systems[2].FirstBody+2].Level = 0 // its giant is not known
	w.Colonies = append(w.Colonies, Colony{ID: 1, Name: "Far b", Body: w.Systems[1].FirstBody + 1})
	s := scout(w)
	s.Supplies, s.Propellant, s.Body = s.Stats.Supplies, s.Stats.Propellant, w.Systems[2].FirstBody+1
	for _, tt := range []struct {
		fuel float64 // t of helium-3
		want string
	}{{10, w.Colonies[0].Name}, {4, "Far b"}} {
		s.WarpFuel = tt.fuel
		if got := w.haven(s, &w.Colonies[0], false).Name; got != tt.want {
			t.Errorf("with %g t: %s, want %s", tt.fuel, got, tt.want)
		}
	}
	w.Colonies[1].Silent = &Silence[Colony]{}
	if got := w.haven(s, &w.Colonies[0], true).Name; got == "Far b" {
		t.Error("sent to a colony out of contact to regain contact")
	}
}

// TestSurveyRefuelFeedsCrew checks that a crewed ship low on propellant heads
// for the refinery at home only if its supplies last, and else for the nearest
// colony.
func TestSurveyRefuelFeedsCrew(t *testing.T) {
	for _, tt := range []struct {
		supplies float64 // share of full
		want     BodyID
	}{{1, 1}, {0.01, 3}} {
		w := solarWorld()
		w.Bodies = append(w.Bodies, Body{ID: 3, Name: "Deimos", Kind: KindRocky, Parent: 2, Orbit: Orbit{A: 2.35e7, GM: 4.28e13}})
		w.startSurveys()
		w.Surveys[2].Level = OrbitalSurvey
		w.SurveyAuto.Mode = Automatic
		w.launch(&w.Colonies[0], &w.Classes[0], w.Classes[0].Stats())
		w.Colonies = append(w.Colonies, Colony{ID: 1, Name: "Deimos", Body: 3})
		s := &w.Ships[0]
		s.Body, s.Propellant, s.Supplies = 2, 0.2*s.Stats.Propellant, tt.supplies*s.Stats.Supplies
		w.surveyAutomation()
		if s.Trip == nil || s.Trip.Target != tt.want {
			t.Errorf("supplies %g: trip %+v, want to %d", tt.supplies, s.Trip, tt.want)
		}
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

// TestSurveyFTLSearchDays checks that a ship that found no work in other
// systems looks again only after up to ftlSearchDays if it can wait: at its
// base, or anywhere without use of supplies. Others look daily.
func TestSurveyFTLSearchDays(t *testing.T) {
	for _, tt := range []struct {
		name     string
		body     BodyID
		crewless bool
		wait     Time // days
	}{
		{"at its base", 1, false, ftlSearchDays},
		{"at Mars, where it eats its supplies", 2, false, 1},
		{"at Mars without a crew", 2, true, ftlSearchDays},
	} {
		w, s := ftlWorld(t, Automatic)
		s.Body = tt.body
		if tt.crewless {
			s.Crew, s.Stats.Automated = 0, true
			s.Stats.WarpSpeed *= 4 // it takes no trips over maxUncrewedSurvey
		}
		fuel := s.WarpFuel
		s.WarpFuel = 3.5 // too little for the way back
		if w.surveyAutomation(); s.Trip != nil {
			t.Fatalf("%s: left without fuel for the way back: %+v", tt.name, s.Trip)
		}
		s.WarpFuel = fuel
		for s.Trip == nil && w.Time < 2*ftlSearchDays*Day {
			w.Time += Day
			w.surveyAutomation()
		}
		if s.Trip == nil || s.Trip.FTL == nil || w.Time != tt.wait*Day {
			t.Errorf("%s: left after %d days, want %d: %+v", tt.name, w.Time/Day, tt.wait, s.Trip)
		}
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

	// Near that limit the way out of the system counts too. The early check
	// skips no system that a full plan would accept.
	early := 0
	for days := 340.0; days <= 366; days++ {
		w, s = ftlWorld(t, Automatic)
		s.Crew, s.Stats.Automated = 0, true
		s.Stats.WarpSpeed = w.SystemDistance(0, 1) / days
		_, ok := w.nearestFTLTarget(s, nil, w.surveyBase(s, false), map[ftlKey]bool{})
		if days < 365 && !w.Systems[1].Generated {
			early++
		}
		if err := w.EnsureSystem(1); err != nil {
			t.Fatal(err)
		}
		if want := w.canSurveyFTL(s, w.Systems[1].FirstBody+1, w.surveyBase(s, false)); ok != want {
			t.Errorf("%g days of warp: found %v, a full plan says %v", days, ok, want)
		}
	}
	if early == 0 {
		t.Error("the way to the warp limit was not checked before generating the system")
	}

	// Direct checks: a full ship can survey and get back; a ship with
	// enough warp fuel for one leg cannot.
	w, s = ftlWorld(t, Automatic)
	if err := w.EnsureSystem(1); err != nil {
		t.Fatal(err)
	}
	base := w.surveyBase(s, false)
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
// foreign body flies back to the home world when it is short of warp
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
		s.Supplies *= 0.9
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
// 1 AU and a surveyed gas giant at 5 AU of richness 0.5.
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
				Richness: 0.5},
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

// TestSurveyRefuelsAbroad checks that a warp scout without fuel in a foreign
// system fills its tanks at the giant there, even though its only colony is
// an FTL leg away, and that one without scoops stays where it is.
func TestSurveyRefuelsAbroad(t *testing.T) {
	w := farGiantWorld(t)
	s := scout(w)
	giant := w.Systems[1].FirstBody + 2
	s.Body, s.Propellant, s.WarpFuel = w.Systems[1].FirstBody+1, s.Stats.Propellant/5, 0
	dry := *s
	dry.ID, dry.Stats.Scoop = s.ID+1, 0
	w.Ships = append(w.Ships, dry)
	s = &w.Ships[0]
	w.surveyAutomation()
	if s.Trip == nil || s.Trip.Target != giant {
		t.Fatalf("did not go to the giant to refuel: %+v", s.Trip)
	}
	if w.Ships[1].Trip != nil {
		t.Errorf("a ship without scoops or warp fuel left: %+v", w.Ships[1].Trip)
	}
	for end := s.Trip.Arrive + Day; w.Time < end; {
		w.Tick()
	}
	base := w.surveyBase(s, false)
	if !w.refuelling(s, base) {
		t.Fatalf("left the giant before its tanks are full: propellant %g, warp fuel %g", s.Propellant, s.WarpFuel)
	}
	before := *s
	for days := 0; s.Trip == nil && days < 100; days++ {
		before = *s
		runDays(w, 1)
	}
	if s.Trip == nil || before.Propellant < s.Stats.Propellant-50*tonne || before.WarpFuel != s.Stats.WarpFuel {
		t.Errorf("left with propellant %g of %g and warp fuel %g of %g", before.Propellant, s.Stats.Propellant, before.WarpFuel, s.Stats.WarpFuel)
	}
}

// TestScoutRoundTrip launches a warp scout without helium-3, as every ship
// built at home is, and leaves it to the automation: it fills up at the
// giant of the home system, surveys the far system and comes home.
func TestScoutRoundTrip(t *testing.T) {
	w := farGiantWorld(t)
	w.Bodies[2].Kind = KindGasGiant
	w.Surveys[2].Level = OrbitalSurvey
	far := w.Systems[1].FirstBody
	w.Surveys[far+1].Level = Observed
	w.launch(&w.Colonies[0], &w.Classes[wayfarer], w.Classes[wayfarer].Stats())
	s := &w.Ships[0]
	if s.WarpFuel != 0 || s.Propellant != s.Stats.Propellant {
		t.Fatalf("launched with %g t of helium-3 and %g kg of propellant", s.WarpFuel, s.Propellant)
	}
	visited := map[BodyID]bool{}
	for w.Time < 5*Year && !(visited[far+1] && s.Trip == nil && s.Body == w.Home) {
		runDays(w, 1)
		if s = &w.Ships[0]; s.Trip == nil {
			visited[s.Body] = true
		}
	}
	if !visited[2] || !visited[far+1] || !w.Surveyed(far+1) || s.Trip != nil || s.Body != w.Home || s.Crew != s.Stats.Crew {
		t.Errorf("visited %v, now at %d with %d crew, trip %+v", visited, s.Body, s.Crew, s.Trip)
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
