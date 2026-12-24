package sim

import (
	"math"
	"slices"
)

// Building with industry points. See docs/design/economy.md#projects.

// swarmBuild multiplies the points of construction modules with swarm robotics.
const swarmBuild = 2

// BuildItem is an entry in a colony's project queue: a facility or a ship.
type BuildItem struct {
	Ship     bool // a ship of class Class, else a facility of type Type
	Type     FacilityType
	Class    int     // index in World.Classes
	Progress float64 // industry points done
}

// FacilityPoints returns the industry points a facility of type t costs at
// colony c, with technology.
func (w *World) FacilityPoints(c *Colony, t FacilityType) float64 {
	points := Facilities[t].Points * w.Modifier(ModFacilityCost)
	if Facilities[t].Planetary {
		points *= w.Bodies[c.Body].area()
	}
	return points
}

// ItemPoints returns the industry points project it costs at colony c.
func (w *World) ItemPoints(c *Colony, it *BuildItem) float64 {
	if it.Ship {
		st := w.Classes[it.Class].Stats()
		return st.Points
	}
	return w.FacilityPoints(c, it.Type)
}

// ItemName returns what project it builds.
func (w *World) ItemName(it *BuildItem) string {
	if it.Ship {
		return w.Classes[it.Class].Name
	}
	return it.Type.String()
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
	return w.FacilityPoints(c, t) / w.BuildPoints(c)
}

// ShipBuildDays returns how many days colony c takes for a ship of class
// stats st alone.
func (w *World) ShipBuildDays(c *Colony, st *ClassStats) float64 {
	return st.Points / (w.BuildPoints(c) * w.Modifier(ModShipbuilding))
}

// build spends colony c's industry points of the day on its queue in order.
// What an item leaves goes to the next one; points left over are lost. Ships
// wait without a shipyard and during a blockade, and what is behind them
// goes first.
func (w *World) build(c *Colony) {
	points := w.BuildPoints(c)
	for points > 0 {
		i := slices.IndexFunc(c.Queue, func(it BuildItem) bool {
			return !it.Ship || c.Has(Shipyard) && !c.Blockaded
		})
		if i < 0 {
			return
		}
		it := &c.Queue[i]
		speed := 1.0
		if it.Ship {
			speed = w.Modifier(ModShipbuilding)
		}
		left := w.ItemPoints(c, it) - it.Progress
		if points*speed < left {
			it.Progress += points * speed
			return
		}
		points -= max(0, left) / speed
		done := *it
		c.Queue = slices.Delete(c.Queue, i, i+1)
		if done.Ship {
			cl := &w.Classes[done.Class]
			w.launch(c, cl, cl.Stats())
			continue
		}
		c.Facilities[done.Type] = true
		w.event(EventConstructionDone, c.ID, false, "%s: built %v", c.Name, done.Type)
	}
}

// credit puts points into the project at the front of c's queue, if any.
func (c *Colony) credit(points float64) {
	if len(c.Queue) > 0 {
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
