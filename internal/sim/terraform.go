package sim

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

// Terraforming. See docs/design/galaxy.md#terraforming.

// TerraformOption is one kind of work a colony's terraformers can do. A
// colony runs several at once, sharing its terraformers by weight.
type TerraformOption uint8

const (
	TerraformGreenhouse TerraformOption = iota
	TerraformMirrors
	TerraformShades
	TerraformAtmosphere // add or remove air toward the colony's target pressure
	TerraformOxygenate
	TerraformWater
	TerraformShield // project a magnetic field

	NumTerraformOptions
)

// terraformInfo describes an option. Rate is per terraformer per year at
// full staff and power on an Earth-sized world: K for quick options, atm
// for the atmosphere, share for oxygen and ocean cover.
type terraformInfo struct {
	Name   string
	Quick  bool
	Rate   float64
	Inputs []Amount // t per terraformer per day; for the atmosphere, only when adding air
}

var terraformInfos = [NumTerraformOptions]terraformInfo{
	TerraformGreenhouse: {Name: "greenhouse gases", Quick: true, Rate: 1, Inputs: []Amount{{Volatiles, 50e3}}},
	TerraformMirrors:    {Name: "orbital mirrors", Quick: true, Rate: 1, Inputs: []Amount{{Alloys, 5e3}, {Components, 2e3}}},
	TerraformShades:     {Name: "orbital shades", Quick: true, Rate: -1, Inputs: []Amount{{Alloys, 5e3}, {Components, 2e3}}},
	TerraformAtmosphere: {Name: "atmosphere", Rate: 0.01, Inputs: []Amount{{Volatiles, 500e3}}},
	TerraformOxygenate:  {Name: "oxygenate", Rate: 0.0005, Inputs: []Amount{{Food, 10e3}}},
	TerraformWater:      {Name: "import water", Rate: 0.001, Inputs: []Amount{{Propellant, 20e3}}},
	TerraformShield:     {Name: "magnetic shield", Inputs: []Amount{{Components, 5e3}, {Electronics, 2e3}}},
}

func (o TerraformOption) String() string { return terraformInfos[o].Name }

// Quick reports whether o is a quick option, whose change fades without
// upkeep.
func (o TerraformOption) Quick() bool { return terraformInfos[o].Quick }

// Limits and constants of terraforming.
const (
	maxWarming       = 60     // K, either way
	warmingFade      = 0.1    // share of quick warming lost per year
	MaxAtmTarget     = 5.0    // atm; the highest target pressure
	DefaultAtmTarget = 1.0    // atm
	maxOceanCover    = 0.9    // importing water stops here
	meltedCover      = 0.3    // ocean cover of melted ice, at least
	lifeKillWarming  = 10     // K of change that kills native life
	daysPerYear      = 365.25 // for yearly rates
	oxygenComp       = "N₂-O₂"
	thickenedAirComp = "N₂-CO₂"

	// Atmosphere retention: the ratio of escape velocity to the thermal
	// speed of nitrogen at the surface temperature. Thermal (Jeans) escape
	// over a time t goes roughly as exp(-ratio²); below holdRatio a world
	// loses added air within centuries, so it cannot be given any. Above
	// it, air leaks at leakScale·exp(-ratio²) of the pressure per year,
	// which is negligible from a ratio of about 4 (the Moon is above 6).
	// Non-thermal losses, which a magnetic field slows, take millions of
	// years on any world that holds air, so they are left out.
	holdRatio = 3
	leakScale = 10           // per year
	n2Mass    = 4.65e-26     // kg, one N₂ molecule
	boltzmann = 1.380649e-23 // J/K

	// Radiation: without a magnetic field, air thinner than radiationAtm
	// lets enough cosmic and solar particle radiation reach the surface to
	// cost radiationPenalty habitability.
	radiationAtm     = 0.5 // atm
	radiationPenalty = 15
	fieldMinMass     = 0.5 // Earth masses; lighter worlds have no lasting dynamo
)

// Terraform is a body's terraforming state. It is set when terraforming
// first changes the body.
type Terraform struct {
	Warming     float64 // K from quick options
	Oxygen      float64 // share of oxygenation done, 0 to 1
	Equilibrium float64 // K, temperature without greenhouse warming or quick warming
	Shield      bool    // a projected magnetic field ran fully today
	// The body as it was before terraforming, to tell when native life dies.
	Temperature0 float64 // K
	Atmosphere0  Atmosphere
	Composition0 string
	Hydrosphere0 Hydrosphere

	shieldWork float64 // terraformer-days of shielding today
}

