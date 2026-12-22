package sim

import (
	"math"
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
		// The colony module unpacks its compact kit; an outpost's
		// freighter has none, so it gets nothing.
		kit := 1
		if tt.want == Outpost {
			kit = 0
		}
		if c.Count(CompactHabitat, 0) != kit || c.Count(CompactFarm, Food) != kit || c.Count(CompactNuclearPlant, 0) != kit || len(c.Facilities) != 3*kit {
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
	s.Kits = []Kit{{Mine, Metals, 100}} // a mine carried in the hold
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
	if c.Stock[Food] != 100 || c.Stock[Alloys] != 50 || c.Count(CompactNuclearPlant, 0) != 1 || c.Count(Mine, Metals) != 1 {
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

// Each colony module unpacks one compact kit, with its plant's first load
// of fissiles.
func TestColonyKitPerModule(t *testing.T) {
	w := solarWorld()
	w.Classes = append(w.Classes, ShipClass{Name: "Twin ark", Parts: []Part{
		{CompHull, 4}, {CompThermalRocket, 4}, {CompBulkTank, 10},
		{CompColonyModule, 2}, {CompQuarters, 1}, {CompSupplies, 3}, {CompFissionReactor, 2},
	}})
	id := shipAtMars(w, len(w.Classes)-1, Stockpile{})
	if err := applyNow(w, FoundColony{Ship: id}); err != nil {
		t.Fatal(err)
	}
	c := w.ColonyAt(2)
	if c.Population() != 20000 || c.Count(CompactHabitat, 0) != 2 || c.Count(CompactFarm, Food) != 2 || c.Count(CompactNuclearPlant, 0) != 2 {
		t.Errorf("%d people, facilities %+v", c.Population(), c.Facilities)
	}
	if want := 2 * kitFuelDays * FissionFuel / CompactScale; math.Abs(c.Stock[Fissiles]-want) > 1e-9*want {
		t.Errorf("fissiles %g, want %g", c.Stock[Fissiles], want)
	}
	if c.capacity(w) < 20000 {
		t.Errorf("houses %g of 20000", c.capacity(w))
	}
}

// The colony module weighs and costs its compact kit, which is 1/100 of a
// full habitat, farm and nuclear plant, and takes the kit's build work.
func TestColonyModuleCarriesKit(t *testing.T) {
	m := ShipComponents[CompColonyModule]
	mass := 100.0 // t, the module itself
	work := mass * ShipDaysPerTonne
	for _, f := range []FacilityType{HabitatModule, Farm, NuclearPlant} {
		mass += f.Mass() / CompactScale
		work += Facilities[f].Work / CompactScale
	}
	if got := m.Mass / tonne; math.Abs(got-mass) > 1e-9*mass {
		t.Errorf("mass %g t, want %g", got, mass)
	}
	if math.Abs(m.Work-work) > 1e-9*work {
		t.Errorf("work %g, want %g", m.Work, work)
	}
	cost := 0.0
	for _, a := range m.Cost {
		cost += a.Tonnes
	}
	if want := mass - 100 + 200; math.Abs(cost-want) > 1e-9*want { // kit plus the module's own 200 t of goods
		t.Errorf("cost %g t, want %g", cost, want)
	}
	if Facilities[CompactHabitat].Workers != Facilities[HabitatModule].Workers/CompactScale || Facilities[CompactNuclearPlant].Output != PowerOutput/CompactScale {
		t.Error("compact facilities not scaled")
	}
	if (&World{}).FacilityAvailable(CompactFarm) {
		t.Error("compact farm can be built")
	}
}

// The Ark lifts its kit with about the delta-v it had before: about a year
// to Mars.
func TestArkFlies(t *testing.T) {
	ark := StartingClasses()[2]
	st := ark.Stats()
	if dv := st.DeltaV(st.Propellant, 0); dv < 15e3 {
		t.Errorf("Ark delta-v %g m/s", dv)
	}
	if a := st.Acceleration(st.Propellant, 0); a < 1e-3 {
		t.Errorf("Ark acceleration %g m/s²", a)
	}
	if st.Work > 4*365 { // about what the 330 t Ark took before
		t.Errorf("Ark takes %g shipyard-days", st.Work)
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

// Old saves get the new starting colony ships; other classes stay.
func TestMigrateCompactKits(t *testing.T) {
	w := solarWorld()
	w.CompactKits = false
	old := []Part{{CompHull, 4}, {CompThermalRocket, 4}, {CompTank, 40}, {CompColonyModule, 1}}
	w.Classes[2].Parts = old
	mine := ShipClass{Name: "My ark", Parts: old}
	w.Classes = append(w.Classes, mine)
	w.migrate()
	if !w.CompactKits || w.Classes[2].Parts[2].Component != CompBulkTank || w.Classes[len(w.Classes)-1].Parts[2].Component != CompTank {
		t.Errorf("classes %+v", w.Classes)
	}
}
