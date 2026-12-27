package sim

import (
	"bytes"
	"math"
	"testing"
)

// share returns the part of guns' power that shoot lets through, over many
// guns.
func share(w *World, g gun, jam, stop float64) float64 {
	g.n, g.power = 200000, 1
	return w.shoot([]gun{g}, jam, stop) / 200000
}

// Jamming makes everything miss more often, interception only missiles, and
// at most interceptMax of them.
func TestShoot(t *testing.T) {
	w := solarWorld()
	for _, tc := range []struct {
		name      string
		g         gun
		jam, stop float64 // stop in points of the 200 000 fired
		want      float64
	}{
		{"beam", gun{hit: 0.8}, 0, 0, 0.8},
		{"jammed beam", gun{hit: 0.8}, 0.25, 0, 0.6},
		{"beam against interception", gun{hit: 0.8}, 0, 1e6, 0.8},
		{"missile", gun{hit: 0.8, missile: true}, 0, 0, 0.8},
		{"jammed missile", gun{hit: 0.8, missile: true}, 0.25, 0, 0.6},
		{"half intercepted", gun{hit: 0.8, missile: true}, 0, 1e5, 0.4},
		{"most intercepted", gun{hit: 0.8, missile: true}, 0, 1e9, 0.16},
	} {
		if got := share(w, tc.g, tc.jam, tc.stop); math.Abs(got-tc.want) > 0.01 {
			t.Errorf("%s: %g gets through, want %g", tc.name, got, tc.want)
		}
	}
}

// Missiles hit less from farther away and more with better drives and their
// bonuses, and projectiles and beams less toward the edge of their range.
func TestHitChance(t *testing.T) {
	w := solarWorld()
	rocket := w.missile()
	if rocket.hits(0) != 1 || rocket.hits(1e8) >= rocket.hits(1e7) {
		t.Errorf("rockets hit %g at 0, %g at 10 000 km, %g at 100 000 km", rocket.hits(0), rocket.hits(1e7), rocket.hits(1e8))
	}
	// 60 s of burn to 18 km/s cover 540 km, the rest takes 5 525.6 s.
	if got, want := rocket.hits(1e8), 1/(1+(60+(1e8-5.4e5)/18000)/3600); !near(got, want) {
		t.Errorf("rockets hit %g at 100 000 km, want %g", got, want)
	}
	last := rocket
	for _, id := range []TechID{TechMagneticNozzles, TechFusionDrive, TechPulsedFusion, TechAntimatterDrive} {
		w.learn(id)
		now := w.missile()
		for _, d := range []float64{1e7, 1e8, 1e9} {
			if now.hits(d) <= last.hits(d) {
				t.Errorf("%s: hits %g at %g m, before %g", Techs[id].Name, now.hits(d), d, last.hits(d))
			}
		}
		last = now
	}
	if shotHit(0, 1e8) != 0.9 || shotHit(1e8, 1e8) != 0.45 {
		t.Errorf("shots hit %g and %g", shotHit(0, 1e8), shotHit(1e8, 1e8))
	}
}

// Every missile reaches farther than the other weapons known by then.
func TestMissileRange(t *testing.T) {
	longest := 0.0
	for i := range int(numWeapons) {
		c := weapon(i)
		if c.Attack == 0 || c.Range == 0 {
			t.Errorf("%s has no firepower or range", c.Name)
		}
		if c.Salvos == 0 {
			longest = max(longest, c.Range)
		} else if c.Range <= longest {
			t.Errorf("%s reaches %g m, an older weapon %g m", c.Name, c.Range, longest)
		}
	}
}

// A battle opens at the longest range and closes in, and only what reaches the
// other side fires.
func TestBattleDistance(t *testing.T) {
	w, _ := warWorld()
	only(&w.Colonies[0])
	s := warship(w, sentinel)
	s.Stats.Weapons = [numWeapons]int{CompCoilgun - CompInterceptors: 1, CompXRayLaser - CompInterceptors: 1}
	s.Stats.HP, s.HP = 1e9, 1e9
	w.Fleets = []Fleet{testFleet(w.Home)}
	w.Fleets[0].HP, w.Fleets[0].Stats.HP = 1e9, 1e9
	x := int(CompXRayLaser - CompInterceptors)
	for hour, want := range []struct {
		guns  int     // of ours that fire
		after float64 // distance
	}{{1, 3e8}, {1, 2e8}, {1, 1e8}, {1, 0}, {2, 0}} {
		d := 4e8
		if b := w.BattleAt(w.Home); b != nil {
			d = b.Distance
		}
		trial := *s
		if got := len(w.fireShip(&trial, d, 1)); got != want.guns {
			t.Errorf("hour %d at %g m: %d kinds of weapon fire, want %d", hour, d, got, want.guns)
		}
		w.combatStep()
		if b := w.BattleAt(w.Home); b == nil || b.Distance != want.after || s.Fired[x] != hour+1 {
			t.Errorf("hour %d: battle %+v, %d salvos fired", hour, b, s.Fired[x])
		}
	}
	w.Fleets = nil
	if w.combatStep(); len(w.Battles) != 0 {
		t.Error("a battle without an enemy")
	}
}