// Terraformable reports whether terraformers can work on body b.
func Terraformable(b *Body) bool {
	switch b.Kind {
	case KindRocky, KindSuperEarth, KindDwarfPlanet:
		return true
	}
	return false
}

// NaturalField reports whether a body has its own magnetic field: giants
// do, and rocky planets of fieldMinMass or more that are not moons and
// not tidally locked, whose cores stay molten and spin fast enough for a
// dynamo. mass is in kg.
func NaturalField(k BodyKind, mass float64, moon, locked bool) bool {
	switch k {
	case KindGasGiant, KindIceGiant, KindSubNeptune:
		return true
	case KindRocky, KindSuperEarth:
		return !moon && !locked && mass >= fieldMinMass*EarthMass
	}
	return false
}

// Shielded reports whether b has a natural or projected magnetic field.
func (b *Body) Shielded() bool {
	return b.MagneticField || b.Terraform != nil && b.Terraform.Shield
}

// Gravity returns b's surface gravity in Earth gravities.
func (b *Body) Gravity() float64 {
	r := b.Radius / EarthRadius
	return b.Mass / EarthMass / (r * r)
}

// atm returns b's surface pressure in atm.
func (b *Body) atm() float64 { return b.Pressure / StandardAtmosphere }

// RetentionRatio returns b's escape velocity over the thermal speed of
// nitrogen at its surface temperature. Below holdRatio it cannot hold air.
func (b *Body) RetentionRatio() float64 {
	if b.Radius <= 0 {
		return 0
	}
	esc := math.Sqrt(2 * G * b.Mass / b.Radius)
	th := math.Sqrt(2 * boltzmann * math.Max(b.Temperature, 1) / n2Mass)
	return esc / th
}

// HoldsAir reports whether b can keep an atmosphere for centuries.
func (b *Body) HoldsAir() bool { return b.RetentionRatio() >= holdRatio }

// airLeak returns the share of b's air lost per year to thermal escape.
func (b *Body) airLeak() float64 {
	r := b.RetentionRatio()
	return math.Min(1, leakScale*math.Exp(-r*r))
}

// CanTerraform reports why colony c's terraformers cannot work on option o
// now, or nil.
func (w *World) CanTerraform(c *Colony, o TerraformOption) error {
	b := &w.Bodies[c.Body]
	switch {
	case o >= NumTerraformOptions:
		return fmt.Errorf("unknown terraforming option %d", o)
	case !w.Research.Known[TechAtmosphericProcessors]:
		return fmt.Errorf("terraforming needs atmospheric processors")
	case !Terraformable(b):
		return fmt.Errorf("%s (%v) cannot be terraformed", b.Name, b.Kind)
	}
	switch o {
	case TerraformGreenhouse:
		if b.Atmosphere < AtmThin {
			return fmt.Errorf("greenhouse gases need at least a thin atmosphere")
		}
	case TerraformAtmosphere:
		target := c.atmTarget()
		if target > b.atm() && !b.HoldsAir() {
			return fmt.Errorf("%s is too small or hot to hold air", b.Name)
		}
		// Tighter than the display tolerance in TerraformStatus: work
		// runs until the pressure is clamped exactly on the target.
		if math.Abs(target-b.atm()) < 1e-6 {
			return fmt.Errorf("the air of %s is at the target", b.Name)
		}
	case TerraformOxygenate:
		switch {
		case b.Composition == oxygenComp:
			return fmt.Errorf("%s already has oxygen", b.Name)
		case b.Atmosphere < AtmThin || b.Hydrosphere != HydroOceans:
			return fmt.Errorf("oxygenating needs at least a thin atmosphere and oceans")
		}
	case TerraformWater:
		if b.OceanCover >= maxOceanCover {
			return fmt.Errorf("%s has water enough", b.Name)
		}
	case TerraformShield:
		switch {
		case b.MagneticField:
			return fmt.Errorf("%s has its own magnetic field", b.Name)
		case w.Research.Known[TechRadioprotectiveGenes]:
			return fmt.Errorf("people's genes already protect them from radiation")
		}
	}
	return nil
}

// Temperatures without a habitability penalty, K.
const (
	comfortMin = 273
	comfortMax = 303
)

