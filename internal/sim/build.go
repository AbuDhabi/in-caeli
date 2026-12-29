package sim

import (
	"math"
	"slices"
	"strings"
)

// Building with industry points. See docs/design/economy.md#projects.

// swarmBuild multiplies the points of construction modules with swarm robotics.
const swarmBuild = 2

// BuildItem is an entry in a project queue: a facility, a ship, a habitat or a
// unit of robots.
type BuildItem struct {
	Ship     bool         // a ship of class Class
	Habitat  ColonyType   // a habitat of this type; Surface for none
	Robots   bool         // a robot marine battalion or, with Army, a robot army
	Army     bool         //
	Type     FacilityType // otherwise a facility of this type
	Class    int          // index in World.Classes
	Progress float64      // industry points done
}

// orbital reports whether it is a ship or a habitat, which only shipyards and
// construction ships build.
func (it *BuildItem) orbital() bool { return it.Ship || it.Habitat != Surface }

// Builds reports whether it is a facility of type t.
func (it *BuildItem) Builds(t FacilityType) bool { return !it.orbital() && !it.Robots && it.Type == t }

// FacilityPoints returns the industry points a facility of type t costs at
// colony c, with technology.
func (w *World) FacilityPoints(c *Colony, t FacilityType) float64 {
	return w.ItemPoints(c.Body, &BuildItem{Type: t})
}

// ItemPoints returns the industry points project it costs at body b, or for a
// free habitat those that its build time is worth.
func (w *World) ItemPoints(b BodyID, it *BuildItem) float64 {
	switch {
	case it.Ship:
		st := w.Classes[it.Class].Stats()
		return st.Points
	case it.Habitat != Surface:
		return Habitats[it.Habitat].Points
	case it.Robots:
		return RobotPoints(it.Army)
	}
	points := Facilities[it.Type].Points * w.Modifier(ModFacilityCost)
	if Facilities[it.Type].Planetary {
		points *= w.Bodies[b].area()
	}
	return points
}

// ItemName returns what project it builds.
func (w *World) ItemName(it *BuildItem) string {
	switch {
	case it.Ship:
		return w.Classes[it.Class].Name
	case it.Habitat != Surface:
		return it.Habitat.String()
	case it.Robots:
		_, name, _ := strings.Cut(robotUnit(it.Army).String(), " ")
		return name
	}
	return it.Type.String()
}

// ShipBuildPoints returns the industry points a day that the construction
// modules of ship s make where it is: none under way, or with an enemy fleet
// in the same orbit.
func (w *World) ShipBuildPoints(s *Ship) float64 {
	if !s.constructs() || w.hostileAt(s.Body) {
		return 0
	}
	points := s.Stats.Build * w.Modifier(ModIndustry) * w.ShipOutput(s)
	if w.Research.Known[TechSwarmRobotics] {
		points *= swarmBuild
	}
	return points
}

// BuildDays returns how many days colony c takes for a facility of type t
// alone; infinite if it makes no industry points.
func (w *World) BuildDays(c *Colony, t FacilityType) float64 {
	return w.FacilityPoints(c, t) / w.IndustryPoints(c)
}

// robotUnit returns the robot army, or marine battalion.
func robotUnit(army bool) Unit {
	if army {
		return UnitRobotArmy
	}
	return UnitRobotMarines
}

// RobotPoints returns the industry points of a robot army, or marine battalion.
func RobotPoints(army bool) float64 {
	if army {
		return robotArmyPoints
	}
	return robotMarinePoints
}

// OrbitalDays returns how many days a builder that makes rate industry points
// a day takes for a ship or habitat of price points alone.
func (w *World) OrbitalDays(points, rate float64) float64 {
	return points / (rate * w.Modifier(ModShipbuilding))
}

// canBuild reports whether colony c can work on it now. Ships and habitats
// wait without a shipyard and during a blockade.
func (c *Colony) canBuild(it *BuildItem) bool {
	return !it.orbital() || c.Has(Shipyard) && !c.Blockaded
}

