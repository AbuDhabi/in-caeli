package sim

import (
	"slices"
	"testing"
)

func TestAutoTargets(t *testing.T) {
	tests := []struct {
		name              string
		pop               int64
		manual            bool
		factory, refinery int // targets of 10 factories at 55% staff and 4 refineries at 50% without metals
		habitats, yard    int
		plant             int // a power plant at 0.05% staff
	}{
		{"no free workers", 1e7, false, 6, 4, 3, 0, 1},
		{"free workers", 1e10, false, 10, 4, 3, 1, 1},
		{"manual", 1e7, true, 0, 0, 0, 0, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := solarWorld()
			c := &w.Colonies[0]
			c.Pops[0].Size = tt.pop
			c.TargetManual = tt.manual
			w.Bodies[c.Body].Habitability = 0 // housing comes from the habitat modules
			c.Stock = Stockpile{}
			c.Stock[Components] = 1000
			c.Facilities = []Facility{ // sorted by type
				{Type: NuclearPlant, Count: 1, Staffed: 0.0005},
				{Type: Refinery, Product: Alloys, Count: 4, Staffed: 0.5},
				{Type: Factory, Product: ConsumerGoods, Count: 10, Staffed: 0.55},
				{Type: HabitatModule, Count: 3},
			}
			w.autoTargets(c)
			target := func(ft FacilityType, p Resource) int {
				if i, ok := c.findFacility(ft, p); ok {
					return c.Facilities[i].Target
				}
				return 0
			}
			got := [5]int{target(Factory, ConsumerGoods), target(Refinery, Alloys), target(HabitatModule, 0), target(ConstructionYard, 0), target(NuclearPlant, 0)}
			if want := [5]int{tt.factory, tt.refinery, tt.habitats, tt.yard, tt.plant}; got != want {
				t.Errorf("targets (factory, refinery, habitat, yard, barely staffed plant) %v, want %v", got, want)
			}
		})
	}
}

// targetWorld is marsColony with targets set as the daily step would, and
// its freighter scaled up to a hold of half a construction yard, since
// facilities weigh millions of tonnes.
func targetWorld(t *testing.T) (*World, *Colony, *Colony) {
	w := marsColony(t, Automatic)
	f := &w.Ships[0]
	k := ConstructionYard.Mass() / 2 * tonne / f.Stats.Cargo
	f.Stats.Cargo *= k
	f.Stats.DryMass *= k
	f.Stats.Thrust *= k
	f.Stats.Propellant *= k
	f.Propellant *= k
	for i := range w.Colonies {
		w.autoTargets(&w.Colonies[i])
	}
	return w, &w.Colonies[0], &w.Colonies[1]
}

func TestShipFacilities(t *testing.T) {
	w, home, mars := targetWorld(t)
	yards := home.Count(ConstructionYard, 0)
	applyNow(w, SetFacilityTarget{Colony: home.ID, Type: ConstructionYard, Target: yards - 2})
	applyNow(w, SetFacilityTarget{Colony: home.ID, Type: AdminCenter})
	applyNow(w, SetFacilityTarget{Colony: mars.ID, Type: ConstructionYard, Target: mars.Count(ConstructionYard, 0) + 1})
	applyNow(w, SetFacilityTarget{Colony: mars.ID, Type: AdminCenter, Target: 1})
	if !home.TargetManual || home.Facilities[0].Target != home.Facilities[0].Count {
		t.Fatal("setting a target did not switch to manual from the automatic targets")
	}
	w.shipFacilities()
	f := &w.Ships[0]
	carry := int(f.Stats.Cargo/tonne) * 100 / int(ConstructionYard.Mass()) // hundredths in the hold
	if len(f.Kits) != 1 || f.Kits[0].Type != ConstructionYard || f.Kits[0].Parts != carry || f.Task != (Task{Kind: TaskDeliver, Colony: mars.ID}) || f.Trip == nil {
		t.Fatalf("freighter kits %v, task %+v, trip %v; want %d hundredths of a yard for Mars", f.Kits, f.Task, f.Trip, carry)
	}
	if got := w.shortfall(mars, mars.Facilities[mars.row(ConstructionYard, 0)]); got != 100-carry {
		t.Errorf("Mars short of %d hundredths, want %d", got, 100-carry)
	}
	for arrive := f.Trip.Arrive; w.Time < arrive+Day; {
		w.Tick()
	}
	if i, _ := mars.findFacility(ConstructionYard, 0); mars.Facilities[i].Parts != carry || len(f.Kits) != 0 {
		t.Errorf("Mars has %d hundredths of a yard, freighter %v", mars.Facilities[i].Parts, f.Kits)
	}
	if mars.Count(AdminCenter, 0) != 0 {
		t.Error("moved an administrative center")
	}
}

