package sim

import "testing"

func TestSurvey(t *testing.T) {
	w := solarWorld()
	if !w.Surveyed(1) || w.Surveyed(2) || w.SurveyOf(2).Level != Observed {
		t.Fatal("starting knowledge wrong")
	}
	w.launch(&w.Colonies[0], &w.Classes[0], w.Classes[0].Stats())
	s := &w.Ships[0]
	s.Body = 2 // in orbit of Mars
	days := 0
	for !w.Surveyed(2) && days < 1000 {
		for range 24 {
			w.Tick()
		}
		days++
	}
	if want := int(OrbitalSurveyWork / s.Stats.Survey); days != want {
		t.Errorf("survey took %d days, want %d", days, want)
	}
}

func TestSurveyNeedsInstruments(t *testing.T) {
	w := solarWorld()
	w.launch(&w.Colonies[0], &w.Classes[1], w.Classes[1].Stats()) // no survey sensors
	w.Ships[0].Body = 2
	for range 100 * 24 {
		w.Tick()
	}
	if w.Surveyed(2) {
		t.Error("a ship without sensors surveyed Mars")
	}
}

func TestSurveyOldSave(t *testing.T) {
	w := &World{}
	if w.SurveyOf(3).Level != Observed {
		t.Error("missing survey entry is not observed")
	}
}
