package sim

import "testing"

// resettleWorld has the home world as a source and a habitat on Mars as a
// destination with room and food for 10 000 more people, and an empty
// liner at home.
func resettleWorld() (*World, *Colony, *Ship) {
	w := solarWorld()
	w.Bodies[2].Orbit.MeanAnomaly0 = 0 // Mars near Earth
	applyNow(w, FoundColony{Ship: shipAtMars(w, 2, Stockpile{})})
	home, mars := &w.Colonies[0], &w.Colonies[1]
	mars.addFacilities(HabitatModule, 0, 1) // room beyond the kit's compact habitat
	home.Migration, mars.Migration = MigrationSource, MigrationDestination
	home.Stability, mars.Stability = 80, 80
	mars.Produced[Food] = float64(mars.Population()+10000) * FoodPerPerson
	w.Resettlement.Mode = Automatic
	w.launch(home, &w.Classes[caravel], w.Classes[caravel].Stats())
	return w, mars, &w.Ships[len(w.Ships)-1]
}

func TestCanTake(t *testing.T) {
	tests := []struct {
		name string
		edit func(c *Colony)
		want bool
	}{
		{"room and food", func(c *Colony) {}, true},
		{"not a destination", func(c *Colony) { c.Migration = MigrationSource }, false},
		{"short of food", func(c *Colony) { c.Short[Food] = true }, false},
		{"food only for its own people", func(c *Colony) { c.Produced[Food] = float64(c.Population()) * FoodPerPerson }, false},
		{"no housing", func(c *Colony) { c.Pops[0].Size = HabitatCapacity + HabitatCapacity/CompactScale - 1000 }, false},
		{"unrest", func(c *Colony) { c.Stability = 20 }, false},
	}
	for _, tt := range tests {
		w, mars, _ := resettleWorld()
		tt.edit(mars)
		if got := w.canTake(mars, 6000); got != tt.want {
			t.Errorf("%s: %v", tt.name, got)
		}
	}
}

func TestResettlement(t *testing.T) {
	w, mars, s := resettleWorld()
	if s.Stats.Passengers != 6000 || applyNow(w, FoundColony{Ship: s.ID}) == nil {
		t.Fatal("liner stats, or a liner founded a colony")
	}
	pop := mars.Population()
	w.resettlement()
	if s.Colonists != 6000 || s.Trip == nil || s.Trip.Target != mars.Body || s.Task.Kind != TaskResettle {
		t.Fatalf("liner did not load and leave: %d aboard, task %v", s.Colonists, s.Task)
	}
	s.Trip, s.Body = nil, mars.Body
	w.resettlement()
	if mars.Population() != pop+6000 || s.Colonists != 0 || s.Task.Kind != TaskNone {
		t.Errorf("not settled: Mars %d (was %d), %d aboard", mars.Population(), pop, s.Colonists)
	}
	// Mars could take more: the empty liner flies back to the source.
	mars.Produced[Food] = float64(mars.Population()+10000) * FoodPerPerson
	w.resettlement()
	if s.Trip == nil || s.Trip.Target != w.Home || s.Colonists != 0 {
		t.Errorf("empty liner did not return to the source: trip %+v", s.Trip)
	}

	// A source and a destination are not enough: Mars has no spare food.
	w, mars, s = resettleWorld()
	mars.Produced[Food] = 0
	w.resettlement()
	if s.Colonists != 0 || s.Trip != nil {
		t.Error("liner left for a destination that cannot feed them")
	}

	w, _, s = resettleWorld()
	w.Resettlement.Mode = Advised
	w.resettlement()
	if len(w.Resettlement.Proposals) != 1 || s.Trip != nil {
		t.Fatalf("advised: %v", w.Resettlement.Proposals)
	}
	applyNow(w, AcceptResettlement{})
	if s.Trip == nil || s.Colonists == 0 {
		t.Error("accepted proposal not carried out")
	}
}
