package sim

import "testing"

// marsColony founds a small habitat on Mars and returns its ID, with one
// idle freighter at the capital.
func marsColony(t *testing.T, mode AutoMode) *World {
	t.Helper()
	w := solarWorld()
	w.Logistics.Mode = mode
	id := shipAtMars(w, 2, Stockpile{})
	if err := applyNow(w, FoundColony{Ship: id}); err != nil {
		t.Fatal(err)
	}
	w.launch(&w.Colonies[0], &w.Classes[1], w.Classes[1].Stats()) // freighter at home
	return w
}

func runDays(w *World, n int) {
	for range n * 24 {
		w.Tick()
	}
}

func TestLogisticsAutomatic(t *testing.T) {
	w := marsColony(t, Automatic)
	runDays(w, 1)
	f := &w.Ships[0]
	if f.Task.Kind != TaskDeliver || f.Trip == nil || f.Cargo[Food] <= 0 {
		t.Fatalf("freighter not sent: %+v", f.Task)
	}
	carried := f.Cargo[Food]
	arrive := f.Trip.Arrive
	before := w.Colonies[1].Stock[Food]
	for w.Time < arrive+Day {
		w.Tick()
	}
	if got := w.Colonies[1].Stock[Food]; got <= before {
		t.Errorf("Mars food %g, was %g, freighter carried %g", got, before, carried)
	}
	if f.Task.Kind != TaskReturn || f.Cargo.Total() != 0 {
		t.Errorf("freighter after delivery: %+v cargo %g", f.Task, f.Cargo.Total())
	}
}

func TestLogisticsManual(t *testing.T) {
	w := marsColony(t, Manual)
	runDays(w, 5)
	if f := w.Ships[0]; f.Trip != nil || f.Cargo.Total() != 0 || len(w.Logistics.Proposals) != 0 {
		t.Error("goods moved in Manual mode")
	}
}

func TestLogisticsAdvised(t *testing.T) {
	w := marsColony(t, Advised)
	runDays(w, 1)
	if w.Ships[0].Trip != nil || len(w.Logistics.Proposals) == 0 {
		t.Fatalf("advised: trip %v, proposals %v", w.Ships[0].Trip, w.Logistics.Proposals)
	}
	w.Apply(AcceptDeliveries{})
	if w.Ships[0].Task.Kind != TaskDeliver {
		t.Error("accepted proposal not sent")
	}
}

func TestLoadCargo(t *testing.T) {
	w := solarWorld()
	w.launch(&w.Colonies[0], &w.Classes[1], w.Classes[1].Stats())
	s := &w.Ships[0]
	home := &w.Colonies[0]
	alloys := home.Stock[Alloys]
	if err := w.Apply(LoadCargo{Ship: s.ID, Resource: Alloys, Tonnes: 100}); err != nil || s.Cargo[Alloys] != 100 || home.Stock[Alloys] != alloys-100 {
		t.Fatalf("load: %v", err)
	}
	if w.Apply(LoadCargo{Ship: s.ID, Resource: Alloys, Tonnes: 1e6}) == nil {
		t.Error("overloaded")
	}
	if err := w.Apply(LoadCargo{Ship: s.ID, Resource: Alloys, Tonnes: -40}); err != nil || s.Cargo[Alloys] != 60 {
		t.Errorf("unload: %v", err)
	}
	if w.Apply(LoadCargo{Ship: s.ID, Resource: Alloys, Tonnes: -100}) == nil {
		t.Error("unloaded more than carried")
	}
}

