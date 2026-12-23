package sim

import (
	"math"
	"strings"
	"testing"
)

func TestComputingModifiers(t *testing.T) {
	for _, tt := range []struct {
		tech TechID
		mod  Modifier
		want float64
	}{
		{TechPlanetaryNetworks, ModResearch, 1.1},
		{TechLogisticsOptimization, ModLoading, 1.5},
		{TechAutomatedPower, ModPower, 1.1},
		{TechDigitalTwins, ModConstruction, 1.2},
		{TechDelayTolerantNetworking, ModRelayLag, 0.5},
		{TechNeuromorphic, ModResearch, 1.2},
		{TechExocortex, ModResearch, 1.25},
		{TechQuantumComputing, ModResearch, 1.2},
		{TechMolecularAssemblers, ModIndustry, 1.25},
		{TechStrongAI, ModResearch, 1.5},
		{TechSelfReplicators, ModIndustry, 2},
		{TechReversibleComputing, ModPowerUse, 0.75},
	} {
		w := testWorld()
		w.learn(tt.tech)
		if got := w.Modifier(tt.mod); !near(got, tt.want) {
			t.Errorf("%s: %v ×%g, want ×%g", Techs[tt.tech].Name, tt.mod, got, tt.want)
		}
	}
}

func TestStaffNeed(t *testing.T) {
	cuts := []TechID{TechIndustrialRobotics, TechPredictiveMaintenance, TechSwarmRobotics,
		TechRobotScientists, TechStrongAI, TechAlgorithmicAdministration}
	for _, tt := range []struct {
		name   string
		techs  []TechID
		safety bool
		want   float64
	}{
		{"none", nil, false, 1},
		{"one", cuts[:1], false, 0.9},
		{"cuts multiply", cuts[:2], false, 0.9 * 0.8},
		{"all", cuts, false, math.Pow(0.9, 4) * 0.8 * 0.8},
		{"regulated strong AI", []TechID{TechStrongAI}, true, 0.9},
	} {
		// 1 000 labs need a billion workers, with power; 400 million people work.
		w, c := bareColony(1e9, Facility{Type: ResearchLab, Count: 1000}, Facility{Type: NuclearPlant, Count: 50})
		for _, id := range tt.techs {
			w.learn(id)
		}
		w.Policies[PolicySafety] = tt.safety
		if got := w.StaffNeed(); !near(got, tt.want) {
			t.Errorf("%s: need %g, want %g", tt.name, got, tt.want)
		}
		w.produce(c)
		i, _ := c.findFacility(ResearchLab, 0)
		if want := 0.4 / 1.05 / tt.want; math.Abs(c.Facilities[i].Staffed/min(want, 1)-1) > 1e-3 {
			t.Errorf("%s: labs staffed %g, want %g", tt.name, c.Facilities[i].Staffed, want)
		}
		if free := w.freeWorkers(c); math.Abs(free) > 1e6 {
			t.Errorf("%s: %g workers free, want none", tt.name, free)
		}
	}
}

