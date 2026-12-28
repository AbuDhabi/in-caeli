package sim

import "testing"

// TestOutrage checks the deeds that cost every world stability once.
func TestOutrage(t *testing.T) {
	for _, tt := range []struct {
		people int64
		want   float64
	}{{0, 0}, {1, 2}, {20, 2}, {50, 5}, {1000, 20}} {
		if got := ScuttleAnger(tt.people); got != tt.want {
			t.Errorf("%d people scuttled: %g, want %g", tt.people, got, tt.want)
		}
	}

	w, home, mars := societyWorld()
	home.Stability, mars.Stability = 80, 3
	s := w.Ship(shipAtMars(w, 0))
	s.Crew, s.Colonists, s.Marines = 10, 20, 70
	if err := applyNow(w, ScuttleShip{Ship: s.ID}); err != nil || home.Stability != 70 || mars.Stability != 0 {
		t.Errorf("scuttled 100 people: %v, stability %g and %g, want 70 and 0", err, home.Stability, mars.Stability)
	}
}

// TestBiospherePrices checks what the treatment of native life costs.
func TestBiospherePrices(t *testing.T) {
	w, home, mars := societyWorld()
	n := len(w.Bodies)
	for range 5 {
		w.Bodies = append(w.Bodies, Body{ID: BodyID(len(w.Bodies)), Name: "Eden", Biosphere: Complex})
	}
	w.Surveys = append(w.Surveys, make([]Survey, len(w.Bodies)-len(w.Surveys))...)
	for i := range 5 {
		w.Surveys[n+i] = Survey{Life: LifeConfirmed, Policy: BioProtect}
		if got, want := partOf(w, mars, "protected biospheres"), min(3, float64(i+1)); got != want {
			t.Errorf("%d protected: %+g, want %+g", i+1, got, want)
		}
	}
	for i := range 4 {
		w.Surveys[n+i].Policy = BioExploit
	}
	if got := partOf(w, home, "exploited biospheres"); got != 0 {
		t.Errorf("exploited without colonies: %+g", got)
	}
	for i := range 4 {
		w.Colonies = append(w.Colonies, Colony{ID: ColonyID(len(w.Colonies)), Body: BodyID(n + i)})
	}
	home = &w.Colonies[0]
	if got := partOf(w, home, "exploited biospheres"); got != -3 {
		t.Errorf("four exploited: %+g, want -3", got)
	}
	if w.learn(TechGeneDrives); partOf(w, home, "exploited biospheres") != 0 {
		t.Error("gene drives did not end the price")
	}

	home.Stability = 80
	w.learn(TechAtmosphericProcessors)
	if err := applyNow(w, SetBioPolicy{Body: BodyID(n), Policy: BioSterilize}); err != nil || home.Stability != 70 {
		t.Errorf("sterilized: %v, stability %g, want 70", err, home.Stability)
	}
}

// TestBombardmentPrice checks the loyalty a day of bombardment costs.
func TestBombardmentPrice(t *testing.T) {
	for _, tt := range []struct {
		name     string
		people   int64
		machines float64
		uprising bool
		want     float64
	}{
		{"people", 1e6, 0, false, 49.9},
		{"nobody", 0, 0, false, 50},
		{"machines", 1e6, 100, false, 50},
		{"our own, in an uprising", 1e6, 0, true, 49.9},
	} {
		w, home, mars := societyWorld()
		w.learn(TechKineticBombardment)
		w.Colonies = append(w.Colonies, Colony{ID: 2, Body: 1, Type: StandardHabitat, Loyalty: 50, Pops: []Pop{{Species: "human", Size: 1000}}})
		home, mars = &w.Colonies[0], &w.Colonies[1]
		home.Loyalty = 100
		s := w.Ship(shipAtMars(w, 0))
		s.Bombard, s.Stats.Attack = true, 100
		mars.Facilities[Fortifications] = true
		mars.Pops[0].Size, mars.Machines = tt.people, tt.machines
		if tt.uprising {
			w.startUprising(mars, &uprisingSources[0], 0.5)
			w.uprisingStep(mars)
		} else {
			w.Polities = []Polity{{ID: 1, Level: -1, War: true}}
			mars.Owner = 1
			w.bombard(mars)
		}
		if got := w.Colonies[2].Loyalty; !near(got, tt.want) || !near(home.Loyalty, tt.want+50) {
			t.Errorf("%s: loyalty %g, want %g; the capital's %g", tt.name, got, tt.want, home.Loyalty)
		}
	}
}
