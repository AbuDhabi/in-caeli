package sim

import "math"

// Loyalty of the government of a colony to the capital's. See
// docs/design/politics.md#loyalty.

// Parts of the loyalty target, points.
const (
	loyaltyBase      = 90
	strengthLoyalty  = 40  // lost by a world as populous as the capital
	decadenceLoyalty = 20  // lost under a completely decadent capital by a world without decadence
	systemLoyalty    = 2   // lost away from the capital's body, in its system
	farLoyalty       = 5   // lost in another system
	lightYearLoyalty = 0.3 // and per light-year to it
	farLoyaltyMax    = 20  // most lost to distance
	navyLoyalty      = 20  // most gained from armed ships in the system
	navyFull         = 200 // their firepower for that, before technology
	nativeLoyalty    = 10  // lost by a world where everyone was born
	factionLoyalty   = 20  // lost with another faction in power than in the capital
	grudgeLoyalty    = 20  // lost at first after a denied demand or a conquest
	grudgeTime       = 10 * Year
)

// loyaltyPull is the share of the gap to its target loyalty closes each month.
const loyaltyPull = 0.05

// LoyaltyWord returns loyalty l in a word.
func LoyaltyWord(l float64) string {
	switch {
	case l >= 75:
		return "devoted"
	case l >= 50:
		return "loyal"
	case l >= resentfulLevel:
		return "wavering"
	case l >= rebelliousLevel:
		return "resentful"
	}
	return "rebellious"
}

// LoyaltyBreakdown returns the parts of colony c's loyalty target. They sum
// to the target before it is clamped to 0 to 100.
func (w *World) LoyaltyBreakdown(c *Colony) []Cause {
	capital := w.capital()
	if capital == nil || capital.ID == c.ID {
		return []Cause{{"seat of the government", 100}}
	}
	parts := []Cause{{"goodwill", loyaltyBase}}
	add := func(name string, v float64) {
		if v != 0 {
			parts = append(parts, Cause{name, v})
		}
	}
	people := float64(c.Population()) / max(1, float64(capital.Population()))
	add("strength", -strengthLoyalty*min(1, math.Sqrt(people)))
	add("decadence of the capital", -decadenceLoyalty*max(0, capital.Decadence-c.Decadence))

	sys, seat := w.SystemOf(c.Body), w.SystemOf(capital.Body)
	switch {
	case sys != seat:
		add("distance", -min(farLoyaltyMax, farLoyalty+lightYearLoyalty*w.SystemDistance(sys, seat)))
	case c.Body != capital.Body:
		add("distance", -systemLoyalty)
	}
	fire := 0.0
	for i := range w.Ships {
		if s := &w.Ships[i]; s.Stats.Attack > 0 && w.ShipPlace(s, w.Time).System == sys {
			fire += s.Stats.Attack
		}
	}
	add("navy", navyLoyalty*min(1, fire/navyFull))
	add("natives", -nativeLoyalty*c.Natives)
	if c.Faction != capital.Faction {
		add("another faction in power", -factionLoyalty)
	}
	add("grudge", -grudgeLoyalty*max(0, float64(c.GrudgeUntil-w.Time)/float64(grudgeTime)))
	w.scaleUnrest(parts)
	return parts
}

// LoyaltyTarget returns the sum of the breakdown, clamped to 0 to 100.
func (w *World) LoyaltyTarget(c *Colony) float64 { return target(w.LoyaltyBreakdown(c)) }

// loyaltyStep runs monthly: it moves the loyalty of the player's colonies
// toward its target. The capital's, and that of a colony without people, is
// always there.
func (w *World) loyaltyStep() {
	capital := w.capital()
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if c.Owner != 0 {
			continue
		}
		pull := loyaltyPull
		if c == capital || c.Population() == 0 {
			pull = 1
		}
		c.Loyalty += pull * (w.LoyaltyTarget(c) - c.Loyalty)
	}
}
