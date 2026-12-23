package sim

import (
	"testing"
)

// testWorld returns a world with one Earth-like body and the home colony.
func testWorld() *World {
	w := &World{Home: 0, Bodies: []Body{{
		ID: 0, Name: "Terra", Kind: KindRocky, Parent: NoBody, Habitability: 95,
		Atmosphere: AtmEarthlike, Pressure: StandardAtmosphere, Hydrosphere: HydroOceans, OceanCover: earthOcean,
		Deposits: []Deposit{
			{Resource: Metals, Amount: 1e15, Access: 1},
			{Resource: Silicates, Amount: 1e15, Access: 1},
			{Resource: Volatiles, Amount: 1e15, Access: 1},
			{Resource: RareElements, Amount: 1e12, Access: 1},
			{Resource: Fissiles, Amount: 1e11, Access: 1},
		},
	}}}
	w.FoundHomeColony()
	return w
}

// bareColony returns a world with one colony of the given population and
// facilities and an empty stockpile.
func bareColony(pop int64, fs ...Facility) (*World, *Colony) {
	w := &World{Bodies: []Body{{Kind: KindRocky, Parent: NoBody, Habitability: 95,
		Deposits: []Deposit{{Resource: Metals, Amount: 1e9, Access: 2}}}}}
	c := Colony{Name: "c", Pops: []Pop{{Species: "human", Size: pop}}, Milestone: milestoneBelow(pop)}
	c.Stock[Fissiles] = 1e4 // fuel for the nuclear plants
	for _, f := range fs {
		c.addFacilities(f.Type, f.Product, f.Count)
	}
	w.Colonies = []Colony{c}
	return w, &w.Colonies[0]
}

func near(got, want float64) bool { return got-want <= 1e-9*want && want-got <= 1e-9*want }

func TestProduction(t *testing.T) {
	refinery := Facility{Type: Refinery, Product: Alloys, Count: 2}
	plant := Facility{Type: NuclearPlant, Count: 1}
	const workers = 10e6 / WorkforceShare // enough for 10 facilities
	tests := []struct {
		name       string
		pop        int64
		fs         []Facility
		metals     float64
		wantAlloys float64
	}{
		{"full supply", workers, []Facility{refinery, plant}, 5e6, 2 * 500e3},
		{"short input", workers, []Facility{refinery, plant}, 1e6, 500e3}, // half the metals: half the output
		{"power shortfall", workers, []Facility{refinery}, 5e6, 0},        // no plant: no power
		{"no workers", 0, []Facility{refinery, plant}, 5e6, 0},
		// One facility's worth of workers: the refineries (2e6 workers) take
		// the plant workers that power them (200 MW = 2e5 workers), so
		// both run at 1/2.2.
		{"short of workers", int64(1e6 / WorkforceShare), []Facility{refinery, plant}, 5e6, 1e6 / 2.2},
	}
	for _, tt := range tests {
		w, c := bareColony(tt.pop, tt.fs...)
		c.Stock.Add(Metals, tt.metals)
		w.produce(c)
		if got := c.Stock[Alloys]; !near(got, tt.wantAlloys) {
			t.Errorf("%s: alloys %g, want %g", tt.name, got, tt.wantAlloys)
		}
		if c.Stock[Metals] < 0 {
			t.Errorf("%s: metals negative", tt.name)
		}
	}
}

func TestPartialPower(t *testing.T) {
	// 13 refineries need 1300 MW; one plant gives 1000 MW.
	w, c := bareColony(1e9, Facility{Type: Refinery, Product: Alloys, Count: 13}, Facility{Type: NuclearPlant, Count: 1})
	c.Stock.Add(Metals, 13e6)
	w.produce(c)
	if want := 13 * 500e3 * 1000.0 / 1300; !near(c.Stock[Alloys], want) {
		t.Errorf("alloys %g, want %g", c.Stock[Alloys], want)
	}
}

