package sim

import (
	"fmt"
	"math"
)

// Rules of the Computing technologies. See docs/design/technology.md and
// docs/tech-list.md#computing.

const (
	quantumNetEach    = 0.02 // research bonus of the quantum internet per colony in contact
	quantumNetMax     = 0.2
	codebreakerFactor = 1.2 // firepower multiplier against alien fleets
)

// ResearchModifier returns the multiplier of research points: technologies
// and policies, times the bonus of the quantum internet.
func (w *World) ResearchModifier() float64 { return w.Modifier(ModResearch) * (1 + w.quantumNet()) }

// quantumNet returns the research bonus of the quantum internet: for each
// colony in contact other than the capital.
func (w *World) quantumNet() float64 {
	if !w.Research.Known[TechQuantumInternet] {
		return 0
	}
	n := 0
	capital := w.Capital()
	for i := range w.Colonies {
		if c := &w.Colonies[i]; c.Owner == 0 && c != capital && c.Silent == nil {
			n++
		}
	}
	return min(quantumNetEach*float64(n), quantumNetMax)
}

// Codebreaking reports whether the player reads alien fleets' orders.
func (w *World) Codebreaking() bool { return w.Research.Known[TechCryptanalysis] }

// cloneRate returns how fast ship s builds its copy, industry points a day.
func (w *World) cloneRate(s *Ship) float64 {
	return s.Stats.Replicate * w.Modifier(ModIndustry) * w.Modifier(ModShipbuilding) * w.ShipOutput(s)
}

// CloneDays returns how many days ship s takes to copy itself where it is.
func (w *World) CloneDays(s *Ship) float64 { return s.Stats.Points / w.cloneRate(s) }

// CanClone reports why ship s cannot copy itself now, or nil.
func (w *World) CanClone(s *Ship) error {
	switch {
	case s.Stats.Replicate == 0:
		return fmt.Errorf("%s has no von Neumann module", s.Name)
	case !s.Stats.Automated:
		return fmt.Errorf("%s needs automation modules: nobody would crew the copy", s.Name)
	case !s.Flown():
		return fmt.Errorf("%s has lost its automation modules", s.Name)
	case s.Trip != nil || !w.Bodies[s.Body].Kind.IsBelt():
		return fmt.Errorf("%s is not at an asteroid or comet belt", s.Name)
	case s.Task.Kind == TaskClone:
		return fmt.Errorf("%s is already copying itself", s.Name)
	case s.Task.Kind != TaskNone:
		return fmt.Errorf("%s has another job", s.Name)
	case w.cloneRate(s) <= 0:
		return fmt.Errorf("%s has no power", s.Name)
	}
	return nil
}

// CloneShip has a ship with a von Neumann module build one copy of itself
// from the belt it is at.
type CloneShip struct{ Ship ShipID }

func (c CloneShip) apply(w *World) error {
	s := w.Ship(c.Ship)
	if s == nil {
		return fmt.Errorf("no ship %d", c.Ship)
	}
	if err := w.CanClone(s); err != nil {
		return err
	}
	s.Task, s.Cloned = Task{Kind: TaskClone}, 0
	return nil
}

// cloneStep runs daily: ships that copy themselves work on the copy, and
// one that has left its belt gives it up, with the material in it.
func (w *World) cloneStep() {
	for i := range w.Ships { // copies launched here wait for the next day
		s := &w.Ships[i]
		if s.Task.Kind != TaskClone {
			continue
		}
		if s.Trip != nil {
			s.Task = Task{}
			w.shipEvent(s, EventOrderFailed, -1, false, "%s left its unfinished copy behind", s.Name)
			continue
		}
		if s.Cloned += w.cloneRate(s); s.Cloned < s.Stats.Points {
			continue
		}
		s.Task = Task{}
		w.NextShip++
		n := Ship{ID: w.NextShip, Name: shipName(s.Class, w.NextShip), Class: s.Class, Stats: s.Stats,
			Body: s.Body, Propellant: s.Stats.Propellant, HP: s.Stats.HP, Manual: s.Manual}
		w.event(EventShipBuilt, -1, false, "%s built a copy of itself at %s: %s", s.Name, w.Bodies[s.Body].Name, n.Name)
		w.Ships = append(w.Ships, n)
	}
}

// CloneProgress returns the share of its copy that ship s has finished.
func (s *Ship) CloneProgress() float64 { return math.Min(1, s.Cloned/s.Stats.Points) }
