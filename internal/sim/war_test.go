package sim

import (
	"math"
	"testing"
)

const (
	caravel  = 4 // index of the Caravel passenger liner in StartingClasses
	sentinel = 5 // index of the Sentinel frigate

	legion = 7 // index of the Legion troop ship
)

// warWorld is civWorld(7), met and at war, with the player's home colony
// on Earth (body 1).
func warWorld() (*World, *Polity) {
	w, p := civWorld(7)
	p.Contact, p.TechLead = Contacted, 0
	w.startWar(p)
	return w, p
}

// warship launches a ship of class cl at the home colony.
func warship(w *World, cl int) *Ship {
	w.launch(&w.Colonies[0], &w.Classes[cl], w.Classes[cl].Stats())
	return &w.Ships[len(w.Ships)-1]
}

func TestWarshipStats(t *testing.T) {
	w := solarWorld()
	st := w.Classes[sentinel].Stats()
	if st.Attack != 30 || st.HP != 200 {
		t.Errorf("Sentinel: attack %g, HP %g", st.Attack, st.HP)
	}
	if w.Classes[legion].Stats().Troops != 2000 {
		t.Error("Legion troops")
	}
	if err := applyNow(w, AddShipOrder{Colony: 0, Class: legion}); err == nil {
		t.Error("built a Legion without its technologies")
	}
	s := warship(w, legion)
	if s.Soldiers() != 0 || s.HP != s.Stats.HP {
		t.Errorf("launched Legion: %g soldiers, %g HP", s.Soldiers(), s.HP)
	}
}

func TestWarAndPeace(t *testing.T) {
	w, p := civWorld(7)
	if applyNow(w, DeclareWar{Polity: 1}) == nil {
		t.Error("declared war on a polity never met")
	}
	p.Contact, p.Relation, p.Info = Contacted, 0, 1
	if err := applyNow(w, DeclareWar{Polity: 1}); err != nil || !p.War || p.Relation != -WarRelationCost {
		t.Fatalf("declare: %v, war %v, relation %g", err, p.War, p.Relation)
	}
	w.Fleets = []Fleet{testFleet(w.Home)}
	p.Relation = -60
	if applyNow(w, OfferPeace{Polity: 1}) == nil {
		t.Error("peace accepted at relation -60 with an even war")
	}
	p.Lost = 1000 // they are losing
	if err := applyNow(w, OfferPeace{Polity: 1}); err != nil || p.War || len(w.Fleets) != 0 {
		t.Errorf("peace while they lose: %v, war %v, fleets %d", err, p.War, len(w.Fleets))
	}
}

func TestFleetsBuildAndAttack(t *testing.T) {
	w, p := warWorld()
	p.Relation, p.Reserve = -100, 1e6
	w.warStep()
	if len(w.Fleets) != maxFleets {
		t.Fatalf("%d fleets", len(w.Fleets))
	}
	if f := w.Fleets[1]; f.Target != NoBody {
		t.Errorf("the home world is left without a guard: %+v", f)
	}
	f := w.Fleets[2]
	if f.Target != w.Home || f.System != 0 || f.Marines != fleetMarines {
		t.Errorf("fleet not sent to the home colony: %+v", f)
	}
	if want := w.Time + 25*Day; f.Arrive != want {
		t.Errorf("5 ly at 0.2 ly/day: arrives %v, want %v", f.Arrive, want)
	}
	// A spacefaring polity's fleets stay home.
	w, p = warWorld()
	p.Level, p.Relation, p.Reserve = 6, -100, 1e6
	w.warStep()
	if f := w.Fleets[maxFleets-1]; f.Target != NoBody || f.Body != p.Home {
		t.Errorf("level 6 fleet: %+v", w.Fleets)
	}
}

func TestBattle(t *testing.T) {
	for _, tc := range []struct {
		ships    int
		fleetWin bool
	}{{1, true}, {5, false}} {
		w, _ := warWorld()
		for range tc.ships {
			warship(w, sentinel)
		}
		w.Fleets = []Fleet{testFleet(w.Home)}
		for range 48 {
			w.combatStep()
		}
		if got := len(w.Fleets) == 1 && len(w.Ships) == 0; got != tc.fleetWin {
			t.Errorf("%d Sentinels: fleets %d, ships %d", tc.ships, len(w.Fleets), len(w.Ships))
		}
	}
}

func TestInvasion(t *testing.T) {
	w, p := warWorld()
	c := &w.Colonies[0]
	pop := c.Population()
	w.Fleets = []Fleet{testFleet(w.Home)}
	w.Fleets[0].Marines = 1e9
	w.groundStep()
	if c.Owner != p.ID || c.Population() >= pop {
		t.Errorf("overwhelming invasion: owner %d, population %d of %d", c.Owner, c.Population(), pop)
	}
	if w.Capital() != nil {
		t.Error("a captured home world is still the capital")
	}

	// An armed ship in orbit stops the landing.
	w, _ = warWorld()
	warship(w, sentinel)
	w.Fleets = []Fleet{testFleet(w.Home)}
	w.Fleets[0].Marines = 1e9
	w.groundStep()
	if w.Colonies[0].Owner != 0 {
		t.Error("landed past a warship")
	}
	if parts := w.StabilityBreakdown(&w.Colonies[0]); len(parts) < 4 {
		t.Errorf("no war or blockade stability parts: %v", parts)
	}
}

