package sim

import (
	"fmt"
	"slices"
)

// Refueling from ship to ship. See docs/design/ships.md#tankers.

// tankerKeeps is the share of its own tanks that a ship with a refueling module
// does not give away (human).
const tankerKeeps = 0.1

// RefuelShips has ship From, which has a refueling module, fill the tanks of
// the ships To at the same body or, without To, of all others there that have no
// such module. If it has too little for all, each gets the same share of what it
// lacks.
type RefuelShips struct {
	From ShipID
	To   []ShipID
}

func (c RefuelShips) apply(w *World) error {
	from := w.Ship(c.From)
	if from == nil {
		return fmt.Errorf("no ship %d", c.From)
	}
	if err := w.CanRefuel(from); err != nil {
		return err
	}
	to := w.Thirsty(from, c.To)
	if len(to) == 0 {
		return nil
	}
	propellant, helium := 0.0, 0.0 // that they lack, kg and t
	for _, s := range to {
		propellant += s.Stats.Propellant - s.Propellant
		helium += s.Stats.WarpFuel - s.WarpFuel
	}
	spareP, spareH := from.spareFuel()
	shareP, shareH := 1.0, 1.0
	if propellant > spareP {
		shareP = spareP / propellant
	}
	if helium > spareH {
		shareH = spareH / helium
	}
	for _, s := range to {
		s.Propellant += shareP * (s.Stats.Propellant - s.Propellant)
		s.WarpFuel += shareH * (s.Stats.WarpFuel - s.WarpFuel)
		s.NextSearch, s.NextTrade = 0, 0 // more may be in its reach now
	}
	from.Propellant -= shareP * propellant
	from.WarpFuel -= shareH * helium
	name := to[0].Name
	if len(to) > 1 {
		name = fmt.Sprintf("%d ships", len(to))
	}
	w.shipEvent(from, EventLogistics, -1, false, "%s refueled %s at %s", from.Name, name, w.Bodies[from.Body].Name)
	return nil
}

// spareFuel returns the propellant, kg, and helium-3, t, that s can give away.
func (s *Ship) spareFuel() (propellant, helium float64) {
	return max(0, s.Propellant-tankerKeeps*s.Stats.Propellant), max(0, s.WarpFuel-tankerKeeps*s.Stats.WarpFuel)
}

// CanRefuel reports why ship s cannot refuel others now, or nil.
func (w *World) CanRefuel(s *Ship) error {
	switch p, h := s.spareFuel(); {
	case !s.Stats.Refuels:
		return fmt.Errorf("%s has no refueling module", s.Name)
	case s.Trip != nil:
		return fmt.Errorf("%s is travelling", s.Name)
	case !s.Flown():
		return fmt.Errorf("%s has no crew or automation left to work its pumps", s.Name)
	case p < tonne && h < 1:
		return fmt.Errorf("%s has no fuel to spare: it keeps %.0f%% of its tanks", s.Name, 100*tankerKeeps)
	}
	return nil
}

// Thirsty returns the ships at the body of from that it could give a tonne or
// more of fuel: those of ids or, without ids, all that have no refueling module
// of their own.
func (w *World) Thirsty(from *Ship, ids []ShipID) []*Ship {
	p, h := from.spareFuel()
	var to []*Ship
	for i := range w.Ships {
		s := &w.Ships[i]
		if s.ID == from.ID || s.Trip != nil || s.Body != from.Body || ids == nil && s.Stats.Refuels || ids != nil && !slices.Contains(ids, s.ID) {
			continue
		}
		if p >= tonne && s.Stats.Propellant-s.Propellant >= tonne || h >= 1 && s.Stats.WarpFuel-s.WarpFuel >= 1 {
			to = append(to, s)
		}
	}
	return to
}
