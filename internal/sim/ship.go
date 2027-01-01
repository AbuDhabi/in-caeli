package sim

import (
	"fmt"
	"math"
	"slices"
	"strings"
)

// ShipID identifies a ship. IDs are never reused.
type ShipID int32

// Ship is a spacecraft.
type Ship struct {
	ID                    ShipID
	Name                  string
	Class                 string     // class name when built
	Stats                 ClassStats // fixed when built
	Body                  BodyID     // body it orbits, or NoBody while travelling
	Trip                  *Trip      // current trip, or nil
	Task                  Task       // automated job
	Crew                  int
	Species               PolityID // of the crew; 0 for humans
	Supplies              float64  // person-days
	Propellant            float64  // kg
	WarpFuel              float64  // t of helium-3
	Colonists             int64
	Settlers              PolityID     // the species of the colonists; 0 for humans
	Cargo                 float64      // t of trade goods aboard
	CargoFrom             BodyID       // where they were made
	NextTrade             Time         // when an idle freighter that found nothing to do looks again
	HP                    float64      // points; the ship is destroyed at 0
	Marines               float64      `json:"Troops"` // soldiers of marine battalions aboard; under its old name in saves
	Army                  float64      // soldiers of armies aboard
	RobotArmy             float64      // soldiers of robot armies aboard
	RobotMarines          float64      // soldiers of robot marine battalions aboard
	ArmyFrom, MarinesFrom []Origin     // the shares of them trained elsewhere than on the home world
	RobotArmyFrom         []Origin     // the shares of them built elsewhere than on the home world
	RobotMarinesFrom      []Origin     //
	Towing                ShipID       // ship this one tows, or 0
	TowedBy               ShipID       // ship towing this one, or 0
	Asteroid              BodyKind     // the kind of belt the captured asteroid or comet it pushes is from; 0 for none
	Cloned                float64      // industry points done on a copy of itself
	Manual                bool         // automation gives it no new jobs
	Bombs                 BombardMode  // what it bombards at enemy colonies it orbits
	Colonize              ColonizeMode // where it founds a colony by itself
	HoldTroops            bool         // its soldiers land at an enemy colony only on order
	Drop                  bool         // they have that order for the colony it orbits
	Queue                 []BuildItem  // ships and habitats its construction modules build, in this order
	Fleet                 int          // number of the player's fleet it is in, or 0
	NextSearch            Time         // when automation searches other systems for it again, after a search in vain for something to survey or colonize

	AutomationLost int             // automation modules destroyed and not yet replaced
	Fired          [numWeapons]int // salvos of each missile weapon used up since it was last restocked

	Silent *Silence[Ship] // out of contact since then, or nil in contact; set every tick
}

// Ship returns the ship with id, or nil.
func (w *World) Ship(id ShipID) *Ship {
	i, ok := slices.BinarySearchFunc(w.Ships, id, func(s Ship, id ShipID) int { return int(s.ID - id) })
	if !ok {
		return nil
	}
	return &w.Ships[i]
}

// launch adds a new ship of class cl at colony c; see launchAt.
func (w *World) launch(c *Colony, cl *ShipClass, s ClassStats) { w.launchAt(c.Body, c, cl, s, c.Name) }

// launchAt adds a new ship of class cl, made by builder at body b. Its crew
// comes from colony c; without one it has nobody aboard. An automated ship
// has no crew, but takes the colonists it can carry like any other (decision,
// human). It starts with full supplies and magazines and with the fuels that
// our colonies at b have, but without soldiers: those are mobilized first.
func (w *World) launchAt(b BodyID, c *Colony, cl *ShipClass, s ClassStats, builder string) {
	w.NextShip++
	sh := Ship{ID: w.NextShip, Name: shipName(cl.Name, w.NextShip), Class: cl.Name, Stats: s, Body: b, HP: s.HP}
	id := ColonyID(-1)
	if c != nil {
		id = c.ID
		sh.Crew = int(c.takePeople(int64(s.Crew)))
		sh.Colonists = c.takePeople(s.Colonists)
		sh.Species, sh.Settlers = c.Species, c.Species // people of the species there (human)
	}
	sh.Supplies = s.Supplies
	w.service(&sh)
	w.Ships = append(w.Ships, sh)
	w.event(EventShipBuilt, id, false, "%s: launched %s (%s)", builder, sh.Name, cl.Name)
}

