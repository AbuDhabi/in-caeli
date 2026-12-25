package sim

import (
	"slices"
	"strings"
	"testing"
)

// farSystems returns twoSystems with n generated systems beyond, 1 to n, each
// step light-years from the last and with a colony of 1 million without a
// relay: colony k in system k.
func farSystems(n int, step float64) *World {
	w := twoSystems()
	sun := w.Systems[1].Star
	w.Systems = w.Systems[:1]
	for i := 1; i <= n; i++ {
		w.Systems = append(w.Systems, System{ID: SystemID(i), Name: "Far", X: step * float64(i), Star: sun})
		if err := w.EnsureSystem(SystemID(i)); err != nil {
			panic(err)
		}
		w.Colonies = append(w.Colonies, Colony{ID: ColonyID(i), Name: string(rune('A' + i - 1)), Body: w.Systems[i].FirstBody + 1,
			Pops: []Pop{{Species: "human", Size: 1e6 * int64(i)}}, Stability: 50, Loyalty: 50})
		w.startJobs(&w.Colonies[i])
	}
	return w
}

// relayShip puts an idle ship with a relay module in system sys.
func relayShip(w *World, sys SystemID) ShipID {
	s := scout(w)
	s.Manual = true
	s.Body = w.Systems[sys].FirstBody + 1
	return s.ID
}

// nextMonth ticks w past the start of the next month.
func nextMonth(w *World) {
	for w.Tick(); !w.Time.IsMonthStart(); {
		w.Tick()
	}
}

// has reports whether the event log mentions text.
func has(w *World, text string) bool {
	return slices.ContainsFunc(w.Events, func(e Event) bool { return strings.Contains(e.Text, text) })
}

// TestSystemLinkedByShip checks that a ship's relay serves the whole system.
func TestSystemLinkedByShip(t *testing.T) {
	w := farSystems(1, 20)
	relay := relayShip(w, 1)
	plain := scout(w)
	plain.Stats.Relay, plain.Body = false, w.Systems[1].FirstBody // elsewhere in the system
	plainID := plain.ID
	w.updateContact()
	if w.Colonies[1].Silent != nil || w.Ship(relay).Silent != nil || w.Ship(plainID).Silent != nil {
		t.Error("no contact in a system with a relay on a ship")
	}
	if !w.ContactAt(w.Ship(plainID), 1) || !w.ContactAt(w.Ship(relay), 0) {
		t.Error("contact not expected there")
	}
	w.Systems[1].X = 26 // out of its range
	w.updateContact()
	if w.Colonies[1].Silent == nil || w.Ship(relay).Silent == nil || w.Ship(plainID).Silent == nil || w.ContactAt(w.Ship(plainID), 1) {
		t.Error("contact beyond the range of the relay")
	}
}

// TestSecession loses a system for longer than the month lasts, and finds it
// again.
func TestSecession(t *testing.T) {
	w := farSystems(1, 20)
	id := relayShip(w, 1)
	w.Colonies[1].Faction = Moralists
	nextMonth(w)
	runDays(w, 5)

	// A gap within a month changes nothing.
	w.Ship(id).Stats.Relay = false
	runDays(w, 10)
	if w.Colonies[1].Silent == nil || !has(w, "Contact with A is lost") {
		t.Fatal("contact without a relay, or no word of its loss")
	}
	w.Ship(id).Stats.Relay = true
	nextMonth(w)
	if c := &w.Colonies[1]; c.Owner != 0 || c.Silent != nil {
		t.Fatalf("after a gap of ten days: owner %d, silent %v", c.Owner, c.Silent != nil)
	}

	w.Ship(id).Stats.Relay = false
	runDays(w, 5)
	people := w.KnownPopulation()
	nextMonth(w)
	c := &w.Colonies[1]
	p := w.polity(c.Owner)
	if p == nil || p.War || p.Faction != Moralists || p.Name != "A Free State" || p.Home != c.Body {
		t.Fatalf("owner %d, polity %+v", c.Owner, p)
	}
	// The player knows nothing of it.
	known, age := w.KnownColony(c)
	if known.Owner != 0 || age < 10*Day || !c.Ours() || len(w.OwnColonies(c.Body)) != 1 || p.Contact != NoContact || has(w, "seceded") {
		t.Errorf("the player knows: owner %d, age %d days, polity %v, event %v", known.Owner, age/Day, p.Contact, has(w, "seceded"))
	}
	if got := w.KnownPopulation() - w.Colonies[0].Population(); got != known.Population() || people == 0 {
		t.Errorf("known people outside home %d, want %d", got, known.Population())
	}
	if err := w.Apply(SetAllocationMode{Colony: 1, Mode: Manual}); err == nil || !strings.Contains(err.Error(), "out of contact") {
		t.Errorf("an order gives it away: %v", err)
	}
	when := w.Time
	runDays(w, 100)

	w.Ship(id).Stats.Relay = true
	w.Tick()
	c = &w.Colonies[1]
	if p = w.polity(c.Owner); p == nil || c.Ours() || p.Contact != Contacted || p.Attitude != Wary {
		t.Errorf("contact is back: ours %v, polity %+v", c.Ours(), p)
	}
	if !has(w, "A has seceded and declared itself the A Free State (on "+when.String()+")") {
		t.Errorf("events %+v", w.Events[max(0, len(w.Events)-5):])
	}
	if has(w, "A: built") || has(w, "A: queued") {
		t.Error("news of the daily life of another polity")
	}
}

