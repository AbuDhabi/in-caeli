package sim

import (
	"bytes"
	"strings"
	"testing"
)

// farShip puts a warp scout, with or without a relay module, in orbit of the
// first planet of system 1 of twoSystems, dist light-years from home.
func farShip(w *World, dist float64, relay bool) ShipID {
	w.Systems[1].X = dist
	w.EnsureSystem(1)
	s := scout(w)
	s.Body, s.Stats.Relay = w.Systems[1].FirstBody+1, relay
	w.updateContact()
	return s.ID
}

// farColony founds a colony of 1 million on the first planet of system 1.
func farColony(w *World, relay bool) *Colony {
	w.EnsureSystem(1)
	id := ColonyID(len(w.Colonies))
	w.Colonies = append(w.Colonies, Colony{ID: id, Name: "Colony", Body: w.Systems[1].FirstBody + 1, Pops: []Pop{{Size: 1e6}}, Stability: 50})
	w.Colonies[id].Facilities[Relay] = relay
	w.updateContact()
	return &w.Colonies[id]
}

func TestShipContact(t *testing.T) {
	for _, tt := range []struct {
		name   string
		dist   float64 // ly
		module bool
		tech   []TechID
		want   bool
	}{
		{"no relay", 5, false, nil, false},
		{"in range", RelayRange, true, nil, true},
		{"out of range", RelayRange + 0.1, true, nil, false},
		{"longer range", 1.5 * 1.5 * RelayRange, true, []TechID{TechCompactRelays, TechDelayTolerantNetworking}, true},
		{"beyond the longer range", 1.5*1.5*RelayRange + 1, true, []TechID{TechCompactRelays, TechDelayTolerantNetworking}, false},
		{"long coherence", 5000, true, []TechID{TechLongCoherence}, true},
		{"long coherence without a module", 5, false, []TechID{TechLongCoherence}, false},
	} {
		w := twoSystems()
		for _, id := range tt.tech {
			w.learn(id)
		}
		s := w.Ship(farShip(w, tt.dist, tt.module))
		if got := s.Silent == nil; got != tt.want {
			t.Errorf("%s: contact %v, want %v", tt.name, got, tt.want)
		}
		if got := w.ContactAt(s, 1); got != tt.want {
			t.Errorf("%s: contact expected at the body %v, want %v", tt.name, got, tt.want)
		}
		s.Body = 2 // Mars, in the capital's system
		if w.updateContact(); s.Silent != nil {
			t.Errorf("%s: no contact in the capital's system", tt.name)
		}
	}
}

// TestRelayChain moves the middle ship of a chain of three out of range.
func TestRelayChain(t *testing.T) {
	w := twoSystems()
	var ids []ShipID
	for i := range 3 {
		w.Systems = append(w.Systems, System{ID: SystemID(2 + i), X: 20 * float64(i+1), Star: w.Systems[1].Star})
		w.EnsureSystem(SystemID(2 + i))
		s := scout(w)
		s.Body = w.Systems[2+i].FirstBody
		ids = append(ids, s.ID)
	}
	contact := func() (c [3]bool) {
		w.updateContact()
		for i, id := range ids {
			c[i] = w.Ship(id).Silent == nil
		}
		return c
	}
	if got := contact(); got != [3]bool{true, true, true} {
		t.Errorf("chain: contact %v", got)
	}
	w.Ship(ids[1]).Stats.Relay = false
	if got := contact(); got != [3]bool{true, false, false} {
		t.Errorf("without the middle relay: contact %v", got)
	}
	w.Ship(ids[1]).Stats.Relay = true
	w.Ship(ids[0]).Body = 1 // home, 40 ly from the next one
	if got := contact(); got != [3]bool{true, false, false} {
		t.Errorf("first ship gone home: contact %v", got)
	}
}

func TestColonyContact(t *testing.T) {
	w := twoSystems()
	c := farColony(w, false)
	if c.Silent == nil {
		t.Fatal("contact without a relay")
	}
	id := farShip(w, 5000, false)
	other := scout(w) // in the same system, not at the same body
	other.Body, other.Stats.Relay = w.Systems[1].FirstBody, false
	c = &w.Colonies[1]
	check := func(name string, colony, here, there bool) {
		t.Helper()
		w.updateContact()
		got := [3]bool{c.Silent == nil, w.Ship(id).Silent == nil, w.Ships[len(w.Ships)-1].Silent == nil}
		if want := [3]bool{colony, here, there}; got != want {
			t.Errorf("%s: contact of colony, ship there, ship elsewhere %v, want %v", name, got, want)
		}
	}
	check("no relay", false, false, false)
	c.Facilities[Relay] = true
	check("colony relay", true, true, true) // it links the whole system
	c.Owner = 1
	check("relay of another polity", true, false, false) // not ours: no last known state either
}