// TerraformStatus says in a word whether option o is needed at colony c's
// body: "needed" ("too thin" or "too thick" against the target pressure
// for the atmosphere), "done", "ok" (at its best, and it stays there without
// this option), "upkeep" (at its best only while this option keeps
// running), "no need" (it would only make things worse) or "n/a" (needed
// but cannot work here now).
func (w *World) TerraformStatus(c *Colony, o TerraformOption) string {
	b := &w.Bodies[c.Body]
	var t Terraform
	if b.Terraform != nil {
		t = *b.Terraform
	}
	upkeep := func(running bool) string {
		if running {
			return "upkeep"
		}
		return "ok"
	}
	var s string
	switch o {
	case TerraformGreenhouse, TerraformMirrors, TerraformShades:
		warms := terraformInfos[o].Rate > 0
		switch {
		case b.Temperature < comfortMin && warms, b.Temperature > comfortMax && !warms:
			s = "needed"
		case b.Temperature < comfortMin, b.Temperature > comfortMax:
			s = "no need"
		default:
			s = upkeep(warms && t.Warming >= 0.5 || !warms && t.Warming <= -0.5)
		}
	case TerraformAtmosphere:
		switch {
		case atTarget(c.atmTarget(), b.atm()):
			s = upkeep(b.atm() > 0 && b.airLeak() > 1e-4)
		case c.atmTarget() > b.atm():
			s = "too thin"
		default:
			s = "too thick"
		}
	case TerraformOxygenate:
		if b.Composition == oxygenComp {
			s = "done"
		} else {
			s = "needed"
		}
	case TerraformWater:
		switch {
		case b.OceanCover < 0.5:
			s = "needed"
		case b.OceanCover > 0.8:
			s = "no need"
		default:
			s = "ok"
		}
	case TerraformShield:
		switch {
		case b.MagneticField || b.atm() >= radiationAtm || w.Research.Known[TechRadioprotectiveGenes]:
			s = "no need"
		case t.Shield:
			s = "upkeep"
		default:
			s = "needed"
		}
	}
	if (s == "needed" || s == "too thin") && w.CanTerraform(c, o) != nil {
		s = "n/a"
	}
	return s
}

// TerraformStatusHelp explains the words of TerraformStatus.
const TerraformStatusHelp = "Status: needed (air: too thin or too thick for the target), ok (stays without it), upkeep (ok only while it runs), done, no need, n/a (cannot work here now)."

// atmTarget returns c's target pressure, atm.
func (c *Colony) atmTarget() float64 {
	if c.AtmTarget <= 0 {
		return DefaultAtmTarget
	}
	return c.AtmTarget
}

// TargetPressure returns colony c's target pressure for the atmosphere option, atm.
func (c *Colony) TargetPressure() float64 { return c.atmTarget() }

// atTarget reports whether atm is close enough to target to count as
// reached: within 1%. Habitability depends on log2(atm), so a 1% error
// costs 0.14 points, and the details panel shows only three significant
// figures, so a tighter cutoff only flags the slow air leak of a world
// that has long since arrived.
func atTarget(target, atm float64) bool {
	return math.Abs(target-atm) <= 0.01*max(target, atm)
}

// shieldNeed returns the terraformers a magnetic shield for b needs at
// full staff and power: one for an Earth-sized world, scaled by area.
func shieldNeed(b *Body) float64 {
	r := b.Radius / EarthRadius
	return r * r
}

// SetTerraformWeight sets how much of colony Colony's terraformers work on
// Option, as a weight against its other options (0 stops it).
type SetTerraformWeight struct {
	Colony ColonyID
	Option TerraformOption
	Weight float64
}

func (c SetTerraformWeight) apply(w *World) error {
	if c.Colony < 0 || int(c.Colony) >= len(w.Colonies) || w.Colonies[c.Colony].Owner != 0 {
		return fmt.Errorf("no colony %d of yours", c.Colony)
	}
	if c.Option >= NumTerraformOptions || c.Weight < 0 {
		return fmt.Errorf("bad terraforming weight %g for option %d", c.Weight, c.Option)
	}
	w.Colonies[c.Colony].Terraform[c.Option] = c.Weight
	return nil
}

// ShowTerraform shows or collapses colony Colony's terraforming section on F4.
type ShowTerraform struct {
	Colony ColonyID
	Show   bool
}

