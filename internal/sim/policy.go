package sim

import (
	"fmt"
	"slices"
)

// Empire-wide policies. See docs/design/politics.md#catastrophes-and-decay.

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
	Name         string
	Techs        []TechID                 // any one of them makes it available; empty: always
	Satisfaction [NumFactionKinds]float64 // added to the factions' satisfaction targets
	Effects      []Effect                 // Modify effects while it is on
	Excludes     []PolicyID               // switched off when it is turned on; listed on both sides
}

// Policies is the policy table, indexed by PolicyID.
var Policies = [NumPolicies]PolicyInfo{
	PolicySafety: {Name: "safety regulation", Techs: []TechID{TechAntimatterCatalysis, TechSelfReplicators, TechStrongAI},
		Satisfaction: [NumFactionKinds]float64{Industrialists: -10}},
	PolicyPronatalism: {Name: "pronatalism"},
	PolicyWombs: {Name: "artificial wombs", Techs: []TechID{TechArtificialWombs},
		Satisfaction: [NumFactionKinds]float64{Clergy: -15}},
	PolicyPredictivePolicing: {Name: "predictive policing", Techs: []TechID{TechPredictivePolicing},
		Satisfaction: [NumFactionKinds]float64{Labor: -5}},
	PolicyFiveYearPlans: {Name: "five-year plans", Techs: []TechID{TechPlannedEconomy},
		Effects: []Effect{modify(ModConstruction, 0.25)}},
	PolicyFederation: {Name: "federation", Techs: []TechID{TechFederalCharter},
		Satisfaction: [NumFactionKinds]float64{Colonists: 10, MilitaryFaction: -10}},
	PolicyHeritage: {Name: "heritage programs", Techs: []TechID{TechCulturalPreservation},
		Satisfaction: [NumFactionKinds]float64{Clergy: 5, Scientists: -5}},
	PolicyAssemblies: {Name: "citizens' assemblies", Techs: []TechID{TechCitizensAssemblies},
		Satisfaction: [NumFactionKinds]float64{Labor: 10, Colonists: 10, Industrialists: -10, MilitaryFaction: -5}},
	PolicySurveillance: {Name: "total surveillance", Techs: []TechID{TechSurveillanceState},
		Satisfaction: [NumFactionKinds]float64{Labor: -10, Scientists: -10},
		Excludes:     []PolicyID{PolicyCognitiveLiberty}},
	PolicyBasicIncome: {Name: "basic income", Techs: []TechID{TechBasicIncome},
		Satisfaction: [NumFactionKinds]float64{Labor: 15},
		Effects:      []Effect{modify(ModGoodsUse, 0.2)}},
	PolicyFrontierMyth: {Name: "frontier myth", Techs: []TechID{TechFrontierMythology},
		Satisfaction: [NumFactionKinds]float64{Industrialists: -5}},
	PolicySocialCredit: {Name: "social credit", Techs: []TechID{TechSocialCredit},
		Satisfaction: [NumFactionKinds]float64{Labor: -5, Scientists: -10, Clergy: -5},
		Excludes:     []PolicyID{PolicyCognitiveLiberty}},
	PolicyCharteredCompanies: {Name: "chartered companies", Techs: []TechID{TechCharteredCompanies},
		Satisfaction: [NumFactionKinds]float64{Colonists: -15}},
	// In a republic every faction gets liquidRepublic more.
	PolicyLiquidDemocracy: {Name: "liquid democracy", Techs: []TechID{TechLiquidDemocracy},
		Satisfaction: [NumFactionKinds]float64{MilitaryFaction: -10}},
	PolicyCognitiveLiberty: {Name: "cognitive liberty", Techs: []TechID{TechNeuralPrivacy},
		Satisfaction: [NumFactionKinds]float64{Scientists: 15, Labor: 5},
		Excludes:     []PolicyID{PolicySurveillance, PolicySocialCredit}},
	PolicyLongevity: {Name: "longevity treatments", Techs: []TechID{TechLongevity}},
	PolicySymbionts: {Name: "alien symbionts", Techs: []TechID{TechAlienSymbiosis},
		Satisfaction: [NumFactionKinds]float64{Clergy: -15}},
	PolicyAgeless: {Name: "ageless citizens", Techs: []TechID{TechNegligibleSenescence},
		Satisfaction: [NumFactionKinds]float64{Labor: 10, Clergy: -20}},
	PolicyNavy: {Name: "standing navy", Techs: []TechID{TechMilitaryDoctrine},
		Satisfaction: [NumFactionKinds]float64{MilitaryFaction: 10},
		Effects:      []Effect{modify(ModIndustry, -0.05)}},
	PolicyDeterrence: {Name: "deterrence", Techs: []TechID{TechDeterrence}},
	PolicyMobilization: {Name: "total mobilization", Techs: []TechID{TechTotalMobilization},
		Effects: []Effect{modify(ModIndustry, 0.25), modify(ModShipbuilding, 1)}},
	PolicySecureComms: {Name: "secure communications", Techs: []TechID{TechQuantumCryptography},
		Satisfaction: [NumFactionKinds]float64{Scientists: -5}},
	PolicyDataCommons: {Name: "private data commons", Techs: []TechID{TechHomomorphicEncryption},
		Satisfaction: [NumFactionKinds]float64{Industrialists: -10},
		Effects:      []Effect{modify(ModResearch, 0.1)}},
	PolicyLedgers: {Name: "transparent ledgers", Techs: []TechID{TechZeroKnowledge},
		Satisfaction: [NumFactionKinds]float64{Industrialists: -5}},
	PolicyUploads: {Name: "uploaded minds", Techs: []TechID{TechBrainEmulation},
		Satisfaction: [NumFactionKinds]float64{Clergy: -20},
		Effects:      []Effect{modify(ModWorkforce, 0.1)}},
	PolicyMinisters: {Name: "AI ministers", Techs: []TechID{TechAlgorithmicAdministration},
		Satisfaction: [NumFactionKinds]float64{Scientists: 10, Labor: -10}},
}

