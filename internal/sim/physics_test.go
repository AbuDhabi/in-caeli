package sim

import (
	"math"
	"testing"
)

func TestRelayNeed(t *testing.T) {
	for _, tt := range []struct {
		name              string
		pop               int64
		stations, compact int
		tech              []TechID
		reach             float64 // ly
		lag               Time
	}{
		{"none", 1000, 0, 0, nil, 0, 0},
		{"enough stations", 2e9, 2, 0, nil, math.Inf(1), 0},
		{"just too few", 2e9 + 1, 2, 0, nil, math.Inf(1), Hour},
		{"half of the need", 4e9, 2, 0, nil, math.Inf(1), 2 * Hour},
		{"rounded", 9.4e9, 4, 0, nil, math.Inf(1), 2 * Hour}, // 2.35 h
		{"halved need", 4e9, 2, 0, []TechID{TechRelayBandwidth}, math.Inf(1), 0},
		{"compact", 1e7, 0, 1, nil, RelayRange, 0},
		{"too few compact", 5e7, 0, 1, nil, RelayRange, 5 * Hour},
		{"longer range", 1e7, 0, 1, []TechID{TechCompactRelays}, 1.5 * RelayRange, 0},
		{"long coherence", 1e9, 0, 1, []TechID{TechLongCoherence}, math.Inf(1), 0},
	} {
		w, c := bareColony(tt.pop)
		c.addFacilities(RelayStation, tt.stations)
		c.addFacilities(CompactRelay, tt.compact)
		for _, id := range tt.tech {
			w.learn(id)
		}
		if got := w.relayReach(c) / LightYear; got != tt.reach && !near(got, tt.reach) {
			t.Errorf("%s: reach %g ly, want %g", tt.name, got, tt.reach)
		}
		if got := w.RelayLag(c); got != tt.lag {
			t.Errorf("%s: relay lag %d s, want %d", tt.name, got, tt.lag)
		}
	}
}

// Too few relays delay signals, but never beyond the light time.
func TestRelayLag(t *testing.T) {
	for _, tt := range []struct {
		name     string
		stations int     // at the capital, for 8 billion people
		au       float64 // distance of the ship
		relay    bool    // the ship has one
		colony   Time    // relay lag at the other end
		want     Time
	}{
		{"enough", 8, 30, true, 0, 0},
		{"short", 4, 30, true, 0, 2 * Hour},
		{"light is faster", 4, 5, true, 0, lightTime(5 * AU)},
		{"no relay there", 4, 30, false, 0, lightTime(30 * AU)},
		{"colony shorter of relays", 4, 30, true, 3 * Hour, 3 * Hour},
	} {
		w := solarWorld()
		s := farShip(w, tt.au*AU)
		w.Colonies[0].Pops[0].Size = 8e9
		w.Colonies[0].addFacilities(RelayStation, tt.stations)
		s.Stats.Relay = tt.relay
		link := relayLink{w.shipRelayReach(s), tt.colony}
		if got := w.ReportAge(w.ShipPlace(s, w.Time), link); got-tt.want > 1 || tt.want-got > 1 {
			t.Errorf("%s: %d s, want %d", tt.name, got, tt.want)
		}
	}
}

func TestRelayAutomation(t *testing.T) {
	w := testWorld()
	w.learn(TechEntanglementRelay)
	c := &w.Colonies[0]
	if f, ok := w.chooseBuild(c); ok && f == RelayStation {
		t.Error("automation builds a first relay unasked")
	}
	c.addFacilities(RelayStation, 1)
	if f, ok := w.chooseBuild(c); !ok || f != RelayStation {
		t.Errorf("one relay for 8 billion people: queues %v", f)
	}
	c.addFacilities(RelayStation, 9)
	if f, ok := w.chooseBuild(c); ok && f == RelayStation {
		t.Error("queues a relay beyond the need")
	}
}

func TestConvertRelays(t *testing.T) {
	w, c := bareColony(3e9)
	c.addFacilities(RelayStation, 3)
	c.Queue = []BuildItem{{Type: RelayStation, Progress: 1}, {Type: RelayStation}}
	if w.FacilityAvailable(CompactRelay) {
		t.Error("compact relay buildable before long coherence")
	}
	w.learn(TechLongCoherence)
	if !w.FacilityAvailable(CompactRelay) || w.FacilityAvailable(RelayStation) {
		t.Error("long coherence does not swap the relays that can be built")
	}
	w.researchStep()
	w.researchStep() // a second day changes nothing
	if c.Count(RelayStation) != 0 || c.Count(CompactRelay) != 3 {
		t.Errorf("%d stations, %d compact relays", c.Count(RelayStation), c.Count(CompactRelay))
	}
	if q := c.Queue; q[0].Type != CompactRelay || q[0].Progress != 1 || q[1].Type != CompactRelay {
		t.Errorf("queue %+v", q)
	}
	if w.relayReach(c) != math.Inf(1) {
		t.Error("converted relays do not serve the colony")
	}
}

