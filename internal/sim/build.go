package sim

import (
	"math"
	"slices"
)

// Building with industry points. See docs/design/economy.md#projects.

// swarmBuild multiplies the points of construction modules with swarm robotics.
const swarmBuild = 2

// BuildItem is an entry in a construction queue.
type BuildItem struct {
	Type     FacilityType
	Progress float64 // industry points done
}

// ShipOrder is a ship in a colony's shipyard queue.
type ShipOrder struct {
	Class    int     // index in World.Classes
	Progress float64 // industry points done
}

// FacilityPoints returns the industry points a facility of type t costs,
// with technology.
func (w *World) FacilityPoints(t FacilityType) float64 {
	return Facilities[t].Points * w.Modifier(ModFacilityCost)
}

// BuildPoints returns the industry points a day that colony c builds with:
// its own, and those of ships with construction modules in orbit.
func (w *World) BuildPoints(c *Colony) float64 {
	points := w.IndustryPoints(c)
	if c.Owner != 0 {
		return points
	}
	module := w.Modifier(ModIndustry)
	if w.Research.Known[TechSwarmRobotics] {
		module *= swarmBuild
	}
	for i := range w.Ships {
		if s := &w.Ships[i]; s.Stats.Build > 0 && s.Trip == nil && s.Body == c.Body && (s.Crew > 0 || s.Stats.Automated) {
			points += s.Stats.Build * module * w.ShipPower(s)
		}
	}
	return points
}

// BuildDays returns how many days colony c takes for a facility of type t
// alone; infinite if it makes no industry points.
func (w *World) BuildDays(c *Colony, t FacilityType) float64 {
	return w.FacilityPoints(t) / w.BuildPoints(c)
}

// ShipBuildDays returns how many days colony c takes for a ship of class
// stats st alone.
func (w *World) ShipBuildDays(c *Colony, st *ClassStats) float64 {
	return st.Points / (w.BuildPoints(c) * w.Modifier(ModShipbuilding))
}

// build spends colony c's industry points of the day: on the ships in its
// queue, which only the player orders, then on facilities. What an item
// leaves goes to the next one; points left over are lost. During a blockade
// ships wait.
func (w *World) build(c *Colony) {
	points := w.BuildPoints(c)
	if c.Count(Shipyard) > 0 && !c.Blockaded {
		speed := w.Modifier(ModShipbuilding)
		for points > 0 && len(c.ShipQueue) > 0 {
			o := &c.ShipQueue[0]
			cl := &w.Classes[o.Class]
			s := cl.Stats()
			if left := s.Points - o.Progress; points*speed < left {
				o.Progress += points * speed
				points = 0
				break
			} else {
				points -= max(0, left) / speed
			}
			c.ShipQueue = slices.Delete(c.ShipQueue, 0, 1)
			w.launch(c, cl, s)
		}
	}
	for points > 0 && len(c.Queue) > 0 {
		it := &c.Queue[0]
		left := w.FacilityPoints(it.Type) - it.Progress
		if points < left {
			it.Progress += points
			return
		}
		points -= max(0, left)
		t := it.Type
		c.Queue = slices.Delete(c.Queue, 0, 1)
		c.addFacilities(t, 1)
		w.event(EventConstructionDone, c.ID, false, "%s: built %v", c.Name, t)
	}
}

// credit puts points into the project colony c works on, if any.
func (c *Colony) credit(points float64) {
	switch {
	case len(c.ShipQueue) > 0:
		c.ShipQueue[0].Progress += points
	case len(c.Queue) > 0:
		c.Queue[0].Progress += points
	}
}

// milestoneBelow returns the largest number of the form 1, 2 or 5 × 10^k
// that is at most n (0 for n < 1).
func milestoneBelow(n int64) int64 {
	var best int64
	for p := int64(1); p > 0 && p <= n; p *= 10 {
		for _, m := range []int64{1, 2, 5} {
			if m*p <= n {
				best = m * p
			}
		}
		if p > math.MaxInt64/10 {
			break
		}
	}
	return best
}

// nextMilestone returns the next milestone above m.
func nextMilestone(m int64) int64 {
	if m <= 0 {
		return 1
	}
	return milestoneBelow(m * 5 / 2) // 1 to 2, 2 to 5, 5 to 10
}
