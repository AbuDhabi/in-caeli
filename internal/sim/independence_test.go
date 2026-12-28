package sim

import (
	"math"
	"testing"
)

// disloyalWorlds returns a world with n colonies in contact, each of loyalty l,
// in systems of their own.
func disloyalWorlds(n int, l float64) *World {
	w := farSystems(n, 20)
	for i := 1; i <= n; i++ {
		w.Colonies[i].Facilities[Relay] = true
		w.Colonies[i].Loyalty = l
	}
	w.updateContact()
	return w
}

// demand has colony c demand independence now.
func demand(w *World, c *Colony) { c.DemandUntil, c.NextDemand = w.Time+answerTime, w.Time+demandPause }

// TestDemandChance counts what worlds of each loyalty do in one month.
func TestDemandChance(t *testing.T) {
	for _, tt := range []struct {
		name          string
		loyalty       float64
		set           func(w *World, c *Colony)
		demand, rebel float64
	}{
		{"wavering", 30, nil, 0, 0},
		{"resentful", 29, nil, demandChance, 0},
		{"rebellious", 14, nil, 0, declareIndep},
		{"asked four years ago", 29, func(w *World, c *Colony) { c.NextDemand = w.Time + Year }, 0, 0},
		{"out of contact", 0, func(w *World, c *Colony) { c.Facilities[Relay] = false; w.updateContact() }, 0, 0},
		{"machine uprising", 0, func(w *World, c *Colony) { c.Uprising = &Uprising{} }, 0, 0},
		{"empty", 0, func(w *World, c *Colony) { c.Pops = nil }, 0, 0},
		{"last world", 0, func(w *World, c *Colony) { w.Colonies[0].Pops = nil }, 0, 0},
	} {
		w := disloyalWorlds(1, tt.loyalty)
		c := &w.Colonies[1]
		if tt.set != nil {
			tt.set(w, c)
		}
		fresh := *c
		const n = 20000
		demands, rebels := 0, 0
		for range n {
			w.independenceStep()
			if c.DemandUntil != 0 {
				demands++
			}
			if c.Owner != 0 {
				rebels++
			}
			*c = fresh
			w.Polities, w.Events = w.Polities[:0], w.Events[:0]
		}
		if d, r := float64(demands)/n, float64(rebels)/n; math.Abs(d-tt.demand) > 0.005 || math.Abs(r-tt.rebel) > 0.005 {
			t.Errorf("%s: demands %.3f, declares %.3f a month; want %g and %g", tt.name, d, r, tt.demand, tt.rebel)
		}
	}
}

// TestAnswerDemand checks each answer to a demand, and none.
func TestAnswerDemand(t *testing.T) {
	for _, tt := range []struct {
		name   string
		answer func(w *World) error
		leaves bool
	}{
		{"granted", func(w *World) error { return w.Apply(AnswerDemand{Colony: 1, Grant: true}) }, true},
		{"denied", func(w *World) error { return w.Apply(AnswerDemand{Colony: 1}) }, false},
		{"no answer", func(w *World) error {
			w.Time += answerTime - Day
			w.independenceStep()
			if len(w.Demands()) != 1 {
				t.Error("the demand ended early")
			}
			w.Time += Day
			w.independenceStep()
			return nil
		}, false},
		{"automatic", func(w *World) error {
			err := w.Apply(SetPoliticsMode{Mode: Automatic})
			w.independenceStep()
			return err
		}, false},
		{"advised", func(w *World) error {
			err := w.Apply(SetPoliticsMode{Mode: Advised})
			if w.independenceStep(); len(w.Demands()) != 1 {
				t.Error("advised automation answered by itself")
			}
			if err == nil {
				err = w.Apply(AcceptPoliticsProposals{})
			}
			return err
		}, false},
	} {
		w := disloyalWorlds(1, 40) // calm enough to do nothing by itself
		c := &w.Colonies[1]
		before := w.LoyaltyTarget(c)
		demand(w, c)
		if err := tt.answer(w); err != nil {
			t.Fatalf("%s: %v", tt.name, err)
		}
		if len(w.Demands()) != 0 {
			t.Errorf("%s: the demand is still open", tt.name)
		}
		if tt.leaves {
			p := w.polity(c.Owner)
			if p == nil || p.War || p.Relation != grantRelation || p.Attitude != Friendly || p.Contact != Contacted || p.LostContact {
				t.Errorf("%s: polity %+v", tt.name, p)
			}
			continue
		}
		if got := w.LoyaltyTarget(c); c.Owner != 0 || !near(got, before-grudgeLoyalty) {
			t.Errorf("%s: owner %d, loyalty target %g, was %g", tt.name, c.Owner, got, before)
		}
	}
	w := disloyalWorlds(1, 40)
	w.Colonies[0].Owner = 1
	demand(w, &w.Colonies[1])
	if w.Apply(AnswerDemand{Colony: 1, Grant: true}) == nil || w.Colonies[1].Owner != 0 {
		t.Error("let the last world go")
	}
	w = disloyalWorlds(1, 40)
	if w.Apply(AnswerDemand{Colony: 1, Grant: true}) == nil {
		t.Error("granted what nobody demanded")
	}
	demand(w, &w.Colonies[1])
	w.PoliticsAuto = Manual
	if w.independenceStep(); len(w.Demands()) != 1 {
		t.Error("manual mode answered")
	}
}