func TestCombineModifiers(t *testing.T) {
	w := testWorld()
	w.learn(TechSuperconductors)
	want := w.Research.Mods
	w.Research.Mods[ModIndustry] = 0.1 // stale
	w.Research.combineModifiers()
	for m := range want {
		if math.Abs(w.Research.Mods[m]-want[m]) > 1e-9 {
			t.Errorf("%v %g, want %g", Modifier(m), w.Research.Mods[m], want[m])
		}
	}
}

// TestPercentagesMultiply checks the general rule for percentages, up and
// down, across technologies, plant types and policies.
func TestPercentagesMultiply(t *testing.T) {
	for _, tt := range []struct {
		name  string
		techs []TechID
		got   func(*World) float64
		want  float64
	}{
		{"two cuts", []TechID{TechGravityAdaptation, TechPantropy}, func(w *World) float64 { return w.Modifier(ModGravityStrain) }, 0.5 * 0.75},
		{"two bonuses", []TechID{TechSuperconductors, TechPostScarcity}, func(w *World) float64 { return w.Modifier(ModIndustry) }, 1.15 * 1.25},
		{"steps add up", []TechID{TechNeutrinoDetectors, TechGravitationalWaves}, (*World).detectionSteps, 2},
		{"military technologies", []TechID{TechCoilguns, TechLasers}, (*World).PlayerFactor, 1.1 * 1.1},
	} {
		w := &World{} // no other technology
		for _, id := range tt.techs {
			w.learn(id)
		}
		if got := tt.got(w); !near(got, tt.want) {
			t.Errorf("%s: %g, want %g", tt.name, got, tt.want)
		}
	}
}

func TestSurveyRate(t *testing.T) {
	w := solarWorld()
	w.launch(&w.Colonies[0], &w.Classes[0], w.Classes[0].Stats())
	s := &w.Ships[0]
	s.Body = 2
	w.learn(TechGravimetricSensors)
	w.surveyStep()
	if got := w.Surveys[2].Progress; !near(got, 1.5) {
		t.Errorf("a day of survey made %g points, want 1.5", got)
	}
	if w.detectionSteps() != 0 {
		t.Error("gravimetric sensors raise the detection range")
	}
	w.learn(TechNeutrinoDetectors)
	if w.detectionSteps() != 1 || !near(w.SurveyRate(s), 2.25) {
		t.Errorf("detection +%g, survey rate %g", w.detectionSteps(), w.SurveyRate(s))
	}
}

func TestMagneticNozzles(t *testing.T) {
	w := solarWorld()
	w.launch(&w.Colonies[0], &w.Classes[0], w.Classes[0].Stats())
	s := &w.Ships[0]
	s.Propellant = s.Stats.Propellant
	before, dv, err := w.PlanTrip(s, 2)
	if err != nil {
		t.Fatal(err)
	}
	w.learn(TechMagneticNozzles)
	after, dv2, err := w.PlanTrip(s, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !near(after.Cruise, 1.5*before.Cruise) || !near(after.Accel, 1.5*before.Accel) {
		t.Errorf("cruise %g to %g, acceleration %g to %g", before.Cruise, after.Cruise, before.Accel, after.Accel)
	}
	// Half the tank's delta-v either way, so the same propellant.
	burn, burn2 := s.Stats.PropellantFor(dv, s.Propellant, 0), w.DriveStats(&s.Stats).PropellantFor(dv2, s.Propellant, 0)
	if !near(burn2, burn) {
		t.Errorf("burns %g kg, want %g", burn2, burn)
	}
}

func TestLaserSail(t *testing.T) {
	for _, tt := range []struct {
		name            string
		sail            bool
		target, blocked bool
		want            float64 // share of the trip's delta-v the ship pays
	}{
		{"no sail", false, true, false, 1},
		{"blockaded", true, false, true, 1},
		{"leaving", true, false, false, 0.75},
		{"leaving and reaching", true, true, false, 0.5},
	} {
		w := solarWorld()
		w.launch(&w.Colonies[0], &w.Classes[0], w.Classes[0].Stats())
		s := &w.Ships[0]
		s.Propellant, s.Stats.Sail = s.Stats.Propellant, tt.sail
		s.Supplies = 1e6
		laser := func(c *Colony) {
			c.addFacilities(SailLaser, 1)
		}
		laser(&w.Colonies[0])
		w.Colonies[0].Blockaded = tt.blocked
		if tt.target {
			w.Colonies = append(w.Colonies, Colony{ID: 1, Body: 2, Name: "Mars"})
			laser(&w.Colonies[1])
		}
		_, dv, err := w.PlanTrip(s, 2)
		if err != nil {
			t.Fatal(err)
		}
		full := s.Propellant
		want := s.Stats.PropellantFor(tt.want*dv, full, 0)
		if err := (MoveShip{Ship: s.ID, Target: 2}).apply(w); err != nil {
			t.Fatal(err)
		}
		if got := full - s.Propellant; !near(got, want) {
			t.Errorf("%s: burned %g kg, want %g", tt.name, got, want)
		}
	}
}
