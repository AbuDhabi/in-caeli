package sim

import (
	"slices"
	"testing"
)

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
	mars.Infrastructure = 1e6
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
		{"no infrastructure", func(c *Colony) { c.Infrastructure = 15000 }, false},
		{"unrest", func(c *Colony) { c.Stability = 20 }, false},
	}
	for _, tt := range tests {
		w, mars, _ := resettleWorld()
		tt.edit(mars)
		if got := w.canTake(mars, 10000, 0); got != tt.want {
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

	// Of two destinations the liner goes to the one with fewer people, even if
	// it is farther, unless its supplies do not last that long.
	for _, tt := range []struct {
		name   string
		people int64
		orbit  float64 // AU
		want   BodyID
	}{
		{"emptier", 100, 1.7, 3},
		{"fuller", 5e5, 1.7, 2},
		{"emptier but out of reach", 100, 5, 2},
	} {
		w, mars, s = resettleWorld()
		w.Bodies = append(w.Bodies, w.Bodies[2])
		b := &w.Bodies[3]
		b.ID, b.Name, b.Orbit.A = 3, "Far", tt.orbit*AU
		other := *mars
		other.ID, other.Body, other.Pops = 2, 3, slices.Clone(mars.Pops)
		other.Pops[0].Size = tt.people
		w.Colonies = append(w.Colonies, other)
		if !w.canTake(&w.Colonies[2], 10000, 0) {
			t.Fatalf("%s: cannot take settlers", tt.name)
		}
		if w.resettlement(false); s.Trip == nil || s.Trip.Target != tt.want || s.Colonists != 10000 {
			t.Errorf("%s: %d aboard, trip %+v", tt.name, s.Colonists, s.Trip)
		}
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

// An empty liner does not starve its crew on the way back to a source: it
// refuels first where it can, and waits at the colony where it cannot.
func TestLinerFeedsCrew(t *testing.T) {
	for _, tt := range []struct {
		name  string
		days  float64 // supplies
		crew  bool
		depot bool   // a refinery on a moon of Mars
		want  BodyID // NoBody: it stays
	}{
		{"supplied", 1e5, true, false, 0},
		{"hungry", 5, true, false, NoBody},
		{"hungry, refinery near", 5, true, true, 3},
		{"no crew", 5, false, false, 0},
	} {
		w, mars, s := resettleWorld()
		w.Bodies = append(w.Bodies, w.Bodies[2])
		moon := &w.Bodies[3]
		moon.ID, moon.Name, moon.Parent, moon.Orbit.A = 3, "Moon", mars.Body, 1e7
		if tt.depot {
			w.Colonies = append(w.Colonies, Colony{ID: 2, Name: "Depot", Body: 3})
			w.Colonies[2].Facilities[Refinery] = true
		}
		s.Body, s.Propellant = 2, s.Stats.Propellant/2
		s.Supplies = tt.days * float64(s.Crew)
		if !tt.crew {
			s.Crew, s.Stats.Crew, s.Stats.Automated = 0, 0, true
		}
		want := tt.want
		if want == 0 {
			want = w.Home
		}
		w.resettlement(false)
		if got := s.TripTarget(); want == NoBody && s.Trip != nil || want != NoBody && got != want {
			t.Errorf("%s: trip to %d, want %d", tt.name, got, want)
		}
	}
}