func TestMineDepletes(t *testing.T) {
	w, c := bareColony(1e9, Facility{Type: Mine, Product: Metals, Count: 1}, Facility{Type: NuclearPlant, Count: 1})
	w.Bodies[0].Deposits[0].Amount = 300
	w.produce(c) // access 2: 500 000 t wanted, 300 t left
	if c.Stock[Metals] != 300 || w.Bodies[0].Deposits[0].Amount != 0 {
		t.Errorf("mined %g, deposit left %g", c.Stock[Metals], w.Bodies[0].Deposits[0].Amount)
	}
}

func TestPopulation(t *testing.T) {
	tests := []struct {
		name  string
		pop   int64
		food  float64 // share of food met
		grows bool
	}{
		{"enough food", 1e9, 1, true},
		{"famine", 1e9, 0, false},
		{"half food", 1e9, 0.5, false},
	}
	for _, tt := range tests {
		w, c := bareColony(tt.pop)
		c.FoodNeed, c.FoodGot = 100, 100*tt.food
		w.grow(c)
		if got := c.Population() > tt.pop; got != tt.grows {
			t.Errorf("%s: population %d from %d", tt.name, c.Population(), tt.pop)
		}
		if c.Pops[0].Needs[NeedFood] != tt.food {
			t.Errorf("%s: food need met %g, want %g", tt.name, c.Pops[0].Needs[NeedFood], tt.food)
		}
	}
}

func TestPopulationNeverNegative(t *testing.T) {
	w, c := bareColony(3)
	for range 1000 {
		c.FoodNeed = 1
		w.grow(c)
		if c.Population() < 0 {
			t.Fatal("population below zero")
		}
	}
}

func TestPopulationCentury(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	w := testWorld()
	w.Colonies[0].Construction.Mode = Manual
	start := w.Colonies[0].Population()
	for range 100 * 360 * 24 {
		w.Tick()
	}
	// 0.25, not 0.5: a dangerous-technology disaster can kill half the
	// people, and whether one strikes depends on the research draws.
	if r := float64(w.Colonies[0].Population()) / float64(start); r < 0.25 || r > 3 {
		t.Errorf("after 100 years population is %.2f times the start, want 0.25..3", r)
	}
}

// TestHomeWorldTwentyYears checks the home economy sustains growth. Later,
// prosperity lowers births below deaths (demography.go).
func TestHomeWorldTwentyYears(t *testing.T) {
	if testing.Short() {
		t.Skip("slow")
	}
	w := testWorld()
	start := w.Colonies[0].Population()
	pop := start
	for y := range 21 {
		for range 360 * 24 {
			w.Tick()
		}
		if y >= 10 && y%10 == 0 {
			if n := w.Colonies[0].Population(); n <= pop {
				t.Errorf("year %d: population %d did not grow from %d", y, n, pop)
			}
			pop = w.Colonies[0].Population()
		}
	}
	if pop <= start {
		t.Errorf("population %d after 20 years, start %d", pop, start)
	}
}

func TestFacilityTable(t *testing.T) {
	names := map[string]bool{}
	for ft := range NumFacilityTypes {
		f := Facilities[ft]
		if f.Name == "" || names[f.Name] {
			t.Errorf("facility %d: name %q missing or duplicate", ft, f.Name)
		}
		names[f.Name] = true
		if (f.Workers <= 0) != (ft.manned() != ft || ft == Minefield) || f.Work <= 0 || f.Power < 0 || (len(f.Cost) == 0) != (f.Excavate > 0) {
			t.Errorf("%s: workers %d, work %g, power %g, cost %v", f.Name, f.Workers, f.Work, f.Power, f.Cost)
		}
		for _, p := range f.Products {
			if _, ok := f.Recipes[p]; !ok && !ft.IsMine() {
				t.Errorf("%s: product %v has no recipe", f.Name, p)
			}
		}
		for p, r := range f.Recipes {
			if !ft.validProduct(p) || r.Output <= 0 {
				t.Errorf("%s: recipe for %v is not a product or has no output", f.Name, p)
			}
		}
	}
}

