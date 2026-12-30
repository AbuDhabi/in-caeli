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
	}{
		{"colonists", KindRocky, true},
		{"crew only", KindDwarfPlanet, false},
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
		if tt.colonists && s.Colonists != 10000 {
			t.Fatalf("%s: ark carries %d colonists", tt.name, s.Colonists)
		}
		if err := applyNow(w, FoundColony{Ship: id}); err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		c := w.SurfaceColony(2)
		if c == nil || c.Type != Surface || c.Population() != want || want == 0 || c.Name != "Mars" {
			t.Errorf("%s: colony %+v", tt.name, c)
		}
		if c != nil && c.Stability < 40 {
			t.Errorf("%s: starts with stability %g", tt.name, c.Stability)
		}
		if w.Ship(id) != nil {
			t.Errorf("%s: ship not used up", tt.name)
		}
		if !c.Has(Relay) || c.FacilityCount() != 1 { // the ark has no relay of its own
			t.Errorf("%s: facilities %+v", tt.name, c.Facilities)
		}
		for range 30 * 24 {
			w.Tick() // the new colony runs without trouble
		}
		if c := w.SurfaceColony(2); c.Failing || c.Population() < want*99/100 {
			t.Errorf("%s: after a month %d of %d people, life support met %g", tt.name, c.Population(), want, w.Met(c, JobLifeSupport))
		}
	}
}

// Only a ship with a colony module founds a colony.
func TestFoundColonyNeedsModule(t *testing.T) {
	w := solarWorld()
	id := shipAtMars(w, 0) // a survey ship
	if applyNow(w, FoundColony{Ship: id}) == nil || w.SurfaceColony(2) != nil {
		t.Error("a survey ship founded a colony")
	}
}

