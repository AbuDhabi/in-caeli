package sim

import (
	"math"
	"slices"
	"strings"
	"testing"
)

// livingWorld is solarWorld with microbial life on Mars, body 2, and a
// colony of pop people there.
func livingWorld(pop int64) (*World, *Colony) {
	w := solarWorld()
	mars := &w.Bodies[2]
	mars.Radius, mars.Mass = 0.53*EarthRadius, 0.107*EarthMass
	mars.Biosphere, mars.Life = Microbial, &Life{Compounds: true}
	w.Colonies = append(w.Colonies, Colony{ID: 1, Body: 2, Name: "Mars", Stability: 70,
		Pops: []Pop{{Species: "human", Size: pop}}})
	w.startJobs(&w.Colonies[1])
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
		c.Type = Habitat // no homes: no births
		w.startJobs(c)
		w.grow(c)
		if got, want := 1e9-float64(c.Population()), 1e9*deathRate/12*tt.want*w.HealthStrain(c); math.Abs(got-want) > 1 {
			t.Errorf("%s: %g deaths in a month, want %g", tt.name, got, want)
		}
	}
}

func TestBirthsAndWork(t *testing.T) {
	w, c := livingWorld(1e6)
	home := &w.Colonies[0]
	home.Decadence = 0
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

func TestExploitedLife(t *testing.T) {
	w, c := livingWorld(1e6)
	if got := w.exploitFactor(c); got != 1 {
		t.Errorf("without a policy: life support ×%g", got)
	}
	w.Surveys[2].Policy = BioExploit
	for _, tt := range []struct {
		drives            bool
		gain, clergy, ind float64
	}{{false, exploitGain * Microbial, -bioFactionEach, bioFactionEach}, {true, 2 * exploitGain * Microbial, 0, bioFactionEach}} {
		if tt.drives {
			w.learn(TechGeneDrives)
		}
		if got := w.exploitFactor(c); !near(got, 1+tt.gain) || w.bioSatisfaction(Clergy) != tt.clergy || w.bioSatisfaction(Industrialists) != tt.ind {
			t.Errorf("gene drives %v: life support ×%g, clergy %g, industrialists %g", tt.drives, got, w.bioSatisfaction(Clergy), w.bioSatisfaction(Industrialists))
		}
	}
	w.Surveys[2].Life = LifeStudied
	if got := w.exploitFactor(c); !near(got, 1+4*exploitGain*Microbial) {
		t.Errorf("useful compounds: life support ×%g", got)
	}
}

func TestRadioprotectiveGenes(t *testing.T) {
	w, c, b := terraWorld(t)
	b.Pressure, b.Oxygen = 0.7*StandardAtmosphere, 1
	b.Hydrosphere, b.Water, b.Temperature, b.MagneticField = HydroOceans, 0.6, 288, false
	w.rateBody(b)
	bare := b.Habitability
	radiation := func() bool {
		return slices.ContainsFunc(w.HabitabilityProblems(b), func(p HabitabilityProblem) bool { return strings.HasPrefix(p.Text, "radiation") })
	}
	if !radiation() {
		t.Fatal("no radiation to begin with")
	}
	w.learn(TechRadioprotectiveGenes)
	if b.Habitability <= bare || radiation() {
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
		c.Terraform[TerraformMirrors] = 1
		w.terraformWork(c)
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
// a colony.
func TestHungryPassengersStay(t *testing.T) {
	w := solarWorld()
	cl := StartingClasses()[slices.IndexFunc(StartingClasses(), func(c ShipClass) bool { return strings.HasPrefix(c.Name, "Caravel") })]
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
		t.Error("6 000 passengers leave for a colony short of life support")
	}
}
