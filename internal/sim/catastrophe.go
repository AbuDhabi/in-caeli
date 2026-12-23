package sim

import "math"

// Accidents and natural disasters. See
// docs/design/politics.md#catastrophes-and-decay.

// Disasters is the difficulty setting for accidents and natural disasters.
// The zero value is normal, so old saves keep normal.
type Disasters uint8

const (
	DisastersNormal Disasters = iota
	DisastersRare
	DisastersFrequent

	NumDisasters
)

var disasterNames = [NumDisasters]string{"normal", "rare", "frequent"}
var disasterFactors = [NumDisasters]float64{1, 0.5, 2}

func (d Disasters) String() string { return disasterNames[d] }

// Yearly chances and effects.
const (
	accidentRisk      = 0.0002 // per running dangerous facility per year
	unstableRisk      = 2      // risk multiplier below 50 stability
	unstableBelow     = 50
	accidentMinor     = 0.95  // share of accidents that are minor
	accidentDevastate = 0.995 // share that are minor or devastating; the rest end the world
	accidentDeaths    = 1e5   // people killed by a minor accident

	impactChance    = 0.002 // per colony per year
	interceptEach   = 0.2   // chance one defense installation intercepts
	interceptMax    = 0.95
	impactDeaths    = 0.05 // share of people killed
	impactDamage    = 0.1  // share of each facility lost
	flareChance     = 0.02 // per red dwarf colony per year
	flareDamage     = 0.1  // share of power plants lost
	flareElectronic = 0.5  // share of the electronics stock lost
	volcanoChance   = 0.002
	volcanoYears    = 3
	volcanicFood    = 0.5 // farm output multiplier during a volcanic winter
)

// chance rolls a yearly chance in a monthly roll, scaled by the difficulty.
func (w *World) chance(perYear float64) bool {
	return w.rand().Float64() < perYear/12*disasterFactors[w.Disasters]
}

// catastropheStep runs monthly: accidents and natural disasters strike the
// player's colonies.
func (w *World) catastropheStep() {
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if c.Owner != 0 || c.Population() == 0 {
			continue
		}
		w.accidents(c)
		w.naturalDisasters(c)
	}
}

// accidents rolls the accident risk of each dangerous technology at c.
func (w *World) accidents(c *Colony) {
	if c.Uprising != nil {
		return // one catastrophe at a time
	}
	for _, d := range dangerous {
		n := c.running(d.Facility)
		if !w.Research.Known[d.Tech] || n == 0 {
			continue
		}
		risk := accidentRisk * n
		if c.Stability < unstableBelow {
			risk *= unstableRisk
		}
		if w.policyOn(PolicySafety) {
			risk *= safetyRisk
		}
		if !w.chance(risk) {
			continue
		}
		_, hit := c.countBoth(d.Facility)
		cause := Techs[d.Tech].Name
		switch x := w.rand().Float64(); {
		case x < accidentMinor:
			c.removeFacilities(hit, 1)
			c.shock(accidentDeaths)
			w.event(EventDisaster, c.ID, false, "%s: a %s accident destroyed a %v; %s dead", c.Name, cause, hit, formatPeople(accidentDeaths))
		case d.Machines > 0:
			w.startUprising(c, d.Tech, d.Facility, d.Machines, math.Pow(w.rand().Float64(), 2))
		case x < accidentDevastate:
			c.shock(c.Population() / 2)
			for j := range c.Facilities {
				c.Facilities[j].Count -= c.Facilities[j].Count / 2
			}
			w.event(EventDisaster, c.ID, false, "%s: a %s disaster killed half the people and wrecked half the facilities", c.Name, cause)
		default:
			w.endWorld(c, cause)
		}
		return
	}
}

