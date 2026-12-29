package sim

import (
	"math"
	"testing"
)

// loyaltyWorld is the example of docs/design/politics.md#loyalty: 100 million
// natives on Mars, not decadent, under a completely decadent home world of 8
// billion.
func loyaltyWorld() (w *World, home, mars *Colony) {
	w, home, mars = societyWorld()
	mars.Pops[0].Size, mars.Natives, home.Decadence = 1e8, 1, 1
	return w, home, mars
}

// farAway moves Mars to a system d light-years from home.
func farAway(w *World, d float64) {
	w.Systems = []System{{ID: 0}, {ID: 1, X: d}}
	w.Bodies[2].System = 1
}

// garrisonMars puts an armed ship of firepower fire at Mars.
func garrisonMars(w *World, fire float64) *Ship {
	s := w.Ship(shipAtMars(w, sentinel))
	s.Stats.Attack = fire
	return s
}

func TestLoyaltyTarget(t *testing.T) {
	other := func(w *World, mars *Colony) { mars.Faction = Moralists }
	far := func(w *World, mars *Colony) { farAway(w, 40) }
	garrison := func(w *World, mars *Colony) { garrisonMars(w, 200) }
	type change = func(w *World, mars *Colony)
	for _, tt := range []struct {
		name    string
		changes []change
		want    float64
	}{
		// The examples of politics.md.
		{"Mars", nil, 34},
		{"another faction", []change{other}, 14},
		{"40 light-years away", []change{far}, 19},
		{"far, another faction", []change{far, other}, -1},
		{"far, another faction, garrison", []change{far, other, garrison}, 19},
		// Each part at its limits.
		{"no natives", []change{func(w *World, mars *Colony) { mars.Natives = 0 }}, 44},
		{"more people than the capital", []change{func(w *World, mars *Colony) { mars.Pops[0].Size = 16e9 }}, -2},
		{"more decadent than the capital", []change{func(w *World, mars *Colony) { w.Colonies[0].Decadence, mars.Decadence = 0.2, 0.9 }}, 54},
		{"at the capital's body", []change{func(w *World, mars *Colony) { mars.Type, mars.Body = StandardHabitat, 1 }}, 36},
		{"very far", []change{func(w *World, mars *Colony) { farAway(w, 1000) }}, 16},
		{"large garrison", []change{func(w *World, mars *Colony) { garrisonMars(w, 1000) }}, 54},
		{"small garrison", []change{func(w *World, mars *Colony) { garrisonMars(w, 50) }}, 39},
		{"fresh grudge", []change{func(w *World, mars *Colony) { mars.GrudgeUntil = w.Time + grudgeTime }}, 14},
		{"half forgotten grudge", []change{func(w *World, mars *Colony) { mars.GrudgeUntil = w.Time + grudgeTime/2 }}, 24},
		{"old grudge", []change{func(w *World, mars *Colony) { w.Time, mars.GrudgeUntil = 20*Year, 15*Year }}, 34},
		{"high unrest", []change{func(w *World, mars *Colony) { w.Unrest = 2 }}, 15},
	} {
		w, _, mars := loyaltyWorld()
		for _, ch := range tt.changes {
			ch(w, mars)
		}
		got := 0.0 // the target before it is clamped
		for _, p := range w.LoyaltyBreakdown(mars) {
			got += p.Value
		}
		if math.Abs(got-tt.want) > 1 || w.LoyaltyTarget(mars) != max(0, got) {
			t.Errorf("%s: target %.1f, want %g: %v", tt.name, got, tt.want, w.LoyaltyBreakdown(mars))
		}
	}
}

// TestCapitalLoyalty checks the local government of the capital: what compares
// worlds with the capital does not count there, the rest does (human).
func TestCapitalLoyalty(t *testing.T) {
	for _, tt := range []struct {
		name   string
		change func(w *World, home *Colony)
		want   float64
	}{
		{"decadent natives", func(w *World, home *Colony) { home.Natives = 1 }, 70},
		{"another faction in the central government", func(w *World, home *Colony) { w.Central.Faction = Moralists }, 50},
		{"another local faction", func(w *World, home *Colony) { home.Faction = Moralists }, 50},
		{"garrison", func(w *World, home *Colony) { garrisonMars(w, 200) }, 90},
		{"patronage", func(w *World, home *Colony) {
			home.Stability, home.Share[JobPatronage] = 100, 0.09 // they expect none
			w.Bodies[home.Body].Richness = 1
		}, 88},
		{"grudge", func(w *World, home *Colony) { home.GrudgeUntil = w.Time + grudgeTime }, 50},
		{"surveillance", func(w *World, home *Colony) {
			w.learn(TechSurveillanceState)
			w.Policies[PolicySurveillance] = true
		}, 60}, // populists reject it
	} {
		w, home, _ := loyaltyWorld()
		if tt.change(w, home); !near(w.LoyaltyTarget(home), tt.want) {
			t.Errorf("%s: target %g, want %g: %v", tt.name, w.LoyaltyTarget(home), tt.want, w.LoyaltyBreakdown(home))
		}
	}
}