func TestHomeColony(t *testing.T) {
	w := testWorld()
	if len(w.Colonies) != 1 || w.Colonies[0].Body != w.Home || w.Colonies[0].Count(Farm, Food) == 0 {
		t.Fatalf("home colony: %+v", w.Colonies)
	}
}

func BenchmarkTickLargeWorld(b *testing.B) {
	w := testWorld()
	for range 200 {
		c := w.Colonies[0]
		c.ID = ColonyID(len(w.Colonies))
		c.Facilities = append([]Facility(nil), c.Facilities...)
		w.Colonies = append(w.Colonies, c)
	}
	for b.Loop() {
		w.Tick()
	}
}

func TestMinable(t *testing.T) {
	he3 := []Deposit{{Resource: Helium3, Amount: 1e9, Access: 4}}
	tests := []struct {
		name string
		kind BodyKind
		deps []Deposit
		r    Resource
		tech bool
		want bool
	}{
		{"regolith", KindRocky, he3, Helium3, false, true},
		{"giant without tech", KindGasGiant, he3, Helium3, false, false},
		{"giant with tech", KindGasGiant, he3, Helium3, true, true},
		{"ice giant without tech", KindIceGiant, he3, Helium3, false, false},
		{"no deposit", KindRocky, nil, Helium3, true, false},
		{"exhausted", KindRocky, []Deposit{{Resource: Helium3, Access: 4}}, Helium3, true, false},
	}
	for _, tt := range tests {
		w, c := bareColony(1e7)
		w.Bodies[0].Kind, w.Bodies[0].Deposits = tt.kind, tt.deps
		w.Research.Known[TechGasGiantHarvesting] = tt.tech
		if got := w.Minable(c, tt.r); got != tt.want {
			t.Errorf("%s: %v", tt.name, got)
		}
		if err := applyNow(w, AddBuildItem{Type: Mine, Product: tt.r}); (err == nil) != tt.want {
			t.Errorf("%s: queue mine: %v", tt.name, err)
		}
	}
}

func TestNewColonyFeedsItself(t *testing.T) {
	// A colony module's kit and 10 000 colonists: far fewer workers than a
	// farm employs, but the farm must still get power and feed them.
	w, c := bareColony(10000, colonyKit...)
	w.produce(c)
	if need := 10000 * FoodPerPerson; c.Produced[Food] < need {
		t.Errorf("food %g t/day, need %g", c.Produced[Food], need)
	}
	if c.powerFactor() < 1 {
		t.Errorf("power factor %g", c.powerFactor())
	}
}

func TestShipFuelShortage(t *testing.T) {
	w := solarWorld()
	c := &w.Colonies[0]
	c.Stock[Propellant] = 0
	w.launch(c, &w.Classes[1], w.Classes[1].Stats())
	w.produce(c)
	if !c.Short[Propellant] {
		t.Fatal("an empty ship waiting for propellant is not a shortage")
	}
	if it, _, ok := w.chooseBuild(c); !ok || it != (BuildItem{Type: Refinery, Product: Propellant}) {
		t.Errorf("automation chose %+v, %v; want a propellant refinery", it, ok)
	}
	c.Stock[Propellant] = 1e9
	w.produce(c)
	if c.Short[Propellant] {
		t.Error("shortage with plenty in stock")
	}
}

