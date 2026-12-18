package sim

import (
	"math"
	"testing"
)

// tugWorld is solarWorld with a tug (thermal rocket, tanks, tow rig) and an
// empty-tanked Mule at home, and a shipyard at the capital.
func tugWorld() (w *World, tug, wreck ShipID) {
	w = solarWorld()
	home := &w.Colonies[0]
	home.addFacilities(Shipyard, 0, 1)
	home.Stock[Propellant] = 1e5
	cl := ShipClass{Name: "Tug", Parts: []Part{{CompHull, 1}, {CompThermalRocket, 2}, {CompTank, 6}, {CompQuarters, 1}, {CompSupplies, 4}, {CompTowRig, 1}}}
	w.launch(home, &cl, cl.Stats())
	tug = w.Ships[len(w.Ships)-1].ID
	w.launch(home, &w.Classes[1], w.Classes[1].Stats())
	wreck = w.Ships[len(w.Ships)-1].ID
	w.Ship(wreck).Propellant = 0
	return w, tug, wreck
}

func TestTow(t *testing.T) {
	w, tug, wreck := tugWorld()
	if applyNow(w, TowShip{Tug: wreck, Target: tug}) == nil {
		t.Error("a ship without a tow rig took another in tow")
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
	alloys, pop := home.Stock[Alloys], home.Population()
	s := w.Ship(tug)
	cost, crew := s.Stats.Cost[Alloys], s.Crew
	if err := applyNow(w, ScrapShip{Ship: tug}); err != nil {
		t.Fatal(err)
	}
	if w.Ship(tug) != nil || home.Stock[Alloys] != alloys+scrapReturn*cost || home.Population() != pop+int64(crew) {
		t.Errorf("scrapped at home: alloys %g (was %g, cost %g), people %d (was %d)", home.Stock[Alloys], alloys, cost, home.Population(), pop)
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
	home.Stock[Propellant] = 1e5
	cl := w.Classes[wayfarer]
	cl.Parts = append(append([]Part(nil), cl.Parts...), Part{CompTowRig, 1}, Part{CompSupplies, 2})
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

func TestScuttleAnger(t *testing.T) {
	tests := []struct {
		people int64
		want   float64
	}{
		{0, 0},
		{4, scuttleMinAnger},
		{100, 10},
		{10000, scuttleMaxAnger},
	}
	for _, tt := range tests {
		if got := ScuttleAnger(tt.people); got != tt.want {
			t.Errorf("ScuttleAnger(%d) = %g, want %g", tt.people, got, tt.want)
		}
	}
}

func TestScuttle(t *testing.T) {
	tests := []struct {
		name  string
		crew  int
		angry bool
	}{
		{"crewed", 50, true},
		{"empty", 0, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, tug, wreck := tugWorld()
			w.startPolitics()
			applyNow(w, TowShip{Tug: tug, Target: wreck})
			s := w.Ship(tug)
			s.Crew, s.Colonists = tt.crew, 0
			pop := w.Colonies[0].Population()
			labor, mil := w.Politics.Factions[Labor].Loyalty, w.Politics.Factions[MilitaryFaction].Loyalty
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
			gotL, gotM := w.Politics.Factions[Labor].Loyalty, w.Politics.Factions[MilitaryFaction].Loyalty
			want := ScuttleAnger(int64(tt.crew))
			if labor-gotL != want || mil-gotM != want || tt.angry != (want > 0) {
				t.Errorf("loyalty lost: labor %g, military %g, want %g", labor-gotL, mil-gotM, want)
			}
		})
	}
}
