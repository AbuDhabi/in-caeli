package sim

import (
	"testing"
)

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
		c := w.ColonyAt(2)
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
		if c.Count(NuclearPlant, 0) != 1 || (tt.want == Habitat) != (c.Count(HabitatModule, 0) == 1) {
			t.Errorf("%s: facilities %+v", tt.name, c.Facilities)
		}
		for range 30 * 24 {
			w.Tick() // the new colony runs without trouble
		}
	}
}

func TestFoundAutomatedSite(t *testing.T) {
	w := solarWorld()
	w.learn(TechAutonomousProbes) // the automation core needs it
	w.Bodies[2].Habitability = 60 // would be a settlement with colonists
	w.Bodies[2].Deposits = []Deposit{{Resource: Metals, Amount: 1e9, Access: 1}}
	// A fully automated ship with a colony module: it takes nobody aboard.
	w.Classes = append(w.Classes, ShipClass{Name: "Probe ark", Parts: []Part{
		{CompHull, 4}, {CompThermalRocket, 4}, {CompTank, 40},
		{CompAutomationCore, 1}, {CompColonyModule, 1}, {CompCargo, 2},
	}})
	id := shipAtMars(w, len(w.Classes)-1, Stockpile{Food: 100, Alloys: 50})
	s := w.Ship(id)
	if !s.Stats.Automated || s.Colonists != 0 || s.Crew != 0 {
		t.Fatalf("automated ship launched with people: stats %+v colonists %d crew %d", s.Stats, s.Colonists, s.Crew)
	}
	if err := applyNow(w, FoundColony{Ship: id}); err != nil {
		t.Fatal(err)
	}
	c := w.ColonyAt(2)
	if c == nil || c.Type != AutomatedSite || c.Population() != 0 || len(c.Pops) != 0 {
		t.Fatalf("colony %+v", c)
	}
	if c.Stock[Food] != 100 || c.Stock[Alloys] != 50 || c.Count(NuclearPlant, 0) != 1 || c.Count(Mine, Metals) != 1 {
		t.Errorf("stock or facilities %+v %+v", c.Stock, c.Facilities)
	}
	if w.Ship(id) != nil {
		t.Error("ship not used up")
	}
	for range 40 * 24 {
		w.Tick() // the site runs unmanned, including monthly steps
	}
	if c := w.ColonyAt(2); c.Type != AutomatedSite || c.Population() != 0 || c.Unrest != Calm || c.Stability != 100 {
		t.Errorf("after 40 days: %+v unrest %v stability %v", c, c.Unrest, c.Stability)
	} else if c.Stock[Metals] <= 0 {
		t.Errorf("robot mine produced nothing: stock %+v", c.Stock)
	}
}

// A colony module unpacks a local industry: freighters cannot carry the
// millions of tonnes a facility costs.
func TestColonyKitIndustry(t *testing.T) {
	tests := []struct {
		name     string
		deposits []Deposit
		mines    [2]int // silicates, metals
		refinery int
	}{
		{"silicates and metals", []Deposit{{Resource: Silicates, Amount: 1e12, Access: 1}, {Resource: Metals, Amount: 1e12, Access: 2}}, [2]int{1, 1}, 1},
		{"silicates only", []Deposit{{Resource: Silicates, Amount: 1e12, Access: 1}}, [2]int{1, 0}, 0},
		{"metals mined out", []Deposit{{Resource: Metals, Amount: 0, Access: 1}}, [2]int{0, 0}, 0},
	}
	for _, tt := range tests {
		w := solarWorld()
		w.Bodies[2].Habitability = 60
		w.Bodies[2].Deposits = tt.deposits
		if err := applyNow(w, FoundColony{Ship: shipAtMars(w, 2, Stockpile{})}); err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		c := w.ColonyAt(2)
		got := [5]int{c.Count(Mine, Silicates), c.Count(Mine, Metals), c.Count(Refinery, Alloys), c.Count(Factory, Components), c.Count(ConstructionYard, 0)}
		if want := [5]int{tt.mines[0], tt.mines[1], tt.refinery, 1, 1}; got != want {
			t.Errorf("%s: silicate and metal mines, refinery, components factory, yard %v, want %v", tt.name, got, want)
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

func applyNow(w *World, cmd Command) error { return cmd.apply(w) }

func TestSettleAndLoadColonists(t *testing.T) {
	w := solarWorld()
	id := shipAtMars(w, 2, Stockpile{})
	if err := applyNow(w, Settle{Ship: id}); err == nil {
		t.Error("settled where there is no colony")
	}
	applyNow(w, FoundColony{Ship: id})
	mars := &w.Colonies[1]
	pop := mars.Population()

	id = shipAtMars(w, 2, Stockpile{})
	s := w.Ship(id)
	n := s.Colonists
	if err := applyNow(w, Settle{Ship: id}); err != nil || mars.Population() != pop+n || s.Colonists != 0 {
		t.Fatalf("settle: %v, population %d (was %d), ship keeps %d", err, mars.Population(), pop, s.Colonists)
	}
	if w.Ship(id) == nil {
		t.Fatal("settling used up the ship")
	}
	if applyNow(w, Settle{Ship: id}) == nil {
		t.Error("settled an empty ship")
	}
	// A colony of 15 000 cannot spare 10 000; the home world can.
	mars.Pops[0].Size = 15000
	if applyNow(w, LoadColonists{Ship: id}) == nil {
		t.Error("loaded more than half of Mars")
	}
	s.Body = w.Home
	home := w.Colonies[0].Population()
	if err := applyNow(w, LoadColonists{Ship: id}); err != nil || s.Colonists != s.Stats.Colonists || w.Colonies[0].Population() != home-s.Colonists {
		t.Errorf("load at home: %v, %d colonists", err, s.Colonists)
	}
}
