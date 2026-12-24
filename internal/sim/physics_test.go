package sim

import (
	"math"
	"testing"
)

func TestRelayReach(t *testing.T) {
	for _, tt := range []struct {
		name   string
		module bool // the ship has a relay module
		colony bool // a colony in its system has a relay
		tech   []TechID
		want   float64 // ly
	}{
		{"none", false, true, nil, 0},
		{"module", true, false, nil, RelayRange},
		{"longer range", true, false, []TechID{TechCompactRelays, TechDelayTolerantNetworking}, 1.5 * 1.5 * RelayRange},
		{"long coherence", true, false, []TechID{TechLongCoherence}, math.Inf(1)},
		{"through the colony", false, true, []TechID{TechRelayBandwidth}, math.Inf(1)},
		{"no colony relay", false, false, []TechID{TechRelayBandwidth}, 0},
	} {
		w := solarWorld()
		s := farShip(w, 30*AU)
		s.Stats.Relay = tt.module
		w.Colonies[0].Facilities[Relay] = tt.colony
		for _, id := range tt.tech {
			w.learn(id)
		}
		if got := w.shipRelayReach(s) / LightYear; got != tt.want && !near(got, tt.want) {
			t.Errorf("%s: reach %g ly, want %g", tt.name, got, tt.want)
		}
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
			c.Facilities[PropulsionLaser] = true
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
