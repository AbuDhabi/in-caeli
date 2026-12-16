package sim

import "fmt"

// Compliance: the government carries out the cabal's orders only while the
// cabal has enough influence over it. See docs/design/politics.md.

// obeyLevel is the government influence at and above which every order is
// carried out. Below it, an order is carried out with chance influence/obeyLevel.
const obeyLevel = 50

// cabalCommand marks commands the cabal carries out itself (political
// actions) or that only set its own automation policies. The government
// cannot ignore them.
type cabalCommand interface{ cabal() }

func (Sway) cabal()                    {}
func (Propaganda) cabal()              {}
func (BackLeader) cabal()              {}
func (Suppress) cabal()                {}
func (Coup) cabal()                    {}
func (Reform) cabal()                  {}
func (SetPoliticsMode) cabal()         {}
func (AcceptPoliticsProposal) cabal()  {}
func (SetConstructionMode) cabal()     {}
func (SetConstructionPriority) cabal() {}
func (SetResearchMode) cabal()         {}
func (SetResearchPolicy) cabal()       {}
func (SetSurveyMode) cabal()           {}
func (SetLogisticsMode) cabal()        {}
func (SetDefenseMode) cabal()          {}

// GovernmentControlled reports whether the government follows its own
// preferences instead of the cabal's policies.
func (w *World) GovernmentControlled() bool {
	return w.Politics.Active() && w.Politics.Government.Influence < obeyLevel
}

// ignores decides whether the government ignores the order cmd.
func (w *World) ignores(cmd Command) bool {
	if _, ok := cmd.(cabalCommand); ok || !w.GovernmentControlled() {
		return false
	}
	return w.rand().Float64() >= w.Politics.Government.Influence/obeyLevel
}

// errIgnored is returned for an order the government ignored.
var errIgnored = fmt.Errorf("the government ignored the order")

// govCategory is the construction category each faction wants.
var govCategory = [NumFactionKinds]Category{Labor: CatHousing, Industrialists: CatIndustry,
	MilitaryFaction: CatMilitary, Scientists: CatResearch, Clergy: CatHousing, Colonists: CatIndustry}

// govField is the research field each faction wants.
var govField = [NumFactionKinds]Field{Labor: Biology, Industrialists: Engineering,
	MilitaryFaction: Military, Scientists: Physics, Clergy: Society, Colonists: Engineering}

// constructionPriority returns the construction policy weights colony c's
// automation uses: the player's, or the government's when it ignores the
// cabal (1 each, plus 3 for what each coalition faction wants).
func (w *World) constructionPriority(c *Colony) [NumCategories]float64 {
	if c.Owner != 0 || !w.GovernmentControlled() {
		return c.Construction.Priority
	}
	p := [NumCategories]float64{1, 1, 1, 1}
	for _, k := range w.Politics.Coalition() {
		p[govCategory[k]] += 3
	}
	return p
}

// researchPolicy returns the research focus policy automation uses: the
// player's, or the government's (2 each, plus 4 for each coalition
// faction's field).
func (w *World) researchPolicy() [NumFields]float64 {
	if !w.GovernmentControlled() {
		return w.Research.Auto.Policy
	}
	var p [NumFields]float64
	for f := range p {
		p[f] = 2
	}
	for _, k := range w.Politics.Coalition() {
		p[govField[k]] += 4
	}
	return p
}
