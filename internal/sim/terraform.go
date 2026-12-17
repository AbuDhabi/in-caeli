package sim

import (
	"fmt"
	"math"
	"slices"
)

// Terraforming. See docs/design/galaxy.md#terraforming.

// TerraformOption is what a colony's terraformers do.
type TerraformOption uint8

const (
	TerraformNone TerraformOption = iota
	TerraformGreenhouse
	TerraformMirrors
	TerraformShades
	TerraformThicken
	TerraformThin
	TerraformOxygenate
	TerraformWater

	NumTerraformOptions
)

// terraformInfo describes an option. Rate is per terraformer per year at
// full staff and power on an Earth-sized world: K for quick options, atm
// for the atmosphere, share for oxygen and ocean cover.
type terraformInfo struct {
	Name   string
	Quick  bool
	Rate   float64
	Inputs []Amount // t per terraformer per day
}

var terraformInfos = [NumTerraformOptions]terraformInfo{
	TerraformNone:       {Name: "none"},
	TerraformGreenhouse: {Name: "greenhouse gases", Quick: true, Rate: 1, Inputs: []Amount{{Volatiles, 50}}},
	TerraformMirrors:    {Name: "orbital mirrors", Quick: true, Rate: 1, Inputs: []Amount{{Alloys, 5}, {Components, 2}}},
	TerraformShades:     {Name: "orbital shades", Quick: true, Rate: -1, Inputs: []Amount{{Alloys, 5}, {Components, 2}}},
	TerraformThicken:    {Name: "thicken atmosphere", Rate: 0.01, Inputs: []Amount{{Volatiles, 500}}},
	TerraformThin:       {Name: "thin atmosphere", Rate: -0.01},
	TerraformOxygenate:  {Name: "oxygenate", Rate: 0.0005, Inputs: []Amount{{Food, 10}}},
	TerraformWater:      {Name: "import water", Rate: 0.001, Inputs: []Amount{{Propellant, 20}}},
}

func (o TerraformOption) String() string { return terraformInfos[o].Name }

// Quick reports whether o is a quick option, whose change fades without
// upkeep.
func (o TerraformOption) Quick() bool { return terraformInfos[o].Quick }

// Limits and constants of terraforming.
const (
	maxWarming       = 60     // K, either way
	warmingFade      = 0.1    // share of quick warming lost per year
	maxThickAtm      = 3      // atm; thickening stops here
	minThinAtm       = 1      // atm; thinning stops here
	minThickenG      = 0.1    // Earth gravities; lighter worlds cannot hold more air
	maxOceanCover    = 0.9    // importing water stops here
	meltedCover      = 0.3    // ocean cover of melted ice, at least
	lifeKillWarming  = 10     // K of change that kills native life
	daysPerYear      = 365.25 // for yearly rates
	oxygenComp       = "N₂-O₂"
	thickenedAirComp = "N₂-CO₂"
)

// Terraform is a body's terraforming state. It is set when terraforming
// first changes the body.
type Terraform struct {
	Warming     float64 // K from quick options
	Oxygen      float64 // share of oxygenation done, 0 to 1
	Equilibrium float64 // K, temperature without greenhouse warming or quick warming
	// The body as it was before terraforming, to tell when native life dies.
	Temperature0 float64 // K
	Atmosphere0  Atmosphere
	Composition0 string
	Hydrosphere0 Hydrosphere
}

// Terraformable reports whether terraformers can work on body b.
func Terraformable(b *Body) bool {
	switch b.Kind {
	case KindRocky, KindSuperEarth, KindDwarfPlanet:
		return true
	}
	return false
}

// Gravity returns b's surface gravity in Earth gravities.
func (b *Body) Gravity() float64 {
	r := b.Radius / EarthRadius
	return b.Mass / EarthMass / (r * r)
}

// atm returns b's surface pressure in atm.
func (b *Body) atm() float64 { return b.Pressure / StandardAtmosphere }