func (c ShowTerraform) apply(w *World) error {
	if c.Colony < 0 || int(c.Colony) >= len(w.Colonies) {
		return fmt.Errorf("no colony %d", c.Colony)
	}
	w.Colonies[c.Colony].HideTerraform = !c.Show
	return nil
}

// SetAtmTarget sets colony Colony's target pressure, atm (0 to MaxAtmTarget).
type SetAtmTarget struct {
	Colony ColonyID
	Atm    float64
}

func (c SetAtmTarget) apply(w *World) error {
	if c.Colony < 0 || int(c.Colony) >= len(w.Colonies) || w.Colonies[c.Colony].Owner != 0 {
		return fmt.Errorf("no colony %d of yours", c.Colony)
	}
	if c.Atm < 0 || c.Atm > MaxAtmTarget {
		return fmt.Errorf("target pressure %g atm is outside 0 to %g", c.Atm, MaxAtmTarget)
	}
	w.Colonies[c.Colony].AtmTarget = math.Max(c.Atm, 1e-9) // 0 would mean the default
	return nil
}

// terraformWork runs colony c's terraformers for a day at scale
// (terraformer count times staffing and power), shared by weight among the
// options that can work now. Goods short of what an option needs slow it
// down, as for recipes.
func (w *World) terraformWork(c *Colony, scale float64, reserve Stockpile) {
	if scale <= 0 {
		return
	}
	total := 0.0
	var active []TerraformOption
	for o := range NumTerraformOptions {
		if c.Terraform[o] > 0 && w.CanTerraform(c, o) == nil {
			active = append(active, o)
			total += c.Terraform[o]
		}
	}
	for _, o := range active {
		w.terraformOption(c, o, scale*c.Terraform[o]/total, reserve)
	}
}

// terraformOption runs option o at c for a day at scale.
func (w *World) terraformOption(c *Colony, o TerraformOption, scale float64, reserve Stockpile) {
	b := &w.Bodies[c.Body]
	info := &terraformInfos[o]
	target := c.atmTarget()
	inputs := info.Inputs
	if o == TerraformAtmosphere && target < b.atm() {
		inputs = nil // venting air costs nothing
	}
	s := 1.0
	for _, in := range inputs {
		if have := max(0, c.Stock[in.Resource]-reserve[in.Resource]); have < in.Tonnes*scale {
			s = min(s, have/(in.Tonnes*scale))
			c.Short[in.Resource] = true
		}
	}
	for _, in := range inputs {
		c.Consumed[in.Resource] += c.Stock.Take(in.Resource, in.Tonnes*scale*s)
	}
	t := b.startTerraform()
	area := EarthRadius / b.Radius
	d := info.Rate * w.Modifier(ModTerraforming) * scale * s * area * area / daysPerYear
	switch o {
	case TerraformGreenhouse, TerraformMirrors:
		t.Warming = min(t.Warming+d, maxWarming)
	case TerraformShades:
		t.Warming = max(t.Warming+d, -maxWarming)
	case TerraformAtmosphere:
		atm := b.atm()
		if target > atm {
			atm = min(atm+d, target)
			if b.Composition == "" {
				b.Composition = thickenedAirComp
			}
		} else {
			atm = max(atm-d, target)
		}
		b.Pressure = atm * StandardAtmosphere
	case TerraformOxygenate:
		if t.Oxygen = min(t.Oxygen+d, 1); t.Oxygen == 1 {
			b.Composition = oxygenComp
		}
	case TerraformWater:
		b.OceanCover = min(b.OceanCover+d, maxOceanCover)
	case TerraformShield:
		t.shieldWork += scale * s
	}
}

// startTerraform returns b's terraforming state, recording the body as it
// is on first use.
func (b *Body) startTerraform() *Terraform {
	if b.Terraform == nil {
		b.Terraform = &Terraform{
			Equilibrium:  b.Temperature - Greenhouse[b.Atmosphere],
			Temperature0: b.Temperature, Atmosphere0: b.Atmosphere,
			Composition0: b.Composition, Hydrosphere0: b.Hydrosphere,
		}
	}
	return b.Terraform
}

