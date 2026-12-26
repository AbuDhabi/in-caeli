package sim

import (
	"math"
	"testing"
)

// tugWorld is solarWorld with a tug (thermal rocket, tanks, tug module) and an
// empty-tanked Pathfinder at home.
func tugWorld() (w *World, tug, wreck ShipID) {
	w = solarWorld()
	home := &w.Colonies[0]
	cl := ShipClass{Name: "Tug", Parts: []Part{{CompHull, 1}, {CompThermalRocket, 2}, {CompTank, 2}, {CompQuarters, 1}, {CompSupplies, 4}, {CompTug, 1}}}
	w.launch(home, &cl, cl.Stats())
	tug = w.Ships[len(w.Ships)-1].ID
	w.launch(home, &w.Classes[0], w.Classes[0].Stats())
	wreck = w.Ships[len(w.Ships)-1].ID
	w.Ship(wreck).Propellant = 0
	return w, tug, wreck
}

func TestTow(t *testing.T) {
	w, tug, wreck := tugWorld()
	if applyNow(w, TowShip{Tug: wreck, Target: tug}) == nil {
		t.Error("a ship without a tug module took another in tow")
	}
	alone, _, err := w.PlanTrip(w.Ship(tug), 2)
	if err != nil {
		t.Fatal(err)
	}
	if err := applyNow(w, TowShip{Tug: tug, Target: wreck}); err != nil {
		t.Fatal(err)
	}
	if applyNow(w, MoveShip{Ship: wreck, Target: 2}) == nil {
		t.Error("a ship in tow flew on its own")
	}
	towing, dvTowing, err := w.PlanTrip(w.Ship(tug), 2)
	if err != nil {
		t.Fatal(err)
	}
	if towing.Arrive <= alone.Arrive || towing.Accel >= alone.Accel {
		t.Errorf("tow does not slow the tug: %v vs %v, accel %g vs %g", towing.Arrive, alone.Arrive, towing.Accel, alone.Accel)
	}
	before := w.Ship(tug).Propellant
	if err := applyNow(w, MoveShip{Ship: tug, Target: 2}); err != nil {
		t.Fatal(err)
	}
	s := w.Ship(tug)
	burned := before - s.Propellant
	if want := s.Stats.PropellantFor(dvTowing, before, w.carried(s)); math.Abs(burned-want) > 1e-6*want {
		t.Errorf("burned %g kg, want %g", burned, want)
	}
	if wr := w.Ship(wreck); wr.Trip == nil || wr.Trip.Arrive != s.Trip.Arrive {
		t.Fatal("the towed ship does not fly with the tug")
	}
	runDays(w, int((s.Trip.Arrive-w.Time)/Day)+2)
	if w.Ship(tug).Body != 2 || w.Ship(wreck).Body != 2 {
		t.Fatalf("tug at %d, towed ship at %d", w.Ship(tug).Body, w.Ship(wreck).Body)
	}
	if err := applyNow(w, ReleaseTow{Tug: tug}); err != nil || w.Tug(w.Ship(wreck)) != nil {
		t.Errorf("release: %v", err)
	}
}

func TestScrap(t *testing.T) {
	w, tug, wreck := tugWorld()
	home := &w.Colonies[0]
	pop := home.Population()
	home.Queue = []BuildItem{{Type: DefenseLaser}}
	s := w.Ship(tug)
	want, crew := scrapReturn*s.Stats.Points, s.Crew
	s.Marines, s.Army = 1000, 1e6
	if err := applyNow(w, ScrapShip{Ship: tug}); err != nil {
		t.Fatal(err)
	}
	if w.Ship(tug) != nil || home.Queue[0].Progress != want || home.Population() != pop+int64(crew) {
		t.Errorf("scrapped at home: %g points in the project, want %g; people %d (was %d)", home.Queue[0].Progress, want, home.Population(), pop)
	}
	if home.Marines != 1000 || home.Army != 1e6 {
		t.Errorf("%g marines and an army of %g left the ship", home.Marines, home.Army)
	}

	// Away from a shipyard, the ship flies to one first.
	wr := w.Ship(wreck)
	wr.Propellant = wr.Stats.Propellant
	if err := applyNow(w, MoveShip{Ship: wreck, Target: 2}); err != nil {
		t.Fatal(err)
	}
	runDays(w, int((wr.Trip.Arrive-w.Time)/Day)+2)
	wr = w.Ship(wreck)
	wr.Propellant = wr.Stats.Propellant
	if err := applyNow(w, ScrapShip{Ship: wreck}); err != nil {
		t.Fatal(err)
	}
	if wr.Task.Kind != TaskScrap || wr.Trip == nil || wr.Trip.Target != w.Home {
		t.Fatalf("not sent to the shipyard: %+v", wr.Task)
	}
	runDays(w, int((wr.Trip.Arrive-w.Time)/Day)+2)
	if w.Ship(wreck) != nil {
		t.Error("not scrapped on arrival")
	}
}

func TestTowInWarp(t *testing.T) {
	w := twoSystems()
	home := &w.Colonies[0]
	cl := w.Classes[wayfarer]
	cl.Parts = append(append([]Part(nil), cl.Parts...), Part{CompTug, 1}, Part{CompSupplies, 2})
	w.launch(home, &cl, cl.Stats())
	tug := &w.Ships[len(w.Ships)-1]
	tug.WarpFuel = tug.Stats.WarpFuel
	tugID := tug.ID
	w.launch(home, &w.Classes[0], w.Classes[0].Stats())
	wreck := w.Ships[len(w.Ships)-1].ID
	if err := applyNow(w, TowShip{Tug: tugID, Target: wreck}); err != nil {
		t.Fatal(err)
	}
	if err := applyNow(w, SendToSystem{Ship: tugID, System: 1}); err != nil {
		t.Fatal(err)
	}
	tr := w.Ship(tugID).Trip
	if wr := w.Ship(wreck); wr.Trip == nil || wr.Trip.FTL == nil {
		t.Fatal("the towed ship is not in warp with the tug")
	}
	runDays(w, int((tr.Arrive-w.Time)/Day)+2)
	if b := w.Ship(wreck).Body; b == NoBody || w.SystemOf(b) != 1 {
		t.Errorf("towed ship at body %d, not in the far system", b)
	}
}

func TestScuttle(t *testing.T) {
	tests := []struct {
		name string
		crew int
	}{
		{"crewed", 50},
		{"empty", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, tug, wreck := tugWorld()
			applyNow(w, TowShip{Tug: tug, Target: wreck})
			s := w.Ship(tug)
			s.Crew, s.Colonists = tt.crew, 0
			pop := w.Colonies[0].Population()
			if err := applyNow(w, ScuttleShip{Ship: tug}); err != nil {
				t.Fatal(err)
			}
			if w.Ship(tug) != nil {
				t.Fatal("ship still there")
			}
			if w.Tug(w.Ship(wreck)) != nil || w.Ship(wreck).TowedBy != 0 {
				t.Error("towed ship still linked")
			}
			if w.Colonies[0].Population() != pop {
				t.Error("people salvaged")
			}
		})
	}
}