func TestFetchFacilities(t *testing.T) {
	w, home, mars := targetWorld(t)
	mars.addFacilities(School, 0, 1)
	applyNow(w, SetFacilityTarget{Colony: mars.ID, Type: School})
	applyNow(w, SetFacilityTarget{Colony: home.ID, Type: School, Target: home.Count(School, 0) + 1})
	w.shipFacilities()
	f := &w.Ships[0]
	if f.Task != (Task{Kind: TaskFetch, Colony: mars.ID}) || f.Trip == nil {
		t.Fatalf("freighter task %+v, trip %v; want fetching from Mars", f.Task, f.Trip)
	}
	for arrive := f.Trip.Arrive; w.Time < arrive+Day; {
		w.Tick()
	}
	if f.Task != (Task{Kind: TaskDeliver, Colony: home.ID}) || len(f.Kits) != 1 || f.Kits[0].Parts != 100 {
		t.Errorf("after fetching: task %+v, kits %v; want a school for the capital", f.Task, f.Kits)
	}
}

func TestFetchFromCapital(t *testing.T) {
	w, home, mars := targetWorld(t)
	f := &w.Ships[0]
	f.Body = mars.Body // idle at Mars, none at the capital
	applyNow(w, SetFacilityTarget{Colony: home.ID, Type: ConstructionYard, Target: home.Count(ConstructionYard, 0) - 1})
	applyNow(w, SetFacilityTarget{Colony: mars.ID, Type: ConstructionYard, Target: mars.Count(ConstructionYard, 0) + 1})
	mars.Stock = Stockpile{} // Mars wants goods too: they must not take the fetcher
	w.shipFacilities()
	if f.Task != (Task{Kind: TaskFetch, Colony: home.ID}) || f.Trip == nil {
		t.Fatalf("freighter task %+v, trip %v; want fetching from the capital", f.Task, f.Trip)
	}
	for arrive := f.Trip.Arrive; w.Time < arrive+Day; {
		w.Tick()
	}
	if f.Task != (Task{Kind: TaskDeliver, Colony: mars.ID}) || len(f.Kits) != 1 || f.Kits[0].Type != ConstructionYard {
		t.Errorf("after fetching: task %+v, kits %v; want a yard for Mars", f.Task, f.Kits)
	}
}

func TestShipInstead(t *testing.T) {
	school := BuildItem{Type: School}
	tests := []struct {
		name     string
		item     BuildItem
		surplus  bool // the capital has a surplus of the item
		bound    bool // a freighter brings Mars one
		mode     AutoMode
		want     bool
		wantGoal int // Mars target
	}{
		{"surplus elsewhere", school, true, false, Automatic, true, 1},
		{"none elsewhere", school, false, false, Automatic, false, 0},
		{"on its way", school, false, true, Automatic, true, 1},
		{"logistics not automatic", school, true, false, Advised, false, 0},
		{"administrative center", BuildItem{Type: AdminCenter}, true, false, Automatic, false, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, home, mars := targetWorld(t)
			w.Logistics.Mode = tt.mode
			if tt.surplus {
				home.Facilities[home.row(tt.item.Type, tt.item.Product)].Target = 0
			}
			if tt.bound {
				f := &w.Ships[0]
				f.Kits = []Kit{{Type: tt.item.Type, Product: tt.item.Product, Parts: 50}}
				f.Task = Task{Kind: TaskDeliver, Colony: mars.ID}
			}
			got := w.shipInstead(mars, tt.item)
			goal := 0
			if i, ok := mars.findFacility(tt.item.Type, tt.item.Product); ok {
				goal = mars.Facilities[i].Target
			}
			if got != tt.want || goal != tt.wantGoal {
				t.Errorf("shipInstead %v, Mars target %d; want %v, %d", got, goal, tt.want, tt.wantGoal)
			}
		})
	}
}

