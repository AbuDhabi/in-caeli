package sim

// Effects of the Society technologies and their policies. See
// docs/design/politics.md#society-technologies-and-policies.
const (
	mediaPropaganda   = 1.5  // propaganda multiplier with mass media analytics
	predictivePolice  = 2    // policing multiplier under predictive policing
	planGoods         = 0.8  // consumer goods output multiplier under five-year plans
	educatedPoints    = 3.0  // research points per school per day with universal higher education
	federationBonus   = 5    // stability of colonies under a federation
	heritageDecadence = 0.5  // decadence growth multiplier under heritage programs
	digitalFatigue    = 2    // fatigue decay multiplier with digital government
	surveillanceLimit = 2    // policing limit multiplier under total surveillance
	surveillanceCoup  = 0.5  // coup chance multiplier under it
	basicIncomeWork   = 0.95 // working share multiplier under basic income
	restorativePull   = 2    // multiplier of rising stability's pace with restorative justice
	lawWarCost        = 0.5  // relation cost multiplier of declaring war with interstellar law
	lawPeace          = -70  // peace threshold with it
	frontierBirths    = 1.5  // birth multiplier under the frontier myth
	frontierPeople    = 1e8  // colonies with fewer people have it
	socialCreditBonus = 10   // stability of every colony under social credit
	narrativeRelation = 15   // added to where relations settle with narrative warfare
	charterOutput     = 1.25 // mining and industry output multiplier outside the capital under chartered companies
	liquidRepublic    = 5    // every faction's satisfaction target under liquid democracy in a republic
	liquidReform      = 2    // reform progress multiplier under it
	contactRelation   = 20   // added to the relation at first contact with xenosociology
	centuryDecadence  = 0.5  // highest decadence with century planning
)

// PropagandaShift returns how much propaganda moves a faction's
// satisfaction at fatigue 0.
func (w *World) PropagandaShift() float64 {
	if w.Research.Known[TechMediaAnalytics] {
		return propagandaShift * mediaPropaganda
	}
	return propagandaShift
}

// FavoritismAnger returns the loyalty the other factions lose when one is
// pleased, at fatigue 0.
func (w *World) FavoritismAnger() float64 {
	if w.Research.Known[TechMemeticEngineering] {
		return 0
	}
	return favoritismAnger
}

// FatigueDecay returns how much fatigue from government actions falls a month.
func (w *World) FatigueDecay() float64 {
	if w.Research.Known[TechDigitalGovernment] {
		return fatigueDecay * digitalFatigue
	}
	return fatigueDecay
}

// ReformStep returns the reform progress of one push at fatigue 0.
func (w *World) ReformStep() float64 {
	if w.policyOn(PolicyLiquidDemocracy) {
		return reformStep * liquidReform
	}
	return reformStep
}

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
	return p.Contact == Contacted || p.Contact == Found && w.Research.Known[TechXenosociology]
}

// SchoolPoints returns the research points a school makes per day.
func (w *World) SchoolPoints() float64 {
	if w.Research.Known[TechUniversalEducation] {
		return educatedPoints
	}
	return SchoolPoints
}

// policing returns the stability colony c gains from its defense
// installations.
func (w *World) policing(c *Colony) float64 {
	per, limit := policingPer, float64(policingMax)
	if w.policyOn(PolicyPredictivePolicing) {
		per *= predictivePolice
	}
	if w.policyOn(PolicySurveillance) {
		limit *= surveillanceLimit
	}
	return min(per*float64(c.Count(Defense, 0)), limit)
}

// charterFactor returns the chartered companies' multiplier for colony c's
// mining and industry output.
func (w *World) charterFactor(c *Colony) float64 {
	if c.Owner == 0 && c.Body != w.Home && w.policyOn(PolicyCharteredCompanies) {
		return charterOutput
	}
	return 1
}

// goodsUse returns the consumer goods colony c's people use a day, t.
func (c *Colony) goodsUse() float64 {
	return GoodsPerPerson * (1 + c.GoodsChange) * float64(c.Population())
}

// decadenceLimit returns the highest decadence a colony reaches.
func (w *World) decadenceLimit() float64 {
	if w.Research.Known[TechCenturyPlanning] {
		return centuryDecadence
	}
	return 1
}

// wantsAdminCenter reports whether construction automation should build an
// administrative center at colony c.
func (w *World) wantsAdminCenter(c *Colony) bool {
	return c.Owner == 0 && c.Body != w.Home && w.FacilityAvailable(AdminCenter) && w.SuitsSite(c, AdminCenter, 0) == nil
}
