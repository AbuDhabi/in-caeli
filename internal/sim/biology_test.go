package sim

import (
	"bytes"
	"math"
	"testing"
)

// livingWorld is solarWorld with microbial life on Mars, body 2, and a
// colony of pop people there.
func livingWorld(pop int64) (*World, *Colony) {
	w := solarWorld()
	mars := &w.Bodies[2]
	mars.Radius, mars.Mass = 0.53*EarthRadius, 0.107*EarthMass
	mars.Habitability = 10 // basic farms need habitability 1 or more
	mars.Biosphere, mars.Life = Microbial, &Life{Compounds: true}
	w.Colonies = append(w.Colonies, Colony{ID: 1, Body: 2, Name: "Mars", Type: Habitat, Stability: 70,
		Pops: []Pop{{Species: "human", Size: pop}}, Construction: Automation{Mode: Manual}})
	w.Surveys[2].Level = LandedSurvey
	w.updateLife(2)
	return w, &w.Colonies[1]
}

func TestDeathFactor(t *testing.T) {
	for _, tt := range []struct {
		name     string
		tech     []TechID
		policies []PolicyID
		studied  int
		want     float64
	}{
		{"nothing", nil, nil, 3, 1},
		{"gene therapy", []TechID{TechGeneTherapy}, nil, 0, 0.85},
		{"organs too", []TechID{TechGeneTherapy, TechPrintedOrgans}, nil, 0, 0.85 * 0.85},
		{"drugs, no biosphere", []TechID{TechXenopharmacology}, nil, 0, 1},
		{"drugs, three", []TechID{TechXenopharmacology}, nil, 3, 0.85},
		{"drugs, seven", []TechID{TechXenopharmacology}, nil, 7, 0.75},
		{"policy without its technology", nil, []PolicyID{PolicyLongevity, PolicyAgeless}, 0, 1},
		{"longevity", []TechID{TechLongevity}, []PolicyID{PolicyLongevity}, 0, 0.7},
		{"both policies", []TechID{TechLongevity, TechNegligibleSenescence}, []PolicyID{PolicyLongevity, PolicyAgeless}, 0, 0.7 * 0.25},
	} {
		w, c := bareColony(1e9)
		for _, id := range tt.tech {
			w.learn(id)
		}
		for _, p := range tt.policies {
			w.Policies[p] = true
		}
		w.Surveys = make([]Survey, 10)
		for i := range tt.studied {
			w.Surveys[i].Life = LifeStudied
		}
		if got := w.deathFactor(); !near(got, tt.want) {
			t.Errorf("%s: factor %g, want %g", tt.name, got, tt.want)
		}
		w.Bodies[0].Habitability = 0 // no homes: no births
		c.addFacilities(HabitatModule, 0, 1)
		w.grow(c)
		if got, want := 1e9-float64(c.Population()), 1e9*deathRate/12*tt.want*w.GravityStrain(c); math.Abs(got-want) > 1 {
			t.Errorf("%s: %g deaths in a month, want %g", tt.name, got, want)
		}
	}
}

func TestBirthsAndWork(t *testing.T) {
	w, c := livingWorld(1e6)
	home := &w.Colonies[0]
	for _, tt := range []struct {
		policy       PolicyID
		tech         TechID
		births, home float64
	}{
		{PolicyLongevity, TechLongevity, 0.85, 0.85},
		{PolicyAgeless, TechNegligibleSenescence, 0.5, 0.5},
		{PolicySymbionts, TechAlienSymbiosis, 1.25, 1}, // the home world's life is not alien
	} {
		if w.Apply(SetPolicy{Policy: tt.policy, On: true}) == nil {
			t.Errorf("%v without its technology", tt.policy)
		}
		w.learn(tt.tech)
		if err := (SetPolicy{Policy: tt.policy, On: true}).apply(w); err != nil {
			t.Fatal(err)
		}
		if got, h := w.Fertility(c), w.Fertility(home); !near(got, tt.births) || !near(h, tt.home) {
			t.Errorf("%v: fertility %g and %g at home, want %g and %g", tt.policy, got, h, tt.births, tt.home)
		}
		w.Policies[tt.policy] = false
	}
	w.Policies[PolicySymbionts] = true
	for level, want := range map[int]float64{0: 1, Prebiotic: 1, Complex: 1.25} {
		if w.Bodies[2].Biosphere = level; !near(w.Fertility(c), want) {
			t.Errorf("symbionts at %s: fertility %g, want %g", LevelName(level), w.Fertility(c), want)
		}
	}
	before := w.workShare(c)
	if w.learn(TechNeuralRegeneration); !near(w.workShare(c), 1.1*before) {
		t.Errorf("working share %g, was %g", w.workShare(c), before)
	}
}

