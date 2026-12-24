package sim

import (
	"fmt"
	"slices"
	"strings"
)

// ShipID identifies a ship. IDs are never reused.
type ShipID int32

// Ship is a spacecraft.
type Ship struct {
	ID         ShipID
	Name       string
	Class      string     // class name when built
	Stats      ClassStats // fixed when built
	Body       BodyID     // body it orbits, or NoBody while travelling
	Trip       *Trip      // current trip, or nil
	Task       Task       // automated job
	Crew       int
	Supplies   float64 // person-days
	Propellant float64 // kg
	WarpFuel   float64 // t of helium-3
	Colonists  int64
	HP         float64  // points; the ship is destroyed at 0
	Troops     float64  // soldiers on board
	Towing     ShipID   // ship this one tows, or 0
	TowedBy    ShipID   // ship towing this one, or 0
	Asteroid   BodyKind // the kind of belt the captured asteroid or comet it pushes is from; 0 for none
	Cloned     float64  // industry points done on a copy of itself
	Manual     bool     // automation gives it no new jobs
	Bombard    bool     // it bombards enemy colonies it orbits
}

// Ship returns the ship with id, or nil.
func (w *World) Ship(id ShipID) *Ship {
	i, ok := slices.BinarySearchFunc(w.Ships, id, func(s Ship, id ShipID) int { return int(s.ID - id) })
	if !ok {
		return nil
	}
	return &w.Ships[i]
}

// launch adds a new ship of class cl at colony c, crewed and supplied from
// its population. An automated ship has no crew, but takes the
// colonists and troops it can carry like any other (decision, human).
func (w *World) launch(c *Colony, cl *ShipClass, s ClassStats) {
	w.NextShip++
	sh := Ship{ID: w.NextShip, Name: shipName(cl.Name, w.NextShip), Class: cl.Name, Stats: s, Body: c.Body}
	sh.Crew = int(c.takePeople(int64(s.Crew)))
	sh.Colonists = c.takePeople(s.Colonists)
	sh.Troops = float64(c.takePeople(int64(s.Troops)))
	sh.HP = s.HP
	w.service(&sh, c)
	w.Ships = append(w.Ships, sh)
	w.event(EventShipBuilt, c.ID, false, "%s: launched %s (%s)", c.Name, sh.Name, cl.Name)
}

// shipName names ship id after the first word of its class.
func shipName(class string, id ShipID) string {
	name, _, _ := strings.Cut(class, " ")
	return fmt.Sprintf("%s %d", name, id)
}

// service resupplies ship s at colony c of ours, for free, and fills its
// tanks if c has a fuel refinery: with propellant, and at a gas or ice giant
// also with helium-3, which comes from nowhere else (human). An automated
// ship that can carry people awake takes supplies before anyone is aboard.
func (w *World) service(s *Ship, c *Colony) {
	if c.Has(Refinery) {
		s.Propellant = s.Stats.Propellant
		if w.Bodies[c.Body].Kind.IsGiant() {
			s.WarpFuel = s.Stats.WarpFuel
		}
	}
	if s.Crew > 0 || s.Stats.Eaters() > 0 {
		s.Supplies = s.Stats.Supplies
	}
}

// takePeople removes up to n people from c's population and returns how
// many it took.
func (c *Colony) takePeople(n int64) int64 {
	taken := int64(0)
	for i := range c.Pops {
		t := min(n-taken, c.Pops[i].Size)
		c.Pops[i].Size -= t
		taken += t
	}
	return taken
}

// AddShipOrder appends a ship of class Class to colony Colony's project queue.
type AddShipOrder struct {
	Colony ColonyID
	Class  int // index in World.Classes
}