// endWorld kills everyone at c and leaves its world dead.
func (w *World) endWorld(c *Colony, cause string) {
	c.kill(c.Population())
	c.Facilities, c.Queue, c.ShipQueue, c.Stock = nil, nil, nil, Stockpile{}
	b := &w.Bodies[c.Body]
	b.Habitability, b.Terraform = 0, nil
	w.event(EventDisaster, c.ID, false, "%s: a %s catastrophe ended all life on %s", c.Name, cause, b.Name)
	if b.Biosphere >= Microbial {
		w.killBiosphere(c.Body, "died with it")
	}
}

// naturalDisasters rolls impacts, flares and supervolcanoes at c.
func (w *World) naturalDisasters(c *Colony) {
	b := &w.Bodies[c.Body]
	if w.chance(impactChance) {
		defs := c.Count(Defense, 0) + fortressIntercept*c.Count(OrbitalFortress, 0)
		intercept := min(1-math.Pow(1-interceptEach, float64(defs)), interceptMax)
		if w.rand().Float64() < intercept {
			w.event(EventDisaster, c.ID, false, "%s: defenses intercepted an incoming impactor", c.Name)
		} else {
			c.kill(int64(impactDeaths * float64(c.Population())))
			for j := range c.Facilities {
				c.Facilities[j].Count -= int(impactDamage * float64(c.Facilities[j].Count))
			}
			w.event(EventDisaster, c.ID, false, "%s: an impact killed %.0f%% of the people", c.Name, 100*impactDeaths)
		}
	}
	if w.redDwarf(b.System) && w.chance(flareChance) {
		if b.Atmosphere >= AtmThick {
			w.event(EventDisaster, c.ID, false, "%s: a stellar flare; the thick air shielded the colony", c.Name)
		} else {
			t := NuclearPlant // the kind of plant the colony has most of
			for _, p := range powerPlants {
				if _, p = c.countBoth(p); c.Count(p, 0) > c.Count(t, 0) {
					t = p
				}
			}
			c.removeFacilities(t, max(1, int(flareDamage*float64(c.Count(t, 0)))))
			c.Stock[Electronics] *= 1 - flareElectronic
			w.event(EventDisaster, c.ID, false, "%s: a stellar flare burned out power plants and electronics", c.Name)
		}
	}
	if (b.Kind == KindRocky || b.Kind == KindSuperEarth) && w.chance(volcanoChance) {
		c.FoodCutUntil = w.Time + volcanoYears*Year
		w.event(EventDisaster, c.ID, false, "%s: a supervolcano erupted; harvests will be poor for %d years", c.Name, volcanoYears)
	}
}

// redDwarf reports whether system id's primary star is a red dwarf.
func (w *World) redDwarf(id SystemID) bool {
	if int(id) >= len(w.Systems) {
		return false
	}
	s := &w.Systems[id].Star
	return s.Stage == MainSequence && s.Class == ClassM
}

// kill removes up to n people from c, from each pop in proportion.
// shock kills n of colony c's people in an accident. Decadence falls in
// proportion to the share killed: by twice that share, so losing half the
// people shakes the survivors out of it entirely.
func (c *Colony) shock(n int64) {
	if total := c.Population(); total > 0 {
		c.Decadence *= max(0, 1-2*float64(min(n, total))/float64(total))
	}
	c.kill(n)
}

func (c *Colony) kill(n int64) {
	total := c.Population()
	if total == 0 || n <= 0 {
		return
	}
	n = min(n, total)
	for i := range c.Pops {
		c.Pops[i].Size -= int64(float64(c.Pops[i].Size) * float64(n) / float64(total))
	}
	if n == total {
		for i := range c.Pops {
			c.Pops[i].Size = 0
		}
	}
}

// removeFacilities removes up to n facilities of type t, any product.
func (c *Colony) removeFacilities(t FacilityType, n int) {
	for i := range c.Facilities {
		f := &c.Facilities[i]
		if f.Type == t && n > 0 {
			k := min(n, f.Count)
			f.Count -= k
			n -= k
		}
	}
}

// countType returns how many facilities of type t c has, any product.
func (c *Colony) countType(t FacilityType) int {
	n := 0
	for _, f := range c.Facilities {
		if f.Type == t {
			n += f.Count
		}
	}
	return n
}