func TestBiologyFactions(t *testing.T) {
	w := testWorld()
	for _, id := range []TechID{TechAlienSymbiosis, TechNegligibleSenescence} {
		w.learn(id)
	}
	for _, tt := range []struct {
		policy        PolicyID
		labor, clergy float64
	}{{PolicySymbionts, 0, -15}, {PolicyAgeless, 10, -20}} {
		w.Policies[tt.policy] = true
		if l, c := w.policySatisfaction(Labor), w.policySatisfaction(Clergy); l != tt.labor || c != tt.clergy {
			t.Errorf("%v: labor %g, clergy %g", tt.policy, l, c)
		}
		w.Policies[tt.policy] = false
	}
}

func TestFermentationPlant(t *testing.T) {
	if (&World{}).FacilityAvailable(FermentationPlant) {
		t.Error("available without precision fermentation")
	}
	for _, tt := range []struct {
		name       string
		facility   FacilityType
		volatiles  float64
		winter     bool
		symbionts  bool
		food, left float64
	}{
		{"plant", FermentationPlant, 1e4, false, false, 4000, 2000},
		{"no volatiles", FermentationPlant, 0, false, false, 0, 0},
		{"plant in a volcanic winter", FermentationPlant, 1e4, true, false, 4000, 2000},
		{"farm in a volcanic winter", Farm, 0, true, false, 4000 * volcanicFood, 0},
		{"farm with symbionts", Farm, 0, false, true, 5000, 0},
	} {
		w, c := livingWorld(1e8)
		c.addFacilities(tt.facility, Food, 1)
		c.addFacilities(NuclearPlant, 0, 2)
		c.Stock[Fissiles], c.Stock[Volatiles] = 1e3, tt.volatiles
		if tt.winter {
			c.FoodCutUntil = Year
		}
		if tt.symbionts {
			w.Research.Known[TechAlienSymbiosis], w.Policies[PolicySymbionts] = true, true
		}
		w.produce(c)
		if !near(c.Produced[Food], tt.food) || !near(c.Stock[Volatiles], tt.left) {
			t.Errorf("%s: %g t of food, %g t of volatiles left, want %g and %g", tt.name, c.Produced[Food], c.Stock[Volatiles], tt.food, tt.left)
		}
	}
}

func TestSelfContainedFarm(t *testing.T) {
	if !Techs[TechVerticalFarming].Core || (&World{}).FacilityAvailable(SelfContainedFarm) {
		t.Error("vertical farming is not core, or self-contained farms are available without it")
	}
	for _, tt := range []struct {
		name     string
		facility FacilityType
		hab      int
		winter   bool
		vertical bool
		want     float64
	}{
		{"farm at habitability 95", Farm, 95, false, false, 4000},
		{"farm at habitability 0", Farm, 0, false, false, 0},
		{"compact farm at habitability 0", CompactFarm, 0, false, false, 40},
		{"self-contained farm at habitability 0", SelfContainedFarm, 0, false, false, 4000},
		{"self-contained farm in a volcanic winter", SelfContainedFarm, 0, true, false, 4000},
		{"self-contained farm with vertical farming", SelfContainedFarm, 0, false, true, 4800},
	} {
		w, c := bareColony(1e8, Facility{Type: tt.facility, Product: Food, Count: 1}, Facility{Type: NuclearPlant, Count: 2})
		w.Bodies[0].Habitability = tt.hab
		c.Stock[Fissiles] = 1e3
		if tt.winter {
			c.FoodCutUntil = Year
		}
		if tt.vertical {
			w.learn(TechVerticalFarming)
		}
		w.produce(c)
		if !near(c.Produced[Food], tt.want) {
			t.Errorf("%s: %g t of food, want %g", tt.name, c.Produced[Food], tt.want)
		}
	}
	// Building: a basic farm is refused at habitability 0, a self-contained
	// farm only needs its technology.
	w, c := bareColony(1e8)
	w.Bodies[0].Habitability = 0
	if err := w.SuitsSite(c, Farm, Food); err == nil {
		t.Error("a farm suits a body with habitability 0")
	}
	if err := w.SuitsSite(c, SelfContainedFarm, Food); err != nil {
		t.Errorf("a self-contained farm does not suit habitability 0: %v", err)
	}
	if err := w.Apply(AddBuildItem{Type: SelfContainedFarm, Product: Food}); err == nil {
		t.Error("a self-contained farm is built before vertical farming")
	}
	w.learn(TechVerticalFarming)
	if err := w.Apply(AddBuildItem{Type: SelfContainedFarm, Product: Food}); err != nil {
		t.Errorf("a self-contained farm is not built after vertical farming: %v", err)
	}
	if err := w.Apply(AddBuildItem{Type: Farm, Product: Food}); err == nil {
		t.Error("a farm is built on habitability 0 after vertical farming")
	}
}

