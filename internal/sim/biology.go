package sim

import "slices"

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
	symbiontFood    = 1.25 // farm output multiplier

	geneDriveYield = 2 // biomass multiplier

	pantropyHabitability = 20 // replaces SettlementHabitability
)

// deathFactor returns what medicine and policies multiply the base death
// rate by. Every cut takes its share of the deaths the others leave
// (decision, human), so deaths never reach zero. Famine deaths are apart.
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
	return w.policyOn(PolicySymbionts) && c.Body != w.Home && w.Bodies[c.Body].Biosphere >= Microbial
}

// Livable reports whether people can live on b outside habitats: from
// SettlementHabitability, or with pantropy from pantropyHabitability, but
// not in extreme gravity.
func (w *World) Livable(b *Body) bool {
	if b.Habitability >= SettlementHabitability {
		return true
	}
	g := b.Gravity()
	return b.Habitability >= w.SettlementMinimum() && g >= MinGravity && g <= MaxGravity
}

// SettlementMinimum returns the lowest habitability where people can live
// outside habitats now.
func (w *World) SettlementMinimum() int {
	if w.Research.Known[TechPantropy] {
		return pantropyHabitability
	}
	return SettlementHabitability
}

// shielded reports whether radiation spares people on b: a magnetic field
// stops it, or their genes let them bear it.
func (w *World) shielded(b *Body) bool {
	return b.Shielded() || w.Research.Known[TechRadioprotectiveGenes]
}

// rateBody recomputes b's habitability from its present state.
func (w *World) rateBody(b *Body) {
	if b.Kind == KindStar || b.Kind == KindAsteroidBelt || b.Kind == KindCometBelt || b.Radius <= 0 {
		return
	}
	ocean := 0.0
	if b.Hydrosphere == HydroOceans {
		ocean = b.OceanCover
	}
	b.Habitability = Habitability(b.Kind, b.Gravity(), b.Temperature, b.atm(), b.Hydrosphere, ocean, b.Composition, w.shielded(b))
}

// rateBodies recomputes every body's habitability.
func (w *World) rateBodies() {
	for i := range w.Bodies {
		w.rateBody(&w.Bodies[i])
	}
}

// awake returns the colonists and passengers aboard s who use supplies:
// those who do not fit its cryo berths.
func (s *Ship) awake() int64 { return max(0, s.Colonists-s.Stats.Asleep) }

// Eaters returns how many people aboard s use supplies. An automated ship
// has some too when it carries colonists or passengers awake.
func (s *Ship) Eaters() int64 { return int64(s.Crew) + s.awake() }

// SupplyDays returns how many days s's supplies last the people aboard.
// The ship must have eaters.
func (s *Ship) SupplyDays() float64 { return s.Supplies / float64(s.Eaters()) }

// Eaters returns how many people use supplies on a full ship.
func (s *ClassStats) Eaters() int64 { return int64(s.Crew) + s.PeopleCapacity() - s.Asleep }

// SupplyDays returns how many days full supplies last a full ship, which
// must have eaters.
func (s *ClassStats) SupplyDays() float64 { return s.Supplies / float64(s.Eaters()) }

// migrateFarms converts a save from before farms needed habitability: those
// on bodies without any, built or queued, become self-contained farms, or
// their colonies would starve. Both kinds cost the same.
func (w *World) migrateFarms() {
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if w.Bodies[c.Body].Habitability > 0 {
			continue
		}
		for j := range c.Queue {
			if c.Queue[j].Type == Farm {
				c.Queue[j].Type = SelfContainedFarm
			}
		}
		if j, ok := c.findFacility(Farm, Food); ok {
			old := c.Facilities[j]
			c.Facilities = slices.Delete(c.Facilities, j, j+1)
			c.addParts(SelfContainedFarm, Food, 100*old.Count+old.Parts)
			f := &c.Facilities[c.row(SelfContainedFarm, Food)]
			f.Staffed, f.Weight, f.Target = old.Staffed, old.Weight, old.Target
		}
	}
	w.EnclosedFarms = true
}

// migrateAwakePassengers converts a save from before colonists and
// passengers used supplies: ships already built keep theirs asleep, and
// the starting liner gets its new design.
func (w *World) migrateAwakePassengers() {
	for i := range w.Ships {
		st := &w.Ships[i].Stats
		st.Asleep = st.PeopleCapacity()
	}
	for _, s := range StartingClasses() {
		if i := w.ClassIndex(s.Name); i >= 0 && s.Stats().Passengers > 0 {
			w.Classes[i].Parts = s.Parts
		}
	}
	w.AwakePassengers = true
}