func TestLoyaltyWord(t *testing.T) {
	for _, tt := range []struct {
		loyalty float64
		want    string
	}{{100, "devoted"}, {75, "devoted"}, {74, "loyal"}, {50, "loyal"}, {49, "wavering"}, {30, "wavering"},
		{29, "resentful"}, {15, "resentful"}, {14, "rebellious"}, {0, "rebellious"}} {
		if got := LoyaltyWord(tt.loyalty); got != tt.want {
			t.Errorf("%g: %s, want %s", tt.loyalty, got, tt.want)
		}
	}
}

// TestLoyaltyPull checks the monthly step, and that a garrison counts only
// while it is in the system.
func TestLoyaltyPull(t *testing.T) {
	w, _, mars := loyaltyWorld()
	farAway(w, 40)
	mars.Loyalty = w.LoyaltyTarget(mars)
	base := mars.Loyalty
	s := garrisonMars(w, 200)
	w.loyaltyStep()
	if want := base + loyaltyPull*navyLoyalty; !near(mars.Loyalty, want) {
		t.Errorf("a month with a garrison: %g, want %g", mars.Loyalty, want)
	}
	for range 200 {
		w.loyaltyStep()
	}
	if math.Abs(mars.Loyalty-base-navyLoyalty) > 0.1 {
		t.Errorf("years with a garrison: %g, want %g", mars.Loyalty, base+navyLoyalty)
	}
	// Another body of the system will do; warp and other systems will not.
	w.Bodies = append(w.Bodies, Body{ID: 3, Name: "Deimos", Kind: KindDwarfPlanet, Parent: 2, System: 1, Orbit: Orbit{A: 2e7, GM: 4e13}})
	s = &w.Ships[0]
	for _, tt := range []struct {
		name  string
		place func()
		want  float64
	}{
		{"at a moon", func() { s.Body = 3 }, base + navyLoyalty},
		{"in warp", func() {
			s.Trip = &Trip{Target: 2, FTL: &FTL{From: 0, To: 1, Out: Trip{Arrive: w.Time - 1}, In: Trip{Depart: w.Time + 1000}}}
		}, base},
		{"at home", func() { s.Trip, s.Body = nil, 1 }, base},
	} {
		tt.place()
		if got := w.LoyaltyTarget(mars); !near(got, tt.want) {
			t.Errorf("%s: target %g, want %g", tt.name, got, tt.want)
		}
	}
}

func TestNatives(t *testing.T) {
	w := marsColony(t)
	mars := &w.Colonies[1]
	if mars.Natives != 0 || !near(mars.Loyalty, w.LoyaltyTarget(mars)) {
		t.Errorf("new colony: natives %g, loyalty %g of %g", mars.Natives, mars.Loyalty, w.LoyaltyTarget(mars))
	}

	// Births are natives, whatever the deaths.
	mars.Pops[0].Size, mars.Natives, mars.Infrastructure = 1e6, 0.5, 1e9
	births, _ := w.Growth(mars)
	w.grow(mars)
	if want := (0.5 + births/12) / (1 + births/12); births <= 0 || !near(mars.Natives, want) {
		t.Errorf("after a month with births of %g a year: %g, want %g", births, mars.Natives, want)
	}
	// Half of a colony is native after 30 to 50 years.
	mars.Natives = 0
	years := 0
	for ; mars.Natives < 0.5 && years < 100; years++ {
		mars.Pops[0].Size = 1e6
		for range 12 {
			w.grow(mars)
		}
	}
	if years < 25 || years > 50 {
		t.Errorf("half native after %d years", years)
	}

	// Arrivals are not natives; deaths and departures take both alike.
	mars.Pops[0].Size, mars.Natives = 1e6, 0.8
	mars.addPeople(1e6)
	if !near(mars.Natives, 0.4) {
		t.Errorf("after as many arrivals: %g, want 0.4", mars.Natives)
	}
	mars.kill(5e5)
	mars.takePeople(5e5)
	if !near(mars.Natives, 0.4) {
		t.Errorf("after deaths and departures: %g, want 0.4", mars.Natives)
	}
	mars.kill(mars.Population())
	mars.addPeople(100)
	if mars.Natives != 0 {
		t.Errorf("settled anew: %g", mars.Natives)
	}
}