// TestBarrenFarmsAreIdle checks that farms without a habitable body leave
// their workers and power to others.
func TestBarrenFarmsAreIdle(t *testing.T) {
	w, c := bareColony(1e7, Facility{Type: Farm, Product: Food, Count: 5}, Facility{Type: ResearchLab, Count: 1}, Facility{Type: NuclearPlant, Count: 1})
	w.Bodies[0].Habitability = 0
	w.produce(c)
	if farm, lab := c.Facilities[0], c.running(ResearchLab); farm.Type != Farm || farm.Staffed != 0 || lab != 1 {
		t.Errorf("farm %+v, labs running %g", farm, lab)
	}
}

func TestAutomationFeedsBarrenColony(t *testing.T) {
	for _, tt := range []struct {
		hab  int
		tech bool
		want FacilityType
	}{{95, true, Farm}, {0, true, SelfContainedFarm}, {0, false, NumFacilityTypes}} {
		w, c := bareColony(1e8, Facility{Type: NuclearPlant, Count: 5})
		w.Bodies[0].Habitability = tt.hab
		if tt.tech {
			w.learn(TechVerticalFarming)
		}
		w.produce(c)
		it, _, ok := w.chooseBuild(c)
		if tt.want == NumFacilityTypes {
			if ok && it.Product == Food {
				t.Errorf("without the technology: chose %v", it.Type)
			}
		} else if !ok || it.Type != tt.want {
			t.Errorf("habitability %d: chose %v, want %v", tt.hab, it.Type, tt.want)
		}
	}
}

func TestMigrateFarms(t *testing.T) {
	w, c := bareColony(1e6, Facility{Type: Farm, Product: Food, Count: 2}, Facility{Type: CompactFarm, Product: Food, Count: 1})
	c.Facilities[0].Parts, c.Facilities[0].Weight = 50, 7
	c.Queue = []BuildItem{{Type: Farm, Product: Food, Paid: true, Progress: 9}}
	w.migrateFarms()
	if c.Count(Farm, Food) != 2 || c.Queue[0].Type != Farm {
		t.Error("farms on a habitable body changed")
	}
	w.EnclosedFarms, w.Bodies[0].Habitability = false, 0
	w.migrateFarms()
	f := c.Facilities[len(c.Facilities)-1]
	if f.Type != SelfContainedFarm || f.Count != 2 || f.Parts != 50 || f.Weight != 7 || c.countType(Farm) != 0 || c.countType(CompactFarm) != 1 {
		t.Errorf("facilities %+v", c.Facilities)
	}
	if q := c.Queue[0]; q.Type != SelfContainedFarm || !q.Paid || q.Progress != 9 {
		t.Errorf("queue %+v", q)
	}
	if !w.EnclosedFarms {
		t.Error("would migrate again")
	}
}

