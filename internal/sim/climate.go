package sim

import (
	"cmp"
	"fmt"
	"math"
	"slices"
)

// Climate, habitability and health: one set of formulas for generation and
// the running game. See docs/design/terraforming.md.

const (
	blackBody      = 278  // K, a black body's temperature at Earth's distance from the Sun
	greenhouseWarm = 33   // K of natural greenhouse warming at 1 atm
	greenhousePow  = 0.6  // how warming grows with pressure
	bareAlbedo     = 0.3  // share of light reflected by a world without ice
	iceAlbedo      = 0.3  // added to it at full ice cover
	freezing       = 273  // K
	boiling        = 373  // K
	liquidAtm      = 0.01 // atm, the least pressure under which water is liquid
	idealTemp      = 288  // K
	idealBand      = 10   // K either way without a loss
	coldestBand    = 60   // K either way at which habitability is 0
	earthOxygen    = 0.21 // atm, partial pressure of Earth's oxygen
	oxygenNone     = 0.06 // atm of oxygen, too thin to help
	oxygenEnough   = 0.16 // atm
	oxygenToxic    = 0.5  // atm
	fieldShare     = 0.3  // of the radiation that passes a magnetic field
	harmlessDose   = 0.1  // radiation below it does nothing
	habRadiation   = 0.6  // habitability lost to full radiation
	enoughWater    = 0.4  // share of the surface under water that costs nothing
	peoplePerEarth = 2e10 // people an Earth-sized world holds
	habitatGravity = 0.65 // health strain of weightless life in standard habitats
)

// SurfaceClimate returns the surface temperature, K, and the state of the
// water of a world with a solid surface. light is the starlight (Earth's is
// 1), atm the pressure, greenhouse the strength of its greenhouse effect (1
// for natural air) and water the share of
// the surface under water or ice. Ice cools a world, so in a narrow range a
// frozen world stays frozen and a thawed one thawed.
func SurfaceClimate(light, atm, greenhouse, water float64, frozen bool) (float64, Hydrosphere) {
	at := func(ice float64) float64 {
		return EquilibriumTemperature(light, bareAlbedo+iceAlbedo*ice) +
			greenhouseWarm*math.Pow(atm, greenhousePow)*greenhouse
	}
	t := at(0)
	if t < freezing || frozen && at(water) < freezing {
		t = at(water)
	}
	switch {
	case water <= 0:
		return t, HydroNone
	case t < freezing:
		return t, HydroIce
	case t <= boiling && atm >= liquidAtm:
		return t, HydroOceans
	}
	return t, HydroNone // all vapor
}

// EquilibriumTemperature returns the temperature, K, at which a body gives
// off the starlight it takes in.
func EquilibriumTemperature(light, albedo float64) float64 {
	return blackBody * math.Pow(light*(1-albedo), 0.25)
}

// Activity returns how much radiation the star gives off for its light,
// against the Sun: red dwarfs flare, and so do young stars.
func (s *Star) Activity() float64 {
	switch {
	case s.Stage == MainSequence && s.Class == ClassM:
		return 3
	case s.Age < 1e9*JulianYear:
		return 2
	}
	return 1
}

// Conditions are how well a body suits people, each from 0 to 1.
type Conditions struct {
	Temperature, Air, Water float64  // 1 is best; Air is how well it can be breathed
	Radiation               float64  // 1 is worst
	Gates                   []string // why nobody can live in the open there; empty if they can
}

