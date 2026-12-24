package sim

import (
	"math"
	"testing"
)

// powerWorld is a Sun with an airless world, a Mars-like world and a
// planet with a moon, at the given distances, plus solarWorld's Earth.
func powerWorld() *World {
	w := solarWorld() // 0 Sun, 1 Earth (1 atm, oceans), 2 Mars
	sun := SolarGM
	w.Bodies[2].Pressure = 0.006 * StandardAtmosphere
	w.Bodies = append(w.Bodies,
		Body{ID: 3, Name: "Rock", Kind: KindRocky, Parent: 0, Orbit: Orbit{A: AU, GM: sun}},
		Body{ID: 4, Name: "Giant", Kind: KindGasGiant, Parent: 0, Orbit: Orbit{A: 5 * AU, GM: sun}},
		Body{ID: 5, Name: "Moon", Kind: KindRocky, Parent: 4, Orbit: Orbit{A: 1e9, GM: 1e17}},
		Body{ID: 6, Name: "Dry", Kind: KindRocky, Parent: 0, Orbit: Orbit{A: AU, GM: sun}, Pressure: 0.3 * StandardAtmosphere},
	)
	return w
}

func TestShipPower(t *testing.T) {
	w := powerWorld()
	cl := ShipClass{Parts: []Part{{CompHull, 1}, {CompSurvey, 1}, {CompAutomation, 1}, {CompSolarReactor, 1}}}
	s := Ship{Stats: cl.Stats(), Body: 3}
	if got := w.ShipPower(&s); got != 1 {
		t.Errorf("solar at 1 AU: %g", got)
	}
	s.Body = 4 // 5 AU: 4 kW of the 11 kW it uses
	if got, want := w.ShipPower(&s), 100e3/25/11e3; math.Abs(got-want) > 1e-9 {
		t.Errorf("solar at 5 AU: %g, want %g", got, want)
	}
	cl.Parts[3] = Part{CompReactor, 1}
	s.Stats = cl.Stats()
	if got := w.ShipPower(&s); got != 1 {
		t.Errorf("reactor at 5 AU: %g", got)
	}
	s.Body = NoBody // between the stars
	if got := w.ShipPower(&s); got != 1 {
		t.Errorf("reactor in interstellar space: %g", got)
	}
}

func TestFit(t *testing.T) {
	w := powerWorld()
	cl := ShipClass{Parts: []Part{{CompParticleBeam, 4}, {CompThermalRocket, 1}, {CompTank, 1}}}
	w.fit(&cl)
	st := cl.Stats()
	// 20 000 kW for the beams and 160 kW for quarters; 35 crew.
	if n := cl.Count(CompReactor); n != 21 || cl.Count(CompQuarters) != 2 || st.Berths < st.Crew || cl.Count(CompHull) != w.HullsNeeded(&cl) {
		t.Errorf("fitted %v", cl.Parts)
	}
}

// Technologies change the power of ships already built.
func TestPowerTechnologies(t *testing.T) {
	w := powerWorld()
	st := ClassStats{PowerUse: 100, Reactor: 10, Solar: 10}
	for _, id := range []TechID{TechFusionReactor, TechAneutronicFusion, TechPerovskiteSolar, TechReversibleComputing} {
		w.learn(id)
	}
	if use, nuclear, solar := w.Power(&st); !near(use, 75) || !near(nuclear, 45) || !near(solar, 12.5) {
		t.Errorf("uses %g, makes %g and %g", use, nuclear, solar)
	}
}