func TestAutomatedFacilities(t *testing.T) {
	for _, a := range automatedOf {
		f, m := Facilities[a[0]], Facilities[a[1]]
		if f.Workers != 0 || f.Power != 5*m.Power || f.Output != m.Output/2 || f.Category != m.Category || f.Work != m.Work {
			t.Errorf("%s: %+v", f.Name, f)
		}
	}
	const people = 1e6 // 400 000 workers, less than one facility's staff
	power := Facility{Type: AutomatedNuclearPlant, Count: 4}
	for _, tt := range []struct {
		name string
		fs   []Facility
		got  func(w *World, c *Colony) float64
		want float64
	}{
		{"lab", []Facility{{Type: AutomatedLab, Count: 2}, power}, func(_ *World, c *Colony) float64 { return c.ResearchPoints }, 20},
		{"lab next to labs without workers", []Facility{{Type: AutomatedLab, Count: 2}, {Type: Shipyard, Count: 100}, power},
			func(_ *World, c *Colony) float64 { return c.ResearchPoints }, 20},
		{"factory", []Facility{{Type: AutomatedFactory, Product: ConsumerGoods, Count: 1}, power}, func(_ *World, c *Colony) float64 { return c.Produced[ConsumerGoods] }, 40e3},
		{"yard", []Facility{{Type: AutomatedYard, Count: 3}, power}, func(w *World, c *Colony) float64 { return w.constructionYards(c) }, 3},
		{"plants", []Facility{{Type: AutomatedLab, Count: 1}, power}, func(_ *World, c *Colony) float64 { return c.PowerSupply }, 2000},
		{"half the fuel", []Facility{{Type: AutomatedLab, Count: 1}, power}, func(_ *World, c *Colony) float64 { return c.Consumed[Fissiles] }, 0.25 * FissionFuel},
		{"no power", []Facility{{Type: AutomatedLab, Count: 2}}, func(_ *World, c *Colony) float64 { return c.ResearchPoints }, 0},
		{"mixed plants at rest", []Facility{{Type: AutomatedNuclearPlant, Count: 2}, {Type: NuclearPlant, Count: 1}},
			func(_ *World, c *Colony) float64 { return c.PowerSupply }, 1000 + 400},
	} {
		w, c := bareColony(people, tt.fs...)
		c.Stock[Components] = 1e6
		w.produce(c)
		if got := tt.got(w, c); math.Abs(got-tt.want) > 1e-9*tt.want {
			t.Errorf("%s: %g, want %g", tt.name, got, tt.want)
		}
	}
}

func TestPowerUse(t *testing.T) {
	w, c := bareColony(1e8, Facility{Type: ResearchLab, Count: 10}, Facility{Type: NuclearPlant, Count: 2})
	w.learn(TechReversibleComputing)
	if w.produce(c); !near(c.PowerDemand, 375) {
		t.Errorf("10 labs use %g MW, want 375", c.PowerDemand)
	}
}

func TestAutomationShortOfWorkers(t *testing.T) {
	techs := []TechID{TechIndustrialRobotics, TechAutomatedPower, TechRobotScientists, TechAutomatedMining}
	stock := []Resource{Food, ConsumerGoods, Electronics, Alloys, Silicates}
	for _, tt := range []struct {
		name  string
		pop   int64
		known bool
		short Resource // or NumResources
		prio  Category
		want  FacilityType // or NumFacilityTypes for nothing
	}{
		{"goods from the policy", 1e7, true, NumResources, CatIndustry, AutomatedFactory},
		{"labs from the policy", 1e7, true, NumResources, CatResearch, AutomatedLab},
		{"no automated defenses", 1e7, true, NumResources, CatMilitary, NumFacilityTypes},
		{"a shortage", 1e7, true, Components, CatResearch, AutomatedFactory},
		{"a mine", 1e7, true, Metals, CatResearch, AutomatedMine},
		{"without the technologies", 1e7, false, NumResources, CatIndustry, NumFacilityTypes},
		{"a small colony", 1e5, true, NumResources, CatIndustry, NumFacilityTypes},
		{"workers to spare", 1e9, true, NumResources, CatIndustry, Factory},
	} {
		w, c := bareColony(tt.pop, Facility{Type: Shipyard, Count: 20}, Facility{Type: AutomatedNuclearPlant, Count: 20})
		if tt.known {
			for _, id := range techs {
				w.learn(id)
			}
		}
		for _, r := range stock {
			c.Stock[r] = 1e9
		}
		w.produce(c)
		c.Produced[Food] = 1e9
		c.Short = [NumResources]bool{}
		if tt.short < NumResources {
			c.Short[tt.short] = true
		}
		c.Construction = Automation{Mode: Automatic}
		c.Construction.Priority[tt.prio] = 1
		it, _, ok := w.chooseBuild(c)
		if !ok {
			it.Type = NumFacilityTypes
		}
		if it.Type != tt.want {
			t.Errorf("%s: chose %d, want %d", tt.name, it.Type, tt.want)
		}
	}
	// Goods factories that already make enough: no more of them.
	w, c := bareColony(1e7, Facility{Type: Shipyard, Count: 20}, Facility{Type: AutomatedNuclearPlant, Count: 20}, Facility{Type: AutomatedFactory, Product: ConsumerGoods, Count: 5})
	w.learn(TechIndustrialRobotics)
	c.Stock[ConsumerGoods], c.Stock[Components], c.Stock[Food] = 1e9, 1e9, 1e9
	w.produce(c)
	c.Produced[Food] = 1e9
	c.Construction = Automation{Mode: Automatic, Priority: [NumCategories]float64{CatIndustry: 1}}
	if it, _, ok := w.chooseBuild(c); ok {
		t.Errorf("enough goods: chose %v", it.Type)
	}
	// Plants that lack staff: more of them do not help, automated ones do.
	w, c = bareColony(1e7, Facility{Type: Shipyard, Count: 20}, Facility{Type: NuclearPlant, Count: 2})
	w.learn(TechAutomatedPower)
	w.produce(c)
	c.Produced[Food] = 1e9
	if it, _, _ := w.chooseBuild(c); it.Type != AutomatedNuclearPlant {
		t.Errorf("short of plant workers: chose %v", it.Type)
	}
}