// Conditions returns b's conditions for a species with needs n under starlight
// light (Earth's is 1) from a star of the given activity. hardy people bear
// more.
func (b *Body) Conditions(n Needs, light, activity float64, hardy bool) Conditions {
	var c Conditions
	minG, maxG, minAtm, maxAtm := 0.05, 2.5, 0.1, 5.0
	if hardy {
		minG, maxG, minAtm, maxAtm = 0.03, 3, 0.05, 8
	}
	minG, maxG, minAtm, maxAtm = minG*n.Gravity, maxG*n.Gravity, minAtm*n.Pressure, maxAtm*n.Pressure
	g, atm := b.Gravity(), b.atm()
	if !b.Kind.IsSolid() {
		c.Gates = append(c.Gates, "no solid surface")
	} else {
		if !(g >= minG && g <= maxG) {
			c.Gates = append(c.Gates, fmt.Sprintf("gravity %.2g g, not %.2g to %.2g g", g, minG, maxG))
		}
		if atm < minAtm || atm > maxAtm {
			c.Gates = append(c.Gates, fmt.Sprintf("pressure %.2g atm, not %.2g to %.2g atm", atm, minAtm, maxAtm))
		}
	}
	c.Temperature = warmth(b.Temperature, n.Temperature)
	if o := earthOxygen * b.Oxygen * atm / n.Pressure; o <= oxygenToxic {
		c.Air = clamp01((o - oxygenNone) / (oxygenEnough - oxygenNone))
	}
	c.Water = 0.5
	if b.Hydrosphere == HydroOceans {
		c.Water = min(1, 0.5+0.5*b.Water/enoughWater, 1-(b.Water-0.8))
	}
	dose := (0.5 + 0.5*light*activity) * math.Exp(-atm)
	if b.Shielded() {
		dose *= fieldShare
	}
	c.Radiation = clamp01((dose - harmlessDose) / (1 - harmlessDose))
	return c
}

// warmth returns how well people for whom ideal is best bear a temperature of t,
// both in K, from 0 to 1.
func warmth(t, ideal float64) float64 {
	return clamp01((coldestBand - math.Abs(t-ideal)) / (coldestBand - idealBand))
}

func clamp01(x float64) float64 { return max(0, min(1, x)) }

// Habitability scores the conditions for people, 0 to 100: how little life
// support they need.
func (c *Conditions) Habitability() int {
	if len(c.Gates) > 0 {
		return 0
	}
	return int(math.Round(100 * c.Temperature * c.air() * c.Water * c.radiation()))
}

func (c *Conditions) air() float64       { return 0.4 + 0.6*c.Air }
func (c *Conditions) radiation() float64 { return 1 - habRadiation*c.Radiation }

// StrainPart is one thing that strains the health of a colony's people.
type StrainPart struct {
	Cause  string
	Amount float64 // added to the health strain
}

// strain returns what the conditions add to the health strain, apart from
// gravity. Where nobody can live in the open, only radiation makes a
// difference.
func (c *Conditions) strain() []StrainPart {
	t, air, water := c.Temperature, c.Air, c.Water
	if len(c.Gates) > 0 {
		t, air, water = 0, 0, 0
	}
	return []StrainPart{{"heat or cold", 0.05 * (1 - t)}, {"bad air", 0.05 * (1 - air)},
		{"lack of water", 0.1 * (1 - water)}, {"radiation", 0.15 * c.Radiation}}
}

// Conditions returns body b's conditions for humans with today's technology.
func (w *World) Conditions(b *Body) Conditions { return w.conditions(b, Humans) }

// conditions returns body b's conditions for a species with needs n.
func (w *World) conditions(b *Body, n Needs) Conditions {
	activity := 1.0
	if s, _ := w.sun(b.ID); s != nil {
		activity = s.Activity()
	}
	c := b.Conditions(n, w.Starlight(b.ID), activity, w.Research.Known[TechPantropy])
	if w.Research.Known[TechRadioprotectiveGenes] {
		c.Radiation = 0
	}
	return c
}

// rateBody recomputes b's habitability from its present state.
func (w *World) rateBody(b *Body) {
	if b.Kind == KindStar || b.Kind.IsBelt() || b.Radius <= 0 {
		return
	}
	c := w.Conditions(b)
	b.Habitability = c.Habitability()
}

// rateBodies recomputes every body's habitability.
func (w *World) rateBodies() {
	for i := range w.Bodies {
		w.rateBody(&w.Bodies[i])
	}
}

// updateClimate lets b's temperature and the state of its water follow from
// its air and water.
func (w *World) updateClimate(b *Body) {
	was := b.Hydrosphere
	b.Atmosphere = PressureClass(b.atm())
	b.Temperature, b.Hydrosphere = SurfaceClimate(w.Starlight(b.ID), b.atm(), 1+b.Greenhouse, b.Water, b.frozen())
	if was == HydroSubsurface && b.Hydrosphere == HydroIce {
		b.Hydrosphere = was // warmed from below
	}
}