func TestQueueSupplies(t *testing.T) {
	w := marsColony(t, Manual)
	mars := &w.Colonies[1]
	mars.Construction.Mode = Manual
	mars.Queue = []BuildItem{{Type: ConstructionYard}}
	mars.Stock[Alloys] = 300

	// Deliveries cover what the queue still needs.
	got := map[Resource]float64{}
	for _, d := range w.deliveriesNeeded() {
		if d.Colony == mars.ID {
			got[d.Resource] += d.Tonnes
		}
	}
	if got[Alloys] != 700 || got[Components] != 500 {
		t.Errorf("deliveries %v, want 700 t alloys and 500 t components", got)
	}

	// A returning freighter leaves the queue's goods behind.
	w.launch(&w.Colonies[0], &w.Classes[1], w.Classes[1].Stats())
	f := &w.Ships[len(w.Ships)-1]
	f.Body = mars.Body
	mars.Stock[Alloys] = 1300 // 300 t surplus, less than the hold
	if err := w.returnWithSurplus(f, mars, w.capital(), NumResources); err != nil {
		t.Fatal(err)
	}
	if mars.Stock[Alloys] != 1000 {
		t.Errorf("left %g t alloys, want the queue's 1000", mars.Stock[Alloys])
	}

	// With the goods there, the colony builds without a yard.
	mars.Stock[Components] = 500
	w.construct(mars)
	if it := mars.Queue[0]; !it.Paid || it.Progress != BaseConstruction {
		t.Errorf("queue %+v, want paid with %g points", it, BaseConstruction)
	}
}

func TestFreighterFetchesShortage(t *testing.T) {
	w := marsColony(t, Automatic)
	mars := &w.Colonies[1]
	mars.Stock[Food], mars.Stock[ConsumerGoods], mars.Stock[Helium3] = 1e9, 1e9, 500
	mars.Stock[Metals] = 1e6 // would fill the hold before helium-3
	// A warp scout waiting at the capital for helium-3 keeps it short.
	w.Colonies[0].Stock[Helium3] = 0
	if w.Colonies[0].Count(Spaceport, 0) == 0 {
		w.Colonies[0].addFacilities(Spaceport, 0, 1)
	}
	w.launch(&w.Colonies[0], &w.Classes[3], w.Classes[3].Stats())
	f := &w.Ships[0]
	runDays(w, 1)
	if f.Trip == nil || f.Trip.Target != mars.Body || f.Task.Kind != TaskDeliver {
		t.Fatalf("no freighter sent to Mars: task %+v", f.Task)
	}
	arrive := f.Trip.Arrive
	for w.Time < arrive+Day {
		w.Tick()
	}
	if f.Task.Kind != TaskReturn || f.Cargo[Helium3] != f.Stats.Cargo/tonne {
		t.Fatalf("freighter returns with %v", f.Cargo)
	}
	arrive = f.Trip.Arrive
	for w.Time < arrive+Day {
		w.Tick()
	}
	if f.Task.Kind == TaskReturn || f.Cargo[Helium3] != 0 {
		t.Errorf("freighter did not unload: task %+v, cargo %v", f.Task, f.Cargo)
	}
	runDays(w, 1) // the scout refuels from what the freighter unloaded
	if w.Ships[1].WarpFuel != w.Ships[1].Stats.WarpFuel {
		t.Errorf("scout warp fuel %g", w.Ships[1].WarpFuel)
	}
}

func TestIdleFreighterAtColonyFetches(t *testing.T) {
	w := marsColony(t, Automatic)
	mars := &w.Colonies[1]
	mars.Stock[Food], mars.Stock[ConsumerGoods], mars.Stock[Helium3] = 1e9, 1e9, 500
	w.Colonies[0].Short[Helium3] = true
	f := &w.Ships[0]
	f.Body = mars.Body // parked at Mars
	w.logisticsStep()
	if f.Trip == nil || f.Trip.Target != w.Home || f.Task.Kind != TaskReturn || f.Cargo[Helium3] <= 0 {
		t.Errorf("idle freighter at Mars: task %+v, cargo %v", f.Task, f.Cargo)
	}
}

