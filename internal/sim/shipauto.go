package sim

import (
	"fmt"
	"math"
)

// ShipAutomation is the automation setting for survey ships.
type ShipAutomation struct {
	Mode      AutoMode
	Proposals []ShipProposal // Advised mode
}

// ShipProposal is a trip the survey automation proposes.
type ShipProposal struct {
	Ship   ShipID
	Target BodyID
}

// isSurveyor reports whether s does survey work (and nothing else).
func (s *Ship) isSurveyor() bool {
	return s.Stats.Survey > 0 && s.Stats.Colonists == 0 && s.Stats.Cargo == 0
}

// surveyAutomation runs daily: each idle survey ship whose body is already
// surveyed goes to the nearest unsurveyed body no other survey ship is
// heading for. The ship's own automation acts, so there is no light lag.
func (w *World) surveyAutomation() {
	a := &w.SurveyAuto
	a.Proposals = a.Proposals[:0]
	if a.Mode == Manual {
		return
	}
	claimed := map[BodyID]bool{}
	for _, s := range w.Ships {
		if !s.isSurveyor() {
			continue
		}
		if s.Trip != nil {
			claimed[s.Trip.Target] = true
		} else if !w.surveyDone(s.Body) {
			claimed[s.Body] = true
		}
	}
	for i := range w.Ships {
		s := &w.Ships[i]
		if !s.isSurveyor() || s.Manual || s.Trip != nil || !w.surveyDone(s.Body) || (s.Crew == 0 && !s.Stats.Automated) {
			continue
		}
		home := w.restockColony(s)
		if w.refuelling(s, home) {
			continue
		}
		refuel, hasRefuel := NoBody, false
		if home == nil && s.Crew == 0 && lowFuel(s) {
			refuel, hasRefuel = w.refuelGiant(s, home)
		}
		target, ok := NoBody, false
		if !hasRefuel && (home == nil || s.Body == home.Body || !lowFuel(s)) {
			target, ok = w.nearestUnsurveyed(s, claimed, home)
		}
		if !ok {
			// A ship low on propellant, or one that can afford no survey,
			// goes to restock, or to refine propellant at a giant if that
			// is quicker.
			if home != nil && s.Body != home.Body && (s.Supplies < s.Stats.Supplies || s.Propellant < s.Stats.Propellant) {
				dest, msg := home.Body, "%s returns to %s to restock"
				if g, ok := w.refuelGiant(s, home); ok && lowFuel(s) {
					dest, msg = g, "%s flies to %s to refine propellant"
				}
				if a.Mode == Advised {
					a.Proposals = append(a.Proposals, ShipProposal{Ship: s.ID, Target: dest})
				} else if err := (MoveShip{Ship: s.ID, Target: dest}).apply(w); err == nil {
					w.event(EventLogistics, -1, true, msg, s.Name, w.Bodies[dest].Name)
				}
			} else if home == nil && hasRefuel {
				// No spaceport in this system: an uncrewed ship refines
				// at a giant instead of starting another survey low.
				if a.Mode == Advised {
					a.Proposals = append(a.Proposals, ShipProposal{Ship: s.ID, Target: refuel})
				} else if err := (MoveShip{Ship: s.ID, Target: refuel}).apply(w); err == nil {
					w.event(EventLogistics, -1, true, "%s flies to %s to refine propellant", s.Name, w.Bodies[refuel].Name)
				}
			}
			continue
		}
		claimed[target] = true
		if a.Mode == Advised {
			a.Proposals = append(a.Proposals, ShipProposal{Ship: s.ID, Target: target})
			continue
		}
		if err := (MoveShip{Ship: s.ID, Target: target}).apply(w); err == nil {
			w.event(EventLogistics, -1, true, "%s leaves to survey %s", s.Name, w.Bodies[target].Name)
		}
	}
}

// supplyMargin is how much more supply a crewed survey ship must carry than
// its planned trips and survey need.
const supplyMargin = 1.2

// A trip may use half of a ship's remaining delta-v, so a ship that flies
// from survey to survey slows down with every trip. Survey automation sends
// a ship to restock once its delta-v falls below refuelDeltaV of a full
// tank's, and does not send a ship without crew (which has no supplies to
// limit it) on a trip longer than maxUncrewedSurvey.
const (
	refuelDeltaV      = 0.4
	maxUncrewedSurvey = Year
)

// lowFuel reports whether s should refuel before its next survey.
func lowFuel(s *Ship) bool {
	cargo := s.Load() * tonne
	return s.Stats.DeltaV(s.Propellant, cargo) < refuelDeltaV*s.Stats.DeltaV(s.Stats.Propellant, cargo)
}

// restockColony returns the player colony with a spaceport in s's system
// that is nearest to s, or nil.
func (w *World) restockColony(s *Ship) *Colony {
	sx, sy := w.ShipPosition(s, w.Time)
	var best *Colony
	bestD := math.Inf(1)
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if c.Owner != 0 || c.Count(Spaceport, 0) == 0 || w.SystemOf(c.Body) != w.SystemOf(s.Body) {
			continue
		}
		x, y := w.BodyPosition(c.Body, w.Time)
		if d := math.Hypot(x-sx, y-sy); d < bestD {
			best, bestD = c, d
		}
	}
	return best
}

