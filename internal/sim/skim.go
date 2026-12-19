package sim

import (
	"errors"
	"math"
)

// Helium-3 skimming: an automatic ship with a skimmer and a cargo bay flies
// from a spaceport to the surveyed giant that brings the most helium-3 per
// day of round trip, scoops until its hold is full, and brings the helium-3
// to the nearest spaceport, where it unloads, refuels and goes again. See
// docs/design/ships.md#helium-3-skimming.

// isSkimmer reports whether s works the helium-3 skimming loop.
func (s *Ship) isSkimmer() bool { return s.Stats.Skim > 0 && s.Stats.Cargo > 0 }

// skimDeposit returns the helium-3 deposit body b's skimmers can scoop, or
// nil if b is not a giant or has none left.
func skimDeposit(b *Body) *Deposit {
	if b.Kind != KindGasGiant && b.Kind != KindIceGiant {
		return nil
	}
	for i := range b.Deposits {
		if d := &b.Deposits[i]; d.Resource == Helium3 && d.Amount > 0 {
			return d
		}
	}
	return nil
}

// skimStep runs daily after logistics: skimmers scoop, unload at their
// spaceport, and idle automatic skimmers start the next round. A manual
// skimmer finishes its round but starts no new one.
func (w *World) skimStep() {
	for i := range w.Ships {
		s := &w.Ships[i]
		if !s.isSkimmer() || s.Trip != nil || w.Tug(s) != nil || w.Towed(s) != nil {
			continue
		}
		switch s.Task.Kind {
		case TaskSkim:
			w.skim(s)
		case TaskSkimReturn:
			c := &w.Colonies[s.Task.Colony]
			s.Task = Task{}
			if s.Body == c.Body && c.Owner == 0 {
				he := s.Cargo[Helium3]
				for r, t := range s.Cargo {
					c.Stock.Add(Resource(r), t)
				}
				s.Cargo = Stockpile{}
				w.event(EventLogistics, c.ID, true, "%s: %s unloads %.0f t of helium-3", c.Name, s.Name, he)
			}
		}
		if s.Task.Kind == TaskNone && !s.Manual && (s.Crew > 0 || s.Stats.Automated) {
			w.startSkim(s)
		}
	}
}

// skim scoops a day's helium-3 into s at its giant, or sends it home when
// the hold is full, the deposit is gone, or one more day's load or supplies
// would keep it from getting home.
func (w *World) skim(s *Ship) {
	if d := skimDeposit(&w.Bodies[s.Body]); d != nil {
		t := min(s.Stats.Skim/d.Access, s.Stats.Cargo/tonne-s.Load(), d.Amount)
		if t >= 1 && w.canBringHome(s, t) {
			d.Amount -= t
			s.Cargo.Add(Helium3, t)
			return
		}
	}
	if err := w.skimHome(s); err != nil {
		w.event(EventLogistics, -1, true, "%s cannot bring its helium-3 home: %v", s.Name, err)
	}
}

// canBringHome reports whether s, with extra t more helium-3 aboard and one
// more day spent, can still reach the nearest spaceport with its supplies
// (and supplyMargin to spare).
func (w *World) canBringHome(s *Ship, extra float64) bool {
	home := w.restockColony(s)
	if home == nil {
		return false
	}
	if home.Body == s.Body {
		return true
	}
	t := *s
	t.Crew = 0 // supplies are checked here, with the margin
	t.Cargo[Helium3] += extra
	tr, _, err := w.PlanTrip(&t, home.Body)
	if err != nil {
		return false
	}
	return s.Crew == 0 || (float64(tr.Arrive-tr.Depart)/float64(Day)+1)*supplyMargin <= s.Supplies/float64(s.Crew)
}

var errNoSpaceport = errors.New("no spaceport in its system")

// skimHome sends s to the nearest spaceport to unload.
func (w *World) skimHome(s *Ship) error {
	home := w.restockColony(s)
	s.Task = Task{}
	if home == nil {
		return errNoSpaceport
	}
	if home.Body != s.Body {
		if err := (MoveShip{Ship: s.ID, Target: home.Body}).apply(w); err != nil {
			return err
		}
	}
	s.Task = Task{Kind: TaskSkimReturn, Colony: home.ID}
	return nil
}

// startSkim gives idle skimmer s its next job: from a spaceport, a round
// to the best giant; at a giant it can scoop and still get home from, the
// rest of a round; anywhere else, the way back to a spaceport.
func (w *World) startSkim(s *Ship) {
	home := w.restockColony(s)
	if home == nil {
		return
	}
	if s.Body != home.Body {
		if skimDeposit(&w.Bodies[s.Body]) != nil && s.Load() < s.Stats.Cargo/tonne-1 && w.canBringHome(s, 0) {
			s.Task = Task{Kind: TaskSkim}
			return
		}
		w.skimHome(s) // an error here only means it stays put; tried again tomorrow
		return
	}
	g, ok := w.bestGiant(s, home)
	if !ok {
		return
	}
	if (MoveShip{Ship: s.ID, Target: g}).apply(w) == nil {
		s.Task = Task{Kind: TaskSkim}
		w.event(EventLogistics, home.ID, true, "%s leaves to skim helium-3 at %s", s.Name, w.Bodies[g].Name)
	}
}

// bestGiant returns the surveyed giant in s's system with helium-3 left
// whose round from home (there, fill the hold, back) brings the most
// helium-3 per day. A load that the trip back or the crew's supplies (with
// supplyMargin) cannot carry is halved until it fits.
func (w *World) bestGiant(s *Ship, home *Colony) (BodyID, bool) {
	room := s.Stats.Cargo/tonne - s.Load()
	best, bestRate := NoBody, 0.0
	for i := range w.Bodies {
		b := &w.Bodies[i]
		d := skimDeposit(b)
		if d == nil || b.System != w.SystemOf(s.Body) || b.ID == s.Body || !w.DepositsKnown(b.ID) {
			continue
		}
		t := *s
		t.Crew = 0 // supplies are checked below, with the margin
		out, used, err := w.PlanTrip(&t, b.ID)
		if err != nil {
			continue
		}
		t.Propellant -= used
		for load := min(room, d.Amount); load >= 1; load /= 2 {
			end := out.Arrive + Time(math.Ceil(load/(s.Stats.Skim/d.Access)))*Day
			t.Cargo[Helium3] = s.Cargo[Helium3] + load
			back, err := w.tripFrom(&t, b.ID, end, home.Body)
			days := float64(back.Arrive-w.Time) / float64(Day)
			if err != nil || s.Crew > 0 && days*supplyMargin > s.Supplies/float64(s.Crew) {
				continue
			}
			if r := load / days; r > bestRate {
				best, bestRate = b.ID, r
			}
			break
		}
	}
	return best, best != NoBody
}

// tripFrom plans s's sublight trip from body from at time t0 to body to,
// with the propellant and load s has now.
func (w *World) tripFrom(s *Ship, from BodyID, t0 Time, to BodyID) (Trip, error) {
	frame := w.commonFrame(from, to)
	x, y := w.BodyPosition(from, t0)
	fx, fy := w.framePos(frame, t0)
	cargo := s.Load() * tonne
	tr, _, err := w.sublight(s, x-fx, y-fy, t0, to, frame,
		s.Stats.Acceleration(s.Propellant, cargo), tripDeltaVShare*s.Stats.DeltaV(s.Propellant, cargo))
	return tr, err
}