func TestStaffWhereUseful(t *testing.T) {
	// A small habitat: one farm, one factory, one yard; 10 000 people,
	// 4 000 workers, far fewer than one farm wants.
	w, c := bareColony(10000, Facility{Type: Farm, Product: Food, Count: 1},
		Facility{Type: Factory, Product: ConsumerGoods, Count: 1}, Facility{Type: ConstructionYard, Count: 1})
	farm := func() *Facility { i, _ := c.findFacility(Farm, Food); return &c.Facilities[i] }
	factory := func() *Facility { i, _ := c.findFacility(Factory, ConsumerGoods); return &c.Facilities[i] }
	yard := func() *Facility { i, _ := c.findFacility(ConstructionYard, 0); return &c.Facilities[i] }

	// Little food in stock: the farm takes nearly everyone.
	c.autoWeights(c.Short, c.Consumed, c.Produced)
	c.staff(WorkforceShare, PowerOutput)
	if yard().Staffed > farm().Staffed/50 {
		t.Errorf("hungry colony staffed the yard %g, the farm %g", yard().Staffed, farm().Staffed)
	}
	// A year of food: the farm staffs for what people eat, the factory has
	// no components and takes nobody, and the yard gets the rest.
	c.Stock[Food] = 365 * FoodPerPerson * 10000
	c.staff(WorkforceShare, PowerOutput)
	want := useMargin * FoodPerPerson * 10000 / Facilities[Farm].Recipes[Food].Output
	if !near(farm().Staffed, want) || factory().Staffed != 0 || yard().Staffed == 0 {
		t.Errorf("farm %g (want %g), factory %g, yard %g", farm().Staffed, want, factory().Staffed, yard().Staffed)
	}
	// The idle factory still reports its missing input.
	w.produce(c)
	if !c.Short[Components] {
		t.Error("missing components not reported as a shortage")
	}
}

func TestStaffWeights(t *testing.T) {
	// 4 000 workers, far fewer than a lab or a school needs. Without power
	// plants, facilities take no power plant workers.
	_, c := bareColony(10000, Facility{Type: ResearchLab, Count: 1}, Facility{Type: School, Count: 1},
		Facility{Type: ConstructionYard, Count: 1})
	get := func(ft FacilityType) *Facility { i, _ := c.findFacility(ft, 0); return &c.Facilities[i] }
	lab, school, yard := get(ResearchLab), get(School), get(ConstructionYard)
	lab.Weight, school.Weight, yard.Weight = 3, 1, 0
	c.staff(WorkforceShare, PowerOutput)
	if !near(lab.Staffed, 3*school.Staffed) || yard.Staffed != 0 {
		t.Errorf("weights 3:1:0 staffed %g, %g, %g", lab.Staffed, school.Staffed, yard.Staffed)
	}
	used := lab.Staffed*float64(Facilities[ResearchLab].Workers) + school.Staffed*float64(Facilities[School].Workers)
	if !near(used, 4000) {
		t.Errorf("used %g of 4000 workers", used)
	}
	// Plenty of workers: the weighted ones fill up, weight 0 gets the rest.
	c.Pops[0].Size = 1e8
	c.staff(WorkforceShare, PowerOutput)
	if lab.Staffed != 1 || school.Staffed != 1 || yard.Staffed <= 0 {
		t.Errorf("plenty: %g, %g, %g", lab.Staffed, school.Staffed, yard.Staffed)
	}
}

func TestSetStaffWeight(t *testing.T) {
	w := testWorld()
	c := &w.Colonies[0]
	if err := applyNow(w, SetStaffWeight{Colony: c.ID, Type: School, Weight: 5}); err != nil {
		t.Fatal(err)
	}
	i, _ := c.findFacility(School, 0)
	if c.Facilities[i].Weight != 5 || !c.StaffManual {
		t.Errorf("weight %g, manual %v", c.Facilities[i].Weight, c.StaffManual)
	}
	w.produce(c)
	if c.Facilities[i].Weight != 5 {
		t.Error("automation changed a manual weight")
	}
	if applyNow(w, SetStaffWeight{Colony: c.ID, Type: NuclearPlant, Weight: 1}) == nil {
		t.Error("weighted power plants")
	}
	applyNow(w, SetStaffMode{Colony: c.ID})
	w.produce(c)
	if c.StaffManual || c.Facilities[i].Weight != DefaultWeight {
		t.Errorf("automatic: weight %g", c.Facilities[i].Weight)
	}
}

