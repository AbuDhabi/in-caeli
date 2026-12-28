package sim

import (
	"fmt"
	"math"
)

// Faction is a political movement. One of them is in power on every world and
// limits how its workers can be allocated. See docs/design/politics.md#factions.
type Faction uint8

const (
	Populists Faction = iota
	Militarists
	Moralists

	NumFactions
)

var factionNames = [NumFactions]string{"populists", "militarists", "moralists"}

func (f Faction) String() string { return factionNames[f] }

const militaristIndulgence = 0.5 // most of the need for indulgences that militarists allow

// laborFactor is how freely workers change jobs under each faction.
var laborFactor = [NumFactions]float64{Populists: 0.75, Militarists: 1.25, Moralists: 1}

// Government is the central government, which sits in the capital above the
// local governments of all worlds, that of the capital too (human).
type Government struct {
	Faction  Faction // in power
	NextCoup Time    // no coup attempt against it before this
}

// SetStartFaction puts f in power in the central government and on the home
// world of a new game (start.faction).
func (w *World) SetStartFaction(f Faction) {
	c := w.Capital()
	c.Faction, w.Central.Faction = f, f
	c.Target = w.AutoTarget(c)
	c.Share = c.Target
}

// Ruling returns the faction in power in the central government.
func (w *World) Ruling() Faction { return w.Central.Faction }

// JobLimits returns the lowest and the highest target the faction in power
// at colony c allows for job j, while the others stay at targets t.
func (w *World) JobLimits(c *Colony, t [NumJobs]float64, j Job) (lo, hi float64) {
	hi = 1
	if w.Adrift(c) {
		return lo, hi
	}
	need := func(j Job) float64 { return min(1, w.JobNeed(c, j)) }
	switch {
	case c.Faction == Populists && j == JobLifeSupport:
		lo = need(j)
	case c.Faction == Populists && j == JobIndulgences:
		if !math.IsInf(w.JobNeed(c, j), 1) {
			lo = min(need(j), 1-need(JobLifeSupport)) // life support comes first
		}
	case c.Faction == Militarists && j == JobIndulgences:
		hi = min(1, militaristIndulgence*w.JobNeed(c, j))
	case c.Faction == Moralists && j == JobIndulgences:
		hi = need(j)
	case c.Faction == Moralists && j == JobResearch:
		hi = t[JobLifeSupport]
	}
	return lo, hi
}

// limited returns the targets nearest to t that the faction in power at
// colony c allows. Workers a job has too many of go to industry; those it
// lacks come from the jobs that cover no need, then from what the other need has
// beyond its own.
func (w *World) limited(c *Colony, t [NumJobs]float64) [NumJobs]float64 {
	var lo [NumJobs]float64
	for _, j := range []Job{JobLifeSupport, JobIndulgences, JobResearch} {
		var hi float64
		lo[j], hi = w.JobLimits(c, t, j)
		if t[j] > hi {
			t[JobIndustry] += t[j] - hi
			t[j] = hi
		}
	}
	for _, j := range []Job{JobLifeSupport, JobIndulgences} {
		lack := lo[j] - t[j]
		if lack <= 0 {
			continue
		}
		t[j] = lo[j]
		if free := freeShare(t); free > 0 {
			keep := max(0, 1-lack/free)
			for _, f := range freeJobs {
				t[f] *= keep
			}
			lack = max(0, lack-free)
		}
		t[JobLifeSupport+JobIndulgences-j] -= lack // the other need
	}
	return t
}

// TargetWith returns colony c's job targets with job j set to share, as far
// as the faction in power allows. See Colony.WithTarget.
func (w *World) TargetWith(c *Colony, j Job, share float64) [NumJobs]float64 {
	lo, hi := w.JobLimits(c, c.Target, j)
	return w.limited(c, c.WithTarget(j, min(max(share, lo), hi)))
}

// FactionLimits says what faction f limits, for the UI.
func FactionLimits(f Faction) string {
	switch f {
	case Populists:
		return "life support and indulgences not below the need"
	case Militarists:
		return fmt.Sprintf("indulgences not above %.0f%% of the need", 100*militaristIndulgence)
	}
	return "indulgences not above the need, research not above life support"
}