// shipName names ship id after the first word of its class.
func shipName(class string, id ShipID) string {
	name, _, _ := strings.Cut(class, " ")
	return fmt.Sprintf("%s %d", name, id)
}

// service resupplies ship s, for free, if it is at a colony of ours that is
// not blockaded, replaces missing crew if one there has twice as many people, if
// possible of the same species,
// and fills its tanks if one there has a fuel refinery: with propellant, and at
// a gas or ice giant also with helium-3, which comes from nowhere else (human).
// One with a munitions factory fills its magazines (human).
func (w *World) service(s *Ship) {
	if w.ownAt(s.Body, func(c *Colony) bool { return !c.Blockaded }) == nil {
		return
	}
	if n := int64(s.Stats.Crew - s.Crew); n > 0 {
		spares := func(c *Colony) bool { return !c.Blockaded && c.Population() >= 2*n }
		c := w.ownAt(s.Body, func(c *Colony) bool { return c.Species == s.Species && spares(c) })
		if c == nil {
			c = w.ownAt(s.Body, spares)
		}
		if c != nil {
			if n > int64(s.Crew) {
				s.Species = c.Species // that of most of the crew
			}
			s.Crew += int(c.takePeople(n))
		}
	}
	s.Supplies = s.Stats.Supplies // also with nobody aboard yet
	if w.ownAt(s.Body, (*Colony).rearms) != nil {
		s.Fired = [numWeapons]int{}
	}
	if w.ownAt(s.Body, (*Colony).refuels) != nil {
		s.Propellant = s.Stats.Propellant
		if w.Bodies[s.Body].Kind.IsGiant() {
			s.WarpFuel = s.Stats.WarpFuel
		}
	}
}

// refuels reports whether ships can fill their tanks at colony c now.
func (c *Colony) refuels() bool { return !c.Blockaded && c.Has(Refinery) }

// rearms reports whether ships can fill their magazines at colony c now.
func (c *Colony) rearms() bool { return !c.Blockaded && c.Has(Munitions) }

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

// AddShipOrder appends a ship of class Class to a project queue: colony
// Colony's or, with Ship set, that of a construction ship.
type AddShipOrder struct {
	Colony ColonyID
	Ship   ShipID // construction ship, or 0
	Class  int    // index in World.Classes
}

func (c AddShipOrder) apply(w *World) error {
	q, b, err := w.orbitalQueue(c.Colony, c.Ship)
	if err != nil {
		return err
	}
	if c.Class < 0 || c.Class >= len(w.Classes) {
		return fmt.Errorf("no ship class %d", c.Class)
	}
	cl := &w.Classes[c.Class]
	if cl.Retired {
		return fmt.Errorf("%s is retired", cl.Name)
	}
	if err := cl.validate(w); err != nil {
		return err
	}
	if c.Ship != 0 && !w.CanCrew(cl, b) {
		return fmt.Errorf("%s needs a crew: only a colony of ours here could give one", cl.Name)
	}
	*q = append(*q, BuildItem{Ship: true, Class: c.Class})
	return nil
}

// CanCrew reports whether a ship of class cl built by a construction ship at
// body b gets a crew: it needs none, or a colony of ours there has people.
func (w *World) CanCrew(cl *ShipClass, b BodyID) bool {
	c := w.ownAt(b, nil)
	return cl.Stats().Automated || c != nil && c.Population() > 0
}

// AddHabitatOrder appends an orbital habitat to a project queue: colony
// Colony's or, with Ship set, that of a construction ship.
type AddHabitatOrder struct {
	Colony ColonyID
	Ship   ShipID // construction ship, or 0
	Type   ColonyType
}

func (c AddHabitatOrder) apply(w *World) error {
	q, b, err := w.orbitalQueue(c.Colony, c.Ship)
	if err != nil {
		return err
	}
	if c.Type == Surface || c.Type >= NumColonyTypes {
		return fmt.Errorf("unknown habitat type %d", c.Type)
	}
	if err := w.SuitsHabitat(c.Type, b); err != nil {
		return err
	}
	*q = append(*q, BuildItem{Habitat: c.Type})
	return nil
}