func TestAddParts(t *testing.T) {
	tests := []struct {
		name       string
		facilities []Facility
		n          int
		wantCount  int
		wantParts  int
	}{{
		name:       "add 260 hundredths",
		facilities: []Facility{{Type: Factory, Product: Components}},
		n:          260,
		wantCount:  2,
		wantParts:  60,
	}, {
		name:       "add 40 hundredths",
		facilities: []Facility{{Type: Factory, Product: Components}},
		n:          40,
		wantCount:  0,
		wantParts:  40,
	}, {
		name:       "borrow from 3 whole",
		facilities: []Facility{{Type: Factory, Product: Components, Count: 3}},
		n:          -1,
		wantCount:  2,
		wantParts:  99,
	}, {
		name:       "carry over",
		facilities: []Facility{{Type: Factory, Product: Components, Count: 2, Parts: 60}},
		n:          40,
		wantCount:  3,
		wantParts:  0,
	}, {
		name:       "drain to zero",
		facilities: []Facility{{Type: Factory, Product: Components, Count: 1, Parts: 50}},
		n:          -150,
		wantCount:  0,
		wantParts:  0,
	}, {
		name:       "carry from 99",
		facilities: []Facility{{Type: Factory, Product: Components, Parts: 99}},
		n:          1,
		wantCount:  1,
		wantParts:  0,
	}, {
		name:      "round down",
		n:         260,
		wantCount: 2,
		wantParts: 60,
	}}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := Colony{Facilities: tt.facilities}
			c.addParts(Factory, Components, tt.n)
			if len(c.Facilities) != 1 {
				t.Fatalf("got %d facilities, want 1", len(c.Facilities))
			}
			if got := c.Facilities[0].Count; got != tt.wantCount {
				t.Errorf("Count = %d, want %d", got, tt.wantCount)
			}
			if got := c.Facilities[0].Parts; got != tt.wantParts {
				t.Errorf("Parts = %d, want %d", got, tt.wantParts)
			}
			if got := c.Count(Factory, Components); got != tt.wantCount {
				t.Errorf("Count() = %d, want %d", got, tt.wantCount)
			}
		})
	}
}

func TestLoadFacility(t *testing.T) {
	w := solarWorld()
	w.launch(&w.Colonies[0], &w.Classes[1], w.Classes[1].Stats()) // 400 t hold
	s := &w.Ships[0]
	home := &w.Colonies[0]
	schools := home.Count(School, 0) // 200 t each
	steps := []struct {
		name         string
		parts        int
		ok           bool
		count, carry int // whole schools at home, hundredths aboard
	}{
		{"load a hundredth", 1, true, schools - 1, 1},
		{"load past the hold", 200, false, schools - 1, 1},
		{"fill the hold", 199, true, schools - 2, 200},
		{"unload more than carried", -201, false, schools - 2, 200},
		{"unload part", -50, true, schools - 2, 150},
		{"unload the rest", -150, true, schools, 0},
		{"nothing", 0, false, schools, 0},
	}
	for _, st := range steps {
		err := w.Apply(LoadFacility{Ship: s.ID, Type: School, Parts: st.parts})
		carry := 0
		if len(s.Kits) > 0 {
			carry = s.Kits[0].Parts
		}
		if (err == nil) != st.ok || home.Count(School, 0) != st.count || carry != st.carry {
			t.Fatalf("%s: err %v, %d schools, %d aboard; want ok %v, %d, %d", st.name, err, home.Count(School, 0), carry, st.ok, st.count, st.carry)
		}
	}
	if len(s.Kits) != 0 {
		t.Errorf("empty kit left in the hold: %v", s.Kits)
	}
}

// A partial facility does not work: 0.4 farms make no food.
func TestPartialFacilityIdle(t *testing.T) {
	w := solarWorld()
	c := &w.Colonies[0]
	c.Facilities = nil
	c.addParts(PowerPlant, 0, 500)
	c.addParts(Farm, Food, 40)
	w.produce(c)
	if c.Produced[Food] != 0 || c.PowerDemand != 0 {
		t.Errorf("0.4 farms made %g t food and used %g MW", c.Produced[Food], c.PowerDemand)
	}
	c.addParts(Farm, Food, 220) // 2.6 farms work as 2
	w.produce(c)
	want := 2 * Facilities[Farm].Recipes[Food].Output
	if got := c.Produced[Food]; got > want*(1+1e-9) || got <= 0 {
		t.Errorf("2.6 farms made %g t food, want at most %g", got, want)
	}
}
