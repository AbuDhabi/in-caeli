package sim

// Effects of the Society technologies and their policies. See
// docs/design/politics.md#policies.
const (
	predictivePolice   = 2    // policing multiplier under predictive policing
	heritageDecadence  = 0.5  // decadence growth multiplier under heritage programs
	surveillancePolice = 2    // policing multiplier under total surveillance
	basicIncomeWork    = 0.95 // working share multiplier under basic income
	restorativePull    = 2    // multiplier of rising stability's pace with restorative justice
	lawWarCost         = 0.5  // relation cost multiplier of declaring war with interstellar law
	lawPeace           = -70  // peace threshold with it
	frontierBirths     = 1.5  // birth multiplier under the frontier myth
	frontierPeople     = 1e8  // colonies with fewer people have it
	narrativeRelation  = 15   // added to where relations settle with narrative warfare
	charterOutput      = 1.25 // industry output multiplier outside the capital under chartered companies
	contactRelation    = 20   // added to the relation at first contact with xenosociology
	centuryDecadence   = 0.5  // highest decadence with century planning
	planetaryDistance  = 0.5  // multiplier of loyalty lost to distance with planetary administration
	memeticNatives     = 0.5  // multiplier of loyalty lost to natives with memetic engineering
	liquidFaction      = 0.5  // multiplier of loyalty lost to another faction under liquid democracy
	mediaStability     = 5    // stability of every colony with mass media analytics
	digitalForgetting  = 2    // how much faster coups and grudges fade with digital government
)

// WarCost returns the relation lost by declaring war.
func (w *World) WarCost() float64 {
	if w.Research.Known[TechInterstellarLaw] {
		return WarRelationCost * lawWarCost
	}
	return WarRelationCost
}

// peaceLevel returns what a polity's relation and the war's course must
// reach for it to accept peace.
func (w *World) peaceLevel() float64 {
	if w.Research.Known[TechInterstellarLaw] {
		return lawPeace
	}
	return peaceThreshold
}

// TraitsKnown reports whether the player knows the psychology of p's species.
func (w *World) TraitsKnown(p *Polity) bool {
	return p.Contact != NoContact && (p.Info >= InfoTraits || w.Research.Known[TechXenosociology])
}

// policing returns the stability colony c gains from its fortifications.
func (w *World) policing(c *Colony) float64 {
	if !c.Has(Fortifications) {
		return 0
	}
	v := float64(policing)
	if w.policyOn(PolicyPredictivePolicing) {
		v *= predictivePolice
	}
	if w.policyOn(PolicySurveillance) {
		v *= surveillancePolice
	}
	return v
}

// charterFactor returns the chartered companies' multiplier for colony c's
// industry.
func (w *World) charterFactor(c *Colony) float64 {
	if c.Owner == 0 && w.policyOn(PolicyCharteredCompanies) && c.ID != w.Capital().ID {
		return charterOutput
	}
	return 1
}

// decadenceLimit returns the highest decadence a colony reaches.
func (w *World) decadenceLimit() float64 {
	if w.Research.Known[TechCenturyPlanning] {
		return centuryDecadence
	}
	return 1
}
