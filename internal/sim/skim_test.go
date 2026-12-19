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
	w.Research.Known[TechHelium3Skimming] = true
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
