package sim

import (
	"fmt"
	"slices"
)

// PolityID identifies a polity. 0 is the player's.
type PolityID int32

// secede moves colonies cs to a new computer polity, named after the most
// populous. The player learns of it only once there is contact.
func (w *World) secede(cs ...*Colony) *Polity {
	p := Polity{ID: PolityID(len(w.Polities) + 1), Level: -1, Left: w.Time}
	seat := w.Capital()
	for _, c := range cs {
		c.Owner, c.TowedBy = p.ID, 0
		c.Queue, c.Proposals, c.DemandUntil = nil, nil, 0
		c.Construction, c.Allocation = Automatic, Automatic // computer control
	}
	main := w.regroup(&p)
	p.Name, p.Faction, p.Stability = main.Name+" Free State", main.Faction, main.Stability
	if main.Silent == nil {
		w.reveal(&p)
	}
	w.Polities = append(w.Polities, p)
	w.Seceded += len(cs)
	w.event(EventRegimeChange, main.ID, false, "%s has seceded and declared itself the %s", main.Name, p.Name)
	for _, c := range cs {
		if c != main {
			w.event(EventRegimeChange, c.ID, false, "%s has seceded and joined the %s", c.Name, p.Name)
		}
	}
	if now := w.Capital(); now != nil && now != seat {
		w.event(EventRegimeChange, now.ID, false, "The central government moved from %s to %s", seat.Name, now.Name)
	}
	return &w.Polities[len(w.Polities)-1]
}

// regroup updates where p, a polity that runs colonies, sits after it gained
// or lost some, and returns its main world, the most populous: nil if it has
// none left.
func (w *World) regroup(p *Polity) *Colony {
	var main *Colony
	home := false // the home of aliens moves only once it is lost
	p.Systems = slices.DeleteFunc(p.Systems, func(id SystemID) bool { return p.Level < 4 || w.Systems[id].Generated })
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if c.Owner != p.ID {
			continue
		}
		home = home || p.Level >= 4 && c.Body == p.Home
		if main == nil || c.Population() > main.Population() {
			main = c
		}
		if sys := w.SystemOf(c.Body); !slices.Contains(p.Systems, sys) {
			p.Systems = append(p.Systems, sys)
		}
	}
	switch {
	case main != nil && !home:
		p.Home, p.HomeSystem = main.Body, w.SystemOf(main.Body)
	case main == nil && p.Level >= 4:
		p.Home, p.Systems, p.Population = NoBody, nil, 0
	}
	return main
}

// reveal makes p known to the player if it arose out of contact.
func (w *World) reveal(p *Polity) {
	switch {
	case p == nil || p.Contact != NoContact || p.Level >= 4:
	case p.Level == MachineLevel:
		p.Contact = Contacted
		w.startWar(p)
	default:
		p.Contact, p.Relation = Contacted, w.baseRelation(p)
		p.Attitude = attitudeFor(p.Relation)
	}
}

// secessionStep runs monthly, after updateContact: the player's colonies with
// people that have no contact secede. All that can still reach each other, in one
// system or through relays on ships, form one polity.
func (w *World) secessionStep() {
	lost := func(c *Colony) bool {
		return c.Owner == 0 && c.Silent != nil && c.Silent.Since < w.Time && c.Population() > 0 && !c.Outpost && c.Uprising == nil && c.CivilWar == nil
	}
	for i := range w.Colonies {
		if !lost(&w.Colonies[i]) {
			continue
		}
		n := &network{systems: map[SystemID]bool{w.SystemOf(w.Colonies[i].Body): true}}
		w.spread(n, nil)
		var piece []*Colony
		for j := range w.Colonies {
			if c := &w.Colonies[j]; lost(c) && n.systems[w.SystemOf(c.Body)] {
				piece = append(piece, c)
			}
		}
		w.secede(piece...).LostContact = true
	}
}

// Summary is the end-of-game summary.
type Summary struct {
	Years          float64
	PeakPopulation int64
	Technologies   int
	Systems        int
	Cause          string
}

// KnownPopulation returns the population of the player's colonies as far as
// they know.
func (w *World) KnownPopulation() int64 {
	n := int64(0)
	for i := range w.Colonies {
		if c, _ := w.KnownColony(&w.Colonies[i]); c.Owner == 0 {
			n += c.Population()
		}
	}
	return n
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
	if !slices.ContainsFunc(w.Colonies, func(c Colony) bool { return c.Owner == 0 }) && w.Seceded > 0 {
		cause = "the last world left the polity"
	} else if w.Seceded > 0 {
		cause = fmt.Sprintf("%d colonies seceded and the rest died out", w.Seceded)
	}
	w.Lost = &Summary{Years: float64(w.Time) / float64(Year), PeakPopulation: w.PeakPopulation,
		Technologies: techs, Systems: 1, Cause: cause}
	w.event(EventGameLost, -1, false, "The polity has no people left: %s", cause)
}
