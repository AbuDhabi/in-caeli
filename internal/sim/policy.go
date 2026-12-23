package sim

import "fmt"

// Empire-wide policies. See docs/design/politics.md#catastrophes-and-decay.

// PolicyID is a policy the player can turn on or off.
type PolicyID uint8

const (
	PolicySafety PolicyID = iota
	PolicyPronatalism
	PolicyWombs
	PolicySecureComms
	PolicyDataCommons
	PolicyLedgers
	PolicyUploads
	PolicyMinisters

	NumPolicies
)

var policyNames = [NumPolicies]string{"safety regulation", "pronatalism", "artificial wombs",
	"secure communications", "private data commons", "transparent ledgers", "uploaded minds", "AI ministers"}

func (p PolicyID) String() string { return policyNames[p] }

// Policy effects.
const (
	safetyRisk     = 0.5  // accident risk multiplier under safety regulation
	safetyBonus    = 0.5  // share of the dangerous technologies' bonuses kept under it
	safetyIndustry = 10   // industrialists' satisfaction target lost under it
	pronatalBirths = 1.5  // birth multiplier under pronatalism
	pronatalWork   = 0.95 // working share multiplier under it
	wombsFertility = 0.5  // lowest fertility with artificial wombs
	wombsClergy    = 15   // the clergy's satisfaction target lost with them
)

// dangerous maps each dangerous technology to the facility type it puts at
// risk of accidents.
var dangerous = []struct {
	Tech     TechID
	Facility FacilityType
}{
	{TechAntimatterCatalysis, NuclearPlant},
	{TechSelfReplicators, Factory},
	{TechStrongAI, ResearchLab},
}

// PolicyAvailable reports whether policy p can be turned on.
func (w *World) PolicyAvailable(p PolicyID) bool {
	switch p {
	case PolicySafety:
		for _, d := range dangerous {
			if w.Research.Known[d.Tech] {
				return true
			}
		}
		return false
	case PolicyWombs:
		return w.Research.Known[TechArtificialWombs]
	case PolicySecureComms:
		return w.Research.Known[TechQuantumCryptography]
	case PolicyDataCommons:
		return w.Research.Known[TechHomomorphicEncryption]
	case PolicyLedgers:
		return w.Research.Known[TechZeroKnowledge]
	case PolicyUploads:
		return w.Research.Known[TechBrainEmulation]
	case PolicyMinisters:
		return w.Research.Known[TechAlgorithmicAdministration]
	}
	return p < NumPolicies
}

// SetPolicy turns a policy on or off.
type SetPolicy struct {
	Policy PolicyID
	On     bool
}

func (c SetPolicy) apply(w *World) error {
	if c.Policy >= NumPolicies {
		return fmt.Errorf("unknown policy %d", c.Policy)
	}
	if c.On && !w.PolicyAvailable(c.Policy) {
		return fmt.Errorf("%v needs a technology first", c.Policy)
	}
	w.Policies[c.Policy] = c.On
	return nil
}

// policyOn reports whether policy p is on and still available: a policy
// whose technology was forgotten stops working.
func (w *World) policyOn(p PolicyID) bool { return w.Policies[p] && w.PolicyAvailable(p) }

// policySatisfaction returns what the policies add to faction k's
// satisfaction target.
func (w *World) policySatisfaction(k FactionKind) float64 {
	t := 0.0
	if k == Industrialists && w.policyOn(PolicySafety) {
		t -= safetyIndustry
	}
	if k == Clergy && w.policyOn(PolicyWombs) {
		t -= wombsClergy
	}
	return t + w.computingSatisfaction(k)
}