// TestCapitalLeaves has the capital demand and declare independence: the
// central government moves on, and one world always stays (human).
func TestCapitalLeaves(t *testing.T) {
	w := disloyalWorlds(2, 60)
	home := &w.Colonies[0]
	w.Colonies[2].Pops[0].Size *= 2
	home.Faction = Moralists
	demand(w, home)
	if err := w.Apply(AnswerDemand{Colony: 0, Grant: true}); err != nil {
		t.Fatal(err)
	}
	if p := w.polity(home.Owner); p == nil || p.War || p.Faction != Moralists || w.Capital() != &w.Colonies[2] || w.Ruling() != Populists || !has(w, "central government moved") {
		t.Errorf("polity %+v, capital %s, %v rule", p, w.Capital().Name, w.Ruling())
	}

	for seed := range uint64(50) {
		w := disloyalWorlds(2, 0)
		w.Seed, w.rng = seed, nil
		w.rebel(&w.Colonies[0])
		if w.Colonies[0].Owner == 0 || w.governed() == 0 {
			t.Fatalf("seed %d: owner of the old capital %d, %d worlds left", seed, w.Colonies[0].Owner, w.governed())
		}
	}
}

// TestRebellion has worlds declare independence with others.
func TestRebellion(t *testing.T) {
	joined := 0
	const n = 400
	for seed := range uint64(n) {
		w := disloyalWorlds(3, 0)
		w.Seed, w.rng = seed, nil
		w.Colonies[2].Loyalty, w.Colonies[3].Loyalty = 29, 30
		demand(w, &w.Colonies[2])
		w.rebel(&w.Colonies[1])
		a, b, c := &w.Colonies[1], &w.Colonies[2], &w.Colonies[3]
		p := w.polity(a.Owner)
		if p == nil || !p.War || p.LostContact || p.Attitude != Hostile || c.Owner != 0 {
			t.Fatalf("polity %+v, a wavering world has owner %d", p, c.Owner)
		}
		if b.Owner == 0 {
			continue
		}
		joined++
		if b.Owner != p.ID || len(p.Systems) != 2 || p.Name != "B Free State" || len(w.Polities) != 1 || len(w.Demands()) != 0 {
			t.Fatalf("together: owners %d and %d, polity %+v", a.Owner, b.Owner, p)
		}
	}
	if share := float64(joined) / n; math.Abs(share-joinChance) > 0.1 {
		t.Errorf("a resentful world joined %.2f of the time", share)
	}

	// A world retaken by force gets the central faction and bears a grudge.
	w := disloyalWorlds(1, 0)
	w.Central.Faction = Militarists
	c := &w.Colonies[1]
	w.rebel(c)
	p := w.polity(c.Owner)
	w.capture(c, 0)
	if c.Owner != 0 || c.Faction != Militarists || p.War || w.Wars() != 0 || c.GrudgeUntil != w.Time+grudgeTime {
		t.Errorf("retaken: %v in power, war %v, grudge until %v", c.Faction, p.War, c.GrudgeUntil)
	}
}

