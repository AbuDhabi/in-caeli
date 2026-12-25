package sim

import "slices"

// Coups change the faction in power on a world. See
// docs/design/politics.md#coups.

const (
	coupRisk       = 0.01  // chance of an attempt a year
	coupUnrest     = 0.006 // added per point of stability below coupStability
	coupStability  = 50
	coupSuccess    = 0.5  // chance to succeed at coupStability
	coupPoint      = 0.01 // added per point below it, taken off per point above
	coupForts      = 0.1  // taken off by fortifications
	coupSuccessMin = 0.1
	coupSuccessMax = 0.9
	coupShock      = 20        // stability lost at first after an attempt
	coupShockTime  = 2 * Year  // over which that fades
	coupPause      = 10 * Year // least time between attempts on a world

	surveillanceCoup = 0.5 // risk multiplier under total surveillance
	secureCoup       = 0.5 // the same under secure communications
)

// coupChance returns the chance of a coup attempt at colony c, a year.
func (w *World) coupChance(c *Colony) float64 {
	if c.Population() == 0 || c.Uprising != nil || w.Time < c.NextCoup {
		return 0
	}
	p := coupRisk + coupUnrest*max(0, coupStability-c.Stability)
	if w.policyOn(PolicySurveillance) {
		p *= surveillanceCoup
	}
	if w.policyOn(PolicySecureComms) {
		p *= secureCoup
	}
	return p
}

// coupOdds returns the chance that a coup attempt at colony c succeeds.
func (w *World) coupOdds(c *Colony) float64 {
	p := coupSuccess + coupPoint*(coupStability-c.Stability)
	if c.Has(Fortifications) {
		p -= coupForts
	}
	return min(max(p, coupSuccessMin), coupSuccessMax)
}

// coupWeights returns how likely each faction is to attempt a coup at colony
// c, relative to the others. The one in power has 0.
func (w *World) coupWeights(c *Colony) [NumFactions]float64 {
	militarists := 2 + min(2, float64(w.Wars()))
	if c.Blockaded {
		militarists++
	}
	weights := [NumFactions]float64{
		Populists:   1 + 4*(1-w.living(c)),
		Militarists: militarists,
		Moralists:   1 + 4*c.Decadence,
	}
	weights[c.Faction] = 0
	return weights
}

// LikelyCoup returns the faction that is the most likely to attempt a coup at
// colony c.
func (w *World) LikelyCoup(c *Colony) Faction {
	weights := w.coupWeights(c)
	return Faction(slices.Index(weights[:], slices.Max(weights[:])))
}

// pretender draws the faction that attempts a coup at colony c.
func (w *World) pretender(c *Colony) Faction {
	weights := w.coupWeights(c)
	sum := 0.0
	for _, v := range weights {
		sum += v
	}
	x := w.rand().Float64() * sum
	last := c.Faction
	for f, v := range weights {
		if v == 0 {
			continue
		}
		last = Faction(f)
		if x -= v; x < 0 {
			break
		}
	}
	return last
}

// coup has faction f attempt a coup at colony c.
func (w *World) coup(c *Colony, f Faction, succeeds bool) {
	c.NextCoup = w.Time + coupPause
	place := c.Name
	if c == w.Capital() {
		place += ", the capital"
	}
	if !succeeds {
		w.event(EventRegimeChange, c.ID, false, "%s: the %v attempted a coup and failed; the %v stay in power", place, f, c.Faction)
		return
	}
	old := c.Faction
	c.Faction = f
	c.Target = w.limited(c, c.Target)
	w.event(EventRegimeChange, c.ID, false, "%s: a coup put the %v in power in place of the %v", place, f, old)
}

// coupShockOf returns the stability colony c still loses to its last coup
// attempt.
func (w *World) coupShockOf(c *Colony) float64 {
	if c.NextCoup == 0 {
		return 0
	}
	since := w.Time - (c.NextCoup - coupPause)
	return coupShock * max(0, 1-w.forgetting()*float64(since)/float64(coupShockTime))
}

// coupStep runs monthly: it rolls for a coup at each colony of the player's
// and ends the policies the capital now forbids.
func (w *World) coupStep() {
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if c.Owner != 0 || w.rand().Float64() >= w.coupChance(c)/12 {
			continue
		}
		w.coup(c, w.pretender(c), w.rand().Float64() < w.coupOdds(c))
	}
	w.banPolicies() // also when another world became the capital
}
