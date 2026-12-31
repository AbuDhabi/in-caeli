package sim

import (
	"math"
	"strings"
	"testing"
)

// sharedWorld is Mars with a colony of ours of 1 million people, whose militia
// is 1000 strong, and one of natives of level 5 with militia times that of ours.
func sharedWorld(t *testing.T, militia float64) (w *World, ours, theirs *Colony) {
	t.Helper()
	w = marsColony(t)
	w.Systems = []System{{ID: 0, Name: "Sol", Generated: true, NumBodies: len(w.Bodies)}}
	w.Polities = []Polity{{ID: 1, Name: "Far Realm", Level: 5, Home: 2, Systems: []SystemID{0}, Info: 1, Contact: Contacted,
		Species: Species{Name: "Farfolk", Psych: [NumPsych]int{Hierarchy: 1}}}}
	w.Colonies = append(w.Colonies, Colony{ID: 2, Name: "Mars (Farfolk)", Body: 2, Owner: 1, Species: 1, Stability: 80, Loyalty: 80, Natives: 1,
		Infrastructure: 1e9, Pops: []Pop{{Species: "Farfolk"}}})
	ours, theirs = &w.Colonies[1], &w.Colonies[2]
	ours.Pops, ours.Decadence = []Pop{{Size: 1e6}}, 0
	theirs.Pops[0].Size = int64(math.Round(1e6 * militia / w.Prowess(1)))
	return w, ours, theirs
}

func TestGroundWarStarts(t *testing.T) {
	w, ours, theirs := sharedWorld(t, 1)
	ours.Decadence = 0.5
	w.groundStep()
	if ours.Fighting || ours.GarrisonLoss != 0 || theirs.GarrisonLoss != 0 {
		t.Fatal("they fight at peace")
	}
	w.startWar(&w.Polities[0])
	events := len(w.Events)
	w.groundStep()
	// A tenth of the strength of the other side, 1000 without decadence and technology.
	want := 100 * w.moraleFactor(ours) * w.PlayerFactor()
	if math.Abs(ours.GarrisonLoss-100) > 0.01 || math.Abs(theirs.GarrisonLoss-want) > 0.01 || ours.Population() >= 1e6 {
		t.Errorf("losses %g and %g, want 100 and %g; %d people", ours.GarrisonLoss, theirs.GarrisonLoss, want, ours.Population())
	}
	if ours.Decadence >= 0.5 {
		t.Error("decadence does not fall")
	}
	if !ours.Fighting || len(w.Events) != events+1 || !strings.HasPrefix(w.Events[events].Text, "Ground war on Mars") {
		t.Errorf("events %v", w.Events[events:])
	}
	w.groundStep()
	if len(w.Events) != events+1 {
		t.Error("the war is announced again")
	}
	w.endWar(&w.Polities[0])
	loss := ours.GarrisonLoss
	if w.groundStep(); ours.Fighting || ours.GarrisonLoss >= loss || ours.Owner != 0 || theirs.Owner != 1 {
		t.Error("they fight on after the peace")
	}
}

func TestGroundWarWinner(t *testing.T) {
	for _, militia := range []float64{0.5, 2} {
		w, ours, theirs := sharedWorld(t, militia)
		w.startWar(&w.Polities[0])
		for range 60 {
			w.groundStep()
		}
		winner := PolityID(0)
		if militia > 1 {
			winner = 1
		}
		if ours.Owner != winner || theirs.Owner != winner {
			t.Errorf("militia %g: ours belongs to %d, theirs to %d", militia, ours.Owner, theirs.Owner)
		}
		if w.Polities[0].War != (winner != 0) {
			t.Errorf("militia %g: war %v", militia, w.Polities[0].War)
		}
		for range 24 * 60 { // the winner can run both
			w.Tick()
		}
	}
}

// Soldiers who land there share the hits with the militia, and habitats and
// other worlds stay out of the fight.
func TestGroundWarLanding(t *testing.T) {
	w, ours, theirs := sharedWorld(t, 20)
	w.startWar(&w.Polities[0])
	s := warship(w, legion)
	s.Body, s.Marines = 2, 1800 // as strong as 9 times our militia
	w.groundStep()
	// 20 000 strong, they deal 2000: 200 to the militia and 1800 to the marines.
	if math.Abs(ours.GarrisonLoss-200) > 0.01 || s.Marines != 0 {
		t.Errorf("militia lost %g, %g marines left", ours.GarrisonLoss, s.Marines)
	}
	if want := 1000 * w.PlayerFactor(); math.Abs(theirs.GarrisonLoss-want) > 0.1 {
		t.Errorf("they lost %g, want %g", theirs.GarrisonLoss, want)
	}
	if w.Colonies[0].GarrisonLoss != 0 {
		t.Error("Earth fights, too")
	}

	w, ours, theirs = sharedWorld(t, 1)
	w.startWar(&w.Polities[0])
	ours.Type = StandardHabitat
	if w.groundStep(); ours.Fighting || theirs.GarrisonLoss != 0 || ours.GarrisonLoss != 0 {
		t.Error("a habitat fights on the ground")
	}
}

// Those who cannot be ruled fight on, down to the last of them.
func TestGroundWarDefiant(t *testing.T) {
	w, ours, theirs := sharedWorld(t, 0.0005)
	w.Polities[0].Species.Psych[Xenophobia] = 2
	w.startWar(&w.Polities[0])
	theirs.Pops[0].Size = 20
	for range 5 {
		w.groundStep()
	}
	if !theirs.Defiant || theirs.Owner != 1 || !ours.Fighting {
		t.Fatalf("defiant %v, owner %d", theirs.Defiant, theirs.Owner)
	}
	for range 60 {
		w.groundStep()
	}
	if !theirs.Gone() || w.Polities[0].War || ours.Owner != 0 {
		t.Errorf("%d of them left, war %v", theirs.Population(), w.Polities[0].War)
	}
}
