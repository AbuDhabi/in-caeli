package sim

// Prosperity, fertility and decadence. See
// docs/design/politics.md#catastrophes-and-decay.

const (
	prosperousNeeds   = 0.95            // every need at least this met counts as a prosperous month
	hardshipNeeds     = 0.8             // a need below this is hardship
	maxProsperity     = 100             // years
	fertilityYears    = 15              // prosperity years that halve fertility
	decadenceRiseFrom = 10              // prosperity years from which decadence grows
	decadenceRise     = 1.0 / (20 * 12) // per month
	decadenceFall     = 1.0 / (5 * 12)  // per month
	decadenceBattle   = 1.0 / 60        // per day of ground combat at the colony: as much as a month of war
	decadenceWork     = 0.25            // working share lost at full decadence
	decadenceDefense  = 0.5             // defense firepower lost at full decadence
)

// Fertility returns the birth rate multiplier of colony c: it falls the
// longer c stays prosperous; artificial wombs set a floor.
func (w *World) Fertility(c *Colony) float64 {
	f := 1 / (1 + c.Prosperity/fertilityYears)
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
	st := w.GravityStrain(c)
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

// updateSociety runs monthly after growth with the needs met last month:
// prosperity and decadence follow.
func (w *World) updateSociety(c *Colony, needs [NumNeeds]float64) {
	low := 1.0
	for _, n := range needs {
		low = min(low, n)
	}
	if low >= prosperousNeeds {
		c.Prosperity = min(c.Prosperity+1.0/12, maxProsperity)
	} else {
		c.Prosperity = max(c.Prosperity-2.0/12, 0)
	}
	strife := w.Wars() > 0 || c.Blockaded || c.Uprising != nil
	rise, limit := decadenceRise, w.decadenceLimit()
	if w.policyOn(PolicyHeritage) {
		rise *= heritageDecadence
	}
	switch {
	case low < hardshipNeeds || strife:
		c.Decadence = max(c.Decadence-decadenceFall, 0)
	case c.Decadence > limit: // from before century planning
		c.Decadence = max(c.Decadence-decadenceFall, limit)
	case c.Prosperity >= decadenceRiseFrom:
		c.Decadence = min(c.Decadence+rise, limit)
	}
}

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
