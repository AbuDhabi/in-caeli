package sim

import "testing"

// ark is the index of the Ark in StartingClasses.
const ark = 1

// shipAtMars launches a ship of class at the home colony and puts it in
// orbit of Mars.
func shipAtMars(w *World, class int) ShipID {
	w.launch(&w.Colonies[0], &w.Classes[class], w.Classes[class].Stats())
	s := &w.Ships[len(w.Ships)-1]
	s.Body = 2
	return s.ID
}

func TestFoundColony(t *testing.T) {
	tests := []struct {
		name      string
		kind      BodyKind
		colonists bool
		want      ColonyType
	}{
		{"surface", KindRocky, true, Surface},
		{"habitat", KindGasGiant, true, Habitat},
		{"crew only", KindRocky, false, Surface},
	}
	for _, tt := range tests {
		w := solarWorld()
		w.Bodies[2].Kind = tt.kind
		id := shipAtMars(w, ark)
		s := w.Ship(id)
		if !tt.colonists {
			s.Colonists = 0
		}
		want := s.Colonists + int64(s.Crew) // the crew stays with the colonists
		if tt.colonists && s.Colonists != 8000 {
			t.Fatalf("%s: ark carries %d colonists", tt.name, s.Colonists)
		}
		if err := applyNow(w, FoundColony{Ship: id}); err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		c := w.ColonyAt(2)
		if c == nil || c.Type != tt.want || c.Population() != want || want == 0 || c.Name != "Mars" {
			t.Errorf("%s: colony %+v", tt.name, c)
		}
		if c != nil && c.Stability < 40 {
			t.Errorf("%s: starts with stability %g", tt.name, c.Stability)
		}
		if w.Ship(id) != nil {
			t.Errorf("%s: ship not used up", tt.name)
		}
		if homes := int(tt.want - Surface); c.Count(CompactHabitat) != homes || len(c.Facilities) != homes {
			t.Errorf("%s: facilities %+v", tt.name, c.Facilities)
		}
		for range 30 * 24 {
			w.Tick() // the new colony runs without trouble
		}
		if c := w.ColonyAt(2); c.Failing || c.Population() < want*99/100 { // a nearly full habitat shrinks a little
			t.Errorf("%s: after a month %d of %d people, life support met %g", tt.name, c.Population(), want, w.Met(c, JobLifeSupport))
		}
	}
}

// Only a ship with a colony module founds a colony.
func TestFoundColonyNeedsModule(t *testing.T) {
	w := solarWorld()
	id := shipAtMars(w, 0) // a survey ship
	if applyNow(w, FoundColony{Ship: id}) == nil || w.ColonyAt(2) != nil {
		t.Error("a survey ship founded a colony")
	}
}

// An automated colony ship takes colonists and their supplies by default.
// Unloaded, it founds an empty colony: no people, no robots, and it stays
// calm until people come.
func TestFoundEmptyColony(t *testing.T) {
	w := solarWorld()
	w.learn(TechAutonomousProbes) // the automation core needs it
	w.Bodies[2].Habitability = 60
	w.Classes = append(w.Classes, ShipClass{Name: "Probe ark", Parts: []Part{
		{CompHull, 4}, {CompThermalRocket, 4}, {CompTank, 40},
		{CompAutomationCore, 1}, {CompColonyModule, 1}, {CompRelay, 1},
	}})
	id := shipAtMars(w, len(w.Classes)-1)
	s := w.Ship(id)
	if !s.Stats.Automated || s.Colonists != 8000 || s.Crew != 0 || !near(s.SupplyDays(), passengerDays) {
		t.Fatalf("automated ship launched with %d colonists, %d crew, %g days of supplies", s.Colonists, s.Crew, s.SupplyDays())
	}
	s.Body = w.Home // unload at home
	if err := applyNow(w, Settle{Ship: id}); err != nil {
		t.Fatal(err)
	}
	s.Body = 2
	if err := applyNow(w, FoundColony{Ship: id}); err != nil {
		t.Fatal(err)
	}
	c := w.ColonyAt(2)
	if c == nil || c.Type != Surface || c.Population() != 0 || len(c.Pops) != 0 {
		t.Fatalf("colony %+v", c)
	}
	if c.Count(CompactRelay) != 1 || len(c.Facilities) != 1 {
		t.Errorf("facilities %+v", c.Facilities)
	}
	for range 40 * 24 {
		w.Tick()
	}
	if c := w.ColonyAt(2); c.Population() != 0 || c.Unrest != Calm || c.Stability != 100 {
		t.Errorf("after 40 days: %+v", c)
	}
}

