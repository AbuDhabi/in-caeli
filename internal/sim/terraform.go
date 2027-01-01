package sim

import (
	"cmp"
	"fmt"
	"math"
	"slices"
)

// Terraforming. See docs/design/terraforming.md#facilities.

// AirTarget is something about the air that an atmospheric processor changes
// toward a target.
type AirTarget uint8

const (
	AirPressure   AirTarget = iota // atm
	AirOxygen                      // share of Earth's
	AirGreenhouse                  // strength of the greenhouse effect; natural air has 1

	NumAirTargets
)

// AirTargetInfo describes a target.
type AirTargetInfo struct {
	Name     string
	Min, Max float64 // what the player can set
	Rate     float64 // change per unit of effort and year
}

// AirTargets is indexed by AirTarget.
var AirTargets = [NumAirTargets]AirTargetInfo{
	AirPressure:   {Name: "pressure", Max: 5, Rate: 0.0002},
	AirOxygen:     {Name: "oxygen", Max: 1, Rate: 0.0002},
	AirGreenhouse: {Name: "greenhouse", Min: 0.5, Max: 3, Rate: 0.0005},
}

func (t AirTarget) String() string { return AirTargets[t].Name }

// AirSetting is a colony's target for its world's air.
type AirSetting struct {
	Manual bool    // the player set Value; else automation picks it
	Value  float64 // in the target's unit
}

const (
	oxygenMinAtm    = 0.1    // atm, the least air that oxygen can be made in
	fieldLife       = 0.05   // share of the workers a magnetic field generator takes, at life support output 1
	terraformShare  = 0.2    // of the workers the needs leave over, that automatic targets give to terraforming
	autoProcessor   = 50e3   // workers that a deployed terraformer does without (human)
	atTarget        = 0.01   // share of a target that counts as reached for automatic allocation
	lifeKillWarming = 10     // K of change that kills native life
	daysPerYear     = 365.25 // for yearly rates
	breathableComp  = "N₂-O₂"
	thickenedComp   = "N₂-CO₂"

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

	fieldMinMass = 0.5 // Earth masses; lighter worlds have no lasting dynamo
)

