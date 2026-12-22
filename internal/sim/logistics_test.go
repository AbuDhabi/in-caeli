package sim

import (
	"math"
	"slices"
	"testing"
)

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
	i := slices.IndexFunc(f.Cargo[:], func(t float64) bool { return t > 0 })
	if f.Task.Kind != TaskDeliver || f.Trip == nil || i < 0 {
		t.Fatalf("freighter not sent: %+v", f.Task)
	}
	r := Resource(i)
	carried := f.Cargo[r]
	arrive := f.Trip.Arrive
	before := w.Colonies[1].Stock[r]
	for w.Time < arrive+Day {
		w.Tick()
	}
	if got := w.Colonies[1].Stock[r]; got <= before {
		t.Errorf("Mars %v %g, was %g, freighter carried %g", r, got, before, carried)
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
	mars.Stock[Alloys] = 300e3

	// Deliveries cover what the queue still needs.
	got := map[Resource]float64{}
	for _, d := range w.deliveriesNeeded() {
		if d.Colony == mars.ID {
			got[d.Resource] += d.Tonnes
		}
	}
	if got[Alloys] != 700e3 || got[Components] != 500e3 || got[Silicates] != 3.75e6 {
		t.Errorf("deliveries %v, want 700 000 t alloys, 500 000 t components and 3.75 million t silicates", got)
	}

	// A returning freighter leaves the queue's goods behind.
	w.launch(&w.Colonies[0], &w.Classes[1], w.Classes[1].Stats())
	f := &w.Ships[len(w.Ships)-1]
	f.Body = mars.Body
	mars.Stock[Alloys] = 1e6 + 300 // 300 t surplus, less than the hold
	if err := w.returnWithSurplus(f, mars, w.capital(), NumResources); err != nil {
		t.Fatal(err)
	}
	if mars.Stock[Alloys] != 1e6 {
		t.Errorf("left %g t alloys, want the queue's 1e6", mars.Stock[Alloys])
	}

	// With the goods there, the colony builds without a yard.
	mars.Stock[Components], mars.Stock[Silicates] = 500e3, 3.75e6
	w.construct(mars)
	if it := mars.Queue[0]; !it.Paid || it.Progress != BaseCrew {
		t.Errorf("queue %+v, want paid with %g yard-days", it, BaseCrew)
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
	w.launch(&w.Colonies[0], &w.Classes[1], w.Classes[1].Stats())
	s := &w.Ships[0]
	s.Stats.Cargo = 2 * School.Mass() * tonne // a hold for two schools
	home := &w.Colonies[0]
	schools := home.Count(School, 0)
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
	c.addParts(NuclearPlant, 0, 500)
	c.addParts(Farm, Food, 40)
	w.produce(c)
	if c.Produced[Food] != 0 || c.PowerDemand != 0 {
		t.Errorf("0.4 farms made %g t food and used %g MW", c.Produced[Food], c.PowerDemand)
	}
	c.addParts(Farm, Food, 220) // 2.6 farms work as 2
	w.produce(c)
	want := 2 * Facilities[Farm].Recipes[Food].Output * w.Modifier(ModFarming)
	if got := c.Produced[Food]; got > want*(1+1e-9) || got <= 0 {
		t.Errorf("2.6 farms made %g t food, want at most %g", got, want)
	}
}

func TestFreightLoad(t *testing.T) {
	for _, tc := range []struct {
		name                          string
		use, cover, hold, have, queue float64 // t/day, days, t, t, t
		wantUrgent, wantExtra         float64 // t
	}{
		{"well stocked", 10, 3, 50, 400, 0, 0, 0},
		{"short less than 30 days and a hold: wait", 5, 4, 15, 160, 0, 0, 0}, // 5*34-160 = 10 < min(150, 15)
		{"short 30 days of use", 10, 10, 1000, 100, 0, 0, 300},               // 10*40-100 = 300 >= min(300, 1000)
		{"short a full hold", 10, 10, 50, 340, 0, 0, 50},                     // 400-340 = 60 >= min(300, 50), in full holds
		{"queue short, no use", 0, 5, 50, 4, 10, 6, 0},                       // 10-4
		{"queue short: top up without waiting", 2, 1, 500, 8, 10, 2, 62},     // 2*31+10-8 = 64, of which 2 urgent
		{"no use, no queue", 0, 5, 20, 10, 0, 0, 0},
	} {
		urgent, extra := freightLoad(tc.use, tc.cover, tc.hold, tc.have, tc.queue)
		if math.Abs(urgent-tc.wantUrgent) > 1e-9*tc.wantUrgent || math.Abs(extra-tc.wantExtra) > 1e-9*tc.wantExtra {
			t.Errorf("%s: got %g urgent, %g extra; want %g, %g", tc.name, urgent, extra, tc.wantUrgent, tc.wantExtra)
		}
	}
}

// TestLogisticsCoversTrip runs a Moon colony whose freighter trips take
// longer than KeepDays: freighters must also carry what it uses while they
// fly, or it runs out of consumer goods between deliveries.
func TestLogisticsCoversTrip(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	w := solarWorld()
	w.Bodies = append(w.Bodies, Body{ID: 3, Name: "Moon", Kind: KindRocky, Parent: 1,
		Orbit: Orbit{A: 3.844e8, GM: 3.986e14}})
	w.Surveys = append(w.Surveys, Survey{Level: Observed})
	id := shipAtMars(w, 2, Stockpile{})
	w.Ship(id).Body = 3
	if err := applyNow(w, FoundColony{Ship: id}); err != nil {
		t.Fatal(err)
	}
	for range 3 {
		w.launch(&w.Colonies[0], &w.Classes[1], w.Classes[1].Stats())
	}
	w.Logistics.KeepDays = 1
	moon := &w.Colonies[1]
	moon.addFacilities(HabitatModule, 0, 1) // room to grow, so its use does not shrink
	// Its kit leaves workers free; construction automation would queue a
	// full facility and keep the freighters hauling silicates.
	moon.Construction.Mode = Manual
	days, _ := w.freightTrip(moon)
	if days <= w.Logistics.KeepDays {
		t.Fatalf("trip to the Moon %.1f days; the test needs more than KeepDays", days)
	}
	use := float64(moon.Population()) * GoodsPerPerson
	moon.Stock[ConsumerGoods] = (days + w.Logistics.KeepDays) * use // lasts until a freighter arrives
	shortDays, trips := 0, 0
	for range 365 {
		runDays(w, 1)
		if moon.Short[ConsumerGoods] {
			shortDays++
		}
		for _, s := range w.Ships {
			if s.Trip != nil && s.Task.Kind == TaskDeliver && s.Cargo[ConsumerGoods] > 0 && w.Time-s.Trip.Depart < Day {
				trips++
			}
		}
	}
	if shortDays > 0 || trips == 0 {
		t.Errorf("Moon short of consumer goods %d days in a year, %d deliveries, trip %.1f days", shortDays, trips, days)
	}
	t.Logf("trip %.1f days, %d deliveries", days, trips)
}
