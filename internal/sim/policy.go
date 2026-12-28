package sim

import (
	"fmt"
	"slices"
)

// Empire-wide policies. See docs/design/politics.md#policies.

// PolicyID is a policy the player can turn on or off.
type PolicyID uint8

const (
	PolicySafety PolicyID = iota
	PolicyPronatalism
	PolicyWombs
	PolicyPredictivePolicing
	PolicyFiveYearPlans
	PolicyFederation
	PolicyHeritage
	PolicyAssemblies
	PolicySurveillance
	PolicyBasicIncome
	PolicyFrontierMyth
	PolicySocialCredit
	PolicyCharteredCompanies
	PolicyLiquidDemocracy
	PolicyCognitiveLiberty
	PolicyLongevity
	PolicySymbionts
	PolicyAgeless
	PolicyNavy
	PolicyDeterrence
	PolicyMobilization // only while at war
	PolicySecureComms
	PolicyDataCommons
	PolicyLedgers
	PolicyUploads
	PolicyMinisters

	NumPolicies
)

// PolicyInfo describes a policy. Effects that are not listed here are in
// the rules they change, behind policyOn.
type PolicyInfo struct {
	Name     string
	Techs    []TechID   // any one of them makes it available; empty: always
	Effects  []Effect   // Modify effects while it is on
	Excludes []PolicyID // switched off when it is turned on; listed on both sides

	Stability     float64   // points on every world
	SeatStability float64   // points in the capital only
	Loyalty       float64   // points on every world
	Banned        []Faction // in power in the central government, they forbid it; elsewhere it costs their loyalty
	Wanted        []Faction // it raises their loyalty
}

// Policies is the policy table, indexed by PolicyID.
var Policies = [NumPolicies]PolicyInfo{
	PolicySafety: {Name: "safety regulation",
		Techs:  []TechID{TechIndustrialRobotics, TechRobotScientists, TechAntimatterCatalysis},
		Wanted: []Faction{Luddites}},
	PolicyPronatalism: {Name: "pronatalism",
		Wanted: []Faction{Militarists, Moralists}},
	PolicyWombs: {Name: "artificial wombs", Techs: []TechID{TechArtificialWombs},
		Stability: -5,
		Banned:    []Faction{Moralists, Luddites}, Wanted: []Faction{Transhumanists}},
	PolicyPredictivePolicing: {Name: "predictive policing", Techs: []TechID{TechPredictivePolicing},
		Loyalty: -5,
		Banned:  []Faction{Populists}, Wanted: []Faction{Algocrats}},
	PolicyFiveYearPlans: {Name: "five-year plans", Techs: []TechID{TechPlannedEconomy},
		Effects: []Effect{modify(ModIndustry, 0.25)},
		Banned:  []Faction{Populists, Hedonists}, Wanted: []Faction{Technocrats, Algocrats}},
	PolicyFederation: {Name: "federation", Techs: []TechID{TechFederalCharter},
		SeatStability: -5, Loyalty: 10,
		Banned: []Faction{Militarists}},
	PolicyHeritage: {Name: "heritage programs", Techs: []TechID{TechCulturalPreservation}, Stability: -5,
		Banned: []Faction{Transhumanists, Hedonists}, Wanted: []Faction{Moralists, Luddites}},
	PolicyAssemblies: {Name: "citizens' assemblies", Techs: []TechID{TechCitizensAssemblies},
		Effects: []Effect{modify(ModLabor, -0.25)}, Stability: 5, Loyalty: 5,
		Banned: []Faction{Militarists, Technocrats, Algocrats}, Wanted: []Faction{Populists, Uprights}},
	PolicySurveillance: {Name: "total surveillance", Techs: []TechID{TechSurveillanceState},
		Excludes: []PolicyID{PolicyCognitiveLiberty}, Stability: -5, Loyalty: -5,
		Banned: []Faction{Populists}, Wanted: []Faction{Militarists}},
	PolicyBasicIncome: {Name: "basic income", Techs: []TechID{TechBasicIncome},
		Effects: []Effect{modify(ModIndulgenceNeed, 0.2)}, Stability: 10,
		Banned: []Faction{Militarists}, Wanted: []Faction{Populists, Hedonists}},
	PolicyFrontierMyth: {Name: "frontier myth", Techs: []TechID{TechFrontierMythology}, Loyalty: -5},
	PolicySocialCredit: {Name: "social credit", Techs: []TechID{TechSocialCredit},
		Excludes: []PolicyID{PolicyCognitiveLiberty}, Stability: 10, Loyalty: -10,
		Banned: []Faction{Populists, Hedonists}, Wanted: []Faction{Moralists, Algocrats}},
	PolicyCharteredCompanies: {Name: "chartered companies", Techs: []TechID{TechCharteredCompanies},
		Loyalty: -10,
		Banned:  []Faction{Uprights}},
	PolicyLiquidDemocracy: {Name: "liquid democracy", Techs: []TechID{TechLiquidDemocracy},
		Stability: -5,
		Banned:    []Faction{Militarists, Algocrats}, Wanted: []Faction{Populists}},
	PolicyCognitiveLiberty: {Name: "cognitive liberty", Techs: []TechID{TechNeuralPrivacy},
		Excludes: []PolicyID{PolicySurveillance, PolicySocialCredit}, Stability: 5, Loyalty: 5,
		Banned: []Faction{Militarists}, Wanted: []Faction{Transhumanists}},
	PolicyLongevity: {Name: "longevity treatments", Techs: []TechID{TechLongevity},
		Wanted: []Faction{Transhumanists, Hedonists}},
	PolicySymbionts: {Name: "alien symbionts", Techs: []TechID{TechAlienSymbiosis},
		Stability: -5,
		Banned:    []Faction{Moralists, Xenophobes, Luddites}, Wanted: []Faction{Transhumanists}},
	PolicyAgeless: {Name: "ageless citizens", Techs: []TechID{TechNegligibleSenescence},
		Banned: []Faction{Moralists, Luddites}, Wanted: []Faction{Transhumanists, Hedonists}},
	PolicyNavy: {Name: "standing navy", Techs: []TechID{TechMilitaryDoctrine},
		Effects: []Effect{modify(ModIndustry, -0.05)},
		Wanted:  []Faction{Militarists, Xenophobes}},
	PolicyDeterrence: {Name: "deterrence", Techs: []TechID{TechDeterrence},
		Wanted: []Faction{Militarists, Xenophobes}},
	PolicyMobilization: {Name: "total mobilization", Techs: []TechID{TechTotalMobilization},
		Effects: []Effect{modify(ModIndustry, 0.25), modify(ModShipbuilding, 1)}, Stability: -15,
		Banned: []Faction{Hedonists}, Wanted: []Faction{Militarists, Xenophobes}},
	PolicySecureComms: {Name: "secure communications", Techs: []TechID{TechQuantumCryptography}, Loyalty: -5,
		Banned: []Faction{Uprights}, Wanted: []Faction{Militarists}},
	PolicyDataCommons: {Name: "private data commons", Techs: []TechID{TechHomomorphicEncryption},
		Effects: []Effect{modify(ModResearch, 0.1)}, Stability: -5,
		Banned: []Faction{Luddites}, Wanted: []Faction{Technocrats}},
	PolicyLedgers: {Name: "transparent ledgers", Techs: []TechID{TechZeroKnowledge}, Stability: -5, Loyalty: 10,
		Wanted: []Faction{Uprights}},
	PolicyUploads: {Name: "uploaded minds", Techs: []TechID{TechBrainEmulation},
		Effects: []Effect{modify(ModWorkforce, 0.1)}, Stability: -5,
		Banned: []Faction{Moralists, Luddites}, Wanted: []Faction{Transhumanists}},
	PolicyMinisters: {Name: "AI ministers", Techs: []TechID{TechAlgorithmicAdministration},
		Effects: []Effect{modify(ModIndustry, 0.1), modify(ModResearch, 0.1)}, Stability: -10,
		Banned: []Faction{Moralists, Luddites}, Wanted: []Faction{Technocrats, Algocrats}},
}