// TestCapitalFalls checks that loyalty follows the capital to the most
// populous colony when the home world is conquered or dies out, and that the
// central government keeps its faction.
func TestCapitalFalls(t *testing.T) {
	for name, fall := range map[string]func(home *Colony){
		"conquered": func(home *Colony) { home.Owner = 1 },
		"died out":  func(home *Colony) { home.kill(home.Population()) },
	} {
		w, home, mars := loyaltyWorld()
		w.Colonies = append(w.Colonies, Colony{ID: 2, Body: 2, Type: StandardHabitat, Faction: Moralists, Loyalty: 40, Natives: 1, Stability: 100, // expects no patronage
			Pops: []Pop{{Species: "human", Size: 1e6}}})
		home, mars = &w.Colonies[0], &w.Colonies[1]
		mars.Faction, mars.Loyalty = Moralists, 20
		hab := &w.Colonies[2]
		before := w.LoyaltyTarget(hab)
		fall(home)
		if w.Capital() != mars {
			t.Fatalf("%s: the capital is colony %d", name, w.Capital().ID)
		}
		// Another faction, same body, no decadence, 1% of the people.
		if got, want := w.LoyaltyTarget(hab), loyaltyBase-4.0-10-20; !near(got, want) || got <= before {
			t.Errorf("%s: target of the habitat %g, was %g, want %g", name, got, before, want)
		}
		w.Central.Faction = Moralists
		w.loyaltyStep()
		if !near(w.LoyaltyTarget(mars), 70) || !near(mars.Loyalty, 22.5) || hab.Loyalty <= 40 {
			t.Errorf("%s: loyalty of the new capital %g, of the habitat %g", name, mars.Loyalty, hab.Loyalty)
		}
	}
}

// TestRetakenWorld checks what a conquest does to the world's government.
func TestRetakenWorld(t *testing.T) {
	w, _, mars := loyaltyWorld()
	w.Central.Faction, mars.Faction = Militarists, Moralists
	calm := w.LoyaltyTarget(mars) + factionLoyalty
	w.secede(mars)
	w.capture(mars, 0)
	if mars.Owner != 0 || mars.Faction != Militarists {
		t.Errorf("owner %d, ruled by %v", mars.Owner, mars.Faction)
	}
	if !near(mars.Loyalty, calm-grudgeLoyalty) {
		t.Errorf("loyalty %g, want %g", mars.Loyalty, calm-grudgeLoyalty)
	}
}

// Patronage buys loyalty with the root of its workers, counted from the share
// that the local government expects: the less stable, the more (human).
func TestPatronage(t *testing.T) {
	w, home, mars := loyaltyWorld()
	for _, tt := range []struct{ share, stability, richness, want float64 }{
		{0, 100, 1, 0}, {0.01, 100, 1, 6}, {0.25, 100, 1, 30}, {0.25, 100, 0.25, 15}, {1, 100, 1, 60},
		{0.04, 60, 1, 0}, {0.04, 60, 0.25, 0}, {0, 60, 1, -12}, {0.01, 60, 1, -6}, {0.16, 60, 1, 12}, {0, 60, 0.25, -6},
		{0.1, 0, 1, 0}, {0, 0, 1, -18.97},
	} {
		mars.Share, mars.Stability = [NumJobs]float64{JobPatronage: tt.share}, tt.stability
		w.Bodies[2].Richness = tt.richness
		if got := loyaltyPart(w, mars, patronagePart); math.Abs(got-tt.want) > 0.01 {
			t.Errorf("%+v: %g", tt, got)
		}
	}
	mars.Share, mars.Stability = [NumJobs]float64{JobPatronage: 1}, 50
	empty, adrift := *mars, *mars
	empty.Pops = nil
	adrift.Type, adrift.Body = StandardHabitat, 0
	if w.ExpectedPatronage(&empty) != 0 || w.ExpectedPatronage(&adrift) != 0 {
		t.Error("patronage expected in an empty colony or a habitat adrift")
	}
	w.Bodies[2].Richness = 1
	made := func() float64 { return w.IndustryPoints(mars) + w.ResearchPoints(mars) }
	if made() != 0 {
		t.Errorf("%g points on Mars", made())
	}

	// Automatic allocation pays what is expected, and a world that would become
	// resentful as much as it takes to keep it at 40.
	home.Decadence = 0
	w.startJobs(mars)
	if !near(mars.Target[JobPatronage], 0.05) || !near(w.AutoTarget(home)[JobPatronage], w.ExpectedPatronage(home)) {
		t.Errorf("patronage %g for a loyal world, %g in the capital", mars.Target[JobPatronage], w.AutoTarget(home)[JobPatronage])
	}
	farAway(w, 40)
	home.Decadence = 0.2
	w.startJobs(mars)
	for range 3 { // paying does not change what it wants to pay
		if mars.Share = w.AutoTarget(mars); mars.Share[JobPatronage] <= 0 || !sums(mars.Share) || !near(w.LoyaltyTarget(mars), 40) {
			t.Errorf("targets %v, loyalty %g", mars.Share, w.LoyaltyTarget(mars))
		}
	}
}

// In the capital patronage works as elsewhere: it keeps a local government of
// another faction loyal and does nothing for stability (human).
func TestCapitalPatronage(t *testing.T) {
	w, home, _ := societyWorld()
	w.startJobs(home)
	w.Unrest = 2 // hard
	home.Faction = Moralists
	calm := w.StabilityTarget(home)
	for range 3 {
		if home.Share = w.AutoTarget(home); home.Share[JobPatronage] <= 0 || !sums(home.Share) || !near(w.LoyaltyTarget(home), 40) {
			t.Errorf("targets %v, loyalty %g", home.Share, w.LoyaltyTarget(home))
		}
	}
	if got := w.StabilityTarget(home); !near(got, calm) {
		t.Errorf("stability %g with patronage, %g without", got, calm)
	}
}