// TestSecessionByPieces cuts off three systems. Relays of ships connect the
// first two of them.
func TestSecessionByPieces(t *testing.T) {
	w := farSystems(3, 20)
	w.Systems[1].X, w.Systems[2].X, w.Systems[3].X = 100, 120, 160
	relayShip(w, 1)
	relayShip(w, 2)
	relayShip(w, 3)
	nextMonth(w)
	a, b, c := &w.Colonies[1], &w.Colonies[2], &w.Colonies[3]
	if a.Owner == 0 || a.Owner != b.Owner || c.Owner == 0 || c.Owner == a.Owner || len(w.Polities) != 2 {
		t.Fatalf("owners %d, %d and %d", a.Owner, b.Owner, c.Owner)
	}
	// B is the more populous one.
	p := w.polity(a.Owner)
	if p.Name != "B Free State" || p.Home != b.Body || p.HomeSystem != 2 || !slices.Equal(p.Systems, []SystemID{1, 2}) || w.Seceded != 3 {
		t.Errorf("polity %+v, %d seceded", p, w.Seceded)
	}
	// Contact with one of its worlds says nothing of the other.
	w.Systems[1].X = 10
	w.updateContact()
	if a.Ours() || !b.Ours() {
		t.Errorf("A ours %v, B ours %v", a.Ours(), b.Ours())
	}

	// They fall one by one; the war ends with the last.
	w.startWar(p)
	w.capture(b, 0)
	if !p.War || p.Home != a.Body || !slices.Equal(p.Systems, []SystemID{1}) {
		t.Errorf("after the loss of B: %+v", p)
	}
	w.capture(a, 0)
	if p.War || len(p.Systems) != 0 {
		t.Errorf("after the loss of both: %+v", p)
	}
}

// TestRiotersDestroyRelay loses the only relay of a system to riots.
func TestRiotersDestroyRelay(t *testing.T) {
	w := farSystems(1, 100)
	c := &w.Colonies[1]
	only(c, Relay)
	c.Construction = Manual
	runDays(w, 3)
	if c.Silent != nil {
		t.Fatal("no contact with a relay")
	}
	for c.Has(Relay) {
		w.riotDamage(c)
	}
	nextMonth(w)
	if c = &w.Colonies[1]; c.Owner == 0 {
		t.Error("the colony did not secede")
	}
}

// TestWhoStays checks which colonies out of contact do not secede.
func TestWhoStays(t *testing.T) {
	w := farSystems(3, 100)
	w.Colonies[1].Pops = nil
	w.Colonies[1].Construction = Manual
	w.Colonies[2].Uprising = &Uprising{Machines: 1}
	w.updateContact()
	w.Time += Hour
	w.secessionStep()
	if a, b, c := w.Colonies[1].Owner, w.Colonies[2].Owner, w.Colonies[3].Owner; a != 0 || b != 0 || c == 0 {
		t.Errorf("owners: empty %d, uprising %d, other %d", a, b, c)
	}
	w.automate(&w.Colonies[1])
	if w.Colonies[1].Construction != Automatic {
		t.Error("the empty colony waits for orders")
	}

	// The machines win unseen: the war starts when the player finds out.
	w.Colonies[2].Facilities[Shipyard] = true
	w.machinesWin(&w.Colonies[2])
	p := w.polity(w.Colonies[2].Owner)
	if p.War || p.Contact != NoContact || has(w, "the machines won") {
		t.Errorf("unseen machines: %+v", p)
	}
	w.Systems[2].X = 0
	relayShip(w, 2)
	w.updateContact()
	if !p.War || p.Contact != Contacted || !has(w, "the machines won") {
		t.Errorf("machines found: %+v", p)
	}
}