// CanTerraform reports why colony c cannot use option o, or nil.
func (w *World) CanTerraform(c *Colony, o TerraformOption) error {
	b := &w.Bodies[c.Body]
	switch {
	case o >= NumTerraformOptions:
		return fmt.Errorf("unknown terraforming option %d", o)
	case o == TerraformNone:
		return nil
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
	case TerraformThicken:
		if b.Gravity() < minThickenG {
			return fmt.Errorf("%s is too light to hold more air", b.Name)
		}
		if b.atm() >= maxThickAtm {
			return fmt.Errorf("the air of %s is thick enough", b.Name)
		}
	case TerraformThin:
		if b.atm() <= minThinAtm {
			return fmt.Errorf("the air of %s is thin enough", b.Name)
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
	}
	return nil
}

// NextTerraform returns the option after colony c's current one that c can
// use, wrapping to none.
func (w *World) NextTerraform(c *Colony) TerraformOption {
	for o := c.Terraform + 1; o < NumTerraformOptions; o++ {
		if w.CanTerraform(c, o) == nil {
			return o
		}
	}
	return TerraformNone
}

// SetTerraform picks what colony c's terraformers do.
type SetTerraform struct {
	Colony ColonyID
	Option TerraformOption
}

func (c SetTerraform) apply(w *World) error {
	if c.Colony < 0 || int(c.Colony) >= len(w.Colonies) || w.Colonies[c.Colony].Owner != 0 {
		return fmt.Errorf("no colony %d of yours", c.Colony)
	}
	col := &w.Colonies[c.Colony]
	if err := w.CanTerraform(col, c.Option); err != nil {
		return err
	}
	col.Terraform = c.Option
	return nil
}

// terraformWork runs colony c's terraformers for a day at scale (terraformer
// count times staffing and power). Goods short of what they need slow them
// down, as for recipes.
func (w *World) terraformWork(c *Colony, scale float64, reserve Stockpile) {
	o := c.Terraform
	if o == TerraformNone || scale <= 0 || w.CanTerraform(c, o) != nil {
		return
	}
	info := &terraformInfos[o]
	s := 1.0
	for _, in := range info.Inputs {
		if have := max(0, c.Stock[in.Resource]-reserve[in.Resource]); have < in.Tonnes*scale {
			s = min(s, have/(in.Tonnes*scale))
			c.Short[in.Resource] = true
		}
	}
	for _, in := range info.Inputs {
		c.Consumed[in.Resource] += c.Stock.Take(in.Resource, in.Tonnes*scale*s)
	}
	b := &w.Bodies[c.Body]
	t := b.startTerraform()
	area := EarthRadius / b.Radius
	d := info.Rate * scale * s * area * area / daysPerYear
	switch o {
	case TerraformGreenhouse, TerraformMirrors:
		t.Warming = min(t.Warming+d, maxWarming)
	case TerraformShades:
		t.Warming = max(t.Warming+d, -maxWarming)
	case TerraformThicken:
		b.Pressure = min(b.atm()+d, maxThickAtm) * StandardAtmosphere
		if b.Composition == "" {
			b.Composition = thickenedAirComp
		}
	case TerraformThin:
		b.Pressure = max(b.atm()+d, minThinAtm) * StandardAtmosphere
	case TerraformOxygenate:
		if t.Oxygen = min(t.Oxygen+d, 1); t.Oxygen == 1 {
			b.Composition = oxygenComp
		}
	case TerraformWater:
		b.OceanCover = min(b.OceanCover+d, maxOceanCover)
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

// terraformStep runs daily after production: quick warming fades, and each
// terraformed body's temperature, water, habitability and native life
// follow its new state.
func (w *World) terraformStep() {
	for i := range w.Bodies {
		b := &w.Bodies[i]
		t := b.Terraform
		if t == nil {
			continue
		}
		t.Warming *= 1 - warmingFade/daysPerYear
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
		ocean := 0.0
		if b.Hydrosphere == HydroOceans {
			ocean = b.OceanCover
		}
		b.Habitability = Habitability(b.Kind, b.Gravity(), b.Temperature, b.atm(), b.Hydrosphere, ocean, b.Composition)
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

// Habitability scores a body for humans, 0 to 100, from its kind, surface
// gravity (Earth gravities), temperature (K), pressure (atm), water, ocean
// cover (0 to 1) and air. 70 or more: outdoors. 30 to 69: breathing gear or
// sealed towns. Below 30: habitats only.
func Habitability(k BodyKind, g, temp, atm float64, hydro Hydrosphere, ocean float64, comp string) int {
	switch k {
	case KindSubNeptune, KindIceGiant, KindGasGiant:
		return 0
	}
	s := 100.0
	s -= 20 * math.Abs(math.Log2(g))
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
	if comp != oxygenComp {
		s = math.Min(s, 69)
	}
	if atm < 0.1 || atm > 5 {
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
	case TerraformNone:
		return "Terraformers idle. Click for the next option this world allows."
	case TerraformGreenhouse:
		s = fmt.Sprintf("Warms %g K/year. Needs at least a thin atmosphere.", info.Rate)
	case TerraformMirrors:
		s = fmt.Sprintf("Warms %g K/year.", info.Rate)
	case TerraformShades:
		s = fmt.Sprintf("Cools %g K/year.", -info.Rate)
	case TerraformThicken:
		s = fmt.Sprintf("Adds %g atm/year, up to %d atm. Needs %g g or more.", info.Rate, maxThickAtm, minThickenG)
	case TerraformThin:
		s = fmt.Sprintf("Removes %g atm/year, down to %d atm.", -info.Rate, minThinAtm)
	case TerraformOxygenate:
		s = fmt.Sprintf("Oxygenates the air, %g%%/year; at 100%% the air is breathable. Needs a thin atmosphere and oceans. Permanent.", 100*info.Rate)
	case TerraformWater:
		s = fmt.Sprintf("Adds %g%% ocean cover/year, up to %.0f%%. Permanent.", 100*info.Rate, 100*maxOceanCover)
	}
	if o.Quick() {
		s += fmt.Sprintf(" Up to %d K either way; fades %.0f%%/year without upkeep.", maxWarming, 100*warmingFade)
	} else if o == TerraformThicken || o == TerraformThin {
		s += " Permanent."
	}
	s += " Rates per terraformer, Earth-sized world."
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
	return s + fmt.Sprintf("\nA change of %d K or more, or of air or water, kills native life.", lifeKillWarming)
}

// HabitabilityProblem is one thing that lowers a body's habitability.
type HabitabilityProblem struct {
	Text    string            // what is wrong, with the value
	Penalty int               // points lost
	Cap     int               // or: the most habitability can be while this lasts
	Fixes   []TerraformOption // options that work on it, if terraformers can work here
}

// HabitabilityProblems lists what keeps body b's habitability below 100,
// worst first, following Habitability.
func HabitabilityProblems(b *Body) []HabitabilityProblem {
	switch b.Kind {
	case KindSubNeptune, KindIceGiant, KindGasGiant:
		return []HabitabilityProblem{{Text: "no solid surface", Penalty: 100}}
	}
	var ps []HabitabilityProblem
	problem := func(p HabitabilityProblem) {
		if !Terraformable(b) {
			p.Fixes = nil
		}
		ps = append(ps, p)
	}
	add := func(pen float64, text string, fixes ...TerraformOption) {
		if p := int(math.Round(pen)); p > 0 {
			problem(HabitabilityProblem{Text: text, Penalty: p, Fixes: fixes})
		}
	}
	g, t, atm := b.Gravity(), b.Temperature, b.atm()
	add(20*math.Abs(math.Log2(g)), fmt.Sprintf("gravity %.2f g", g))
	warm := []TerraformOption{TerraformMirrors}
	if b.Atmosphere >= AtmThin {
		warm = []TerraformOption{TerraformGreenhouse, TerraformMirrors}
	}
	switch tp := 1.5 * math.Max(0, math.Abs(t-288)-15); {
	case t < 288:
		add(tp, fmt.Sprintf("cold, %.0f K", t), warm...)
	case atm > minThinAtm:
		add(tp, fmt.Sprintf("hot, %.0f K", t), TerraformShades, TerraformThin)
	default:
		add(tp, fmt.Sprintf("hot, %.0f K", t), TerraformShades)
	}
	thicken := []TerraformOption{TerraformThicken}
	if g < minThickenG {
		thicken = nil
	}
	switch {
	case atm <= 0:
		add(60, "no atmosphere", thicken...)
	case atm < 1:
		add(10*math.Abs(math.Log2(atm)), fmt.Sprintf("thin air, %.2g atm", atm), thicken...)
	default:
		add(10*math.Abs(math.Log2(atm)), fmt.Sprintf("thick air, %.2g atm", atm), TerraformThin)
	}
	switch {
	case b.Hydrosphere == HydroIce && b.Atmosphere < AtmThin:
		add(25, "water only as ice", append(thicken, warm...)...) // liquid water needs air
	case b.Hydrosphere == HydroIce:
		add(25, "water only as ice", warm...)
	case b.Hydrosphere == HydroSubsurface:
		add(25, "water only under the surface")
	case b.Hydrosphere == HydroNone:
		add(25, "no water", TerraformWater)
	case b.OceanCover < 0.5:
		add(20*(0.5-b.OceanCover)/0.5, fmt.Sprintf("dry, %.0f%% ocean", 100*b.OceanCover), TerraformWater)
	default:
		add(20*(b.OceanCover-0.8)/0.5, fmt.Sprintf("wet, %.0f%% ocean", 100*b.OceanCover))
	}
	slices.SortStableFunc(ps, func(a, b HabitabilityProblem) int { return b.Penalty - a.Penalty })
	// Caps go last: they bound the score whatever the penalties.
	if atm < 0.1 || atm > 5 {
		fix := thicken
		if atm > 5 {
			fix = []TerraformOption{TerraformThin}
		}
		problem(HabitabilityProblem{Text: "pressure not 0.1-5 atm", Cap: 29, Fixes: fix})
	}
	if b.Composition != oxygenComp {
		problem(HabitabilityProblem{Text: "no breathable oxygen", Cap: 69, Fixes: []TerraformOption{TerraformOxygenate}})
	}
	return ps
}