// terraformStep runs daily after production: quick warming fades, air
// leaks from small worlds, the projected field holds if it got enough
// work, and each terraformed body's temperature, water, habitability and
// native life follow its new state.
func (w *World) terraformStep() {
	for i := range w.Bodies {
		b := &w.Bodies[i]
		t := b.Terraform
		if t == nil {
			continue
		}
		t.Warming *= 1 - warmingFade/daysPerYear
		t.Shield, t.shieldWork = t.shieldWork >= shieldNeed(b)*(1-1e-9), 0
		b.Pressure *= 1 - b.airLeak()/daysPerYear
		b.Atmosphere = PressureClass(b.atm())
		b.Temperature = t.Equilibrium + Greenhouse[b.Atmosphere] + t.Warming
		liquid := b.Atmosphere >= AtmThin && b.Temperature >= 273 && b.Temperature <= 373
		switch {
		case b.Hydrosphere == HydroIce && liquid:
			b.Hydrosphere, b.OceanCover = HydroOceans, max(b.OceanCover, meltedCover)
		case b.Hydrosphere == HydroOceans && !liquid:
			b.Hydrosphere = HydroIce
		case b.Hydrosphere == HydroNone && b.OceanCover > 0:
			b.Hydrosphere = HydroIce
			if liquid {
				b.Hydrosphere = HydroOceans
			}
		}
		w.rateBody(b)
		if b.Biosphere >= Microbial && (math.Abs(b.Temperature-t.Temperature0) >= lifeKillWarming ||
			b.Atmosphere != t.Atmosphere0 || b.Composition != t.Composition0 || b.Hydrosphere != t.Hydrosphere0) {
			w.killBiosphere(BodyID(i), "was terraformed over")
		}
	}
}

// Greenhouse is the surface warming per atmosphere class, K.
var Greenhouse = [...]float64{
	AtmNone: 0, AtmTrace: 0, AtmThin: 5,
	AtmEarthlike: 33, AtmThick: 100, AtmCrushing: 400,
}

// PressureClass returns the atmosphere class for a surface pressure in atm.
func PressureClass(atm float64) Atmosphere {
	switch {
	case atm < 0.001:
		return AtmNone
	case atm < 0.01:
		return AtmTrace
	case atm < 0.5:
		return AtmThin
	case atm < 2:
		return AtmEarthlike
	case atm < 10:
		return AtmThick
	}
	return AtmCrushing
}

// Surface gravity people can live in for good, in Earth gravities. Outside
// it a world is for habitats only; inside it gravity strains health instead
// of lowering habitability (see gravityStrain).
const (
	MinGravity = 0.05 // g
	MaxGravity = 2.5  // g
)

// Habitability scores a body for humans, 0 to 100, from its kind, surface
// gravity (Earth gravities), temperature (K), pressure (atm), water, ocean
// cover (0 to 1), air and whether a magnetic field shields it. 70 or more:
// outdoors. 30 to 69: outdoors with breathing gear. Below 30: habitats only.
func Habitability(k BodyKind, g, temp, atm float64, hydro Hydrosphere, ocean float64, comp string, shielded bool) int {
	switch k {
	case KindSubNeptune, KindIceGiant, KindGasGiant:
		return 0
	}
	s := 100.0
	s -= 1.5 * math.Max(0, math.Abs(temp-288)-15)
	if atm > 0 {
		s -= 10 * math.Abs(math.Log2(atm))
	} else {
		s -= 60
	}
	if hydro == HydroOceans {
		s -= 20 * math.Max(0, math.Max(0.5-ocean, ocean-0.8)/0.5)
	} else {
		s -= 25
	}
	if !shielded && atm < radiationAtm {
		s -= radiationPenalty
	}
	if comp != oxygenComp {
		s = math.Min(s, 69)
	}
	if atm < 0.1 || atm > 5 || !(g >= MinGravity && g <= MaxGravity) {
		s = math.Min(s, 29)
	}
	return int(math.Round(math.Max(0, math.Min(s, 100))))
}

