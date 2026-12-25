package sim

import "testing"

// resettleWorld has the home world as a source and a colony on Mars as a
// destination, and an empty
// liner at home.
func resettleWorld() (*World, *Colony, *Ship) {
	w := solarWorld()
	w.Bodies[2].Orbit.MeanAnomaly0 = 0 // Mars near Earth
	applyNow(w, FoundColony{Ship: shipAtMars(w, ark)})
	home, mars := &w.Colonies[0], &w.Colonies[1]
	home.Migration, mars.Migration = MigrationSource, MigrationDestination
	home.Stability, mars.Stability = 80, 80
	mars.Space = 1e6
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
		{"room", func(c *Colony) {}, true},
		{"not a destination", func(c *Colony) { c.Migration = MigrationSource }, false},
		{"life support short", func(c *Colony) { c.Share[JobLifeSupport] /= 2 }, false},
		{"no room", func(c *Colony) { c.Pops[0].Size = peoplePerEarth }, false},
		{"no living space", func(c *Colony) { c.Space = 15000 }, false},
		{"unrest", func(c *Colony) { c.Stability = 20 }, false},
	}
	for _, tt := range tests {
		w, mars, _ := resettleWorld()
		tt.edit(mars)
		if got := w.canTake(mars, 10000); got != tt.want {
			t.Errorf("%s: %v", tt.name, got)
		}
	}
}

func TestResettlement(t *testing.T) {
	w, mars, s := resettleWorld()
	if s.Stats.Passengers != 10000 || applyNow(w, FoundColony{Ship: s.ID}) == nil {
		t.Fatal("liner stats, or a liner founded a colony")
	}
	pop := mars.Population()
	w.resettlement(false)
	if s.Colonists != 10000 || s.Trip == nil || s.Trip.Target != mars.Body || s.Task.Kind != TaskResettle {
		t.Fatalf("liner did not load and leave: %d aboard, task %v", s.Colonists, s.Task)
	}
	s.Trip, s.Body = nil, mars.Body
	w.resettlement(false)
	if mars.Population() != pop+10000 || s.Colonists != 0 || s.Task.Kind != TaskNone {
		t.Errorf("not settled: Mars %d (was %d), %d aboard", mars.Population(), pop, s.Colonists)
	}
	// Mars could take more: the empty liner flies back to the source.
	w.resettlement(false)
	if s.Trip == nil || s.Trip.Target != w.Home || s.Colonists != 0 {
		t.Errorf("empty liner did not return to the source: trip %+v", s.Trip)
	}

	// A source and a destination are not enough: Mars has no spare life support.
	w, mars, s = resettleWorld()
	mars.Share[JobLifeSupport] = 0
	w.resettlement(false)
	if s.Colonists != 0 || s.Trip != nil {
		t.Error("liner left for a destination that cannot feed them")
	}

	w, _, s = resettleWorld()
	w.Resettlement.Mode = Advised
	w.resettlement(false)
	if len(w.Resettlement.Proposals) != 1 || s.Trip != nil {
		t.Fatalf("advised: %v", w.Resettlement.Proposals)
	}
	applyNow(w, AcceptResettlement{})
	if s.Trip == nil || s.Colonists == 0 {
		t.Error("accepted proposal not carried out")
	}
}
