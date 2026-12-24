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
		{TechLogisticsOptimization, ModLabor, 1.25},
		{TechAutomatedPower, ModLifeSupport, 1.1},
		{TechDigitalTwins, ModFacilityCost, 0.9},
		{TechDelayTolerantNetworking, ModRelayLag, 0.5},
		{TechNeuromorphic, ModResearch, 1.2},
		{TechExocortex, ModResearch, 1.25},
		{TechQuantumComputing, ModResearch, 1.2},
		{TechMolecularAssemblers, ModIndustry, 1.25},
		{TechStrongAI, ModResearch, 1.5},
		{TechSelfReplicators, ModIndustry, 2},
		{TechReversibleComputing, ModResearch, 1.1},
	} {
		w := testWorld()
		w.learn(tt.tech)
		if got := w.Modifier(tt.mod); !near(got, tt.want) {
			t.Errorf("%s: %v ×%g, want ×%g", Techs[tt.tech].Name, tt.mod, got, tt.want)
		}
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
		c.Type = Habitat // no homes: no births
		w.startJobs(c)
		w.grow(c)
		return 1e9 - float64(c.Population()), w.workShare(c)
	}
	d0, s0 := deaths(false)
	d1, s1 := deaths(true)
	if d0 <= 0 || math.Abs(d1/d0-0.75) > 1e-4 || !near(s1, 1.1*s0) {
		t.Errorf("deaths %g to %g, working share %g to %g", d0, d1, s0, s1)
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
		w.Colonies[0].addFacilities(RelayStation, 8)
		for range tt.colonies {
			c := Colony{ID: ColonyID(len(w.Colonies)), Body: 2}
			if tt.relays {
				c.addFacilities(CompactRelay, 1)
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
		w.Colonies[0].addFacilities(Defense, 1)
		w.Colonies[0].Decadence = 0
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
	if err := clone(); err != nil {
		t.Fatal(err)
	}
	if clone() == nil {
		t.Error("two copies at once")
	}
	st := cl.Stats()
	days := 0
	for len(w.Ships) == 2 && days < 100000 {
		w.cloneStep()
		days++
	}
	if want := int(math.Ceil(st.Points / (st.Replicate * w.Modifier(ModIndustry)))); days < want || days > want+1 {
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
