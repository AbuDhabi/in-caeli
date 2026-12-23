package sim

import (
	"math"
	"slices"
)

// Power plant figures. See docs/design/economy.md#power-plants.
const (
	// FissionFuel is the fissiles a nuclear plant burns per day at full
	// output, t: a light-water reactor takes about 160 t of natural
	// uranium per GW-year. Fusion plants burn deuterium and lithium in
	// amounts too small to track.
	FissionFuel = 160.0 / 365
	airDimming  = 0.5  // optical depth of sunlight per atm of surface pressure
	earthOcean  = 0.71 // Earth's ocean cover, where renewable plants are rated
)

// Starlight returns the starlight at body id relative to Earth's: the
// star's luminosity over the square of the distance, both in solar units.
// A moon takes its planet's distance; a body without a star (or a ship
// between the stars, NoBody) has none.
func (w *World) Starlight(id BodyID) float64 {
	if id < 0 || int(id) >= len(w.Bodies) {
		return 0 // between the stars
	}
	b := &w.Bodies[id]
	for b.Parent != NoBody && w.Bodies[b.Parent].Kind != KindStar {
		b = &w.Bodies[b.Parent]
	}
	if b.Parent == NoBody || b.Orbit.A == 0 {
		return 0
	}
	star := &w.Bodies[b.Parent]
	if star.Star == nil {
		return 0
	}
	d := b.Orbit.A / AU
	return star.Star.Luminosity / SolarLuminosity / (d * d)
}

// PlantOutput returns what one power plant of type t at full staff makes on
// body id, MW, before technology. Nuclear plants make their rating
// anywhere. Solar plants are rated for Earth's surface; they scale with
// starlight and the share an atmosphere lets through. Renewable plants
// (wind and hydro) need at least a thin atmosphere; half the rating comes
// from wind, growing with pressure up to 1 atm, and half from hydro,
// growing with ocean cover.
func (w *World) PlantOutput(t FacilityType, id BodyID) float64 {
	b := &w.Bodies[id]
	rated := Facilities[t].Output
	switch t.manned() {
	case SolarPlant:
		return rated * w.Starlight(id) * math.Exp(-airDimming*(b.atm()-1))
	case RenewablePlant:
		if PressureClass(b.atm()) < AtmThin {
			return 0
		}
		ocean := 0.0
		if b.Hydrosphere == HydroOceans {
			ocean = b.OceanCover
		}
		return rated * (0.5*min(b.atm(), 1) + 0.5*ocean/earthOcean)
	}
	return rated
}

// fusion reports whether nuclear plants run on fusion and need no fissiles.
func (w *World) fusion() bool { return w.Research.Known[TechFusionReactor] }

// plantModifier returns the technology multiplier of power plants of type t.
func (w *World) plantModifier(t FacilityType) float64 {
	m := w.Modifier(ModPower)
	switch t.manned() {
	case SolarPlant:
		m += w.Modifier(ModSolar) - 1
	case NuclearPlant, CompactNuclearPlant:
		m += w.Modifier(ModNuclear) - 1
	}
	return m
}

// powerCapacity returns what colony c's power plants make at full staff
// today, MW, with technology: nuclear plants only as far as the fissiles
// in stock fuel them. nuclear is the nuclear part of it.
func (w *World) powerCapacity(c *Colony) (total, nuclear float64) { return w.powerMade(c, false) }

// powerMade returns the same as powerCapacity, or with staffed, what the
// plants make at their present staff.
func (w *World) powerMade(c *Colony, staffed bool) (total, nuclear float64) {
	full := 0.0 // nuclear MW at full staff
	for _, f := range c.Facilities {
		if !f.Type.IsPower() {
			continue
		}
		mw := w.PlantOutput(f.Type, c.Body) * float64(f.Count) * w.plantModifier(f.Type)
		isNuclear := f.Type.manned() == NuclearPlant || f.Type == CompactNuclearPlant
		if isNuclear {
			full += mw
		}
		if staffed {
			mw *= f.Staffed
		}
		if isNuclear {
			nuclear += mw
		} else {
			total += mw
		}
	}
	if fuel := c.Stock[Fissiles] / FissionFuel * PowerOutput; !w.fusion() && full > fuel {
		nuclear *= fuel / full
	}
	return total + nuclear, nuclear
}