// TestInvasionLowersDecadence checks that a day of landings counts once,
// however many fleets land.
func TestInvasionLowersDecadence(t *testing.T) {
	w, _ := warWorld()
	c := &w.Colonies[0]
	c.Decadence = 1
	f := testFleet(w.Home)
	f.Marines = 1
	w.Fleets = []Fleet{f, f}
	w.groundStep()
	if want := 1 - decadenceBattle; c.Owner != 0 || math.Abs(c.Decadence-want) > 1e-9*want {
		t.Errorf("owner %d, decadence %g, want %g", c.Owner, c.Decadence, want)
	}
}

func TestPlayerInvasion(t *testing.T) {
	w, _ := warWorld()
	// A seceded colony on Mars.
	w.Colonies = append(w.Colonies, Colony{ID: 2, Name: "Mars", Body: 2, Pops: []Pop{{Size: 1e6}}})
	w.secede(&w.Colonies[2])
	rebels := w.polity(w.Colonies[2].Owner)
	s := warship(w, legion)
	s.Body, s.Marines = 2, 2000
	w.groundStep()
	if w.Colonies[2].Owner == 0 {
		t.Fatal("invaded at peace")
	}
	w.startWar(rebels)
	for range 10 {
		w.groundStep()
	}
	// 2000 soldiers against a militia of 1000.
	if w.Colonies[2].Owner != 0 || s.Marines <= 0 {
		t.Errorf("owner %d, troops left %g", w.Colonies[2].Owner, s.Marines)
	}
}

func TestDefenseAutomation(t *testing.T) {
	w, _ := warWorld()
	w.Colonies = append(w.Colonies, Colony{ID: 2, Name: "Mars", Body: 2, Pops: []Pop{{Size: 1e6}}})
	w.Fleets = []Fleet{testFleet(2)}
	w.groundStep()
	s := warship(w, sentinel)
	w.DefenseAuto.Mode = Advised
	w.defenseAutomation()
	if len(w.DefenseAuto.Proposals) != 1 || s.Trip != nil {
		t.Fatalf("advised: %v", w.DefenseAuto.Proposals)
	}
	w.DefenseAuto.Mode = Automatic
	w.defenseAutomation()
	if s.Trip == nil || s.Trip.Target != 2 {
		t.Errorf("frigate did not leave to defend Mars: %v", applyNow(w, MoveShip{Ship: s.ID, Target: 2}))
	}
}

// Aliens who want peace offer it, and the war goes on until the player accepts
// (human).
func TestPeaceOffer(t *testing.T) {
	setup := func() (*World, *Polity) {
		w, p := warWorld()
		p.Info, p.Relation, p.Lost = 1, -38, 1000
		w.PoliticsAuto = Manual
		return w, p
	}
	w, p := setup()
	w.warStep()
	if !p.War || len(w.PeaceOffers()) != 1 || p.PeaceUntil != w.Time+answerTime {
		t.Fatalf("war %v, offer until %v", p.War, p.PeaceUntil)
	}
	if err := applyNow(w, AnswerPeace{Polity: p.ID}); err != nil || !p.War || len(w.PeaceOffers()) != 0 {
		t.Fatalf("refused: %v, war %v", err, p.War)
	}
	if applyNow(w, AnswerPeace{Polity: p.ID, Accept: true}) == nil {
		t.Error("accepted an offer that was refused")
	}
	if w.warStep(); p.PeaceUntil != 0 {
		t.Error("offers again at once")
	}
	w.Time = p.NextPeace
	if w.warStep(); p.PeaceUntil == 0 {
		t.Error("never offers again")
	}
	// Winning again, they withdraw it.
	p.Inflicted = 5000
	if w.warStep(); p.PeaceUntil != 0 || !p.War {
		t.Error("the offer stands though they no longer lose")
	}

	w, p = setup()
	w.warStep()
	if w.Time = p.PeaceUntil; len(w.PeaceOffers()) != 1 {
		t.Fatal("no offer")
	}
	if w.warStep(); p.PeaceUntil != 0 || !p.War {
		t.Errorf("lapsed: offer until %v, war %v", p.PeaceUntil, p.War)
	}

	for _, answer := range []Command{AnswerPeace{Polity: 1, Accept: true}, OfferPeace{Polity: 1}, AcceptPoliticsProposals{}} {
		w, p = setup()
		w.warStep()
		p.Relation = -100 // an offer they made holds
		if err := applyNow(w, answer); err != nil || p.War || p.PeaceUntil != 0 {
			t.Errorf("%T: %v, war %v", answer, err, p.War)
		}
	}

	for _, tt := range []struct {
		name       string
		edit       func(p *Polity)
		war, offer bool
	}{
		{"they fare well", func(p *Polity) { p.Lost = 0 }, true, false},
		{"they like us better", func(p *Polity) { p.Lost, p.Relation = 0, peaceRelation }, true, true},
		{"utterly xenophobic", func(p *Polity) { p.Species.Psych[Xenophobia] = 2 }, true, false},
		{"we cannot talk", func(p *Polity) { p.Info = 0 }, true, false},
		{"we cannot talk, they like us better", func(p *Polity) { p.Info, p.Relation = 0, peaceRelation }, false, false},
	} {
		w, p = setup()
		tt.edit(p)
		if w.warStep(); p.War != tt.war || (len(w.PeaceOffers()) == 1) != tt.offer {
			t.Errorf("%s: war %v, %d offers", tt.name, p.War, len(w.PeaceOffers()))
		}
	}
}