// Terraform is a body's terraforming state. It is set when terraforming
// first changes the body.
type Terraform struct {
	Shield bool // a magnetic field generator ran today
	// The body as it was before terraforming, to tell when native life dies.
	Temperature0 float64 // K
	Atmosphere0  Atmosphere
	Oxygen0      int // oxygenClass
	Hydrosphere0 Hydrosphere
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

// Air returns the present value of what t changes about b.
func (b *Body) Air(t AirTarget) float64 {
	switch t {
	case AirPressure:
		return b.atm()
	case AirOxygen:
		return b.Oxygen
	}
	return 1 + b.Greenhouse
}

// setAir sets it.
func (b *Body) setAir(t AirTarget, v float64) {
	switch t {
	case AirPressure:
		if v > b.atm() && (b.Composition == "" || b.Composition == "CO₂") {
			b.Composition = thickenedComp
		}
		b.Pressure = v * StandardAtmosphere
	case AirOxygen:
		b.Oxygen = v
		switch {
		case v >= 0.5:
			b.Composition = breathableComp
		case b.Composition == breathableComp:
			b.Composition = thickenedComp
		}
	case AirGreenhouse:
		b.Greenhouse = v - 1
	}
}

// AirGoal returns the target for t that colony c's atmospheric processor
// works toward: that of the player, or what suits worldNeeds.
func (w *World) AirGoal(c *Colony, t AirTarget) float64 {
	return w.airGoal(c, &w.Bodies[c.Body], w.worldNeeds(c), t)
}

// airGoal returns the target for t at colony c with world b, for a species with
// needs n.
func (w *World) airGoal(c *Colony, b *Body, n Needs, t AirTarget) float64 {
	switch {
	case c.Air[t].Manual:
		return c.Air[t].Value
	case t == AirPressure:
		return min(n.Pressure, AirTargets[AirPressure].Max)
	case t == AirGreenhouse:
		return w.idealGreenhouse(b, n, w.airGoal(c, b, n, AirPressure))
	}
	return 1
}

// idealGreenhouse returns the greenhouse strength that brings b closest to the
// temperature that needs n name at a pressure of atm. While its water is frozen it is at least
// what melts the ice, which reflects sunlight; after that b stays warm with
// less.
func (w *World) idealGreenhouse(b *Body, n Needs, atm float64) float64 {
	air := greenhouseWarm * math.Pow(atm, greenhousePow)
	if air == 0 {
		return 1
	}
	light := w.Starlight(b.ID)
	g := (n.Temperature - EquilibriumTemperature(light, bareAlbedo)) / air
	if b.Water > 0 && b.frozen() {
		g = max(g, (freezing+1-EquilibriumTemperature(light, bareAlbedo+iceAlbedo*b.Water))/air)
	}
	return min(max(g, AirTargets[AirGreenhouse].Min), AirTargets[AirGreenhouse].Max)
}

// canChange reports why no processor can move b's air toward goal for t now,
// or nil.
func (b *Body) canChange(t AirTarget, goal float64) error {
	switch {
	case t == AirPressure && goal > b.atm() && !b.HoldsAir():
		return fmt.Errorf("%s is too small or hot to hold air", b.Name)
	case t == AirOxygen && b.atm() < oxygenMinAtm:
		return fmt.Errorf("oxygen needs at least %g atm of air", oxygenMinAtm)
	case t == AirGreenhouse && b.Pressure == 0:
		return fmt.Errorf("%s has no air", b.Name)
	}
	return nil
}

// CanChangeAir reports why colony c's processor cannot work on t now, or nil.
func (w *World) CanChangeAir(c *Colony, t AirTarget) error {
	return w.Bodies[c.Body].canChange(t, w.AirGoal(c, t))
}

// airWork returns the effort in years that t still takes at colony c.
func (w *World) airWork(c *Colony, t AirTarget) float64 {
	return math.Abs(w.AirGoal(c, t)-w.Bodies[c.Body].Air(t)) / AirTargets[t].Rate
}

// fieldOn reports whether colony c wants its magnetic field generator to run.
func (w *World) fieldOn(c *Colony) bool {
	return c.Has(FieldGenerator) && !c.FieldOff && !w.Bodies[c.Body].MagneticField
}

// fieldNeed returns the share of colony c's workers its magnetic field
// generator takes in life support, on top of what the people need.
func (w *World) fieldNeed(c *Colony) float64 {
	if !w.fieldOn(c) {
		return 0
	}
	return fieldLife / w.output(c, JobLifeSupport) // infinite where nothing works
}

// TerraformEffort returns the effort of colony c's atmospheric processor: the
// square root of the thousands of life support workers that neither the
// people nor the magnetic field need, over the world's area. A deployed
// terraformer works as if it had autoProcessor of them.
func (w *World) TerraformEffort(c *Colony) float64 {
	if !c.Has(Processor) || c.Owner != 0 {
		return 0
	}
	workers := autoProcessor
	if !c.Outpost {
		workers = max(0, c.Share[JobLifeSupport]-w.JobNeed(c, JobLifeSupport)-w.fieldNeed(c)) * w.Workers(c)
	}
	return math.Sqrt(workers/crowd) * w.Modifier(ModTerraforming) / w.Bodies[c.Body].area()
}

// AirRate returns how much t changes in a year at colony c at the present
// effort, toward its target: 0 if it is reached or out of reach.
func (w *World) AirRate(c *Colony, t AirTarget) float64 {
	n := 0
	for o := range NumAirTargets {
		if w.airNeedsWork(c, o) {
			n++
		} else if o == t {
			return 0
		}
	}
	rate := w.TerraformEffort(c) / float64(n) * AirTargets[t].Rate
	return math.Copysign(rate, w.AirGoal(c, t)-w.Bodies[c.Body].Air(t))
}

// TerraformYears returns how long colony c's processor needs for all its
// targets at the present effort, in years: infinite without a surplus. What
// waits for thicker air counts if the air is getting thicker.
func (w *World) TerraformYears(c *Colony) float64 {
	thickens := w.CanChangeAir(c, AirPressure) == nil && w.AirGoal(c, AirPressure) >= oxygenMinAtm
	work := 0.0
	for t := range NumAirTargets {
		if w.CanChangeAir(c, t) == nil || t != AirPressure && thickens {
			work += w.airWork(c, t)
		}
	}
	if work == 0 {
		return 0
	}
	return work / w.TerraformEffort(c)
}

// airNeedsWork reports whether t is clearly off its target at colony c, and
// a processor can change it. What leaks away from a small world after its
// target was reached does not count.
func (w *World) airNeedsWork(c *Colony, t AirTarget) bool {
	goal, now := w.AirGoal(c, t), w.Bodies[c.Body].Air(t)
	return math.Abs(goal-now) > atTarget*max(goal, now) && w.CanChangeAir(c, t) == nil
}

// Terraforming reports whether colony c's processor has work worth workers.
func (w *World) Terraforming(c *Colony) bool {
	for t := range NumAirTargets {
		if c.Has(Processor) && w.airNeedsWork(c, t) {
			return true
		}
	}
	return false
}

// HabitabilityAtTargets returns the habitability of colony c's world for its
// people once
// its air is at the targets, with the water and magnetic field of today.
func (w *World) HabitabilityAtTargets(c *Colony) int {
	b := w.atTargets(c, w.worldNeeds(c))
	cond := w.conditions(&b, w.speciesNeeds(c.Species))
	return cond.Habitability()
}

// atTargets returns the world of colony c as it will be then, with automatic
// targets for a species with needs n.
func (w *World) atTargets(c *Colony, n Needs) Body {
	b := w.Bodies[c.Body]
	for range 2 { // the greenhouse target changes when the ice melts
		for t := range NumAirTargets {
			if goal := w.airGoal(c, &b, n, t); b.canChange(t, goal) == nil {
				b.setAir(t, goal)
			}
		}
		w.updateClimate(&b)
	}
	return b
}

// Improvable reports whether an atmospheric processor could raise the
// habitability of body id for humans above 0 with some targets that a player can set. What
// water and a magnetic field would add makes no difference to that.
func (w *World) Improvable(id BodyID) bool { return w.improvable(id, Humans) }

// improvable is Improvable for a species with needs n.
func (w *World) improvable(id BodyID, n Needs) bool {
	b, ok := w.mildest(id, n)
	c := w.conditions(&b, n)
	return ok && c.Habitability() > 0
}

// mildest returns body id as an atmospheric processor would bring it closest to
// the ideal temperature with air that a species with needs n can live in, or
// false if it cannot have such air.
func (w *World) mildest(id BodyID, n Needs) (best Body, ok bool) {
	b := w.Bodies[id]
	if !b.Kind.IsSolid() {
		return b, false
	}
	// Most worlds fail for their gravity, or for air that they cannot hold.
	if b.Pressure = min(b.Pressure, n.Pressure*StandardAtmosphere); b.HoldsAir() {
		b.Pressure = n.Pressure * StandardAtmosphere
	}
	if c := w.conditions(&b, n); len(c.Gates) > 0 {
		return b, false
	}
	// With the best greenhouse strength for each, these pressures cover all
	// the warming there can be.
	for _, atm := range []float64{1, 5, 0.101} {
		c := Colony{Body: id}
		c.Air[AirPressure] = AirSetting{Manual: true, Value: min(atm*n.Pressure, AirTargets[AirPressure].Max)}
		if b := w.atTargets(&c, n); !ok || math.Abs(b.Temperature-n.Temperature) < math.Abs(best.Temperature-n.Temperature) {
			best, ok = b, true
		}
		if warmth(best.Temperature, n.Temperature) == 1 {
			break
		}
	}
	return best, true
}

// CometsNeeded returns how many comets bring b's water to the best range.
func CometsNeeded(b *Body) int {
	return int(math.Ceil(max(0, enoughWater-b.Water) * b.area() / cometWater))
}

// SetAirTarget sets colony Colony's target for Target to Value, or gives it
// back to automation.
type SetAirTarget struct {
	Colony ColonyID
	Target AirTarget
	Auto   bool
	Value  float64 // in the target's unit; ignored with Auto
}

func (c SetAirTarget) apply(w *World) error {
	col, err := w.colony(c.Colony)
	if err != nil {
		return err
	}
	if c.Target >= NumAirTargets {
		return fmt.Errorf("unknown terraforming target %d", c.Target)
	}
	if c.Auto {
		col.Air[c.Target] = AirSetting{}
		return nil
	}
	if info := AirTargets[c.Target]; !(c.Value >= info.Min && c.Value <= info.Max) {
		return fmt.Errorf("target %s %g is outside %g to %g", info.Name, c.Value, info.Min, info.Max)
	}
	col.Air[c.Target] = AirSetting{Manual: true, Value: c.Value}
	return nil
}

// SetField switches colony Colony's magnetic field generator on or off.
type SetField struct {
	Colony ColonyID
	On     bool
}

func (c SetField) apply(w *World) error {
	col, err := w.colony(c.Colony)
	if err != nil {
		return err
	}
	if !col.Has(FieldGenerator) {
		return fmt.Errorf("%s has no magnetic field generator", col.Name)
	}
	col.FieldOff = !c.On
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
	col := &w.Colonies[c.Colony]
	col.HideTerraform = !c.Show
	if col.Silent != nil {
		col.Silent.Known.HideTerraform = !c.Show
	}
	return nil
}

// terraformWork runs colony c's atmospheric processor for a day. Its effort
// is split evenly over the targets not reached yet; what one of them does not
// need goes to the others.
func (w *World) terraformWork(c *Colony) {
	effort := w.TerraformEffort(c) / daysPerYear
	if effort <= 0 {
		return
	}
	type job struct {
		t          AirTarget
		goal, work float64
	}
	var jobs []job
	for t := range NumAirTargets {
		if work := w.airWork(c, t); work > 0 && w.CanChangeAir(c, t) == nil {
			jobs = append(jobs, job{t, w.AirGoal(c, t), work})
		}
	}
	if len(jobs) == 0 {
		return
	}
	b := &w.Bodies[c.Body]
	b.startTerraform()
	slices.SortStableFunc(jobs, func(a, b job) int { return cmp.Compare(a.work, b.work) })
	for i, j := range jobs {
		e := effort / float64(len(jobs)-i)
		if e >= j.work {
			b.setAir(j.t, j.goal)
			effort -= j.work
			continue
		}
		b.setAir(j.t, b.Air(j.t)+math.Copysign(e*AirTargets[j.t].Rate, j.goal-b.Air(j.t)))
		effort -= e
	}
}

// startTerraform returns b's terraforming state, recording the body as it
// is on first use.
func (b *Body) startTerraform() *Terraform {
	if b.Terraform == nil {
		b.Terraform = &Terraform{
			Temperature0: b.Temperature, Atmosphere0: b.Atmosphere,
			Oxygen0: b.oxygenClass(), Hydrosphere0: b.Hydrosphere,
		}
	}
	return b.Terraform
}

// terraformStep runs daily after production: magnetic field generators run
// where life support covers the people and them, air leaks from small
// worlds, and each terraformed body's temperature, water, habitability and
// native life follow its new state.
func (w *World) terraformStep() {
	field := map[BodyID]bool{}
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if w.fieldOn(c) && c.Population() > 0 && c.Share[JobLifeSupport] >= w.JobNeed(c, JobLifeSupport)+w.fieldNeed(c) {
			field[c.Body] = true
			w.Bodies[c.Body].startTerraform()
		}
	}
	for i := range w.Bodies {
		b := &w.Bodies[i]
		t := b.Terraform
		if t == nil {
			continue
		}
		t.Shield = field[BodyID(i)]
		b.Pressure *= 1 - b.airLeak()/daysPerYear
		w.updateClimate(b)
		w.rateBody(b)
		if b.Biosphere >= Microbial && b.changed() {
			w.killBiosphere(BodyID(i), "was terraformed over")
			w.outrage(biosphereKilled)
		}
	}
}

// changed reports whether terraforming has changed b too much for its native
// life. Water brought to a dry world does it no harm.
func (b *Body) changed() bool {
	t := b.Terraform
	return math.Abs(b.Temperature-t.Temperature0) >= lifeKillWarming ||
		b.Atmosphere != t.Atmosphere0 || b.oxygenClass() != t.Oxygen0 ||
		t.Hydrosphere0 != HydroNone && (b.Hydrosphere == HydroOceans) != (t.Hydrosphere0 == HydroOceans)
}

// oxygenClass returns how b's oxygen is to breathe: 0 for none to speak of,
// 1 for too little, 2 for enough, 3 for toxic.
func (b *Body) oxygenClass() int {
	o, n := earthOxygen*b.Oxygen*b.atm(), 0
	for _, limit := range []float64{oxygenNone, oxygenEnough, oxygenToxic} {
		if o >= limit {
			n++
		}
	}
	return n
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
