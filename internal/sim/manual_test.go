package sim

import "testing"

// TestManualShipsSkipped checks that every ship automation leaves a manual
// ship alone, and still sends the same ship when it is automatic.
func TestManualShipsSkipped(t *testing.T) {
	tests := []struct {
		name  string
		setup func(t *testing.T) (*World, *Ship) // an idle ship automation would send
		run   func(w *World)
	}{
		{"survey", func(t *testing.T) (*World, *Ship) {
			w := solarWorld()
			w.SurveyAuto.Mode = Automatic
			w.launch(&w.Colonies[0], &w.Classes[0], w.Classes[0].Stats())
			return w, &w.Ships[0]
		}, func(w *World) { w.surveyAutomation() }},
		{"logistics", func(t *testing.T) (*World, *Ship) {
			w := marsColony(t, Automatic)
			return w, &w.Ships[0]
		}, func(w *World) { runDays(w, 1) }},
		{"resettlement", func(t *testing.T) (*World, *Ship) {
			w, _, s := resettleWorld()
			return w, s
		}, func(w *World) { w.resettlement() }},
		{"defense", func(t *testing.T) (*World, *Ship) {
			w, _ := warWorld()
			w.Colonies = append(w.Colonies, Colony{ID: 1, Name: "Mars", Body: 2, Pops: []Pop{{Size: 1e6}}})
			w.Fleets = []Fleet{{Polity: 1, Attack: 1, HP: 1, Body: 2, Target: NoBody}}
			w.groundStep()
			w.DefenseAuto.Mode = Automatic
			return w, warship(w, sentinel)
		}, func(w *World) { w.defenseAutomation() }},
	}
	for _, tt := range tests {
		for _, manual := range []bool{true, false} {
			w, s := tt.setup(t)
			id := s.ID
			if err := applyNow(w, SetShipManual{Ship: id, Manual: manual}); err != nil {
				t.Fatal(err)
			}
			tt.run(w)
			s = w.Ship(id)
			if moved := s.Trip != nil; moved == manual {
				t.Errorf("%s, manual %v: ship sent %v, task %+v", tt.name, manual, moved, s.Task)
			}
		}
	}
}

// TestManualShipFinishesJob checks that a liner switched to manual on its
// way still settles its passengers, then takes no new job.
func TestManualShipFinishesJob(t *testing.T) {
	w, mars, s := resettleWorld()
	w.resettlement()
	if s.Task.Kind != TaskResettle {
		t.Fatalf("liner not sent: %+v", s.Task)
	}
	if err := applyNow(w, SetShipManual{Ship: s.ID, Manual: true}); err != nil {
		t.Fatal(err)
	}
	s.Trip, s.Body = nil, mars.Body
	w.resettlement()
	if s.Colonists != 0 || s.Task.Kind != TaskNone {
		t.Fatalf("manual liner did not finish its job: %d aboard, task %+v", s.Colonists, s.Task)
	}
	mars.Produced[Food] = float64(mars.Population()+10000) * FoodPerPerson
	w.resettlement()
	if s.Trip != nil {
		t.Error("manual liner took a new job")
	}
}
