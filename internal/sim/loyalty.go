package sim

import "math"

// Loyalty of the government of a colony to the capital's. See
// docs/design/politics.md#loyalty.

// Parts of the loyalty target, points.
const (
	loyaltyBase        = 60
	strengthLoyalty    = 40  // lost by a world as populous as the capital
	decadenceLoyalty   = 20  // lost under a completely decadent capital by a world without decadence
	systemLoyalty      = 2   // lost away from the capital's body, in its system
	farLoyalty         = 5   // lost in another system
	lightYearLoyalty   = 0.3 // and per light-year to it
	farLoyaltyMax      = 20  // most lost to distance
	navyLoyalty        = 20  // most gained from armed ships in the system
	navyFull           = 200 // their firepower for that, before technology
	nativeLoyalty      = 10  // lost by a world where everyone was born
	factionLoyalty     = 20  // lost with another faction in power than in the capital
	grudgeLoyalty      = 20  // lost at first after a denied demand or a conquest
	grudgeTime         = 10 * Year
	patronageLoyalty   = 60 // gained with all workers in patronage at richness 1; goes with the root of their share
	patronageStability = 30 // stability gained by the capital in the same way

	patronageGoal = 40  // loyalty that automatic allocation keeps up with patronage
	patronageCalm = 50  // the same for the stability of the capital
	patronageAuto = 0.5 // most of the workers left over from the needs that it takes for that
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
	capital := w.Capital()
	if capital == nil || capital.ID == c.ID {
		return []Cause{{"seat of the government", 100}}
	}
	parts := []Cause{{"goodwill", loyaltyBase}}
	known := &w.Research.Known
	add := func(name string, v float64) {
		if v != 0 {
			parts = append(parts, Cause{name, v})
		}
	}
	people := float64(c.Population()) / max(1, float64(capital.Population()))
	add("strength", -strengthLoyalty*min(1, math.Sqrt(people)))
	add("decadence of the capital", -decadenceLoyalty*max(0, capital.Decadence-c.Decadence))

	sys, seat := w.SystemOf(c.Body), w.SystemOf(capital.Body)
	distance := 0.0
	switch {
	case sys != seat:
		distance = min(farLoyaltyMax, farLoyalty+lightYearLoyalty*w.SystemDistance(sys, seat))
	case c.Body != capital.Body:
		distance = systemLoyalty
	}
	if known[TechPlanetaryAdministration] {
		distance *= planetaryDistance
	}
	add("distance", -distance)
	fire := 0.0
	for i := range w.Ships {
		if s := &w.Ships[i]; s.Stats.Attack > 0 && w.ShipPlace(s, w.Time).System == sys {
			fire += s.Stats.Attack
		}
	}
	add("patronage", w.Patronage(c))
	add("navy", navyLoyalty*min(1, fire/navyFull))
	natives := nativeLoyalty * c.Natives
	if known[TechMemeticEngineering] {
		natives *= memeticNatives
	}
	add("natives", -natives)
	if c.Faction != capital.Faction {
		v := float64(factionLoyalty)
		if w.policyOn(PolicyLiquidDemocracy) {
			v *= liquidFaction
		}
		add("another faction in power", -v)
	}
	if c.Species != 0 {
		add("ruled by another species", -foreignRule)
		if h := w.SurfaceColony(c.Body); h == nil || h.Owner != 0 || h.Population() == 0 {
			add("no humans on their world", -noHumans)
		}
		add("how they see strangers", -xenophobiaLoyal*w.trait(c, Xenophobia))
	}
	if c.GrudgeUntil > w.Time {
		since := float64(w.Time - (c.GrudgeUntil - grudgeTime))
		add("grudge", -grudgeLoyalty*max(0, 1-w.forgetting()*since/float64(grudgeTime)))
	}
	for p := range NumPolicies {
		if w.policyOn(p) {
			add(p.String(), Policies[p].Loyalty)
		}
	}
	w.scaleUnrest(parts)
	return parts
}

// Patronage returns what colony c gains from the workers in patronage: the
// capital stability, the others loyalty (human).
func (w *World) Patronage(c *Colony) float64 {
	return w.patronageWeight(c) * math.Sqrt(c.Share[JobPatronage]*w.output(c, JobPatronage))
}

func (w *World) patronageWeight(c *Colony) float64 {
	if c == w.Capital() {
		return patronageStability
	}
	return patronageLoyalty
}

// patronageNeed returns the share of colony c's workers that lifts its loyalty
// target, or the stability target of the capital, to what automatic allocation
// keeps up.
func (w *World) patronageNeed(c *Colony) float64 {
	if c.Owner != 0 {
		return 0
	}
	goal, parts := float64(patronageGoal), w.LoyaltyBreakdown
	if c == w.Capital() {
		goal, parts = patronageCalm, w.StabilityBreakdown
	}
	lack := goal + w.Patronage(c)
	for _, p := range parts(c) {
		lack -= p.Value
	}
	out := w.output(c, JobPatronage)
	if lack <= 0 || out <= 0 {
		return 0
	}
	share := lack / w.patronageWeight(c)
	return min(1, share*share/out)
}

// forgetting returns how much faster than usual coups and grudges fade.
func (w *World) forgetting() float64 {
	if w.Research.Known[TechDigitalGovernment] {
		return digitalForgetting
	}
	return 1
}

// LoyaltyTarget returns the sum of the breakdown, clamped to 0 to 100.
func (w *World) LoyaltyTarget(c *Colony) float64 { return target(w.LoyaltyBreakdown(c)) }

// loyaltyStep runs monthly: it moves the loyalty of the player's colonies
// toward its target. The capital's, and that of a colony without people, is
// always there.
func (w *World) loyaltyStep() {
	capital := w.Capital()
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
