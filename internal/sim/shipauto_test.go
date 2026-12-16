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
