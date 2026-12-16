package gen

import (
	"fmt"
	"math"
	"math/rand/v2"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

// Life step (docs/design/life.md#where-life-appears).
const (
	prebioticChance  = 0.2 // of candidates without life
	compatibleChance = 0.03
	compoundsChance  = 0.4
	hazardChance     = 0.2
	signatureChance  = 0.7   // life on a surface with air shows from afar
	falseAnomaly     = 0.005 // lifeless worlds with air that look odd
	minOceanMoon     = 0.02  // M⊕, smallest moon with a lasting ocean (Europa is 0.008)
)

var anomalies = []string{"free oxygen alongside methane", "seasonal color changes",
	"methane with no clear source", "unexplained ozone"}

// candidate reports whether p has, or had, liquid water and an energy
// source, and the highest level life there can reach.
func candidate(p *planet, s *Star, a float64) (bool, int) {
	if s.Stage == sim.NeutronStar || s.Stage == sim.BlackHole || p.scorched {
		return false, 0
	}
	switch {
	case p.hydro == sim.HydroSubsurface:
		// Ocean moons cap at 3. Small ones freeze through too early.
		return p.mass >= minOceanMoon, sim.Complex
	case p.kind != sim.KindRocky && p.kind != sim.KindSuperEarth:
		return false, 0
	case p.hydro == sim.HydroOceans:
		return true, sim.Complex
	case p.hydro == sim.HydroIce && a <= 1.3*s.zones().hzOut && p.mass >= 0.3:
		return true, sim.Microbial // frozen over: life from a wetter past
	}
	return false, 0
}

// complexChance is the chance that life climbs to level 3: about 2 Gyr of
// stable light from a G, K or early M star.
func complexChance(s *Star) float64 {
	if s.Stage != sim.MainSequence || s.Mass < 0.3 || s.Class < sim.ClassG {
		return 0
	}
	return 0.5 * math.Min(1, math.Max(0, (s.Age-2)/2))
}

// lifeStep runs the life step on the planets and moons of a system.
func lifeStep(r *rand.Rand, sys *system, ab sim.Abundance) {
	s := &sys.star
	run := func(p *planet, a float64) {
		if p.forced {
			return
		}
		ok, top := candidate(p, s, a)
		if ok {
			switch {
			case r.Float64() < ab.Chance():
				p.biosphere = sim.Microbial
				if top >= sim.Complex && r.Float64() < complexChance(s) {
					p.biosphere = sim.Complex
				}
			case r.Float64() < prebioticChance:
				p.biosphere = sim.Prebiotic
			}
		}
		if p.biosphere >= sim.Prebiotic {
			p.life = biochemistry(r, p, s, a)
		}
		air := p.atm >= sim.AtmThin && p.atm < sim.AtmCrushing
		switch {
		case p.biosphere >= sim.Microbial && air && p.hydro == sim.HydroOceans && r.Float64() < signatureChance:
			p.anomaly = anomalies[r.IntN(len(anomalies))]
		case p.biosphere < sim.Microbial && air && r.Float64() < falseAnomaly:
			p.anomaly = anomalies[r.IntN(len(anomalies))] // volcanism or photochemistry
		}
	}
	for i := range sys.planets {
		run(&sys.planets[i], sys.planets[i].a)
	}
	for i := range sys.moons {
		run(&sys.moons[i], sys.planets[sys.moons[i].parent].a)
	}
}

// biochemistry draws the chemistry and look of p's life.
func biochemistry(r *rand.Rand, p *planet, s *Star, a float64) *sim.Life {
	l := &sim.Life{Solvent: "water", Compatible: r.Float64() < compatibleChance,
		Compounds: r.Float64() < compoundsChance}
	switch {
	case p.temperature < 150 && r.Float64() < 0.3:
		l.Solvent = "hydrocarbons"
	case p.temperature < 240 && r.Float64() < 0.15:
		l.Solvent = "ammonia"
	}
	where := "in its seas"
	if p.hydro == sim.HydroSubsurface {
		where = "in the ocean under the ice"
	} else if p.hydro == sim.HydroIce {
		where = "in brine pockets under the ice"
	}
	switch p.biosphere {
	case sim.Prebiotic:
		l.Description = fmt.Sprintf("Complex organic chemistry %s, but nothing alive.", where)
		return l
	case sim.Microbial:
		l.Description = fmt.Sprintf("Single-celled organisms %s, using %s as solvent.", where, l.Solvent)
	default:
		l.Description = fmt.Sprintf("%s Their chemistry uses %s as solvent.", bodyPlan(r, p, s, a), l.Solvent)
	}
	if !l.Compatible {
		l.Description += " Incompatible with human biochemistry."
	} else {
		l.Description += " Its chemistry is close to ours."
	}
	if r.Float64() < hazardChance {
		l.Hazard = []string{"toxic spores", "corrosive secretions", "aggressive predators", "allergenic proteins"}[r.IntN(4)]
	}
	if l.Compatible && l.Hazard == "" {
		l.Hazard = "a disease risk to humans"
	}
	return l
}

// bodyPlan describes complex life, weighted by gravity, air and light.
func bodyPlan(r *rand.Rand, p *planet, s *Star, a float64) string {
	g := p.mass / (p.radius * p.radius) // Earth = 1
	light := s.Luminosity / (a * a)     // Earth = 1
	water := 0.5
	if p.hydro == sim.HydroOceans {
		water = 3 * p.ocean
	} else if p.hydro == sim.HydroSubsurface {
		water = 10
	}
	surface := p.hydro != sim.HydroSubsurface
	walk, fly := 0.0, 0.0
	if surface {
		walk, fly = 2/g, p.pressure/g
	}
	move := []string{"walkers", "swimmers", "flyers", "sessile filter feeders"}[pick(r, []float64{walk, water, fly, 0.7})]
	sym := []string{"bilaterally symmetric", "radially symmetric", "asymmetric"}[pick(r, []float64{7, 2, 1})]
	limbs := ""
	switch move {
	case "walkers":
		n := []int{2, 4, 6, 8}[pick(r, []float64{1, 3, 2 * g, g})]
		limbs = fmt.Sprintf(" on %d limbs", n)
	case "flyers":
		limbs = " with membrane wings"
	case "swimmers":
		limbs = " with fins and jets"
	}
	var senses []string
	if surface && light > 0.05 {
		senses = append(senses, "sight")
	}
	if p.pressure > 0.3 || !surface {
		senses = append(senses, "sound")
	}
	senses = append(senses, "smell")
	if move == "swimmers" && r.Float64() < 0.5 {
		senses = append(senses, "electric sense")
	}
	sense := senses[0]
	for i, x := range senses[1:] {
		if i == len(senses)-2 {
			sense += " and " + x
		} else {
			sense += ", " + x
		}
	}
	return fmt.Sprintf("Multicellular xenofauna: mostly %s %s%s, sensing by %s.", sym, move, limbs, sense)
}
