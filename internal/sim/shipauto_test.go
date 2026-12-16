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
