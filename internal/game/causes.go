package game

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

// Stability and loyalty show as words, and their causes with marks, never as
// numbers. See docs/design/politics.md#what-the-player-sees.

// strongCause is from how many points on a cause has a double mark.
const strongCause = 10

// mark returns the mark of a cause of v points: ++, +, − or −−.
func mark(v float64) string {
	m := "+"
	if v < 0 {
		m = "−"
	}
	if math.Abs(v) >= strongCause {
		m += m
	}
	return m
}

// causesText lists parts with their marks, a line each, the strongest first.
func causesText(parts []sim.Cause) string {
	parts = slices.DeleteFunc(slices.Clone(parts), func(c sim.Cause) bool { return math.Abs(c.Value) < 0.5 })
	slices.SortStableFunc(parts, func(a, b sim.Cause) int { return cmp.Compare(math.Abs(b.Value), math.Abs(a.Value)) })
	lines := make([]string, len(parts))
	for i, c := range parts {
		lines[i] = mark(c.Value) + " " + c.Name
	}
	return strings.Join(lines, "\n")
}

// heading says where a measure goes, if that has another word than now.
func heading(now, target string) string {
	if now == target {
		return ""
	}
	return "Heading for: " + target + ".\n"
}

// stabilityTipOf explains colony c's stability.
func stabilityTipOf(w *sim.World, c *sim.Colony) string {
	return heading(sim.StabilityWord(c.Stability), sim.StabilityWord(w.StabilityTarget(c))) + causesText(w.StabilityBreakdown(c)) + "\n" + stabilityTip
}

// loyaltyTipOf explains colony c's loyalty.
func loyaltyTipOf(w *sim.World, c *sim.Colony) string {
	return heading(sim.LoyaltyWord(c.Loyalty), sim.LoyaltyWord(w.LoyaltyTarget(c))) + causesText(w.LoyaltyBreakdown(c)) + "\n" + loyaltyTip
}

// factionTipOf explains the faction in power at colony c.
func factionTipOf(w *sim.World, c *sim.Colony) string {
	return factionText(w, c.Faction) + fmt.Sprintf("\nThe likeliest to attempt a coup: the %v.", w.LikelyCoup(c, c.Faction))
}

// factionText says what worlds under faction f are like: the limits on their
// targets, and what makes them loyal.
func factionText(w *sim.World, f sim.Faction) string {
	lines := []string{"Sets no limits on the targets."}
	if s := sim.FactionLimits(f); s != "" {
		lines[0] = "Limits the targets: " + s + "."
	}
	if s := sim.FactionMood(f); s != "" {
		lines = append(lines, title(s)+".")
	}
	var wants, rejects []string
	for id := range sim.NumPolicies {
		if !w.PolicyAvailable(id) {
			continue
		}
		if slices.Contains(sim.Policies[id].Wanted, f) {
			wants = append(wants, id.String())
		}
		if slices.Contains(sim.Policies[id].Banned, f) {
			rejects = append(rejects, id.String())
		}
	}
	if len(wants) > 0 {
		lines = append(lines, "More loyal with: "+strings.Join(wants, ", ")+".")
	}
	if len(rejects) > 0 {
		lines = append(lines, "Less loyal with: "+strings.Join(rejects, ", ")+".")
	}
	return strings.Join(lines, "\n")
}

const (
	stabilityTip = "How orderly the people are.\nFrom best to worst: placid, orderly, strikes (output 90%), riots (75%), insurgency (50%), anarchy (30%).\nThe worse, the less the people follow your targets for their work, the more patronage their government expects, and the likelier a coup or a civil war; rioters destroy facilities."
	loyaltyTip   = "Of the local government to the central government.\nFrom best to worst: devoted, loyal, wavering, resentful, rebellious.\nA resentful world may demand independence, a rebellious one declare it. Patronage and warships in the system raise it."
)