func TestAutoTargetsHabitats(t *testing.T) {
	tests := []struct {
		name         string
		habitability int
		pop          int64
		role         MigrationRole
		want         int // target of 10 habitat modules
	}{
		{"habitable world needs none", 95, 6.5e9, MigrationSource, 0},
		{"habitat colony keeps people with headroom", 0, 4e6, NoMigration, 5},
		{"crowded habitat keeps all", 0, 9.5e6, NoMigration, 10},
		{"destination keeps all", 95, 6.5e9, MigrationDestination, 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := solarWorld()
			c := &w.Colonies[0]
			w.Bodies[c.Body].Habitability = tt.habitability
			c.Pops[0].Size = tt.pop
			c.Migration = tt.role
			c.Facilities = []Facility{{Type: HabitatModule, Count: 10}}
			w.autoTargets(c)
			i, _ := c.findFacility(HabitatModule, 0)
			if got := c.Facilities[i].Target; got != tt.want {
				t.Errorf("habitat target %d, want %d", got, tt.want)
			}
		})
	}
}

func TestSurplus(t *testing.T) {
	tests := []struct {
		count, parts, target, want int
	}{
		{3, 0, 1, 200},
		{0, 60, 0, 60}, // a partial left by a freighter goes too
		{3, 50, 2, 150},
		{2, 60, 3, 0},
		{3, 0, 3, 0},
	}
	for _, tt := range tests {
		f := Facility{Count: tt.count, Parts: tt.parts, Target: tt.target}
		if got := f.surplus(); got != tt.want {
			t.Errorf("surplus of %d.%02d with target %d = %d, want %d", tt.count, tt.parts, tt.target, got, tt.want)
		}
	}
}

// Unlocked facilities a colony lacks have a row to set a target on, which
// stays in place when the target is set.
func TestFacilityRows(t *testing.T) {
	w, _, mars := targetWorld(t)
	mars.Facilities = []Facility{{Type: Mine, Product: Metals, Count: 2}, {Type: HabitatModule, Count: 1}}
	w.Bodies[mars.Body].Deposits = []Deposit{{Resource: Metals, Amount: 1e6, Access: 1}, {Resource: Silicates, Amount: 1e6, Access: 1}}
	find := func(ft FacilityType, p Resource) int {
		return slices.IndexFunc(w.FacilityRows(mars), func(f Facility) bool { return f.Type == ft && f.Product == p })
	}
	for _, tt := range []struct {
		name string
		t    FacilityType
		p    Resource
		want bool
	}{
		{"own", Mine, Metals, true},
		{"deposit without a mine", Mine, Silicates, true},
		{"no deposit", Mine, Fissiles, false},
		{"unlocked", School, 0, true},
		{"unlocked product", Factory, ConsumerGoods, true},
		{"locked", Terraformer, 0, false},
		{"cannot be moved", AdminCenter, 0, false},
	} {
		if got := find(tt.t, tt.p) >= 0; got != tt.want {
			t.Errorf("%s: row for %s shown %v, want %v", tt.name, ItemName(tt.t, tt.p), got, tt.want)
		}
	}
	w.Research.Known = [NumTechs]bool{}
	for i := range w.Research.Known {
		w.Research.Known[i] = true
	}
	if find(Terraformer, 0) < 0 {
		t.Error("no row for a terraformer once it is unlocked")
	}
	at := find(School, 0)
	if err := applyNow(w, SetFacilityTarget{Colony: mars.ID, Type: School, Target: 1}); err != nil {
		t.Fatal(err)
	}
	if got := find(School, 0); got != at || w.FacilityRows(mars)[got].Target != 1 {
		t.Errorf("school row moved from %d to %d or lost its target", at, got)
	}
}