func TestAutomatedAccidents(t *testing.T) {
	w, c := disasterWorld()
	c.removeFacilities(Factory, c.countType(Factory))
	c.addFacilities(AutomatedFactory, Components, 1000)
	staff(c)
	w.learn(TechSelfReplicators)
	if !strike(c, 100000, func() { w.accidents(c) }) {
		t.Error("automated factories have no accidents")
	}
}

func TestComputingPolicies(t *testing.T) {
	for _, tt := range []struct {
		policy PolicyID
		tech   TechID
		want   map[FactionKind]float64
	}{
		{PolicySecureComms, TechQuantumCryptography, map[FactionKind]float64{Scientists: -5}},
		{PolicyDataCommons, TechHomomorphicEncryption, map[FactionKind]float64{Industrialists: -10}},
		{PolicyLedgers, TechZeroKnowledge, map[FactionKind]float64{Industrialists: -5}},
		{PolicyUploads, TechBrainEmulation, map[FactionKind]float64{Clergy: -20}},
		{PolicyMinisters, TechAlgorithmicAdministration, map[FactionKind]float64{Scientists: 10, Labor: -10}},
	} {
		w := testWorld()
		w.startPolitics()
		w.Politics.Government.Leader.Traits = nil
		if applyNow(w, SetPolicy{Policy: tt.policy, On: true}) == nil {
			t.Errorf("%v without its technology", tt.policy)
		}
		w.learn(tt.tech)
		for k := range NumFactionKinds {
			before := w.policySatisfaction(k)
			w.Policies[tt.policy] = true
			if got := w.policySatisfaction(k) - before; got != tt.want[k] {
				t.Errorf("%v: %v %+g, want %+g", tt.policy, k, got, tt.want[k])
			}
			w.Policies[tt.policy] = false
		}
	}
}

func TestLeaderTraitPolicies(t *testing.T) {
	corrupt := func(on ...PolicyID) (*World, float64) {
		w := testWorld()
		w.startPolitics()
		w.Politics.Government.Leader.Traits = []Trait{Corrupt, Hawk}
		w.learn(TechZeroKnowledge)
		w.learn(TechAlgorithmicAdministration)
		for _, p := range on {
			w.Policies[p] = true
		}
		part := 0.0
		for _, s := range w.StabilityBreakdown(&w.Colonies[0]) {
			if s.Name == "corrupt leader" {
				part = s.Value
			}
		}
		return w, part
	}
	for _, tt := range []struct {
		name                                string
		on                                  []PolicyID
		stability, labor, industry, militar float64
	}{
		{"no policy", nil, -5, -10, 5, 15},
		{"transparent ledgers", []PolicyID{PolicyLedgers}, 0, 0, 5, 15},
		{"AI ministers", []PolicyID{PolicyMinisters}, 0, 0, 0, 0},
	} {
		w, stability := corrupt(tt.on...)
		c, h := w.TraitSatisfaction(Corrupt), w.TraitSatisfaction(Hawk)
		if stability != tt.stability || c[Labor] != tt.labor || c[Industrialists] != tt.industry || h[MilitaryFaction] != tt.militar {
			t.Errorf("%s: stability %g, traits %v %v", tt.name, stability, c, h)
		}
	}
}

