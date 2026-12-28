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
	return fmt.Sprintf("Limits the targets: %s.\nThe likeliest to attempt a coup: the %v.", sim.FactionLimits(c.Faction), w.LikelyCoup(c, c.Faction))
}

const (
	stabilityTip = "How orderly the people are.\nFrom best to worst: placid, orderly, strikes (output 90%), riots (75%), insurgency (50%), anarchy (30%).\nThe worse, the less the people follow your targets for their work, and the likelier a coup or a civil war; rioters destroy facilities."
	loyaltyTip   = "Of the local government to the central government.\nFrom best to worst: devoted, loyal, wavering, resentful, rebellious.\nA resentful world may demand independence, a rebellious one declare it. Patronage and warships in the system raise it."
)