// An automated colony ship takes colonists and their supplies by default.
// Unloaded, it founds an empty colony: no people, no robots, and it stays
// calm until people come.
func TestFoundEmptyColony(t *testing.T) {
	w := solarWorld()
	w.learn(TechAutonomousProbes) // automation modules need it
	w.Bodies[2].Habitability = 60
	w.Classes = append(w.Classes, fitted(w, Part{CompThermalRocket, 4}, Part{CompTank, 40},
		Part{CompAutomation, 1}, Part{CompColony, 1}))
	id := shipAtMars(w, len(w.Classes)-1)
	s := w.Ship(id)
	if !s.Stats.Automated || s.Colonists != 10000 || s.Crew != 0 || !near(s.SupplyDays(), 730) {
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
	c := w.SurfaceColony(2)
	if c == nil || c.Type != Surface || c.Population() != 0 || len(c.Pops) != 0 {
		t.Fatalf("colony %+v", c)
	}
	if !c.Has(Relay) || c.FacilityCount() != 1 {
		t.Errorf("facilities %+v", c.Facilities)
	}
	for range 40 * 24 {
		w.Tick()
	}
	if c := w.SurfaceColony(2); c.Population() != 0 || c.Unrest != Calm || c.Stability != 100 {
		t.Errorf("after 40 days: %+v", c)
	}
}

// Automated ships with people aboard may not outlast their supplies, but
// empty ones may.
func TestAutomatedShipsFeedPeople(t *testing.T) {
	w := solarWorld()
	w.learn(TechAutonomousProbes)
	cl := fitted(w, Part{CompThermalRocket, 4}, Part{CompTank, 40}, Part{CompAutomation, 1}, Part{CompPassenger, 1}, Part{CompReactor, 1})
	w.launch(&w.Colonies[0], &cl, cl.Stats())
	s := &w.Ships[0]
	if !near(s.Supplies, s.Stats.Supplies) {
		t.Errorf("%g of %g crew-days aboard", s.Supplies, s.Stats.Supplies)
	}
	if err := (LoadColonists{Ship: s.ID}).apply(w); err != nil || s.Colonists != 10000 {
		t.Fatalf("%d passengers: %v", s.Colonists, err)
	}
	s.Supplies = 10000 * 2000 // days enough for this slow ship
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
	for _, k := range []BodyKind{KindStar, KindGasGiant, KindIceGiant, KindAsteroidBelt, KindCometBelt} {
		w.Ship(id).Body, w.Bodies[2].Kind = 2, k
		if applyNow(w, FoundColony{Ship: id}) == nil {
			t.Errorf("colony on a %v accepted", k)
		}
	}
	w.Ship(id).Body, w.Ship(id).Trip = NoBody, &Trip{Target: 2}
	if applyNow(w, FoundColony{Ship: id}) == nil {
		t.Error("colony from a travelling ship accepted")
	}
}

func applyNow(w *World, cmd Command) error { return cmd.apply(w) }

// arrive runs w until ship id is no longer on a trip, or gone.
func arrive(t *testing.T, w *World, id ShipID) {
	t.Helper()
	for n := 0; w.Ship(id) != nil && w.Ship(id).Trip != nil; n++ {
		if n > 24*365*3 {
			t.Fatal("no arrival in three years")
		}
		w.Tick()
	}
}

// sendTo sends ship id to colonize body target. One on its way there keeps its
// course.
func sendTo(w *World, id ShipID, target BodyID) error {
	if s := w.Ship(id); s == nil || s.TripTarget() != target {
		if err := w.Apply(MoveShip{Ship: id, Target: target}); err != nil {
			return err
		}
	}
	return w.Apply(OnArrival{Ship: id, Task: Task{Kind: TaskColonize}})
}

// TestColonize checks that a ship sent to colonize founds the colony in the
// hour it arrives, that a second one joins it or says why not, and that the
// order can be given and called off under way.
func TestColonize(t *testing.T) {
	setup := func() (*World, *Ship) {
		w := solarWorld()
		w.Bodies[2].Orbit.MeanAnomaly0 = 0 // Mars near Earth
		w.launch(&w.Colonies[0], &w.Classes[ark], w.Classes[ark].Stats())
		return w, &w.Ships[len(w.Ships)-1]
	}

	w, s := setup()
	id, people := s.ID, s.People()
	if err := sendTo(w, id, 2); err != nil || s.Trip == nil || s.Trip.Target != 2 {
		t.Fatalf("not sent: %v, trip %+v", err, s.Trip)
	}
	due := s.Trip.Arrive
	arrive(t, w, id)
	c := w.SurfaceColony(2)
	if c == nil || c.Population() != people || w.Ship(id) != nil || w.Time-due >= Hour {
		t.Fatalf("at %v, due %v: colony %+v", w.Time, due, c)
	}
	if sendTo(w, id, 2) == nil {
		t.Error("a used up ship took an order")
	}

	// The order on the way keeps the trip and its propellant; so does calling
	// it off, after which the ship waits in orbit.
	w, s = setup()
	id = s.ID
	applyNow(w, MoveShip{Ship: id, Target: 2})
	trip, left := s.Trip, s.Propellant
	for _, k := range []TaskKind{TaskColonize, TaskNone} {
		if err := w.Apply(OnArrival{Ship: id, Task: Task{Kind: k}}); err != nil || s.Trip != trip || s.Propellant != left || s.Task.Kind != k {
			t.Errorf("task %d: %v, task %+v, trip changed %v", k, err, s.Task, s.Trip != trip)
		}
	}
	if arrive(t, w, id); w.Ship(id) == nil || w.SurfaceColony(2) != nil {
		t.Error("founded a colony after the order was called off")
	}
	if sendTo(w, id, 2) == nil {
		t.Error("an order for the arrival of a ship in orbit")
	}

	// A new course calls it off too.
	w, s = setup()
	id = s.ID
	sendTo(w, id, 2)
	w.Tick()
	if err := applyNow(w, MoveShip{Ship: id, Target: 1}); err != nil || s.Task.Kind != TaskNone {
		t.Errorf("sent home: %v, task %+v", err, s.Task)
	}

	// So it is for a ship that was to be scrapped.
	w, s = setup()
	s.Task = Task{Kind: TaskScrap}
	if err := applyNow(w, MoveShip{Ship: s.ID, Target: 2}); err != nil || s.Task.Kind != TaskNone {
		t.Errorf("no longer to be scrapped: %v, task %+v", err, s.Task)
	}

	// Someone was faster: the people join if there is room, and stay aboard
	// with a message if not.
	for _, room := range []bool{true, false} {
		w, s = setup()
		id = s.ID
		sendTo(w, id, 2)
		applyNow(w, FoundColony{Ship: shipAtMars(w, ark)})
		c := w.SurfaceColony(2)
		if room {
			c.Infrastructure = 1e6
		} else {
			c.Queue = []BuildItem{{Type: Processor}} // takes all the industry
		}
		arrive(t, w, id)
		s := w.Ship(id)
		if s == nil || s.Task.Kind != TaskNone || (s.Colonists == 0) != room {
			t.Errorf("room %v: ship %+v", room, s)
		}
		if failed := w.Events[len(w.Events)-1].Kind == EventOrderFailed; failed == room {
			t.Errorf("room %v: last event %q", room, w.Events[len(w.Events)-1].Text)
		}
	}

	// Refused: no solid surface, a colony there, no colony module.
	w, s = setup()
	for _, target := range []BodyID{0, 1, 99} {
		if sendTo(w, s.ID, target) == nil {
			t.Errorf("colonizing body %d accepted", target)
		}
	}
	w.launch(&w.Colonies[0], &w.Classes[0], w.Classes[0].Stats())
	if sendTo(w, w.Ships[len(w.Ships)-1].ID, 2) == nil {
		t.Error("a ship without a colony module took the order")
	}
}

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
	if applyNow(w, Settle{Ship: id, Colony: 1}) == nil {
		t.Error("settled more people than the infrastructure is for")
	}
	mars.Infrastructure = 1e5
	if err := applyNow(w, Settle{Ship: id, Colony: 1}); err != nil || mars.Population() != pop+n || s.Colonists != 0 {
		t.Fatalf("settle: %v, population %d (was %d), ship keeps %d", err, mars.Population(), pop, s.Colonists)
	}
	if w.Ship(id) == nil {
		t.Fatal("settling used up the ship")
	}
	if applyNow(w, Settle{Ship: id, Colony: 1}) == nil {
		t.Error("settled an empty ship")
	}
	// A colony of 15 000 cannot spare 10 000; the home world can.
	mars.Pops[0].Size = 15000
	if applyNow(w, LoadColonists{Ship: id, Colony: 1}) == nil {
		t.Error("loaded more than half of Mars")
	}
	s.Body = w.Home
	home := w.Colonies[0].Population()
	if err := applyNow(w, LoadColonists{Ship: id}); err != nil || s.Colonists != s.Stats.Colonists || w.Colonies[0].Population() != home-s.Colonists {
		t.Errorf("load at home: %v, %d colonists", err, s.Colonists)
	}
}

// marsColony founds a small colony on Mars.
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