// TestSeat checks that contact is counted from the biggest colony left when
// the capital falls.
func TestSeat(t *testing.T) {
	w := twoSystems()
	c := farColony(w, false)
	w.Colonies = append(w.Colonies, Colony{ID: 2, Name: "Mars", Body: 2, Pops: []Pop{{Size: 1000}}})
	w.Colonies[0].Owner = 1
	w.updateContact()
	c = &w.Colonies[c.ID]
	if c.Silent != nil || w.Colonies[2].Silent == nil {
		t.Errorf("new capital in contact %v, small colony elsewhere %v", c.Silent == nil, w.Colonies[2].Silent == nil)
	}
}

func TestOrdersRefusedOutOfContact(t *testing.T) {
	w := twoSystems()
	id := farShip(w, 5, false)
	c := farColony(w, false)
	c.Queue = []BuildItem{{Type: Shipyard}}
	for _, cmd := range []Command{
		MoveShip{Ship: id, Target: 1}, SetShipManual{Ship: id, Manual: true}, ScuttleShip{Ship: id}, FoundColony{Ship: id},
		SetConstructionMode{Colony: c.ID, Mode: Automatic}, AddBuildItem{Colony: c.ID, Type: Relay}, RemoveBuildItem{Colony: c.ID},
		SetAllocationMode{Colony: c.ID, Mode: Automatic}, SetMigrationRole{Colony: c.ID}, SetField{Colony: c.ID},
		SetBioPolicy{Body: c.Body}, TearDown{Colony: c.ID, Type: Relay}, AddShipOrder{Colony: 0, Ship: id},
	} {
		if err := w.Apply(cmd); err == nil || !strings.Contains(err.Error(), "out of contact") {
			t.Errorf("%T: %v", cmd, err)
		}
	}
	if len(w.Ships) != 1 || len(c.Queue) != 1 {
		t.Error("a refused order did something")
	}
	if err := w.Apply(ShowQueue{Colony: c.ID}); err != nil || !c.Silent.Known.HideQueue {
		t.Errorf("collapsing the queue on screen: %v", err)
	}
	if err := w.Apply(MoveShip{Ship: 99}); err == nil || strings.Contains(err.Error(), "contact") {
		t.Errorf("order to no ship: %v", err)
	}
}

// TestLastKnown loses contact with a ship on its way out and with a colony,
// saves, and regains contact.
func TestLastKnown(t *testing.T) {
	w := twoSystems()
	s := scout(w)
	id := s.ID
	s.Stats.Relay = false
	if err := w.Apply(SendToSystem{Ship: id, System: 1}); err != nil {
		t.Fatal(err)
	}
	c := farColony(w, false).ID
	for w.Ship(id).Trip != nil {
		w.Tick()
	}
	w.Colonies[c].Pops[0].Size = 5
	w.event(EventUnrest, c, false, "unrest there")

	known, age := w.KnownShip(w.Ship(id))
	if known.Trip == nil || age < 10*Day || !w.ShipPlace(known, w.Time-age).Warp {
		t.Errorf("last known ship: trip %+v, %d days old", known.Trip, age/Day)
	}
	if k, age := w.KnownColony(&w.Colonies[c]); k.Population() < 1000 || age < 10*Day {
		t.Errorf("last known colony: %d people, %d days old", k.Population(), age/Day)
	}
	told := func(w *World, text string) bool {
		for _, e := range w.Events {
			if strings.Contains(e.Text, text) {
				return true
			}
		}
		return false
	}
	if told(w, "arrived at") || told(w, "unrest there") {
		t.Error("news from out of contact")
	}

	var b bytes.Buffer
	if err := w.Save(&b); err != nil {
		t.Fatal(err)
	}
	w, err := Load(&b)
	if err != nil {
		t.Fatal(err)
	}
	if w.Ship(id).Silent == nil || w.Colonies[c].Silent == nil {
		t.Fatal("last known state lost in the save")
	}
	w.Colonies[c].Facilities[Relay] = true
	w.Ship(id).Stats.Relay = true
	w.updateContact()
	if _, age := w.KnownShip(w.Ship(id)); age != 0 || !told(w, "arrived at") || !told(w, "unrest there") {
		t.Errorf("contact back: report %d s old, events %+v", age, w.Events)
	}
}