func TestSecureCommunications(t *testing.T) {
	w := testWorld()
	w.startPolitics()
	w.Politics.Factions[MilitaryFaction].Loyalty = 10
	base := w.CoupChance()
	w.learn(TechQuantumCryptography)
	w.Policies[PolicySecureComms] = true
	if got := w.CoupChance(); base <= 0 || !near(got, base/2) {
		t.Errorf("coup chance %g, was %g", got, base)
	}
}

func TestUploadedMinds(t *testing.T) {
	deaths := func(on bool) (float64, float64) {
		w, c := bareColony(1e9)
		w.learn(TechBrainEmulation)
		w.Policies[PolicyUploads] = on
		c.Prosperity = 1e12 // no births
		w.grow(c)
		return 1e9 - float64(c.Population()), w.workShare(c)
	}
	d0, s0 := deaths(false)
	d1, s1 := deaths(true)
	if d0 <= 0 || math.Abs(d1/d0-0.75) > 1e-4 || !near(s1, 1.1*s0) {
		t.Errorf("deaths %g to %g, working share %g to %g", d0, d1, s0, s1)
	}
}

func TestIdleAnger(t *testing.T) {
	for _, tt := range []struct {
		labs int
		want float64 // points
	}{{0, 30}, {25, 20}, {50, 10}, {75, 0}, {100, 0}} {
		w, c := bareColony(100e6/WorkforceShare, Facility{Type: ResearchLab, Count: tt.labs})
		if tt.labs > 0 {
			c.Facilities[0].Staffed = 1
		}
		if got := w.IdleAnger(); math.Abs(got-tt.want) > 1e-9 {
			t.Errorf("%d%% at work: labor loses %g, want %g", tt.labs, got, tt.want)
		}
	}
}

func TestResearchBonuses(t *testing.T) {
	for _, tt := range []struct {
		name     string
		commons  bool
		colonies int
		relays   bool
		want     float64
	}{
		{"nothing", false, 0, true, 1},
		{"commons", true, 0, true, 1.1},
		{"three colonies", false, 3, true, 1.06},
		{"at most 20%", false, 15, true, 1.2},
		{"no relays there", false, 3, false, 1},
		{"both multiply", true, 3, true, 1.1 * 1.06},
	} {
		w := solarWorld()
		w.learn(TechHomomorphicEncryption)
		w.learn(TechQuantumInternet)
		w.Policies[PolicyDataCommons] = tt.commons
		w.Colonies[0].addFacilities(RelayStation, 0, 8)
		for range tt.colonies {
			c := Colony{ID: ColonyID(len(w.Colonies)), Body: 2}
			if tt.relays {
				c.addFacilities(CompactRelay, 0, 1)
			}
			w.Colonies = append(w.Colonies, c)
		}
		if got := w.ResearchModifier(); !near(got, tt.want) {
			t.Errorf("%s: research ×%g, want ×%g", tt.name, got, tt.want)
		}
	}
}

func TestDelayTolerantLag(t *testing.T) {
	w, c := bareColony(3e9, Facility{Type: RelayStation, Count: 1})
	before := w.RelayLag(c)
	w.learn(TechDelayTolerantNetworking)
	if got := w.RelayLag(c); before != 3*Hour || got != 3*Hour/2 {
		t.Errorf("lag %d s, was %d s", got, before)
	}
}

func TestCodebreaking(t *testing.T) {
	for _, known := range []bool{false, true} {
		w := solarWorld()
		w.Systems = []System{{Name: "Sol"}}
		w.Polities = []Polity{{ID: 1, Name: "Vex", Level: 7, War: true, Systems: []SystemID{0}, Home: NoBody}}
		w.Fleets = []Fleet{{Polity: 1, Name: "Vex fleet", Attack: 1, HP: 1e6, Body: NoBody, Target: NoBody}}
		if known {
			w.learn(TechCryptanalysis)
		}
		n := len(w.Events)
		w.sendFleets()
		told := false
		for _, e := range w.Events[n:] {
			told = told || strings.Contains(e.Text, "arrives on")
		}
		if w.Fleets[0].Target != 1 || told != known {
			t.Errorf("codebreaking %v: fleet bound for %d, told %v", known, w.Fleets[0].Target, told)
		}
		w.Fleets[0].Body, w.Fleets[0].Target = 1, NoBody
		w.Colonies[0].addFacilities(Defense, 0, 1)
		w.battle(1)
		want := defenseAttack * w.PlayerFactor()
		if known {
			want *= 1.2
		}
		if got := 1e6 - w.Fleets[0].HP; math.Abs(got-want) > 1e-6 {
			t.Errorf("codebreaking %v: %g damage, want %g", known, got, want)
		}
	}
}

