package sim

import (
	"bytes"
	"math"
	"testing"
)

const (
	caravel  = 6 // index of the Caravel passenger liner in StartingClasses
	sentinel = 7 // index of the Sentinel frigate

	legion = 9 // index of the Legion troop ship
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
	w.Colonies[0].Stock[Propellant] = 1e5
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
	if s.Troops != 2000 || s.HP != s.Stats.HP {
		t.Errorf("launched Legion: %g troops, %g HP", s.Troops, s.HP)
	}
}

func TestWarAndPeace(t *testing.T) {
	w, p := civWorld(7)
	if applyNow(w, DeclareWar{Polity: 1}) == nil {
		t.Error("declared war on a polity never met")
	}
	p.Contact, p.Relation = Contacted, 0
	if err := applyNow(w, DeclareWar{Polity: 1}); err != nil || !p.War || p.Relation != -WarRelationCost {
		t.Fatalf("declare: %v, war %v, relation %g", err, p.War, p.Relation)
	}
	w.Fleets = []Fleet{{Polity: 1, HP: 1}}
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
	p.Population = 1e10 // 100 points a month: one fleet
	p.Relation = -100
	w.warStep()
	if len(w.Fleets) != 1 {
		t.Fatalf("%d fleets", len(w.Fleets))
	}
	f := w.Fleets[0]
	if f.Target != w.Home || f.System != 0 || f.Troops != fleetTroops {
		t.Errorf("fleet not sent to the home colony: %+v", f)
	}
	if want := w.Time + 25*Day; f.Arrive != want {
		t.Errorf("5 ly at 0.2 ly/day: arrives %v, want %v", f.Arrive, want)
	}
	// A spacefaring polity's fleets stay home.
	w, p = warWorld()
	p.Level, p.Population, p.Relation = 6, 1e10, -100
	w.warStep()
	if len(w.Fleets) != 1 || w.Fleets[0].Target != NoBody || w.Fleets[0].Body != p.Home {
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
		w.Fleets = []Fleet{{Polity: 1, Name: "test fleet", Attack: fleetSize, HP: fleetSize * fleetHPPerPoint, Body: w.Home, Target: NoBody}}
		for range 48 {
			w.combatStep()
		}
		if got := len(w.Fleets) == 1 && len(w.Ships) == 0; got != tc.fleetWin {
			t.Errorf("%d Sentinels: fleets %d, ships %d", tc.ships, len(w.Fleets), len(w.Ships))
		}
	}
	// Five ships with Lanchester losses: two ships take the damage
	// while the fleet lives (500 HP / (5 x 30) = 4 hours, 400 damage).
	w, p := warWorld()
	for range 5 {
		warship(w, sentinel)
	}
	w.Fleets = []Fleet{{Polity: 1, Attack: fleetSize, HP: fleetSize * fleetHPPerPoint, Body: w.Home, Target: NoBody}}
	for range 10 {
		w.combatStep()
	}
	if len(w.Ships) != 3 || p.Lost != 500 || p.Inflicted != 400 {
		t.Errorf("ships %d, lost %g, inflicted %g", len(w.Ships), p.Lost, p.Inflicted)
	}
}

func TestDefensesFightFirst(t *testing.T) {
	w, _ := warWorld()
	c := &w.Colonies[0]
	c.addFacilities(Defense, 0, 2)
	s := warship(w, legion)
	w.Fleets = []Fleet{{Polity: 1, Attack: fleetSize, HP: 1e9, Body: w.Home, Target: NoBody}}
	for range 5 {
		w.combatStep()
	}
	if c.Count(Defense, 0) != 1 || s.HP != s.Stats.HP {
		t.Errorf("after 500 damage: %d defenses, ship HP %g", c.Count(Defense, 0), s.HP)
	}
}

func TestInvasion(t *testing.T) {
	w, p := warWorld()
	c := &w.Colonies[0]
	pop := c.Population()
	w.Fleets = []Fleet{{Polity: 1, Attack: fleetSize, HP: 1, Troops: 1e9, Body: w.Home, Target: NoBody}}
	w.groundStep()
	if c.Owner != p.ID || c.Population() >= pop {
		t.Errorf("overwhelming invasion: owner %d, population %d of %d", c.Owner, c.Population(), pop)
	}
	if w.capital() != nil {
		t.Error("a captured home world is still the capital")
	}

	// An armed ship in orbit stops the landing.
	w, _ = warWorld()
	warship(w, sentinel)
	w.Fleets = []Fleet{{Polity: 1, Attack: 1, HP: 1e9, Troops: 1e9, Body: w.Home, Target: NoBody}}
	w.groundStep()
	if w.Colonies[0].Owner != 0 {
		t.Error("landed past a warship")
	}
	if StabilityParts := w.StabilityBreakdown(&w.Colonies[0]); len(StabilityParts) < 4 {
		t.Errorf("no war or blockade stability parts: %v", StabilityParts)
	}
}

// TestInvasionLowersDecadence checks that a day of landings counts once,
// however many fleets land.
func TestInvasionLowersDecadence(t *testing.T) {
	w, _ := warWorld()
	c := &w.Colonies[0]
	c.Decadence = 1
	f := Fleet{Polity: 1, Attack: 1, HP: 1, Troops: 1, Body: w.Home, Target: NoBody}
	w.Fleets = []Fleet{f, f}
	w.groundStep()
	if want := 1 - decadenceBattle; c.Owner != 0 || math.Abs(c.Decadence-want) > 1e-9*want {
		t.Errorf("owner %d, decadence %g, want %g", c.Owner, c.Decadence, want)
	}
}

func TestPlayerInvasion(t *testing.T) {
	w, _ := warWorld()
	// A seceded colony on Mars.
	w.Colonies = append(w.Colonies, Colony{ID: 1, Name: "Mars", Body: 2, Pops: []Pop{{Size: 1e6}}})
	w.secede(&w.Colonies[1])
	rebels := w.polity(w.Colonies[1].Owner)
	s := warship(w, legion)
	s.Body = 2
	w.groundStep()
	if w.Colonies[1].Owner == 0 {
		t.Fatal("invaded at peace")
	}
	w.startWar(rebels)
	for range 10 {
		w.groundStep()
	}
	// 2000 soldiers against a militia of 1000.
	if w.Colonies[1].Owner != 0 || s.Troops <= 0 {
		t.Errorf("owner %d, troops left %g", w.Colonies[1].Owner, s.Troops)
	}
}

func TestDefenseAutomation(t *testing.T) {
	w, _ := warWorld()
	w.Colonies = append(w.Colonies, Colony{ID: 1, Name: "Mars", Body: 2, Pops: []Pop{{Size: 1e6}}})
	w.Fleets = []Fleet{{Polity: 1, Attack: 1, HP: 1, Body: 2, Target: NoBody}}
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

func TestMigrate(t *testing.T) {
	w := solarWorld()
	w.Classes = w.Classes[:3]
	s := warship(w, 1)
	s.Stats.HP, s.HP = 0, 0
	var buf bytes.Buffer
	if err := w.Save(&buf); err != nil {
		t.Fatal(err)
	}
	got, err := Load(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Classes) != len(StartingClasses()) || got.Ships[0].HP != 100 {
		t.Errorf("classes %d, ship HP %g", len(got.Classes), got.Ships[0].HP)
	}
}
