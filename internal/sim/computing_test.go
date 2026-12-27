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
		{TechDelayTolerantNetworking, ModRelayRange, 1.5},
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

func TestUploadedMinds(t *testing.T) {
	deaths := func(on bool) (float64, float64) {
		w, c := bareColony(1e9)
		w.learn(TechBrainEmulation)
		w.Policies[PolicyUploads] = on
		c.Type = StandardHabitat // no room: no births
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
		w := twoSystems()
		w.EnsureSystem(1)
		w.learn(TechHomomorphicEncryption)
		w.learn(TechQuantumInternet)
		w.Policies[PolicyDataCommons] = tt.commons
		for range tt.colonies {
			c := Colony{ID: ColonyID(len(w.Colonies)), Body: w.Systems[1].FirstBody}
			if tt.relays {
				c.Facilities[Relay] = true
			}
			w.Colonies = append(w.Colonies, c)
		}
		w.updateContact()
		if got := w.ResearchModifier(); !near(got, tt.want) {
			t.Errorf("%s: research ×%g, want ×%g", tt.name, got, tt.want)
		}
	}
}

func TestCodebreaking(t *testing.T) {
	var dealt []float64 // with the same rolls
	for _, known := range []bool{false, true} {
		w := solarWorld()
		w.Systems = []System{{Name: "Sol"}}
		w.Polities = []Polity{{ID: 1, Name: "Vex", Level: 7, War: true, Systems: []SystemID{0}, Home: NoBody}}
		f := testFleet(NoBody)
		f.HP, f.Stats.HP = 1e6, 1e6
		w.Fleets = []Fleet{f}
		w.Systems = append(w.Systems, System{ID: 1, Name: "Vex"})
		w.Polities[0].HomeSystem = 1 // the fleet does not guard it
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
		only(&w.Colonies[0], DefenseLaser)
		w.Colonies[0].Decadence = 0
		w.rng = nil
		w.Battles = []Battle{{Body: 1}}
		w.battle(1, nil, nil)
		dealt = append(dealt, (1e6-w.Fleets[0].HP)/w.PlayerFactor())
	}
	if dealt[0] == 0 || math.Abs(dealt[1]/dealt[0]-1.2) > 1e-6 {
		t.Errorf("%g damage, with codebreaking %g", dealt[0], dealt[1])
	}
}

func TestSwarmIntelligence(t *testing.T) {
	w := solarWorld()
	before := w.navyFactor()
	if w.learn(TechSwarmIntelligence); !near(w.navyFactor(), 1.25*before) {
		t.Errorf("firepower factor %g, was %g", w.navyFactor(), before)
	}
}

func TestCloneShip(t *testing.T) {
	w, _ := beltWorld()
	w.learn(TechSelfReplicators)
	w.learn(TechAutonomousProbes)
	cl := fitted(w, Part{CompThermalRocket, 1}, Part{CompTank, 2}, Part{CompVonNeumann, 1}, Part{CompAutomation, 1}, Part{CompReactor, 1})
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