// Automated ships with people aboard may not outlast their supplies, but
// empty ones may.
func TestAutomatedShipsFeedPeople(t *testing.T) {
	w := solarWorld()
	w.learn(TechAutonomousProbes)
	cl := ShipClass{Name: "Probe liner", Parts: []Part{{CompHull, 4}, {CompThermalRocket, 4}, {CompTank, 100},
		{CompAutomationCore, 1}, {CompPassengerCabin, 1}, {CompFissionReactor, 1}}}
	w.launch(&w.Colonies[0], &cl, cl.Stats())
	s := &w.Ships[0]
	if !near(s.Supplies, s.Stats.Supplies) {
		t.Errorf("%g of %g crew-days aboard", s.Supplies, s.Stats.Supplies)
	}
	if err := (LoadColonists{Ship: s.ID}).apply(w); err != nil || s.Colonists != 2000 {
		t.Fatalf("%d passengers: %v", s.Colonists, err)
	}
	s.Supplies = 2000 * 2000 // days enough for this slow ship
	if _, _, err := w.PlanTrip(s, 2); err != nil {
		t.Errorf("supplied passengers stay: %v", err)
	}
	s.Supplies = 0
	if _, _, err := w.PlanTrip(s, 2); err == nil {
		t.Error("passengers leave without supplies")
	}
	s.Colonists = 0
	if _, _, err := w.PlanTrip(s, 2); err != nil {
		t.Errorf("an empty automated ship needs supplies: %v", err)
	}
}

// Off a surface each colony module unpacks one compact habitat.
func TestHabitatPerModule(t *testing.T) {
	w := solarWorld()
	w.Classes = append(w.Classes, ShipClass{Name: "Twin ark", Parts: []Part{
		{CompHull, 4}, {CompThermalRocket, 4}, {CompBulkTank, 10},
		{CompColonyModule, 2}, {CompQuarters, 1}, {CompSupplies, 3}, {CompFissionReactor, 2},
	}})
	id := shipAtMars(w, len(w.Classes)-1)
	w.Bodies[2].Kind = KindGasGiant
	want := 16000 + int64(w.Ship(id).Crew)
	if err := applyNow(w, FoundColony{Ship: id}); err != nil {
		t.Fatal(err)
	}
	c := w.ColonyAt(2)
	if c.Population() != want || c.Count(CompactHabitat) != 2 {
		t.Errorf("%d people, facilities %+v", c.Population(), c.Facilities)
	}
	if c.capacity(w) < float64(want) {
		t.Errorf("houses %g of %d", c.capacity(w), want)
	}
}

// A crew of a handful grows: fractions of a person carry over months.
func TestSmallCrewGrows(t *testing.T) {
	w, c := bareColony(20)
	for range 10 * 12 {
		w.grow(c)
	}
	if n := c.Population(); n <= 20 || n > 30 {
		t.Errorf("20 people became %d in 10 years", n)
	}
}

// The Ark needs about a year to Mars.
func TestArkFlies(t *testing.T) {
	cl := StartingClasses()[ark]
	st := cl.Stats()
	if dv := st.DeltaV(st.Propellant, 0); dv < 15e3 {
		t.Errorf("Ark delta-v %g m/s", dv)
	}
	if a := st.Acceleration(st.Propellant, 0); a < 1e-3 {
		t.Errorf("Ark acceleration %g m/s²", a)
	}
}

func TestFoundColonyRefused(t *testing.T) {
	w := solarWorld()
	id := shipAtMars(w, ark)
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
	id := shipAtMars(w, ark)
	if err := applyNow(w, Settle{Ship: id}); err == nil {
		t.Error("settled where there is no colony")
	}
	applyNow(w, FoundColony{Ship: id})
	mars := &w.Colonies[1]
	pop := mars.Population()

	id = shipAtMars(w, ark)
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

// marsColony founds a small habitat on Mars.
func marsColony(t *testing.T) *World {
	t.Helper()
	w := solarWorld()
	if err := applyNow(w, FoundColony{Ship: shipAtMars(w, ark)}); err != nil {
		t.Fatal(err)
	}
	return w
}

func runDays(w *World, n int) {
	for range n * 24 {
		w.Tick()
	}
}