// canSurvey reports whether s can fly to target, survey it and fly on to
// home before its crew runs out of supplies. Ships without crew only need
// to reach target.
func (w *World) canSurvey(s *Ship, target BodyID, home *Colony) bool {
	t := *s
	t.Crew = 0 // supplies are checked here, for the whole round trip
	out, _, err := w.PlanTrip(&t, target)
	if err != nil || s.Crew == 0 {
		return err == nil && out.Arrive-out.Depart <= maxUncrewedSurvey
	}
	if home == nil {
		return false
	}
	work := 0.0
	if !w.DepositsKnown(target) {
		work += OrbitalSurveyWork
	}
	if sv := w.SurveyOf(target); sv.Level < LandedSurvey && (sv.Life == LifeAnomaly || sv.Life == LifeProbable) && landable(&w.Bodies[target]) {
		work += LandedSurveyWork
	}
	end := out.Arrive + Time(math.Ceil(work/s.Stats.Survey))*Day
	if target != home.Body {
		back, err := w.tripFrom(&t, target, end, home.Body)
		if err != nil {
			return false
		}
		end = back.Arrive
	}
	return float64(end-w.Time)/float64(Day)*supplyMargin <= s.Supplies/float64(s.Crew)
}

// nearestUnsurveyed returns the closest body to s that is not surveyed, not
// claimed, and that s can survey (see canSurvey).
func (w *World) nearestUnsurveyed(s *Ship, claimed map[BodyID]bool, home *Colony) (BodyID, bool) {
	sx, sy := w.ShipPosition(s, w.Time)
	best, bestD := NoBody, math.Inf(1)
	for _, b := range w.Bodies {
		if b.Kind == KindStar || b.System != w.SystemOf(s.Body) || w.surveyDone(b.ID) || claimed[b.ID] {
			continue
		}
		x, y := w.BodyPosition(b.ID, w.Time)
		if d := math.Hypot(x-sx, y-sy); d < bestD {
			if w.canSurvey(s, b.ID, home) {
				best, bestD = b.ID, d
			}
		}
	}
	return best, best != NoBody
}

// SetSurveyMode sets the survey automation mode.
type SetSurveyMode struct{ Mode AutoMode }

func (c SetSurveyMode) apply(w *World) error {
	if c.Mode >= numAutoModes {
		return fmt.Errorf("unknown automation mode %d", c.Mode)
	}
	w.SurveyAuto.Mode = c.Mode
	return nil
}

// AcceptSurveyProposals sends the trips proposed in Advised mode.
type AcceptSurveyProposals struct{}

func (AcceptSurveyProposals) apply(w *World) error {
	for _, p := range w.SurveyAuto.Proposals {
		if s := w.Ship(p.Ship); s != nil && !s.Manual && s.Trip == nil {
			_ = MoveShip{Ship: p.Ship, Target: p.Target}.apply(w)
		}
	}
	w.SurveyAuto.Proposals = nil
	return nil
}

// defenseAutomation runs daily: each idle armed ship not already in a
// fight goes to the nearest player colony in its system that has enemy
// fleets in orbit.
func (w *World) defenseAutomation() {
	a := &w.DefenseAuto
	a.Proposals = a.Proposals[:0]
	if a.Mode == Manual {
		return
	}
	for i := range w.Ships {
		s := &w.Ships[i]
		if s.Stats.Attack == 0 || s.Manual || s.Trip != nil || w.hostileAt(s.Body) || (s.Crew == 0 && !s.Stats.Automated) {
			continue
		}
		sx, sy := w.BodyPosition(s.Body, w.Time)
		target, best := NoBody, math.Inf(1)
		for j := range w.Colonies {
			c := &w.Colonies[j]
			if c.Owner != 0 || !c.Blockaded || w.SystemOf(c.Body) != w.SystemOf(s.Body) {
				continue
			}
			x, y := w.BodyPosition(c.Body, w.Time)
			if d := math.Hypot(x-sx, y-sy); d < best {
				target, best = c.Body, d
			}
		}
		if target == NoBody {
			continue
		}
		if a.Mode == Advised {
			a.Proposals = append(a.Proposals, ShipProposal{Ship: s.ID, Target: target})
			continue
		}
		if err := (MoveShip{Ship: s.ID, Target: target}).apply(w); err == nil {
			w.event(EventCombat, -1, true, "%s leaves to defend %s", s.Name, w.Bodies[target].Name)
		}
	}
}

// SetDefenseMode sets the defense automation mode.
type SetDefenseMode struct{ Mode AutoMode }

func (c SetDefenseMode) apply(w *World) error {
	if c.Mode >= numAutoModes {
		return fmt.Errorf("unknown automation mode %d", c.Mode)
	}
	w.DefenseAuto.Mode = c.Mode
	return nil
}

// AcceptDefenseProposals sends the trips proposed in Advised mode.
type AcceptDefenseProposals struct{}

func (AcceptDefenseProposals) apply(w *World) error {
	for _, p := range w.DefenseAuto.Proposals {
		if s := w.Ship(p.Ship); s != nil && !s.Manual && s.Trip == nil {
			_ = MoveShip{Ship: p.Ship, Target: p.Target}.apply(w)
		}
	}
	w.DefenseAuto.Proposals = nil
	return nil
}
