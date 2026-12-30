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
		c.Type = StandardHabitat // no room: no births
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

func TestExploitedLife(t *testing.T) {
	w, c := livingWorld(1e6)
	if got := w.exploitFactor(c); got != 1 {
		t.Errorf("without a policy: life support ×%g", got)
	}
	w.Surveys[2].Policy = BioExploit
	for _, tt := range []struct {
		drives bool
		gain   float64
	}{{false, exploitGain * Microbial}, {true, 2 * exploitGain * Microbial}} {
		if tt.drives {
			w.learn(TechGeneDrives)
		}
		if got := w.exploitFactor(c); !near(got, 1+tt.gain) {
			t.Errorf("gene drives %v: life support ×%g", tt.drives, got)
		}
	}
	w.Surveys[2].Life = LifeStudied
	if got := w.exploitFactor(c); !near(got, 1+4*exploitGain*Microbial) {
		t.Errorf("useful compounds: life support ×%g", got)
	}
}

func TestRadioprotectiveGenes(t *testing.T) {
	w, _, b := terraWorld(t)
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
	if w.radiationHurts(b, Humans) {
		t.Error("automation still wants a magnetic field")
	}
	if w.forget(TechRadioprotectiveGenes); b.Habitability != bare {
		t.Errorf("habitability %d after forgetting, want %d", b.Habitability, bare)
	}
}

func TestTerraformingSpeed(t *testing.T) {
	effort := func(tech ...TechID) float64 {
		w, c, _ := terraWorld(t)
		for _, id := range tech {
			w.learn(id)
		}
		spare(w, c, 0.1)
		return w.TerraformEffort(c)
	}
	base := effort()
	for _, tt := range []struct {
		tech []TechID
		want float64
	}{{[]TechID{TechPioneerMicrobes}, 1.5}, {[]TechID{TechBiosphereDesign}, 2}, {[]TechID{TechPioneerMicrobes, TechBiosphereDesign}, 3}} {
		if got := effort(tt.tech...); !near(got, tt.want*base) {
			t.Errorf("%v: ×%g, want %g", tt.tech, got/base, tt.want)
		}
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
		{"passenger", CompPassenger, 10000, 10000, false},
		{"colony", CompColony, 10000, 10000, false},
		{"cryo passenger", CompCryoPassenger, 10000, 0, true},
		{"cryo colony", CompCryoColony, 10000, 0, true},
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
}

// TestWasteRecycling checks the use of supplies and the losses without them, with
// recycling for none, some and all of 100 crew and 900 passengers.
func TestWasteRecycling(t *testing.T) {
	for _, tt := range []struct {
		modules  int
		eaters   int64
		crew     int   // left after a day without supplies
		aboard   int64 // passengers left then
		farAllow bool  // may fly on almost no supplies
	}{
		{0, 1000, 95, 855, false},
		{30, 400, 98, 882, false},
		{49, 20, 99, 899, false},
		{50, 0, 100, 900, true},
		{80, 0, 100, 900, true},
	} {
		w := solarWorld()
		cl := fitted(w, Part{CompFusionDrive, 1}, Part{CompTank, 5}, Part{CompPassenger, 1}, Part{CompRecycling, tt.modules})
		s := &Ship{ID: 1, Name: "Test 1", Stats: cl.Stats(), Body: 2, Crew: 100, Colonists: 900, Supplies: 5000}
		s.Propellant = s.Stats.Propellant
		w.Ships = []Ship{*s}
		s = &w.Ships[0]
		if s.Eaters() != tt.eaters || s.AwakeAboard() != 1000 {
			t.Errorf("%d modules: %d of %d use supplies, want %d", tt.modules, s.Eaters(), s.AwakeAboard(), tt.eaters)
		}
		w.supplyShips()
		if s.Supplies != 5000-float64(tt.eaters) {
			t.Errorf("%d modules: %g of 5000 supplies left", tt.modules, s.Supplies)
		}
		s.Supplies = 1.5 * float64(tt.eaters) // more than a day, so nobody starves yet
		if _, _, err := w.PlanTrip(s, 1); (err == nil) != tt.farAllow {
			t.Errorf("%d modules: trip without supplies for it: %v", tt.modules, err)
		}
		s.Supplies = 0
		w.supplyShips()
		if s.Crew != tt.crew || s.Colonists != tt.aboard {
			t.Errorf("%d modules: %d crew and %d passengers left, want %d and %d", tt.modules, s.Crew, s.Colonists, tt.crew, tt.aboard)
		}
	}
}

// A crew that recycling feeds needs no supply store, a larger one does.
func TestRecyclingReplacesStore(t *testing.T) {
	w := solarWorld()
	w.learn(TechLifeSupport)
	for _, tt := range []struct {
		quarters, rockets, modules int
		ok                         bool
	}{{1, 9, 0, false}, {1, 9, 1, true}, {2, 14, 1, false}, {2, 14, 2, true}} {
		cl := fitted(w, Part{CompThermalRocket, tt.rockets}, Part{CompTank, 1}, Part{CompQuarters, tt.quarters}, Part{CompReactor, 1})
		cl.Set(CompRecycling, tt.modules)
		w.FitStructure(&cl, true, true)
		if err := w.ValidateClass(&cl); (err == nil) != tt.ok {
			t.Errorf("%d crew, %d modules: %v", cl.Stats().Crew, tt.modules, err)
		}
	}
}

// Passengers may not set out on a trip their supplies do not last, even to
// a colony, unless the supplies are gone and they starve where they are.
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
	s.Supplies = 2 * float64(s.Eaters())
	if _, _, err := w.PlanTrip(s, 1); err == nil {
		t.Error("6 000 passengers leave for a colony short of life support")
	}
	s.Supplies = 0
	for _, b := range []BodyID{0, 1} {
		if _, _, err := w.PlanTrip(s, b); err != nil {
			t.Errorf("starving ship may not go to %s: %v", w.Bodies[b].Name, err)
		}
	}
	if err := (MoveShip{Ship: s.ID, Target: 0}).apply(w); err != nil {
		t.Fatal(err)
	}
	w.Time += Day
	if _, _, err := w.PlanTrip(s, 1); err != nil {
		t.Errorf("starving ship may not turn around: %v", err)
	}

	// At a colony of ours people are fed, so they wait for supplies there. A
	// ship that arrives is restocked at once.
	s.Body, s.Trip = 1, nil
	if _, _, err := w.PlanTrip(s, 2); err == nil {
		t.Error("ship without supplies leaves a colony that feeds it")
	}
	s.Body, s.Trip = NoBody, &Trip{Target: 1, Arrive: w.Time}
	if w.moveShips(); s.Supplies != s.Stats.Supplies {
		t.Errorf("%g of %g person-days on arrival", s.Supplies, s.Stats.Supplies)
	}
}
