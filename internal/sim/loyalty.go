package sim

import "math"

// Loyalty of the local government of a colony to the central government. See
// docs/design/politics.md#loyalty.

// Parts of the loyalty target, points.
const (
	loyaltyBase      = 70
	strengthLoyalty  = 40  // lost by a world as populous as the capital
	decadenceLoyalty = 20  // lost under a completely decadent capital by a world without decadence
	systemLoyalty    = 2   // lost away from the capital's body, in its system
	farLoyalty       = 5   // lost in another system
	lightYearLoyalty = 0.3 // and per light-year to it
	farLoyaltyMax    = 20  // most lost to distance
	navyLoyalty      = 20  // most gained from armed ships in the system
	navyFull         = 200 // their firepower for that, before technology
	nativeLoyalty    = 10  // lost by a world where everyone was born
	factionLoyalty   = 20  // lost with another faction in power than in the central government
	grudgeLoyalty    = 20  // lost at first after a denied demand or a conquest
	grudgeTime       = 10 * Year
	patronageLoyalty = 60  // gained with all workers in patronage at richness 1 if none are expected; goes with the root of their share
	patronageExpect  = 0.1 // share of the workers that a local government expects in patronage at stability 0; none at 100

	patronageGoal = 40  // loyalty that automatic allocation keeps up with patronage
	patronageAuto = 0.5 // most of the workers left over from the needs that it takes for patronage
)

// patronagePart names the part of the loyalty target that patronage gives.
const patronagePart = "patronage"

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
	parts := []Cause{{"goodwill", loyaltyBase}}
	add := func(name string, v float64) {
		if v != 0 {
			parts = append(parts, Cause{name, v})
		}
	}
	sys := w.SystemOf(c.Body)
	if capital != nil && capital.ID != c.ID { // what compares a world with the capital
		w.rivalry(c, capital, add)
	}
	fire := 0.0
	for i := range w.Ships {
		if s := &w.Ships[i]; s.Stats.Attack > 0 && w.ShipPlace(s, w.Time).System == sys {
			fire += s.Stats.Attack
		}
	}
	add(patronagePart, w.Patronage(c))
	add("navy", navyLoyalty*min(1, fire/navyFull))
	if c.Faction != w.Ruling() {
		v := float64(factionLoyalty)
		if w.policyOn(PolicyLiquidDemocracy) {
			v *= liquidFaction
		}
		add("another faction in power", -v)
	}
	w.ideology(c, add)
	if c.Species != 0 {
		add("ruled by another species", -foreignRule)
		if h := w.SurfaceColony(c.Body); !c.Settled && (h == nil || h.Owner != 0 || h.Population() == 0) {
			add("no humans on their world", -noHumans)
		}
		add("how they see strangers", -xenophobiaLoyal*w.trait(c, Xenophobia))
	}
	if c.GrudgeUntil > w.Time {
		since := float64(w.Time - (c.GrudgeUntil - grudgeTime))
		add("grudge", -grudgeLoyalty*max(0, 1-w.forgetting()*since/float64(grudgeTime)))
	}
	add("bombarding people", -c.Outrage)
	for p := range NumPolicies {
		if w.policyOn(p) {
			add(p.String(), Policies[p].Loyalty)
		}
	}
	w.scaleUnrest(parts)
	return parts
}

// rivalry adds the parts of colony c's loyalty target that come from how it
// compares with the capital, another world.
func (w *World) rivalry(c, capital *Colony, add func(string, float64)) {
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
	if w.Research.Known[TechPlanetaryAdministration] {
		distance *= planetaryDistance
	}
	add("distance", -distance)
	natives := nativeLoyalty * c.Natives
	if w.Research.Known[TechMemeticEngineering] {
		natives *= memeticNatives
	}
	add("natives", -natives)
}

// ExpectedPatronage returns the share of colony c's workers in patronage that
// its local government takes for granted: the less stable the world, the more
// (human). Uprights want none, and a habitat away from any world has nobody to
// spare for it.
func (w *World) ExpectedPatronage(c *Colony) float64 {
	if c.Population() == 0 || c.Faction == Uprights || w.Adrift(c) {
		return 0
	}
	return patronageExpect * (1 - c.Stability/100)
}

// Patronage returns the loyalty that colony c gains from the workers in
// patronage, or loses if they are fewer than expected or under uprights.
func (w *World) Patronage(c *Colony) float64 {
	v := patronageLoyalty * math.Sqrt(w.output(c, JobPatronage)) *
		(math.Sqrt(c.Share[JobPatronage]) - math.Sqrt(w.ExpectedPatronage(c)))
	if c.Faction == Uprights {
		return -v
	}
	return v
}

// patronageNeed returns the share of colony c's workers that automatic
// allocation wants in patronage: what is expected, or more if it takes more to
// lift the loyalty target to patronageGoal.
func (w *World) patronageNeed(c *Colony) float64 {
	out := w.output(c, JobPatronage)
	if c.Owner != 0 || c.Faction == Uprights || out <= 0 {
		return 0
	}
	lack := float64(patronageGoal)
	for _, p := range w.LoyaltyBreakdown(c) {
		if p.Name != patronagePart {
			lack -= p.Value
		}
	}
	root := math.Sqrt(w.ExpectedPatronage(c)) + max(0, lack)/(patronageLoyalty*math.Sqrt(out))
	return min(1, root*root)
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
// toward its target, and outrage fades. That of a colony without people is
// always there.
func (w *World) loyaltyStep() {
	for i := range w.Colonies {
		c := &w.Colonies[i]
		c.Outrage = max(0, c.Outrage-outrageFade/12.0)
		if c.Owner != 0 {
			continue
		}
		pull := loyaltyPull
		if c.Population() == 0 {
			pull = 1
		}
		c.Loyalty += pull * (w.LoyaltyTarget(c) - c.Loyalty)
	}
}