func (p PolicyID) String() string { return Policies[p].Name }

// Policy effects.
const (
	safetyRisk     = 0.5  // accident risk multiplier under safety regulation
	safetyBonus    = 0.5  // share of the dangerous technologies' bonuses kept under it
	pronatalBirths = 1.5  // birth multiplier under pronatalism
	pronatalWork   = 0.95 // working share multiplier under it
	wombsFertility = 0.5  // lowest fertility with artificial wombs
)

// dangerous maps each dangerous technology to the facility type it puts at
// risk of accidents.
var dangerous = []struct {
	Tech     TechID
	Facility FacilityType
	Machines float64 // strength per running facility of the strongest uprising, before technology; 0: severe accidents strike at once
}{
	{TechAntimatterCatalysis, NuclearPlant, 0},
	{TechSelfReplicators, Factory, 3500},
	{TechStrongAI, ResearchLab, 2400},
}

// machinesPer returns the strength per running facility of technology id's
// strongest uprising, before technology.
func machinesPer(id TechID) float64 {
	for _, d := range dangerous {
		if d.Tech == id {
			return d.Machines
		}
	}
	return 0
}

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
	w.Policies[c.Policy] = c.On
	if c.On {
		for _, p := range Policies[c.Policy].Excludes {
			w.Policies[p] = false
		}
	}
	return nil
}

// policyOn reports whether policy p is on and still available: a policy
// whose technology was forgotten stops working.
func (w *World) policyOn(p PolicyID) bool { return w.Policies[p] && w.PolicyAvailable(p) }

// policySatisfaction returns what the policies add to faction k's
// satisfaction target.
func (w *World) policySatisfaction(k FactionKind) float64 {
	t := 0.0
	for p := range NumPolicies {
		if w.policyOn(p) {
			t += Policies[p].Satisfaction[k]
		}
	}
	if w.policyOn(PolicyLiquidDemocracy) && w.Politics.Government.Form == Republic {
		t += liquidRepublic
	}
	return t
}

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
