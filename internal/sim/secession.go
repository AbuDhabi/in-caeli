package sim

import (
	"fmt"
	"slices"
)

// PolityID identifies a polity. 0 is the player's.
type PolityID int32

// secessionMonths is how long a colony stays in the secession stage
// before it leaves.
const secessionMonths = 3

// secessionStep counts months in the secession stage for colonies other
// than the capital, and lets them go.
func (w *World) secessionStep() {
	capital := w.capital()
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if c.Owner != 0 || c == capital || c.Population() == 0 {
			continue // empty colonies cannot secede
		}
		if c.Unrest < SecessionStage || c.Uprising != nil {
			c.SecedeMonths = 0
			continue
		}
		c.SecedeMonths++
		if c.SecedeMonths >= secessionMonths {
			w.secede(c)
		}
	}
}

// secede moves colony c to a new computer polity.
func (w *World) secede(c *Colony) {
	id := PolityID(len(w.Polities) + 1)
	name := c.Name + " Free State"
	w.Polities = append(w.Polities, Polity{ID: id, Name: name, Level: -1, HomeSystem: w.SystemOf(c.Body), Home: c.Body,
		Systems: []SystemID{w.SystemOf(c.Body)}, Form: w.Politics.Government.Form, Stability: c.Stability,
		Contact: Contacted, Attitude: Wary})
	c.Owner = id
	c.Queue, c.ShipQueue = nil, nil
	c.Construction, c.Allocation = Automatic, Automatic // computer control
	w.Seceded++
	w.event(EventSecession, c.ID, false, "%s has seceded and declared itself the %s", c.Name, name)
}

// Summary is the end-of-game summary.
type Summary struct {
	Years          float64
	PeakPopulation int64
	Technologies   int
	Systems        int
	Cause          string
}

// PlayerPopulation returns the population of the player's colonies.
func (w *World) PlayerPopulation() int64 {
	n := int64(0)
	for i := range w.Colonies {
		if w.Colonies[i].Owner == 0 {
			n += w.Colonies[i].Population()
		}
	}
	return n
}

// checkLoss records the peak population and ends the game when the player
// has nobody left. It runs monthly.
func (w *World) checkLoss() {
	if w.Lost != nil || len(w.Colonies) == 0 {
		return
	}
	pop := w.PlayerPopulation()
	w.PeakPopulation = max(w.PeakPopulation, pop)
	if pop > 0 {
		return
	}
	techs := 0
	for id, k := range w.Research.Known {
		if k && !slices.Contains(StartingTechs, TechID(id)) {
			techs++
		}
	}
	cause := "the last people of the polity died out"
	if w.Seceded > 0 {
		cause = fmt.Sprintf("%d colonies seceded and the rest died out", w.Seceded)
	}
	w.Lost = &Summary{Years: float64(w.Time) / float64(Year), PeakPopulation: w.PeakPopulation,
		Technologies: techs, Systems: 1, Cause: cause}
	w.event(EventGameLost, -1, false, "The polity has no people left: %s", cause)
}