// TestOneRelayPerSystem checks what construction automation wants.
func TestOneRelayPerSystem(t *testing.T) {
	w := farSystems(1, 20)
	w.learn(TechEntanglementRelay)
	w.Colonies = append(w.Colonies, Colony{ID: 2, Name: "habitat", Body: w.Systems[1].FirstBody, Type: StandardHabitat})
	a, b := &w.Colonies[1], &w.Colonies[2]
	check := func(name string, home, first, second bool) {
		t.Helper()
		if got, want := [3]bool{w.lacksRelay(&w.Colonies[0]), w.lacksRelay(a), w.lacksRelay(b)}, [3]bool{home, first, second}; got != want {
			t.Errorf("%s: relay wanted %v, want %v", name, got, want)
		}
	}
	w.Colonies[0].Facilities[Relay] = false
	check("no relay", false, true, true)
	a.Queue = []BuildItem{{Type: Shipyard}, {Type: Relay}}
	check("one queued", false, false, false)
	a.Queue = nil
	b.Facilities[Relay] = true
	check("one built", false, false, false)
	b.Owner = 1
	check("another polity's", false, true, false)
}

// TestShipsKeepLink checks that automation leaves the last relay of a system
// with people where it is.
func TestShipsKeepLink(t *testing.T) {
	for _, tt := range []struct {
		name string
		set  func(w *World)
		want bool // the ship stays
	}{
		{"last relay", func(w *World) {}, true},
		{"a colony has one", func(w *World) { w.Colonies[1].Facilities[Relay] = true }, false},
		{"another ship has one", func(w *World) { relayShip(w, 1) }, false},
		{"the other ship is leaving", func(w *World) {
			o := w.Ship(relayShip(w, 1))
			o.Trip = &Trip{Target: 1, FTL: &FTL{From: 1, Out: Trip{Target: 1, Arrive: w.Time + Day}, In: Trip{Depart: w.Time + 2*Day}}}
		}, true},
		{"nobody lives there", func(w *World) { w.Colonies[1].Pops = nil }, false},
		{"it links the next system", func(w *World) {
			w.Colonies[1].Pops = nil
			relayShip(w, 2)
		}, true},
	} {
		w := farSystems(2, 20)
		id := relayShip(w, 1)
		tt.set(w)
		w.updateContact()
		s := w.Ship(id)
		if got := len(w.CutOff(s)) > 0; got != tt.want {
			t.Errorf("%s: cuts off %v, want %v", tt.name, got, tt.want)
		}
		if w.keepsLink(s, w.Systems[1].FirstBody) {
			t.Errorf("%s: it may not move inside the system", tt.name)
		}
		s.Propellant, s.WarpFuel, s.Supplies = s.Stats.Propellant, s.Stats.WarpFuel, s.Stats.Supplies
		w.send(s, 1, &ShipAutomation{Mode: Automatic}, "to go")
		if got := s.Trip == nil; got != tt.want {
			t.Errorf("%s: stays %v, want %v", tt.name, got, tt.want)
		}
	}
}

// TestCutOffBy checks which orders give up the last relay of a system with
// people.
func TestCutOffBy(t *testing.T) {
	w := farSystems(2, 20)
	a, b := relayShip(w, 1), relayShip(w, 1) // the two relays of system 1
	w.Colonies[2].Facilities[Relay] = true
	w.updateContact()
	home, other := w.Home, w.Ship(a).Body
	for _, tt := range []struct {
		name string
		cmds []Command
		want string // the colony cut off
	}{
		{"one of two ships", []Command{MoveShip{Ship: a, Target: home}}, ""},
		{"both ships", []Command{MoveShip{Ship: a, Target: home}, SendToSystem{Ship: b, System: 0}}, "A"},
		{"both, inside the system", []Command{MoveShip{Ship: a, Target: other}, MoveShip{Ship: b, Target: other}}, ""},
		{"one leaves, one is scrapped", []Command{MoveShip{Ship: a, Target: home}, ScrapShip{Ship: b}}, "A"},
		{"scuttled", []Command{ScuttleShip{Ship: a}, ScuttleShip{Ship: b}}, "A"},
		{"torn down", []Command{TearDown{Colony: 2, Type: Relay}}, "B"},
		{"another facility", []Command{TearDown{Colony: 2, Type: Shipyard}}, ""},
		{"no such ship", []Command{ScuttleShip{Ship: 99}}, ""},
	} {
		got := ""
		for _, c := range w.CutOffBy(tt.cmds...) {
			got += c.Name
		}
		if got != tt.want {
			t.Errorf("%s: cuts off %q, want %q", tt.name, got, tt.want)
		}
	}
	if !w.Colonies[2].Has(Relay) {
		t.Error("asking tore down the relay")
	}

	// A tug takes the ship it tows, and its relay, along.
	w = farSystems(1, 20)
	a, b = relayShip(w, 1), relayShip(w, 1)
	tug := w.Ship(b)
	tug.Stats.Relay, tug.Towing, w.Ship(a).TowedBy = false, a, b
	w.updateContact()
	if len(w.CutOffBy(MoveShip{Ship: b, Target: w.Home})) != 1 {
		t.Error("towing the last relay away cuts nobody off")
	}
}