// bestPlant returns the power plant automation builds at colony c: a
// renewable plant, else a solar plant, where it makes at least half what a
// nuclear plant makes, all with technology; else a nuclear plant.
func (w *World) bestPlant(c *Colony) FacilityType {
	output := func(t FacilityType) float64 { return w.PlantOutput(t, c.Body) * w.plantModifier(t) }
	for _, t := range powerPlants {
		if t == NuclearPlant || output(t) >= 0.5*output(NuclearPlant) {
			return t
		}
	}
	return NuclearPlant
}

// burnFission takes the fissiles colony c's nuclear plants burn today, of
// nuclear MW they can supply: they follow the load, so they burn only for
// the demand that solar and renewable plants leave. Before fusion, plants
// short of fuel make fissiles a shortage.
func (w *World) burnFission(c *Colony, nuclear float64) {
	n := float64(c.Count(NuclearPlant, 0)) + float64(c.Count(CompactNuclearPlant, 0))/CompactScale + float64(c.Count(AutomatedNuclearPlant, 0))*automatedOutput
	if n == 0 || w.fusion() {
		return
	}
	used := max(0, min(nuclear, c.PowerDemand-(c.PowerSupply-nuclear)))
	c.Consumed[Fissiles] += c.Stock.Take(Fissiles, used/PowerOutput*FissionFuel)
	if c.Stock[Fissiles] < FissionFuel*n {
		c.Short[Fissiles] = true
	}
}

// ShipPower returns the share of its power use that ship s's reactors and
// solar arrays cover where it is, 0 to 1. Its instruments, skimmers,
// refineries and weapons work at that share.
func (w *World) ShipPower(s *Ship) float64 {
	st := &s.Stats
	if st.PowerUse == 0 {
		return 1
	}
	return min(1, (st.Reactor+st.Solar*w.Starlight(s.Body))/st.PowerUse)
}

// fitPower adds the best known reactor until the class's power covers its
// use: better components may need more of it.
func (w *World) fitPower(c *ShipClass) {
	r := CompFissionReactor
	if w.ComponentAvailable(CompFusionReactor) {
		r = CompFusionReactor
	}
	for st := c.Stats(); st.Reactor+st.Solar < st.PowerUse; st = c.Stats() {
		if i := slices.IndexFunc(c.Parts, func(p Part) bool { return p.Component == r }); i >= 0 {
			c.Parts[i].Count++
		} else {
			c.Parts = append(c.Parts, Part{r, 1})
		}
	}
}

// migratePower updates a save from before power plant kinds and ship
// power: plants become nuclear plants with a year of fuel, starting
// classes take their new parts, other classes get reactors, and ships take
// their class's power numbers (their mass stays as built).
func (w *World) migratePower() {
	for i := range w.Colonies {
		c := &w.Colonies[i]
		c.Stock.Add(Fissiles, float64(c.Count(NuclearPlant, 0))*kitFuelDays*FissionFuel)
	}
	start := StartingClasses()
	for i := range w.Classes {
		cl := &w.Classes[i]
		if j := slices.IndexFunc(start, func(s ShipClass) bool { return s.Name == cl.Name }); j >= 0 {
			cl.Parts = start[j].Parts
		}
		w.fitPower(cl)
	}
	for i := range w.Ships {
		s := &w.Ships[i]
		if j := w.ClassIndex(s.Class); j >= 0 {
			st := w.Classes[j].Stats()
			s.Stats.PowerUse, s.Stats.Reactor, s.Stats.Solar = st.PowerUse, st.Reactor, st.Solar
		}
	}
	w.PowerTypes = true
}

// migrateCompactKits updates a save from before compact colony kits: the
// starting colony ships take their bulk tanks, so they can lift the heavier
// colony module. Ships already built keep their stats, and colonies keep
// their facilities.
func (w *World) migrateCompactKits() {
	start := StartingClasses()
	for i := range w.Classes {
		cl := &w.Classes[i]
		j := slices.IndexFunc(start, func(s ShipClass) bool { return s.Name == cl.Name })
		if j >= 0 && slices.ContainsFunc(start[j].Parts, func(p Part) bool { return p.Component == CompBulkTank }) {
			cl.Parts = start[j].Parts
		}
	}
	w.CompactKits = true
}