// TestColonyBuildsRelay leaves a colony on Manual without a relay.
func TestColonyBuildsRelay(t *testing.T) {
	for _, mode := range []AutoMode{Manual, Advised} {
		w := twoSystems()
		w.learn(TechEntanglementRelay)
		w.Systems[1].X = 100
		c := farColony(w, false)
		w.Bodies[c.Body].Richness = 1
		c.Pops[0].Size = 1e8
		c.Construction = mode
		c.Share, c.Target = [NumJobs]float64{JobIndustry: 1}, [NumJobs]float64{JobIndustry: 1}
		w.automate(c)
		if c.Construction != Automatic || len(c.Queue) != 1 || c.Queue[0].Type != Relay {
			t.Fatalf("from %v: construction %v, queue %+v", mode, c.Construction, c.Queue)
		}
		for range 5000 {
			w.build(c)
		}
		if w.updateContact(); !c.Has(Relay) || c.Silent != nil {
			t.Errorf("from %v: relay %v, silent %v", mode, c.Has(Relay), c.Silent != nil)
		}
	}
}

// TestReturnToContact checks which idle ships fly back into contact.
func TestReturnToContact(t *testing.T) {
	for _, tt := range []struct {
		name string
		set  func(w *World, s *Ship)
		want bool
	}{
		{"nothing to survey", func(w *World, s *Ship) {}, true},
		{"manual ship", func(w *World, s *Ship) { s.Manual = true }, false},
		{"manual automation", func(w *World, s *Ship) { w.SurveyAuto.Mode = Manual }, false},
		{"advised cannot ask", func(w *World, s *Ship) { w.SurveyAuto.Mode = Advised }, false},
		{"survey unfinished", func(w *World, s *Ship) { w.Surveys[s.Body].Level = Observed }, false},
		{"in contact", func(w *World, s *Ship) { s.Stats.Relay = true; w.updateContact() }, false},
	} {
		w := twoSystems()
		s := w.Ship(farShip(w, 5, false))
		w.SurveyAuto.Mode = Automatic
		for i := range w.Surveys {
			w.Surveys[i].Level = LandedSurvey
		}
		s.Propellant, s.Supplies = s.Stats.Propellant, s.Stats.Supplies
		tt.set(w, s)
		w.surveyAutomation()
		if got := s.Trip != nil && s.Trip.Target == 1; got != tt.want {
			t.Errorf("%s: flies home %v, want %v", tt.name, got, tt.want)
		}
		if len(w.SurveyAuto.Proposals) > 0 {
			t.Errorf("%s: a silent ship proposes", tt.name)
		}
	}
}

// TestWarshipsAndLinersReturn does the same for the other automations.
func TestWarshipsAndLinersReturn(t *testing.T) {
	for _, tt := range []struct {
		name string
		set  func(s *Ship)
		want bool
	}{
		{"warship", func(s *Ship) { s.Stats.Attack = 1 }, true},
		{"bombarding warship", func(s *Ship) { s.Stats.Attack, s.Bombs = 1, BombardAll }, false},
		{"liner", func(s *Ship) { s.Stats.Passengers = 100 }, true},
		{"neither", func(s *Ship) {}, false},
	} {
		w := twoSystems()
		s := w.Ship(farShip(w, 5, false))
		s.Stats.Survey = 0
		s.Propellant, s.Supplies = s.Stats.Propellant, s.Stats.Supplies
		tt.set(s)
		if s.Bombs == BombardAll {
			w.Polities = []Polity{{ID: 1, War: true}}
			w.Colonies = append(w.Colonies, Colony{ID: ColonyID(len(w.Colonies)), Body: s.Body, Owner: 1, Pops: []Pop{{Size: 1000}}})
		}
		w.DefenseAuto.Mode, w.Resettlement.Mode = Automatic, Automatic
		w.defenseAutomation()
		w.resettlement(false)
		if got := s.Trip != nil && s.Trip.Target == 1; got != tt.want {
			t.Errorf("%s: flies home %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestRelayUnlock(t *testing.T) {
	w := &World{}
	if w.FacilityAvailable(Relay) {
		t.Error("relay before the technology")
	}
	w.learn(TechEntanglementRelay)
	if !w.FacilityAvailable(Relay) || !w.ComponentAvailable(CompRelay) {
		t.Error("relay not unlocked")
	}
}
