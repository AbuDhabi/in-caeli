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
		} else if !w.DepositsKnown(s.Body) {
			claimed[s.Body] = true
		}
	}
	for i := range w.Ships {
		s := &w.Ships[i]
		if !s.isSurveyor() || s.Trip != nil || !w.DepositsKnown(s.Body) || (s.Crew == 0 && !s.Stats.Automated) {
			continue
		}
		target, ok := w.nearestUnsurveyed(s, claimed)
		if !ok {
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

// nearestUnsurveyed returns the closest body to s that is not surveyed, not
// claimed, and that s can reach.
func (w *World) nearestUnsurveyed(s *Ship, claimed map[BodyID]bool) (BodyID, bool) {
	sx, sy := w.ShipPosition(s, w.Time)
	best, bestD := NoBody, math.Inf(1)
	for _, b := range w.Bodies {
		if b.Kind == KindStar || b.System != w.SystemOf(s.Body) || w.DepositsKnown(b.ID) || claimed[b.ID] {
			continue
		}
		x, y := w.BodyPosition(b.ID, w.Time)
		if d := math.Hypot(x-sx, y-sy); d < bestD {
			if _, _, err := w.PlanTrip(s, b.ID); err == nil {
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
		if s := w.Ship(p.Ship); s != nil && s.Trip == nil {
			_ = MoveShip{Ship: p.Ship, Target: p.Target}.apply(w)
		}
	}
	w.SurveyAuto.Proposals = nil
	return nil
}
