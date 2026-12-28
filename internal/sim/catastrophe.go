package sim

import "math"

// Accidents and natural disasters. See
// docs/design/politics.md#catastrophes-and-decay.

// Disasters is the difficulty setting for accidents and natural disasters. The
// zero value is normal.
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
	accidentRisk      = 0.002 // of antimatter per colony of accidentPeople a year
	accidentPeople    = 1e7
	unstableRisk      = 2 // risk multiplier below 50 stability
	unstableBelow     = 50
	accidentMinor     = 0.95  // share of accidents that are minor
	accidentDevastate = 0.995 // share that are minor or devastating; the rest end the world
	accidentDeaths    = 1e5   // people killed by a minor accident
	accidentWork      = 0.1   // share of the project at the front of the queue lost with it

	impactChance      = 0.002 // per colony per year
	laserIntercept    = 0.5   // chance a defense laser intercepts
	fortressIntercept = 0.95  // the same with orbital fortresses
	impactDeaths      = 0.05  // share of people killed
	impactDamage      = 0.1   // chance of each facility to be lost
	flareChance       = 0.02  // per red dwarf colony per year
	flareTime         = Year / 4
	volcanoChance     = 0.002
	volcanoYears      = 3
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

// accidents rolls for machine uprisings and antimatter accidents at c.
func (w *World) accidents(c *Colony) {
	if c.Uprising != nil || c.CivilWar != nil {
		return // one catastrophe at a time
	}
	risk := 1.0
	if c.Stability < unstableBelow {
		risk *= unstableRisk
	}
	if w.policyOn(PolicySafety) {
		risk *= safetyRisk
	}
	for i := range uprisingSources {
		s := &uprisingSources[i]
		if !c.Has(s.Facility) {
			continue
		}
		r := risk * uprisingRisk
		if w.Research.Known[s.Tech] {
			r *= uprisingTechRisk
		}
		if w.chance(r) {
			w.startUprising(c, s, math.Pow(w.rand().Float64(), 2))
			return
		}
	}
	if !w.Research.Known[TechAntimatterCatalysis] || c.Population() < accidentPeople || !w.chance(risk*accidentRisk) {
		return
	}
	defer w.raise(Luddites, "A technology turned on us")
	cause := Techs[TechAntimatterCatalysis].Name
	switch x := w.rand().Float64(); {
	case x < accidentMinor:
		c.shock(accidentDeaths)
		if len(c.Queue) > 0 {
			c.Queue[0].Progress *= 1 - accidentWork
		}
		w.event(EventDisaster, c.ID, false, "%s: an accident with %s; %s dead", c.Name, cause, formatPeople(accidentDeaths))
	case x < accidentDevastate:
		c.shock(c.Population() / 2)
		w.wreck(c, 0.5)
		w.event(EventDisaster, c.ID, false, "%s: a disaster with %s killed half the people and wrecked half the facilities", c.Name, cause)
	default:
		w.endWorld(c, cause)
	}
}

// endWorld kills everyone at c and leaves its world dead, unless c is a
// habitat: then only that is lost.
func (w *World) endWorld(c *Colony, cause string) {
	c.kill(c.Population())
	c.Queue = nil
	w.wreck(c, 1)
	if c.Type != Surface {
		w.event(EventDisaster, c.ID, false, "%s: a %s catastrophe killed everyone", c.Name, cause)
		return
	}
	b := &w.Bodies[c.Body]
	b.setAir(AirOxygen, 0)
	w.rateBody(b)
	w.event(EventDisaster, c.ID, false, "%s: a %s catastrophe ended all life on %s", c.Name, cause, b.Name)
	if b.Biosphere >= Microbial {
		w.killBiosphere(c.Body, "died with it")
	}
}

// naturalDisasters rolls impacts, flares and supervolcanoes at c.
func (w *World) naturalDisasters(c *Colony) {
	b := &w.Bodies[c.Body]
	if w.chance(impactChance) {
		intercept := 0.0
		if c.Has(DefenseLaser) {
			intercept = laserIntercept
			if w.Research.Known[TechOrbitalFortresses] {
				intercept = fortressIntercept
			}
		}
		if w.rand().Float64() < intercept {
			w.event(EventDisaster, c.ID, false, "%s: the defense laser intercepted an incoming impactor", c.Name)
		} else {
			c.kill(int64(impactDeaths * float64(c.Population())))
			w.wreck(c, impactDamage)
			w.event(EventDisaster, c.ID, false, "%s: an impact killed %.0f%% of the people", c.Name, 100*impactDeaths)
		}
	}
	if w.redDwarf(b.System) && w.chance(flareChance) {
		if c.Type == Surface && b.Atmosphere >= AtmThick || b.Shielded() {
			w.event(EventDisaster, c.ID, false, "%s: a stellar flare; air or a magnetic field shielded the colony", c.Name)
		} else {
			c.FlareUntil = w.Time + flareTime
			w.event(EventDisaster, c.ID, false, "%s: a stellar flare; industry and research are halved for 3 months", c.Name)
		}
	}
	if c.Type == Surface && (b.Kind == KindRocky || b.Kind == KindSuperEarth) && w.chance(volcanoChance) {
		c.VolcanoUntil = w.Time + volcanoYears*Year
		w.event(EventDisaster, c.ID, false, "%s: a supervolcano erupted; life support takes more work for %d years", c.Name, volcanoYears)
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

// shock kills n of colony c's people in an accident. Decadence falls in
// proportion to the share killed: by twice that share, so losing half the
// people shakes the survivors out of it entirely.
func (c *Colony) shock(n int64) {
	if total := c.Population(); total > 0 {
		c.Decadence *= max(0, 1-2*float64(min(n, total))/float64(total))
	}
	c.kill(n)
}

// kill removes up to n people from c, from each pop in proportion.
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