// Describe returns a short reference for option o: what it does, how fast,
// what it uses and its limits. Rates are per terraformer at full staff and
// power on an Earth-sized world; smaller worlds change faster.
func (o TerraformOption) Describe() string {
	info := &terraformInfos[o]
	var s string
	switch o {
	case TerraformGreenhouse:
		s = fmt.Sprintf("Warms %g K/year. Needs at least a thin atmosphere.", info.Rate)
	case TerraformMirrors:
		s = fmt.Sprintf("Warms %g K/year.", info.Rate)
	case TerraformShades:
		s = fmt.Sprintf("Cools %g K/year.", -info.Rate)
	case TerraformAtmosphere:
		s = fmt.Sprintf("Adds or removes %g atm/year toward the target pressure, then holds it. Adding needs a world that can hold air; removing is free. Permanent.", info.Rate)
	case TerraformOxygenate:
		s = fmt.Sprintf("Oxygenates the air, %g%%/year; at 100%% the air is breathable. Needs a thin atmosphere and oceans. Permanent.", 100*info.Rate)
	case TerraformWater:
		s = fmt.Sprintf("Adds %g%% ocean cover/year, up to %.0f%%. Permanent.", 100*info.Rate, 100*maxOceanCover)
	case TerraformShield:
		s = fmt.Sprintf("Projects a magnetic field against surface radiation while it runs. Needs 1 terraformer per Earth surface area. For worlds without a field and under %g atm.", radiationAtm)
	}
	if o.Quick() {
		s += fmt.Sprintf(" Up to %d K either way, all options together; fades %.0f%%/year without upkeep.", maxWarming, 100*warmingFade)
	}
	if o != TerraformShield {
		s += " Rates per terraformer, Earth-sized world."
	}
	if len(info.Inputs) > 0 {
		s += "\nUses per terraformer per day:"
		for i, in := range info.Inputs {
			if i > 0 {
				s += ","
			}
			s += fmt.Sprintf(" %g t %v", in.Tonnes, in.Resource)
		}
		s += "."
	}
	s += fmt.Sprintf("\nA change of %d K or more, or of air or water, kills native life.", lifeKillWarming)
	return strings.ReplaceAll(s, ". ", ".\n") // one sentence a line
}

// HabitabilityProblem is one thing that lowers a body's habitability.
type HabitabilityProblem struct {
	Text    string // what is wrong, with the value
	Penalty int    // points lost
	Cap     int    // or: the most habitability can be while this lasts
}

// HabitabilityProblems lists what keeps body b's habitability below 100,
// worst first, following Habitability.
func (w *World) HabitabilityProblems(b *Body) []HabitabilityProblem {
	switch b.Kind {
	case KindSubNeptune, KindIceGiant, KindGasGiant:
		return []HabitabilityProblem{{Text: "no solid surface", Penalty: 100}}
	}
	var ps []HabitabilityProblem
	add := func(pen float64, text string) {
		if p := int(math.Round(pen)); p > 0 {
			ps = append(ps, HabitabilityProblem{Text: text, Penalty: p})
		}
	}
	g, t, atm := b.Gravity(), b.Temperature, b.atm()
	if tp := 1.5 * math.Max(0, math.Abs(t-288)-15); t < 288 {
		add(tp, fmt.Sprintf("cold, %.0f K", t))
	} else {
		add(tp, fmt.Sprintf("hot, %.0f K", t))
	}
	switch {
	case atm <= 0:
		add(60, "no atmosphere")
	case atm < 1:
		add(10*math.Abs(math.Log2(atm)), fmt.Sprintf("thin air, %.2g atm", atm))
	default:
		add(10*math.Abs(math.Log2(atm)), fmt.Sprintf("thick air, %.2g atm", atm))
	}
	switch b.Hydrosphere {
	case HydroIce:
		add(25, "water only as ice")
	case HydroSubsurface:
		add(25, "water only under the surface")
	case HydroNone:
		add(25, "no water")
	default:
		if b.OceanCover < 0.5 {
			add(20*(0.5-b.OceanCover)/0.5, fmt.Sprintf("dry, %.0f%% ocean", 100*b.OceanCover))
		} else {
			add(20*(b.OceanCover-0.8)/0.5, fmt.Sprintf("wet, %.0f%% ocean", 100*b.OceanCover))
		}
	}
	if !w.shielded(b) && atm < radiationAtm {
		add(radiationPenalty, "radiation: no magnetic field")
	}
	slices.SortStableFunc(ps, func(a, b HabitabilityProblem) int { return b.Penalty - a.Penalty })
	// Caps go last: they bound the score whatever the penalties.
	if atm < 0.1 || atm > 5 {
		ps = append(ps, HabitabilityProblem{Text: "pressure not 0.1-5 atm", Cap: 29})
	}
	if !(g >= MinGravity && g <= MaxGravity) {
		ps = append(ps, HabitabilityProblem{Text: fmt.Sprintf("gravity %.2f g, not %g-%g g", g, MinGravity, MaxGravity), Cap: 29})
	}
	if b.Composition != oxygenComp {
		ps = append(ps, HabitabilityProblem{Text: "no breathable oxygen", Cap: 69})
	}
	return ps
}