func TestDroneSwarm(t *testing.T) {
	c := ShipClass{Parts: []Part{{CompDroneSwarm, 2}}}
	if st := c.Stats(); st.Attack != 100 || st.Crew != 0 {
		t.Errorf("two drone swarms: firepower %g, crew %d", st.Attack, st.Crew)
	}
}

func TestRawTonnes(t *testing.T) {
	for _, tt := range []struct {
		r    Resource
		want float64 // t for one tonne
	}{{Metals, 1}, {Alloys, 2}, {Propellant, 2}, {Components, 2.025}, {Electronics, 2.2}, {ConsumerGoods, 0.25 * 2.025}} {
		if got := rawTonnes(tt.r, 1); !near(got, tt.want) {
			t.Errorf("1 t of %v takes %g t, want %g", tt.r, got, tt.want)
		}
	}
}

func TestCloneShip(t *testing.T) {
	w, _ := beltWorld()
	w.learn(TechSelfReplicators)
	w.learn(TechAutonomousProbes)
	cl := ShipClass{Name: "Seed ship", Parts: []Part{{CompHull, 1}, {CompThermalRocket, 1}, {CompTank, 2},
		{CompVonNeumann, 1}, {CompAutomationCore, 1}, {CompFissionReactor, 2}}}
	if err := w.ValidateClass(&cl); err != nil {
		t.Fatal(err)
	}
	w.launch(&w.Colonies[0], &cl, cl.Stats())
	id := w.Ships[1].ID
	clone := func() error { return CloneShip{Ship: id}.apply(w) }
	if clone() == nil {
		t.Error("copied itself at a planet")
	}
	w.Ships[1].Body = 3
	w.Ships[1].Stats.Automated = false
	if clone() == nil {
		t.Error("copied a ship that needs a crew")
	}
	w.Ships[1].Stats.Automated = true
	w.Bodies[3].Deposits[0].Amount, w.Bodies[3].Deposits[1].Amount = 10, 10
	if clone() == nil {
		t.Error("copied itself from an empty belt")
	}
	w.Bodies[3].Deposits[0].Amount = 1e6
	if err := clone(); err != nil {
		t.Fatal(err)
	}
	if clone() == nil {
		t.Error("two copies at once")
	}
	st := cl.Stats()
	if got := 1e6 + 10 - w.Bodies[3].Deposits[0].Amount - w.Bodies[3].Deposits[1].Amount; math.Abs(got-st.CloneRaw()) > 1e-6 {
		t.Errorf("took %g t, want %g", got, st.CloneRaw())
	}
	// A tenth of a shipyard, as fast as a ship construction module.
	days := 0
	for len(w.Ships) == 2 && days < 100000 {
		w.cloneStep()
		days++
	}
	if want := int(math.Ceil(10 * st.Work)); days < want || days > want+1 {
		t.Errorf("took %d days, want %d", days, want)
	}
	n := &w.Ships[2]
	if n.ID <= id || n.Class != cl.Name || n.Body != 3 || n.Propellant != st.Propellant || n.Crew != 0 || n.HP != st.HP || n.Task.Kind != TaskNone {
		t.Errorf("copy: %+v", n)
	}
	if w.Ships[1].Task.Kind != TaskNone {
		t.Error("the ship goes on by itself")
	}
	// Leaving gives the copy up.
	if err := clone(); err != nil {
		t.Fatal(err)
	}
	w.Ships[1].Trip = &Trip{}
	if w.cloneStep(); w.Ships[1].Task.Kind != TaskNone || len(w.Ships) != 3 {
		t.Error("a ship under way still copies itself")
	}
}

func TestMachineLearningSlot(t *testing.T) {
	// Saves that knew scientific machine learning, number 23, know
	// automated power generation (decision, human).
	if TechAutomatedPower != 23 || !Techs[23].Core || Techs[23].Name != "automated power generation" {
		t.Errorf("slot 23 is %+v", Techs[23])
	}
}
