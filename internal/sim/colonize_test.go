package sim

import "testing"

// shipAtMars launches a ship of class at the home colony and puts it in
// orbit of Mars with cargo.
func shipAtMars(w *World, class int, cargo Stockpile) ShipID {
	w.launch(&w.Colonies[0], &w.Classes[class], w.Classes[class].Stats())
	s := &w.Ships[len(w.Ships)-1]
	s.Body, s.Cargo = 2, cargo
	return s.ID
}

func TestFoundColony(t *testing.T) {
	var cargo Stockpile
	cargo[Food] = 100
	cargo[Alloys] = 50
	tests := []struct {
		name         string
		class        int
		habitability int
		want         ColonyType
		people       int64
	}{
		{"settlement", 2, 60, Settlement, 10000},
		{"habitat", 2, 10, Habitat, 10000},
		{"outpost", 1, 60, Outpost, -1}, // the freighter's crew
	}
	for _, tt := range tests {
		w := solarWorld()
		w.Bodies[2].Habitability = tt.habitability
		id := shipAtMars(w, tt.class, cargo)
		crew := int64(w.Ship(id).Crew)
		if err := applyNow(w, FoundColony{Ship: id}); err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		c := w.colonyAt(2)
		want := tt.people
		if want < 0 {
			want = crew
		}
		if c == nil || c.Type != tt.want || c.Population() != want || c.Stock[Food] != 100 || c.Stock[Alloys] != 50 || c.Name != "Mars" {
			t.Errorf("%s: colony %+v", tt.name, c)
		}
		if w.Ship(id) != nil {
			t.Errorf("%s: ship not used up", tt.name)
		}
		if c.Count(PowerPlant, 0) != 1 || (tt.want == Habitat) != (c.Count(HabitatModule, 0) == 1) {
			t.Errorf("%s: facilities %+v", tt.name, c.Facilities)
		}
		for range 30 * 24 {
			w.Tick() // the new colony runs without trouble
		}
	}
}

func TestFoundColonyRefused(t *testing.T) {
	w := solarWorld()
	id := shipAtMars(w, 2, Stockpile{})
	w.Ship(id).Body = 1 // home already has a colony
	if applyNow(w, FoundColony{Ship: id}) == nil {
		t.Error("second colony on a body accepted")
	}
	w.Ship(id).Body = 0
	if applyNow(w, FoundColony{Ship: id}) == nil {
		t.Error("colony on a star accepted")
	}
	w.Ship(id).Body, w.Ship(id).Trip = NoBody, &Trip{Target: 2}
	if applyNow(w, FoundColony{Ship: id}) == nil {
		t.Error("colony from a travelling ship accepted")
	}
}

func TestBuildFromShip(t *testing.T) {
	w := solarWorld()
	var cargo Stockpile
	for _, a := range Facilities[Mine].Cost {
		cargo[a.Resource] = a.Tonnes
	}
	id := shipAtMars(w, 1, cargo)
	if applyNow(w, BuildFromShip{Ship: id, Type: Mine, Product: Metals}) == nil {
		t.Error("built with no colony")
	}
	w.Ship(id).Body = 1
	home := &w.Colonies[0]
	before := home.Count(Mine, Metals)
	if err := applyNow(w, BuildFromShip{Ship: id, Type: Mine, Product: Metals}); err != nil {
		t.Fatal(err)
	}
	if home.Count(Mine, Metals) != before+1 || w.Ship(id).Cargo.Total() != 0 {
		t.Error("mine not built from cargo")
	}
	if applyNow(w, BuildFromShip{Ship: id, Type: Mine, Product: Metals}) == nil {
		t.Error("built with an empty hold")
	}
}

// applyNow applies cmd without light lag, to test the command itself.
func applyNow(w *World, cmd Command) error { return cmd.apply(w) }