func TestBiomass(t *testing.T) {
	w, c := livingWorld(1e6) // eats 500 t a day
	c.Stock[Food], c.Stock[Biomass] = 200, 1000
	w.produce(c)
	if c.Stock[Food] != 0 || !near(c.Stock[Biomass], 700) || c.Short[Food] || !near(c.FoodGot, 500) {
		t.Errorf("food %g, biomass %g, short %v, eaten %g", c.Stock[Food], c.Stock[Biomass], c.Short[Food], c.FoodGot)
	}
	c.Stock[Biomass] = 100
	if w.produce(c); !c.Short[Food] || c.Stock[Biomass] != 0 {
		t.Error("too little biomass hides the famine")
	}

	c.Stock = Stockpile{}
	w.Surveys[2].Policy = BioExploit
	for _, tt := range []struct {
		drives               bool
		biomass, clergy, ind float64
	}{{false, exploitYield * Microbial, -bioFactionEach, bioFactionEach}, {true, 2 * exploitYield * Microbial, 0, bioFactionEach}} {
		if tt.drives {
			w.learn(TechGeneDrives)
		}
		c.Stock[Biomass] = 0
		w.lifeProduction(c)
		if c.Stock[Biomass] != tt.biomass || w.bioSatisfaction(Clergy) != tt.clergy || w.bioSatisfaction(Industrialists) != tt.ind {
			t.Errorf("gene drives %v: %g t, clergy %g, industrialists %g", tt.drives, c.Stock[Biomass], w.bioSatisfaction(Clergy), w.bioSatisfaction(Industrialists))
		}
	}
}

func TestLivable(t *testing.T) {
	const earth = 1.0
	for _, tt := range []struct {
		hab      int
		g        float64
		pantropy bool
		want     bool
	}{
		{30, earth, false, true},
		{29, earth, false, false},
		{29, earth, true, true}, // such as thin air
		{20, earth, true, true},
		{19, earth, true, false},
		{29, 3, true, false},
		{29, 0.01, true, false},
	} {
		w, c := bareColony(1e6)
		b := &w.Bodies[0]
		b.Habitability, b.Radius, b.Mass = tt.hab, EarthRadius, tt.g*EarthMass
		if tt.pantropy {
			w.learn(TechPantropy)
		}
		if got := w.Livable(b); got != tt.want {
			t.Errorf("habitability %d at %g g, pantropy %v: %v", tt.hab, tt.g, tt.pantropy, got)
		}
		c.Type = Habitat
		if w.settle(c); (c.Type == Settlement) != tt.want {
			t.Errorf("habitability %d at %g g, pantropy %v: %v", tt.hab, tt.g, tt.pantropy, c.Type)
		}
	}
	w, c := bareColony(1e6)
	before := c.capacity(w)
	if w.learn(TechSoilEcosystems); !near(c.capacity(w), 1.25*before) {
		t.Errorf("room for %g people, was %g", c.capacity(w), before)
	}
}

func TestRadioprotectiveGenes(t *testing.T) {
	w, c, b := terraWorld(t)
	b.Pressure, b.Atmosphere, b.Composition = 0.3*StandardAtmosphere, AtmThin, oxygenComp
	b.Hydrosphere, b.OceanCover, b.Temperature, b.MagneticField = HydroOceans, 0.6, 288, false
	w.rateBody(b)
	bare := b.Habitability
	radiation := func() bool {
		for _, p := range w.HabitabilityProblems(b) {
			if p.Penalty == radiationPenalty {
				return true
			}
		}
		return false
	}
	if !radiation() {
		t.Fatal("no radiation to begin with")
	}
	w.learn(TechRadioprotectiveGenes)
	if b.Habitability != bare+radiationPenalty || radiation() {
		t.Errorf("habitability %d, was %d", b.Habitability, bare)
	}
	if w.CanTerraform(c, TerraformShield) == nil || w.TerraformStatus(c, TerraformShield) != "no need" {
		t.Error("the magnetic shield still works")
	}
	if w.forget(TechRadioprotectiveGenes); b.Habitability != bare {
		t.Errorf("habitability %d after forgetting, want %d", b.Habitability, bare)
	}
}

func TestTerraformingSpeed(t *testing.T) {
	warmed := func(tech ...TechID) float64 {
		w, c, b := terraWorld(t)
		for _, id := range tech {
			w.learn(id)
		}
		c.Stock[Alloys], c.Stock[Components] = 1e6, 1e6
		c.Terraform[TerraformMirrors] = 1
		w.terraformWork(c, 1, Stockpile{})
		return b.Terraform.Warming
	}
	base := warmed()
	if got := warmed(TechPioneerMicrobes); !near(got, 1.5*base) {
		t.Errorf("pioneer microbes: ×%g", got/base)
	}
	if got := warmed(TechBiosphereDesign); !near(got, 2*base) {
		t.Errorf("biosphere design: ×%g", got/base)
	}
}