// QueueDays returns in how many days each project in colony c's queue is done
// at today's output: infinite for one that waits. Free habitats go on next to
// the rest, one after the other.
func (w *World) QueueDays(c *Colony) []float64 {
	days, rate := make([]float64, len(c.Queue)), w.IndustryPoints(c)
	var paid, free float64
	for i := range c.Queue {
		it := &c.Queue[i]
		if !c.canBuild(it) {
			days[i] = math.Inf(1)
			continue
		}
		sum := &paid
		if w.FreeHabitat(it.Habitat, c.Body) {
			sum = &free
		}
		left := max(0, w.ItemPoints(c.Body, it)-it.Progress)
		if it.orbital() {
			*sum += w.OrbitalDays(left, rate)
		} else {
			*sum += left / rate
		}
		days[i] = *sum
	}
	return days
}

// build spends colony c's industry points of the day on its queue, and what
// that leaves on infrastructure. It may add colonies, so c is not valid
// afterwards.
func (w *World) build(c *Colony) {
	id := c.ID
	left := w.work(&c.Queue, w.IndustryPoints(c), c.Body, c, c.Name, c.canBuild)
	w.buildInfrastructure(&w.Colonies[id], left)
}

// shipsBuild has the construction ships work on their queues for a day. A
// ship that needs a crew takes it from the biggest colony of ours at the same
// body, and waits without one.
func (w *World) shipsBuild() {
	for i := range len(w.Ships) { // new ships start tomorrow
		s := &w.Ships[i]
		points := w.ShipBuildPoints(s)
		if len(s.Queue) == 0 || points == 0 {
			continue
		}
		q := s.Queue // launching can move w.Ships
		w.work(&q, points, s.Body, nil, s.Name, func(it *BuildItem) bool {
			if it.Ship {
				return w.CanCrew(&w.Classes[it.Class], w.Ships[i].Body)
			}
			return w.SuitsHabitat(it.Habitat, w.Ships[i].Body) == nil // it may have moved out of a belt
		})
		w.Ships[i].Queue = q
	}
}

// work spends points on queue q of a builder at body b, in order, skipping
// what can says has to wait. What an item leaves goes to the next one; it
// returns the points left over. The first free habitat goes on next to that,
// as fast as all the points would build it. c is the builder if it is a colony, else nil.
func (w *World) work(q *[]BuildItem, points float64, b BodyID, c *Colony, builder string, can func(*BuildItem) bool) float64 {
	var habitats []ColonyType
	next := func(free bool) int {
		return slices.IndexFunc(*q, func(it BuildItem) bool { return w.FreeHabitat(it.Habitat, b) == free && can(&it) })
	}
	if i := next(true); i >= 0 {
		it := &(*q)[i]
		it.Progress += points * w.Modifier(ModShipbuilding)
		if it.Progress >= w.ItemPoints(b, it) {
			habitats = append(habitats, it.Habitat)
			*q = slices.Delete(*q, i, i+1)
		}
	}
	for points > 0 {
		i := next(false)
		if i < 0 {
			break
		}
		it := &(*q)[i]
		speed := 1.0
		if it.orbital() {
			speed = w.Modifier(ModShipbuilding)
		}
		left := w.ItemPoints(b, it) - it.Progress
		if points*speed < left {
			it.Progress += points * speed
			points = 0
			break
		}
		points -= max(0, left) / speed
		done := *it
		*q = slices.Delete(*q, i, i+1)
		switch {
		case done.Ship:
			from, cl := c, &w.Classes[done.Class]
			if from == nil {
				from = w.ownAt(b, nil)
			}
			w.launchAt(b, from, cl, cl.Stats(), builder)
		case done.Habitat != Surface:
			habitats = append(habitats, done.Habitat)
		case done.Robots:
			u := robotUnit(done.Army)
			c.force(u).add([]Origin{{c.ID, u.Size()}})
			w.event(EventConstructionDone, c.ID, false, "%s: built %v", c.Name, u)
		default:
			c.Facilities[done.Type] = true
			w.event(EventConstructionDone, c.ID, false, "%s: built %v", c.Name, done.Type)
		}
	}
	// Last, since they move w.Colonies, and with it c and its queue.
	for _, t := range habitats {
		w.addHabitat(t, b, builder)
	}
	return points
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