// frozen reports whether ice covers b's water.
func (b *Body) frozen() bool { return b.Hydrosphere == HydroIce || b.Hydrosphere == HydroSubsurface }

// HealthStrain returns what life at colony c divides births and multiplies
// the base death rate by: 1 on a world like Earth.
func (w *World) HealthStrain(c *Colony) float64 {
	s := 1.0
	for _, p := range w.StrainParts(c) {
		s += p.Amount
	}
	return s
}

// StrainParts returns what makes up the health strain at colony c above 1.
// Habitats are climate-controlled, so only gravity counts there, in those
// that do not spin.
func (w *World) StrainParts(c *Colony) []StrainPart {
	gravity := 0.0
	var rest []StrainPart
	switch c.Type {
	case StandardHabitat:
		gravity = habitatGravity
	case Surface:
		b, n := &w.Bodies[c.Body], w.speciesNeeds(c.Species)
		if g := b.Gravity(); g > 0 {
			gravity = 0.15 * math.Abs(math.Log2(g/n.Gravity))
		}
		cond := w.conditions(b, n)
		rest = cond.strain()
	}
	return append([]StrainPart{{"gravity", gravity * max(0, w.Modifier(ModGravityStrain))}}, rest...)
}

// HabitabilityProblem is one thing that lowers a body's habitability.
type HabitabilityProblem struct {
	Text  string // what is wrong, with the value
	Gate  bool   // nobody can live in the open there while it lasts
	Gain  int    // points that fixing it alone would gain, as far as that is possible for a temperature
	worst float64
}

// HabitabilityProblems lists what keeps body b's habitability for humans below
// 100, worst first.
func (w *World) HabitabilityProblems(b *Body) []HabitabilityProblem {
	var ps []HabitabilityProblem
	c := w.Conditions(b)
	for _, g := range c.Gates {
		ps = append(ps, HabitabilityProblem{Text: g, Gate: true})
	}
	if !b.Kind.IsSolid() {
		return ps
	}
	add := func(factor float64, fixed Conditions, text string) {
		if factor < 0.995 {
			ps = append(ps, HabitabilityProblem{Text: text, worst: 1 - factor, Gain: fixed.Habitability() - c.Habitability()})
		}
	}
	f := c
	f.Temperature = 1
	text := fmt.Sprintf("hot, %.0f K", b.Temperature)
	if b.Temperature < idealTemp {
		text = fmt.Sprintf("cold, %.0f K", b.Temperature)
	}
	if best, ok := w.mildest(b.ID, Humans); ok && warmth(best.Temperature, idealTemp) < 1 {
		t := best.Temperature
		f.Temperature = max(c.Temperature, warmth(t, idealTemp))
		if math.Abs(t-idealTemp) < math.Abs(b.Temperature-idealTemp)-1 {
			text += fmt.Sprintf(", at best %.0f K", t)
		}
		if t > idealTemp {
			text += ": too much starlight"
		} else {
			text += ": too little starlight"
		}
	}
	add(c.Temperature, f, text)
	f = c
	f.Air = 1
	switch o := earthOxygen * b.Oxygen * b.atm(); {
	case o == 0:
		add(c.air(), f, "no oxygen")
	case o > oxygenToxic:
		add(c.air(), f, fmt.Sprintf("too much oxygen, %.2g atm", o))
	default:
		add(c.air(), f, fmt.Sprintf("too little oxygen, %.2g atm", o))
	}
	f = c
	f.Water = 1
	switch {
	case b.Hydrosphere == HydroOceans && b.Water < enoughWater:
		add(c.Water, f, fmt.Sprintf("dry, %.0f%% water", 100*b.Water))
	case b.Hydrosphere == HydroOceans:
		add(c.Water, f, fmt.Sprintf("little land, %.0f%% water", 100*b.Water))
	case b.Hydrosphere == HydroNone:
		add(c.Water, f, "no water")
	default:
		add(c.Water, f, "water frozen")
	}
	f = c
	f.Radiation = 0
	add(c.radiation(), f, fmt.Sprintf("radiation %.0f%%", 100*c.Radiation))
	slices.SortStableFunc(ps[len(c.Gates):], func(a, b HabitabilityProblem) int { return cmp.Compare(b.worst, a.worst) })
	return ps
}