func TestPassengersEat(t *testing.T) {
	for _, tt := range []struct {
		name      string
		component ComponentType
		people    int64
		eaten     float64 // crew-days a day, without the crew
		tech      bool
	}{
		{"cabin", CompPassengerCabin, 2000, 2000, false},
		{"colony module", CompColonyModule, 8000, 8000, false},
		{"cryo berths", CompCryoBerths, 10000, 0, true},
		{"cryo colony module", CompCryoColonyModule, 8000, 0, true},
	} {
		w := solarWorld()
		if w.ComponentAvailable(tt.component) == tt.tech {
			t.Errorf("%s: wrong availability", tt.name)
		}
		cl := ShipClass{Name: "Liner", Parts: []Part{{CompHull, 1}, {CompThermalRocket, 1}, {CompTank, 1}, {CompQuarters, 1}, {CompSupplies, 1}, {tt.component, 1}}}
		w.launch(&w.Colonies[0], &cl, cl.Stats())
		s := &w.Ships[0]
		if s.Colonists == 0 { // passengers board later
			if err := (LoadColonists{Ship: s.ID}).apply(w); err != nil {
				t.Fatal(err)
			}
		}
		if s.Colonists != tt.people {
			t.Errorf("%s: carries %d", tt.name, s.Colonists)
		}
		if tt.eaten > 0 && s.SupplyDays() < 700 {
			t.Errorf("%s: supplies for %g days", tt.name, s.SupplyDays())
		}
		s.Body = 2
		before := s.Supplies
		w.supplyShips()
		if got := before - s.Supplies; got != tt.eaten+float64(s.Crew) {
			t.Errorf("%s: used %g crew-days with %d crew", tt.name, got, s.Crew)
		}
		s.Supplies = 0
		w.supplyShips()
		want := tt.people - int64(tt.eaten*crewLossPerDay)
		if s.Colonists != want {
			t.Errorf("%s: %d left after a day without supplies, want %d", tt.name, s.Colonists, want)
		}
	}
	if c, b := ShipComponents[CompPassengerCabin], ShipComponents[CompCryoBerths]; !near(c.Mass, 750*tonne) || b.Mass != 20*tonne {
		t.Errorf("cabin %g kg, berths %g kg", c.Mass, b.Mass)
	}
}

// Passengers may not set out on a trip their supplies do not last, even to
// a spaceport.
func TestHungryPassengersStay(t *testing.T) {
	w := solarWorld()
	cl := StartingClasses()[6] // the Caravel
	if err := w.ValidateClass(&cl); err != nil {
		t.Fatal(err)
	}
	w.launch(&w.Colonies[0], &cl, cl.Stats())
	s := &w.Ships[0]
	s.Body, s.Supplies = 2, float64(s.Crew)*10
	if _, _, err := w.PlanTrip(s, 1); err != nil {
		t.Errorf("empty liner cannot go home: %v", err)
	}
	s.Colonists = 6000
	if _, _, err := w.PlanTrip(s, 1); err == nil {
		t.Error("6 000 passengers leave with no food")
	}
}

func TestOldPassengersSleep(t *testing.T) {
	w := solarWorld()
	cl := StartingClasses()[6]
	cl.Parts = []Part{{CompHull, 2}, {CompThermalRocket, 2}, {CompTank, 30}, {CompPassengerCabin, 3}, {CompQuarters, 1}, {CompSupplies, 2}, {CompSolarArray, 1}}
	w.Classes[6] = cl
	w.launch(&w.Colonies[0], &cl, cl.Stats())
	w.Ships[0].Colonists = 6000
	w.AwakePassengers = false
	var buf bytes.Buffer
	if err := w.Save(&buf); err != nil {
		t.Fatal(err)
	}
	got, err := Load(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if got.Ships[0].awake() != 0 || !samePart(got.Classes[6].Parts, StartingClasses()[6].Parts) {
		t.Errorf("%d awake, class %v", got.Ships[0].awake(), got.Classes[6].Parts)
	}
}
