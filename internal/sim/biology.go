package sim

import "math"

// Rules of the Biology technologies. See docs/tech-list.md#biology.

const (
	geneTherapyCut = 0.15 // share of deaths prevented
	organsCut      = 0.15
	xenoDrugsCut   = 0.05 // per studied biosphere
	xenoDrugsMax   = 0.25
	longevityCut   = 0.3
	agelessCut     = 0.75
	uploadCut      = 0.25

	longevityBirths = 0.85 // birth multipliers
	agelessBirths   = 0.5
	symbiontBirths  = 1.25

	geneDriveYield = 2 // multiplier of what exploited biospheres give
)

// deathFactor returns what medicine and policies multiply the base death
// rate by. Every cut takes its share of the deaths the others leave
// (decision, human), so deaths never reach zero. Deaths for want of life support are apart.
func (w *World) deathFactor() float64 {
	f := 1.0
	cut := func(on bool, share float64) {
		if on {
			f *= 1 - share
		}
	}
	known := &w.Research.Known
	cut(known[TechGeneTherapy], geneTherapyCut)
	cut(known[TechPrintedOrgans], organsCut)
	if known[TechXenopharmacology] {
		cut(true, min(xenoDrugsCut*float64(w.studiedBiospheres()), xenoDrugsMax))
	}
	cut(w.policyOn(PolicyLongevity), longevityCut)
	cut(w.policyOn(PolicyAgeless), agelessCut)
	cut(w.policyOn(PolicyUploads), uploadCut)
	return f
}

// studiedBiospheres returns how many biospheres the player has studied.
// What was learned stays known if the life dies out.
func (w *World) studiedBiospheres() int {
	n := 0
	for i := range w.Surveys {
		if w.Surveys[i].Life == LifeStudied {
			n++
		}
	}
	return n
}

// symbiotic reports whether alien symbionts help colony c: the policy is on
// and its world has alien life.
func (w *World) symbiotic(c *Colony) bool {
	return w.policyOn(PolicySymbionts) && c.Type == Surface && c.Species == 0 && c.Body != w.Home && w.Bodies[c.Body].Biosphere >= Microbial
}

// awake returns the colonists and passengers aboard s who use supplies:
// those who do not fit its cryo modules.
func (s *Ship) awake() int64 { return max(0, s.Colonists-s.Stats.Asleep) }

// awakeTroops returns the soldiers aboard s who use supplies.
func (s *Ship) awakeTroops() float64 { return max(0, s.troops()-s.Stats.TroopsAsleep) }

// AwakeAboard returns how many people aboard s are awake. An automated ship
// has some too when it carries people outside cryo modules.
func (s *Ship) AwakeAboard() int64 {
	return int64(s.Crew) + s.awake() + int64(math.Ceil(s.awakeTroops()))
}

// Eaters returns how many people aboard s use supplies: those awake whom its
// waste recycling does not feed.
func (s *Ship) Eaters() int64 { return max(0, s.AwakeAboard()-s.Stats.Recycles) }

// lasts reports whether the supplies of s, with supplyMargin, last the people
// aboard for time d.
func (s *Ship) lasts(d Time) bool {
	return s.Eaters() == 0 || float64(d)/float64(Day)*supplyMargin <= s.SupplyDays()
}

// SupplyDays returns how many days s's supplies last the people aboard.
// The ship must have eaters.
func (s *Ship) SupplyDays() float64 { return s.Supplies / float64(s.Eaters()) }

// AwakeAboard returns how many people are awake on a full ship.
func (s *ClassStats) AwakeAboard() int64 {
	return int64(s.Crew) + s.PeopleCapacity() - s.Asleep + int64(s.Troops-s.TroopsAsleep)
}

// Eaters returns how many people use supplies on a full ship.
func (s *ClassStats) Eaters() int64 { return max(0, s.AwakeAboard()-s.Recycles) }

// SupplyDays returns how many days full supplies last a full ship, which
// must have eaters.
func (s *ClassStats) SupplyDays() float64 { return s.Supplies / float64(s.Eaters()) }