func (c AddShipOrder) apply(w *World) error {
	col, err := w.colony(c.Colony)
	if err != nil {
		return err
	}
	if !col.Has(Shipyard) {
		return fmt.Errorf("%s has no shipyard", col.Name)
	}
	if c.Class < 0 || c.Class >= len(w.Classes) {
		return fmt.Errorf("no ship class %d", c.Class)
	}
	if w.Classes[c.Class].Retired {
		return fmt.Errorf("%s is retired", w.Classes[c.Class].Name)
	}
	if err := w.Classes[c.Class].validate(w); err != nil {
		return err
	}
	col.Queue = append(col.Queue, BuildItem{Ship: true, Class: c.Class})
	return nil
}

// repairPerDay is the share of a ship's hit points a shipyard of ours or a
// construction ship restores per day.
const repairPerDay = 0.1

// crewLossPerDay is the share of the crew, and of the colonists, passengers
// and soldiers awake, lost each day without supplies.
const crewLossPerDay = 0.05

// ColonyAt returns the first colony on body b, or nil.
func (w *World) ColonyAt(b BodyID) *Colony {
	for i := range w.Colonies {
		if w.Colonies[i].Body == b {
			return &w.Colonies[i]
		}
	}
	return nil
}

// supplyShips runs the daily supply step: ships at a colony of ours that is
// not blockaded are serviced; ships away from our colonies use a person-day
// for everyone aboard who is awake, and lose people when supplies run out.
// Shipyards and construction ships repair the ships at their body,
// self-healing hulls repair themselves anywhere, and fuel scoops fill the
// tanks of ships at a giant.
func (w *World) supplyShips() {
	repair := w.repairs()
	for i := range w.Ships {
		s := &w.Ships[i]
		w.harvest(s, false)
		heal := s.Stats.Repair
		if s.Trip == nil {
			heal += repair[s.Body]
		}
		s.HP = min(s.Stats.HP, s.HP+heal*s.Stats.HP)
		if s.Trip == nil {
			if c := w.ColonyAt(s.Body); c != nil && c.Owner == 0 {
				if !c.Blockaded {
					w.service(s, c)
				}
				continue
			}
		}
		eat := float64(s.Eaters())
		if eat == 0 {
			continue
		}
		if s.Supplies >= eat {
			s.Supplies -= eat
			continue
		}
		if s.Supplies > 0 {
			s.Supplies = 0
			w.event(EventOutOfSupplies, -1, false, "%s is out of supplies; the people aboard are starving", s.Name)
		}
		s.Crew -= max(1, int(float64(s.Crew)*crewLossPerDay))
		s.Crew = max(s.Crew, 0)
		if n := s.awake(); n > 0 {
			s.Colonists -= max(1, int64(float64(n)*crewLossPerDay))
		}
		if n := s.awakeTroops(); n > 0 {
			s.Troops = max(0, s.Troops-max(1, n*crewLossPerDay))
		}
	}
}

// repairs returns the share of their hit points that ships at each body get
// back today from a shipyard of ours that is not blockaded, or from a
// construction ship, which works at the share of power it has.
func (w *World) repairs() map[BodyID]float64 {
	at := map[BodyID]float64{}
	for i := range w.Ships {
		if s := &w.Ships[i]; s.constructs() {
			at[s.Body] = max(at[s.Body], repairPerDay*w.ShipPower(s))
		}
	}
	for i := range w.Colonies {
		if c := &w.Colonies[i]; c.Owner == 0 && !c.Blockaded && c.Has(Shipyard) {
			at[c.Body] = repairPerDay
		}
	}
	return at
}

// constructs reports whether s has a construction module that can work: it
// orbits a body and someone runs it.
func (s *Ship) constructs() bool {
	return s.Stats.Build > 0 && s.Trip == nil && (s.Crew > 0 || s.Stats.Automated)
}

// SetShipManual takes a ship off automation (Manual true) or puts it back.
// A manual ship finishes its current automated job but gets no new one.
type SetShipManual struct {
	Ship   ShipID
	Manual bool
}

func (c SetShipManual) apply(w *World) error {
	s := w.Ship(c.Ship)
	if s == nil {
		return fmt.Errorf("no ship %d", c.Ship)
	}
	s.Manual = c.Manual
	return nil
}