func (p PolicyID) String() string { return Policies[p].Name }

// Policy effects.
const (
	safetyRisk     = 0.5  // accident risk multiplier under safety regulation
	safetyBonus    = 0.5  // share of the bonuses of dangerous technologies and facilities kept under it
	pronatalBirths = 1.5  // birth multiplier under pronatalism
	pronatalWork   = 0.95 // working share multiplier under it
	wombsFertility = 0.5  // lowest fertility with artificial wombs
)

// dangerous lists the technologies whose bonuses safety regulation cuts.
var dangerous = []TechID{TechAntimatterCatalysis, TechSelfReplicators, TechStrongAI}

// PolicyAvailable reports whether policy p can be turned on.
func (w *World) PolicyAvailable(p PolicyID) bool {
	if p >= NumPolicies || (p == PolicyMobilization && w.Wars() == 0) {
		return false
	}
	techs := Policies[p].Techs
	return len(techs) == 0 || slices.ContainsFunc(techs, func(t TechID) bool { return w.Research.Known[t] })
}

// SetPolicy turns a policy on or off. Turning one on switches off those it
// excludes.
type SetPolicy struct {
	Policy PolicyID
	On     bool
}

func (c SetPolicy) apply(w *World) error {
	if c.Policy >= NumPolicies {
		return fmt.Errorf("unknown policy %d", c.Policy)
	}
	if c.On && !w.PolicyAvailable(c.Policy) {
		if c.Policy == PolicyMobilization && w.Research.Known[TechTotalMobilization] {
			return fmt.Errorf("%v needs a war", c.Policy)
		}
		return fmt.Errorf("%v needs a technology first", c.Policy)
	}
	if c.On && w.PolicyBanned(c.Policy) {
		return fmt.Errorf("the %v in the central government forbid %v", w.Ruling(), c.Policy)
	}
	w.Policies[c.Policy] = c.On
	if c.On {
		for _, p := range Policies[c.Policy].Excludes {
			w.Policies[p] = false
		}
	}
	return nil
}

// PolicyBanned reports whether the faction in power in the central government
// forbids policy p.
func (w *World) PolicyBanned(p PolicyID) bool {
	return slices.Contains(Policies[p].Banned, w.Ruling())
}

// banPolicies switches off the policies that the faction in power in the
// central government forbids.
func (w *World) banPolicies() {
	for p := range NumPolicies {
		if w.Policies[p] && w.PolicyBanned(p) {
			w.Policies[p] = false
			w.event(EventRegimeChange, -1, false, "The %v in the central government forbid %v: the policy ends", w.Ruling(), p)
		}
	}
}

// policyOn reports whether policy p is on and still available: a policy
// whose technology was forgotten stops working.
func (w *World) policyOn(p PolicyID) bool { return w.Policies[p] && w.PolicyAvailable(p) }

// policyFactor returns the policies' multiplier for modifier m. Percentages
// multiply: +20% twice is ×1.44.
func (w *World) policyFactor(m Modifier) float64 {
	v := 1.0
	for p := range NumPolicies {
		if !w.policyOn(p) {
			continue
		}
		for _, e := range Policies[p].Effects {
			if e.Modifier == m {
				v *= 1 + e.Value
			}
		}
	}
	return v
}