// Missiles run out, also those of alien fleets, and a munitions factory
// restocks them; other weapons never do.
func TestMunitions(t *testing.T) {
	w, _ := warWorld()
	home := &w.Colonies[0]
	only(home)
	s := warship(w, sentinel)
	if left, full := s.Missiles(); left != 60 || full != 60 {
		t.Fatalf("new Sentinel: %d of %d missiles", left, full)
	}
	for hour := range missileSalvos {
		if len(w.fireShip(s, 0, 1)) != 1 {
			t.Fatalf("out of missiles after %d hours", hour)
		}
	}
	if len(w.fireShip(s, 0, 1)) != 0 || s.CanFire() || w.armedAt(w.Home) {
		t.Error("fires without missiles")
	}
	w.service(s)
	if left, _ := s.Missiles(); left != 0 {
		t.Error("restocked without a factory")
	}
	home.Facilities[Munitions], home.Blockaded = true, true
	if w.service(s); s.CanFire() {
		t.Error("restocked under a blockade")
	}
	home.Blockaded = false
	if w.service(s); !s.CanFire() {
		t.Error("not restocked")
	}
	s.Stats.Weapons = [numWeapons]int{CompCoilgun - CompInterceptors: 1}
	for range 100 {
		if len(w.fireShip(s, 0, 1)) != 1 {
			t.Fatal("a coilgun ran out")
		}
	}

	f := testFleet(w.Home)
	for range missileSalvos {
		w.fireFleet(&f, 0)
	}
	if guns := w.fireFleet(&f, 0); len(guns) != 1 || guns[0].missile {
		t.Errorf("a fleet without missiles fires %+v", guns)
	}
	f.Body, f.System = NoBody, w.polity(1).HomeSystem
	w.Colonies = nil // nowhere to go
	w.Fleets = []Fleet{f}
	if w.sendFleets(); w.Fleets[0].Fired != 0 {
		t.Error("a fleet at home does not restock")
	}
}

// An idle automatic warship goes for missiles once half of them are gone.
func TestRestockAutomation(t *testing.T) {
	w, _ := warWorld()
	w.Colonies = append(w.Colonies, Colony{ID: 2, Name: "Mars", Body: 2, Pops: []Pop{{Size: 1e6}}})
	w.Colonies[2].Facilities[Munitions] = true
	w.DefenseAuto.Mode = Automatic
	s := warship(w, sentinel)
	s.Fired[0] = missileSalvos/2 - 1
	if w.defenseAutomation(); s.Trip != nil {
		t.Fatal("left with half of its missiles")
	}
	s.Fired[0]++
	if w.defenseAutomation(); s.Trip == nil || s.Trip.Target != 2 {
		t.Error("did not leave to restock")
	}
}

func TestBoarding(t *testing.T) {
	setup := func(marines, hp float64) (*World, *Polity, *Ship) {
		w, p := warWorld()
		only(&w.Colonies[0])
		s := warship(w, legion)
		s.Marines = marines
		f := testFleet(w.Home)
		f.Stats.Attack, f.Stats.Weapons, f.HP, f.Marines = 0, [numWeapons]int{}, hp, fleetMarines
		w.Fleets = []Fleet{f}
		w.Battles = []Battle{{Body: w.Home}}
		return w, p, s
	}
	w, p, s := setup(2000, 100)
	w.combatStep()
	if len(w.Fleets) != 0 || len(w.Ships) != 2 || p.Lost != 100 {
		t.Fatalf("%d fleets, %d ships, %g lost", len(w.Fleets), len(w.Ships), p.Lost)
	}
	s = &w.Ships[0]
	prize := &w.Ships[1]
	if prize.ID <= s.ID || prize.Body != w.Home || prize.HP <= 0 || prize.HP >= prize.Stats.HP || prize.Crew != prize.Stats.Crew ||
		prize.Class != "Farfolk cruiser" || p.Info != infoCapture {
		t.Errorf("prize %+v", prize)
	}
	// 11 000 x f against our 20 000 x f: by the square law.
	f := w.PlayerFactor()
	if want := 2000 * math.Sqrt(1-math.Pow(10100/(20000*f), 2)); math.Abs(s.Marines+float64(prize.Crew)-want) > 2 {
		t.Errorf("%g marines and %d in the prize crew left, want %g together", s.Marines, prize.Crew, want)
	}

	for name, x := range map[string]struct{ marines, hp, distance float64 }{
		"too few marines": {500, 100, 0},
		"not crippled":    {2000, 200, 0},
		"far away":        {2000, 100, 2e8},
	} {
		w, _, _ := setup(x.marines, x.hp)
		w.Battles[0].Distance = x.distance
		if w.combatStep(); len(w.Fleets) != 1 || len(w.Ships) != 1 {
			t.Errorf("%s: boarded", name)
		}
	}

	// Our guns spare a warship that our marines can take.
	w, _, _ = setup(2000, 500)
	warship(w, sentinel).Stats.Weapons[0] = 1000
	if w.combatStep(); len(w.Ships) != 3 {
		t.Errorf("%d ships after a volley that would have destroyed the fleet", len(w.Ships))
	}

	// They board ours, too, unless there are marines aboard.
	for _, marines := range []float64{0, 2000} {
		w, _, s := setup(marines, 500)
		if s.HP = s.Stats.HP / 5; marines > 0 {
			w.Fleets[0].HP = 400 // not to be boarded itself
		}
		if w.combatStep(); (len(w.Ships) == 1) != (marines > 0) {
			t.Errorf("crippled ship with %g marines: %d ships left", marines, len(w.Ships))
		}
	}
}

// Ships from saves before weapons had a range get them from their class.
func TestOldShipsArmed(t *testing.T) {
	w := solarWorld()
	s := warship(w, sentinel)
	want := s.Stats.Weapons
	s.Stats.Weapons = [numWeapons]int{}
	var buf bytes.Buffer
	if err := w.Save(&buf); err != nil {
		t.Fatal(err)
	}
	got, err := Load(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if got.Ships[0].Stats.Weapons != want || want == ([numWeapons]int{}) {
		t.Errorf("weapons %v, want %v", got.Ships[0].Stats.Weapons, want)
	}
}