// apart returns a world whose colony left by losing contact years ago and is in
// contact again.
func apart(years float64, people int64) (*World, *Colony, *Polity) {
	w := farSystems(1, 100)
	c := &w.Colonies[1]
	c.Pops[0].Size, c.Faction = people, Moralists
	w.updateContact()
	w.Time += Hour
	w.secessionStep()
	w.Time += Time(years * float64(Year))
	relayShip(w, 0)
	w.Systems[1].X = 10
	relayShip(w, 1)
	w.updateContact()
	return w, c, w.polity(c.Owner)
}

func TestWillingness(t *testing.T) {
	for _, tt := range []struct {
		years  float64
		people int64 // the player has 8 billion
		want   float64
	}{{0, 8e6, 0.999}, {20, 8e6, 0.699}, {0, 4e9, 0.5}, {20, 4e9, 0.2}, {70, 8e6, 0}, {0, 16e9, 0}} {
		w, _, p := apart(tt.years, tt.people)
		if got := w.willingness(p); math.Abs(got-tt.want) > 0.001 {
			t.Errorf("%g years, %d people: %g, want %g", tt.years, tt.people, got, tt.want)
		}
	}
}

// TestReturn checks the offer to return, and each answer.
func TestReturn(t *testing.T) {
	w, c, p := apart(0.1, 1e6) // nearly certain
	if w.PoliticsAuto = Advised; !p.LostContact || p.Contact != Contacted {
		t.Fatalf("polity %+v", p)
	}
	w.independenceStep()
	if len(w.Returns()) != 1 {
		t.Fatal("no offer")
	}
	if err := w.Apply(AnswerReturn{Polity: p.ID}); err != nil || c.Owner != p.ID || len(w.Returns()) != 0 {
		t.Errorf("refused: %v, owner %d", err, c.Owner)
	}
	w.Time += returnPause - Day
	if w.independenceStep(); len(w.Returns()) != 0 {
		t.Error("asked again within five years")
	}
	w.Time += Day
	for range 20 { // about 92% a try
		p.NextReturn = w.Time
		if w.independenceStep(); len(w.Returns()) != 0 {
			break
		}
	}
	w.Time += answerTime
	if w.independenceStep(); len(w.Returns()) != 0 || c.Owner != p.ID {
		t.Error("the offer did not run out")
	}

	// At war nobody asks, and an open offer is void.
	p.ReturnUntil = w.Time + answerTime
	w.startWar(p)
	if w.Apply(AnswerReturn{Polity: p.ID, Accept: true}) == nil || len(w.Returns()) != 0 {
		t.Error("returned in the middle of a war")
	}
	w.independenceStep()
	if w.endWar(p); p.ReturnUntil != 0 {
		t.Error("the offer outlived the war")
	}

	p.ReturnUntil = w.Time + answerTime
	if err := w.Apply(AnswerReturn{Polity: p.ID, Accept: true}); err != nil {
		t.Fatal(err)
	}
	if c.Owner != 0 || c.Faction != Moralists || !near(c.Loyalty, w.LoyaltyTarget(c)) || len(p.Systems) != 0 {
		t.Errorf("returned: owner %d, %v in power, loyalty %g, polity %+v", c.Owner, c.Faction, c.Loyalty, p)
	}
	w.Time += returnPause
	if w.independenceStep(); len(w.Returns()) != 0 {
		t.Error("a polity without worlds offers to return")
	}

	// Automatic takes them back at once; those who left in anger never ask.
	w, c, _ = apart(0.1, 1e6)
	w.PoliticsAuto = Automatic
	if w.independenceStep(); c.Owner != 0 {
		t.Error("automatic: not taken back")
	}
	w = disloyalWorlds(1, 40)
	w.grant(&w.Colonies[1])
	if w.independenceStep(); len(w.Returns()) != 0 {
		t.Error("a polity that was let go asks to return")
	}
}
