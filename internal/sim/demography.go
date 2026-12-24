package sim

import "math"

// Births, deaths and decadence. See docs/design/economy.md#population.

// Population rates per year.
const (
	birthRate  = 0.03  // at zero crowding; falls to 0 at the population limit
	deathRate  = 0.008 // with life support for everyone
	starveRate = 0.5   // extra deaths without any life support
)

// Decadence, change per year, and its effects.
const (
	fertilityFall     = 4        // fertility is 1/(1 + this × decadence)
	decadenceRise     = 0.01     // always
	decadenceHarsh    = 0.015    // fall at habitability 0
	decadenceIndulged = 0.04     // rise at a full surplus of indulgences
	decadenceWant     = 0.2      // fall without any indulgences or life support
	decadenceBattle   = 1.0 / 60 // fall per day of ground combat at the colony
	decadenceWork     = 0.25     // working share lost at full decadence
	decadenceDefense  = 0.5      // defense firepower lost at full decadence
)

// Fertility returns the birth rate multiplier of colony c: it falls with
// decadence; artificial wombs set a floor.
func (w *World) Fertility(c *Colony) float64 {
	f := 1 / (1 + fertilityFall*c.Decadence)
	if w.policyOn(PolicyWombs) {
		f = max(f, wombsFertility)
	}
	if w.policyOn(PolicyPronatalism) {
		f *= pronatalBirths
	}
	if w.policyOn(PolicyFrontierMyth) && c.Population() < frontierPeople {
		f *= frontierBirths
	}
	if w.policyOn(PolicyLongevity) {
		f *= longevityBirths
	}
	if w.policyOn(PolicyAgeless) {
		f *= agelessBirths
	}
	if w.symbiotic(c) {
		f *= symbiontBirths
	}
	return f
}

// BirthsBelowDeaths reports whether colony c's births, without crowding,
// no longer make up for its deaths.
func (w *World) BirthsBelowDeaths(c *Colony) bool {
	st := w.HealthStrain(c)
	return birthRate*w.Fertility(c)/st < deathRate*w.deathFactor()*st
}

// workShare returns the share of colony c's people who work.
func (w *World) workShare(c *Colony) float64 {
	s := WorkforceShare * (1 - decadenceWork*c.Decadence)
	s *= w.Modifier(ModWorkforce)
	if w.policyOn(PolicyPronatalism) {
		s *= pronatalWork
	}
	if w.policyOn(PolicyBasicIncome) {
		s *= basicIncomeWork
	}
	return s
}

// grow runs the monthly population step for colony c.
func (w *World) grow(c *Colony) {
	total := float64(c.Population())
	crowding := 1.0
	if capacity := c.capacity(w); capacity > 0 {
		crowding = total / capacity
	}
	met := w.Met(c, JobLifeSupport)
	surplus := 1 + min(surplusMax, surplusBirths*max(0, met-1))
	missing := max(0, 1-met)
	strain := w.HealthStrain(c)
	for i := range c.Pops {
		p := &c.Pops[i]
		size := float64(p.Size)
		births := size * birthRate * w.Fertility(c) * surplus / strain / 12 * max(0, 1-crowding)
		deaths := size * (deathRate*w.deathFactor()*strain + starveRate*missing) / 12
		// Fractions carry over, so a small crew still grows, slowly.
		change := births - deaths + p.Growth
		n := math.Round(change)
		p.Size, p.Growth = max(0, p.Size+int64(n)), change-n
	}
	if n := c.Population(); n >= nextMilestone(c.Milestone) {
		c.Milestone = milestoneBelow(n)
		w.event(EventPopulationMilestone, c.ID, false, "%s: population reached %s", c.Name, formatPeople(c.Milestone))
	}
}

// decay runs monthly after growth: good living raises decadence, a harsh
// world and want lower it.
func (w *World) decay(c *Colony) {
	life, indulged := w.Met(c, JobLifeSupport), w.Met(c, JobIndulgences)
	rise := decadenceRise + decadenceIndulged*fullSurplus(indulged)
	if w.policyOn(PolicyHeritage) {
		rise *= heritageDecadence
	}
	fall := decadenceHarsh*(1-w.habitability(c)) + decadenceWant*(max(0, 1-indulged)+max(0, 1-life))
	c.Decadence = min(max(c.Decadence+(rise-fall)/12, 0), w.decadenceLimit())
}

// fullSurplus returns how much of its full effect a surplus of indulgences
// has at met times the need, 0 to 1.
func fullSurplus(met float64) float64 { return min(max(0, met-1)/fullIndulgence, 1) }

// battle lowers c's decadence for a day of ground combat there (decision,
// human).
func (c *Colony) battle() { c.Decadence = max(0, c.Decadence-decadenceBattle) }

// SocietyHint describes colony c's decadence in words.
func SocietyHint(c *Colony) string {
	switch {
	case c.Decadence < 0.25:
		return "driven"
	case c.Decadence < 0.5:
		return "comfortable"
	case c.Decadence < 0.75:
		return "complacent"
	}
	return "decadent"
}