// orbitalQueue returns the project queue that ships and habitats are added
// to, and the body they are built at. The builder is colony col, which needs
// a shipyard, or the construction ship if ship is not 0.
func (w *World) orbitalQueue(col ColonyID, ship ShipID) (*[]BuildItem, BodyID, error) {
	if ship == 0 {
		c, err := w.colony(col)
		if err != nil {
			return nil, NoBody, err
		}
		if !c.Has(Shipyard) {
			return nil, NoBody, fmt.Errorf("%s has no shipyard", c.Name)
		}
		return &c.Queue, c.Body, nil
	}
	s := w.Ship(ship)
	switch {
	case s == nil:
		return nil, NoBody, fmt.Errorf("no ship %d", ship)
	case s.Stats.Build == 0:
		return nil, NoBody, fmt.Errorf("%s has no construction module", s.Name)
	case s.Trip != nil:
		return nil, NoBody, fmt.Errorf("%s is travelling", s.Name)
	}
	return &s.Queue, s.Body, nil
}

// queue returns the project queue of colony col or, if ship is not 0, of
// that ship.
func (w *World) queue(col ColonyID, ship ShipID) (*[]BuildItem, error) {
	if ship != 0 {
		if s := w.Ship(ship); s != nil {
			return &s.Queue, nil
		}
		return nil, fmt.Errorf("no ship %d", ship)
	}
	c, err := w.colony(col)
	if err != nil {
		return nil, err
	}
	return &c.Queue, nil
}

// repairPerDay is the share of a ship's hit points a shipyard of ours or a
// construction ship restores per day.
const repairPerDay = 0.1

// crewLossPerDay is the share of the crew, and of the colonists, passengers
// and soldiers awake, lost each day without supplies. Waste recycling lowers
// it by the share of them that it feeds.
const crewLossPerDay = 0.05

// supplyShips runs the daily supply step: ships at a colony of ours that is
// not blockaded are serviced; ships away from our colonies use a person-day
// for everyone awake aboard whom waste recycling does not feed, and lose people when supplies run out.
// Shipyards and construction ships repair the ships at their body and replace
// automation modules, self-healing hulls repair themselves anywhere, and fuel
// scoops fill the tanks of ships at a giant.
func (w *World) supplyShips() {
	repair := w.repairs()
	for i := range w.Ships {
		s := &w.Ships[i]
		w.harvest(s, false)
		heal := s.Stats.Repair
		if s.Trip == nil {
			r := repair[s.Body]
			heal += r
			_, need := s.Automation()
			s.AutomationLost = max(0, s.AutomationLost-int(math.Ceil(r*float64(need))))
		}
		s.HP = min(s.Stats.HP, s.HP+heal*s.Stats.HP)
		if s.Trip == nil {
			if w.ownAt(s.Body, nil) != nil {
				w.service(s)
				continue
			}
		}
		eat := float64(s.Eaters())
		if eat == 0 {
			continue
		}
		if s.Supplies > 0 {
			fed := s.Supplies >= eat
			if s.Supplies = max(0, s.Supplies-eat); s.Supplies > 0 {
				continue
			}
			w.shipEvent(s, EventOutOfSupplies, -1, false, "%s is out of supplies; the people aboard are starving", s.Name)
			if fed {
				continue // today still
			}
		}
		loss := crewLossPerDay * eat / float64(s.AwakeAboard())
		s.Crew -= max(1, int(float64(s.Crew)*loss))
		s.Crew = max(s.Crew, 0)
		if n := s.awake(); n > 0 {
			s.Colonists -= max(1, int64(float64(n)*loss))
		}
		if n := s.awakeTroops(); n > 0 {
			share := max(1, n*loss) / s.troops()
			s.Army, s.Marines = fallen(s.Army, share), fallen(s.Marines, share)
		}
	}
}

// repairs returns the share of their hit points that ships at each body get
// back today from a shipyard of ours that is not blockaded, or from a
// construction ship, which works at its ShipOutput.
func (w *World) repairs() map[BodyID]float64 {
	at := map[BodyID]float64{}
	for i := range w.Ships {
		if s := &w.Ships[i]; s.constructs() {
			at[s.Body] = max(at[s.Body], repairPerDay*w.ShipOutput(s))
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
	return s.Stats.Build > 0 && s.Trip == nil && s.Flown()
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
