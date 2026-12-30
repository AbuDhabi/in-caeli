package sim

import "slices"

// Coups change the faction in power on a world or in the central government. See
// docs/design/politics.md#coups.

const (
	coupRisk      = 0.01  // chance of an attempt a year
	coupUnrest    = 0.006 // added per point of stability below coupStability
	coupStability = 50
	coupSuccess   = 0.5       // chance to succeed at coupStability
	coupPoint     = 0.005     // added per point below it, taken off per point above and per point of loyalty from patronage
	coupBought    = 50        // loyalty from patronage that would rule out attempts
	coupLeast     = 0.2       // but this share of the risk always stays
	coupForts     = 0.1       // taken off by fortifications
	coupShock     = 20        // stability lost at first after an attempt
	coupShockTime = 2 * Year  // over which that fades
	coupPause     = 10 * Year // least time between attempts on a government

	surveillanceCoup = 0.5 // risk multiplier under total surveillance
	secureCoup       = 0.5 // the same under secure communications
)

// coupChance returns the chance of a coup attempt at colony c, a year, against
// a government that is safe until next: the one of c or, in the capital, the
// central one.
func (w *World) coupChance(c *Colony, next Time) float64 {
	if c.Population() == 0 || c.Outpost || c.Uprising != nil || c.CivilWar != nil || w.Time < next {
		return 0
	}
	p := coupRisk + coupUnrest*max(0, coupStability-c.Stability)
	p *= max(coupLeast, 1-w.Patronage(c)/coupBought)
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
	p := coupSuccess + coupPoint*(coupStability-c.Stability-w.Patronage(c))
	if c.Has(Fortifications) {
		p -= coupForts
	}
	return p
}

// coupWeights returns how likely each faction is to attempt a coup at colony
// c, relative to the others. The ruling one has 0.
func (w *World) coupWeights(c *Colony, ruling Faction) [NumFactions]float64 {
	militarists := 2 + min(2, float64(w.Wars()))
	if c.Blockaded {
		militarists++
	}
	weights := [NumFactions]float64{
		Populists:      1 + 4*(1-w.living(c)),
		Militarists:    militarists,
		Moralists:      1 + 4*c.Decadence,
		Transhumanists: 1 + float64(w.demanded(Transhumanists)),
		Xenophobes:     1 + w.tolerated()/10,
		Hedonists:      1 + 2*c.Decadence,
		Luddites:       1 + 2*float64(c.dangers()),
		Uprights:       1 + min(4, 10*c.Share[JobPatronage]),
		Technocrats:    1 + 4*c.Share[JobResearch],
		Algocrats:      1 + float64(c.automated()),
	}
	if c.Species != 0 {
		weights[Xenophobes] = 0
	}
	for f := range NumFactions {
		if f == ruling || !w.FactionRisen(f) {
			weights[f] = 0
		}
	}
	return weights
}

// LikelyCoup returns the faction that is the most likely to attempt a coup at
// colony c against the ruling one.
func (w *World) LikelyCoup(c *Colony, ruling Faction) Faction {
	weights := w.coupWeights(c, ruling)
	return Faction(slices.Index(weights[:], slices.Max(weights[:])))
}

// pretender draws the faction that attempts a coup at colony c against the
// ruling one.
func (w *World) pretender(c *Colony, ruling Faction) Faction {
	weights := w.coupWeights(c, ruling)
	sum := 0.0
	for _, v := range weights {
		sum += v
	}
	x := w.rand().Float64() * sum
	last := ruling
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

// coup has faction f attempt a coup against the local government of colony c.
func (w *World) coup(c *Colony, f Faction, succeeds bool) {
	c.NextCoup = w.Time + coupPause
	if !succeeds {
		w.event(EventRegimeChange, c.ID, false, "%s: the %v attempted a coup and failed; the %v stay in power", c.Name, f, c.Faction)
		return
	}
	old := c.Faction
	c.Faction = f
	c.Target = w.limited(c, c.Target)
	w.event(EventRegimeChange, c.ID, false, "%s: a coup put the %v in power in place of the %v", c.Name, f, old)
}

// centralCoup has faction f attempt a coup against the central government. If
// it succeeds, the policies f forbids end.
func (w *World) centralCoup(f Faction, succeeds bool) {
	seat, old := w.Capital(), w.Central.Faction
	w.Central.NextCoup = w.Time + coupPause
	if !succeeds {
		w.event(EventRegimeChange, seat.ID, false, "The %v attempted a coup against the central government and failed; the %v stay in power", f, old)
		return
	}
	w.Central.Faction = f
	w.event(EventRegimeChange, seat.ID, false, "A coup put the %v in power in the central government in place of the %v", f, old)
	w.banPolicies()
}

// coupShockOf returns the stability still lost to the last coup attempt
// against a government that is safe until next.
func (w *World) coupShockOf(next Time) float64 {
	if next == 0 {
		return 0
	}
	since := w.Time - (next - coupPause)
	return coupShock * max(0, 1-w.forgetting()*float64(since)/float64(coupShockTime))
}

// coupStep runs monthly: it rolls for a coup at each colony of the player's
// and in the central government, whose chances are those of the capital.
func (w *World) coupStep() {
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if c.Owner != 0 || w.rand().Float64() >= w.coupChance(c, c.NextCoup)/12 {
			continue
		}
		w.coup(c, w.pretender(c, c.Faction), w.rand().Float64() < w.coupOdds(c))
	}
	if c := w.Capital(); c != nil && w.rand().Float64() < w.coupChance(c, w.Central.NextCoup)/12 {
		w.centralCoup(w.pretender(c, w.Central.Faction), w.rand().Float64() < w.coupOdds(c))
	}
}