func TestAutoWeights(t *testing.T) {
	_, c := bareColony(10000, Facility{Type: Farm, Product: Food, Count: 1}, Facility{Type: Factory, Product: ConsumerGoods, Count: 1},
		Facility{Type: Mine, Product: Metals, Count: 1}, Facility{Type: Mine, Product: Silicates, Count: 1},
		Facility{Type: Refinery, Product: Alloys, Count: 1}, Facility{Type: ResearchLab, Count: 1})
	var short [NumResources]bool
	short[Silicates] = true
	c.Stock[Alloys] = 1000
	c.Stock[Metals] = 1000
	c.autoWeights(short, Stockpile{Metals: 100}, Stockpile{Alloys: 10, Metals: 100})
	want := map[FacilityType]map[Resource]float64{
		Farm: {Food: weightFood}, Factory: {ConsumerGoods: weightGoods},
		Mine:        {Metals: DefaultWeight, Silicates: weightShort}, // 10 days of metals: not stocked
		Refinery:    {Alloys: weightStocked},                         // 100 days of output
		ResearchLab: {0: DefaultWeight},
	}
	for _, f := range c.Facilities {
		if got := f.Weight; got != want[f.Type][f.Product] {
			t.Errorf("%v (%v): weight %g, want %g", f.Type, f.Product, got, want[f.Type][f.Product])
		}
	}
}

func TestBuildSkipsIdleFacilities(t *testing.T) {
	tests := []struct {
		name         string
		farmStaffed  float64
		plantStaffed float64
		foodShort    bool
		powerShort   bool
		want         BuildItem
		wantOK       bool
		avoidType    FacilityType
	}{
		{
			name:         "food short, farms full",
			farmStaffed:  1,
			plantStaffed: 1,
			foodShort:    true,
			powerShort:   false,
			want:         BuildItem{Type: Farm, Product: Food},
			wantOK:       true,
		},
		{
			name:         "food short, farms idle",
			farmStaffed:  0.2,
			plantStaffed: 1,
			foodShort:    true,
			powerShort:   false,
			avoidType:    Farm,
		},
		{
			name:         "power short, plants full",
			farmStaffed:  1,
			plantStaffed: 1,
			foodShort:    false,
			powerShort:   true,
			want:         BuildItem{Type: NuclearPlant},
			wantOK:       true,
		},
		{
			name:         "power short, plants idle",
			farmStaffed:  1,
			plantStaffed: 0.3,
			foodShort:    false,
			powerShort:   true,
			avoidType:    NuclearPlant,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w, c := bareColony(1e9,
				Facility{Type: Farm, Product: Food, Count: 10},
				Facility{Type: NuclearPlant, Count: 5},
			)
			for i := range c.Facilities {
				switch c.Facilities[i].Type {
				case Farm:
					c.Facilities[i].Staffed = tc.farmStaffed
				case NuclearPlant:
					c.Facilities[i].Staffed = tc.plantStaffed
				}
			}
			if tc.foodShort {
				c.Produced[Food] = 0
			} else {
				c.Produced[Food] = 2 * float64(c.Population()) * FoodPerPerson
			}
			if tc.powerShort {
				c.PowerSupply, c.PowerDemand = 1, 10
			} else {
				c.PowerSupply, c.PowerDemand = 10, 10
			}
			it, _, ok := w.chooseBuild(c)
			if tc.wantOK {
				if !ok || it != tc.want {
					t.Errorf("%s: chooseBuild() = (%+v, ok=%v), want (%+v, ok=true)", tc.name, it, ok, tc.want)
				}
			} else if ok && it.Type == tc.avoidType {
				t.Errorf("%s: chooseBuild() returned %+v, want no %v item", tc.name, it, tc.avoidType)
			}
		})
	}
}

func TestStaffPowersWhatItStaffs(t *testing.T) {
	// 20 plants could power far more labs than the workers can staff:
	// staffing must leave enough plant workers to power the labs it runs,
	// not spread the plants' workers over every lab at full staff.
	w, c := bareColony(2e7/WorkforceShare, Facility{Type: NuclearPlant, Count: 20},
		Facility{Type: ResearchLab, Count: 1000})
	w.produce(c)
	i, _ := c.findFacility(NuclearPlant, 0)
	if f := c.powerFactor(); f < 0.999 || c.Facilities[i].Staffed >= 1 {
		t.Errorf("power factor %g with plants %g staffed; want 1 and spare plants", f, c.Facilities[i].Staffed)
	}
}
