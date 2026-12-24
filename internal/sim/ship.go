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
	ID         ShipID
	Name       string
	Class      string     // class name when built
	Stats      ClassStats // fixed when built
	Body       BodyID     // body it orbits, or NoBody while travelling
	Trip       *Trip      // current trip, or nil
	Task       Task       // automated job
	Crew       int
	Supplies   float64   // crew-days
	Propellant float64   // kg
	WarpFuel   float64   // t of helium-3
	Cargo      Stockpile // t
	Kits       []Kit     // dismantled facilities in the hold
	Colonists  int64
	HP         float64  // points; the ship is destroyed at 0
	Troops     float64  // soldiers on board
	Towing     ShipID   // ship this one tows, or 0
	TowedBy    ShipID   // ship towing this one, or 0
	ReadyAt    Time     // loading or unloading ends; it cannot depart before
	Asteroid   BodyKind // the kind of belt the captured asteroid or comet it pushes is from; 0 for none
	Cloned     float64  // shipyard-days done on a copy of itself
	Manual     bool     // automation gives it no new jobs
	Bombard    bool     // it bombards enemy colonies it orbits
}

// Kit is a dismantled facility, or part of one, in a ship's hold.
type Kit struct {
	Type    FacilityType
	Product Resource
	Parts   int // hundredths of a facility
}

// Load returns the mass in the hold: goods and kits, t.
func (s *Ship) Load() float64 {
	t := s.Cargo.Total()
	for _, k := range s.Kits {
		t += k.Type.Mass() * float64(k.Parts) / 100
	}
	return t
}

// ShipOrder is a ship in a colony's shipyard queue.
type ShipOrder struct {
	Class    int // index in World.Classes
	Paid     bool
	Progress float64 // shipyard-days done
}

// Ship returns the ship with id, or nil.
func (w *World) Ship(id ShipID) *Ship {
	i, ok := slices.BinarySearchFunc(w.Ships, id, func(s Ship, id ShipID) int { return int(s.ID - id) })
	if !ok {
		return nil
	}
	return &w.Ships[i]
}

// buildShips runs colony c's shipyards for a day. Each shipyard takes one
// order, in queue order; orders whose goods are not available yet wait and
// let later ones go first. Spare shipyards join the orders, with
// diminishing returns (yardSpeed).
func (w *World) buildShips(c *Colony) {
	i, ok := c.findFacility(Shipyard, 0)
	if !ok || len(c.ShipQueue) == 0 {
		return
	}
	f := c.Facilities[i]
	yards := float64(f.Count) * f.Staffed * c.powerFactor()
	if yards <= 0 {
		return
	}
	var active []int
	for i := 0; i < len(c.ShipQueue) && len(active) < projects(yards); i++ {
		o := &c.ShipQueue[i]
		if !o.Paid {
			s := w.Classes[o.Class].Stats()
			if !c.canPayStock(s.Cost) {
				continue
			}
			for r, t := range s.Cost {
				t := c.Stock.Take(Resource(r), t)
				c.Consumed[r] += t
				c.Spent[r] += t
			}
			o.Paid = true
		}
		active = append(active, i)
	}
	if len(active) == 0 {
		return
	}
	rate := yardSpeed(yards/float64(len(active))) * w.Modifier(ModConstruction) * w.Modifier(ModShipbuilding)
	done := map[int]bool{}
	for _, i := range active {
		o := &c.ShipQueue[i]
		cl := &w.Classes[o.Class]
		s := cl.Stats()
		if o.Progress += rate; o.Progress >= s.Work {
			done[i] = true
			w.launch(c, cl, s)
		}
	}
	c.ShipQueue = deleteIndices(c.ShipQueue, done)
}

// canPayStock reports whether the colony's stock covers cost, in tonnes
// per resource.
func (c *Colony) canPayStock(cost [NumResources]float64) bool {
	for r, t := range cost {
		if c.Stock[r] < t {
			return false
		}
	}
	return true
}

// launch adds a new ship of class cl at colony c, crewed and supplied from
// its population and stock. An automated ship has no crew, but takes the
// colonists and troops it can carry like any other (decision, human).
func (w *World) launch(c *Colony, cl *ShipClass, s ClassStats) {
	w.NextShip++
	sh := Ship{ID: w.NextShip, Name: shipName(cl.Name, w.NextShip), Class: cl.Name, Stats: s, Body: c.Body}
	sh.Crew = int(c.takePeople(int64(s.Crew)))
	sh.Colonists = c.takePeople(s.Colonists)
	sh.Troops = float64(c.takePeople(int64(s.Troops)))
	sh.HP = s.HP
	w.Ships = append(w.Ships, sh)
	w.service(&w.Ships[len(w.Ships)-1], c)
	w.event(EventShipBuilt, c.ID, false, "%s: launched %s (%s)", c.Name, sh.Name, cl.Name)
}

// shipName names ship id after the first word of its class.
func shipName(class string, id ShipID) string {
	name, _, _ := strings.Cut(class, " ")
	return fmt.Sprintf("%s %d", name, id)
}

// service refuels and resupplies ship s from colony c's stock. Supplies are
// food: one crew-day is one person's daily food. An automated ship that can
// carry people awake takes them before anyone is aboard.
func (w *World) service(s *Ship, c *Colony) {
	need := (s.Stats.Propellant - s.Propellant) / tonne
	s.Propellant += c.Stock.Take(Propellant, need) * tonne
	s.WarpFuel += c.Stock.Take(Helium3, s.Stats.WarpFuel-s.WarpFuel)
	if s.Crew > 0 || s.Stats.Eaters() > 0 {
		need = (s.Stats.Supplies - s.Supplies) * FoodPerPerson
		s.Supplies += c.Stock.Take(Food, need) / FoodPerPerson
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

// AddShipOrder queues a ship of class Class at colony Colony.
type AddShipOrder struct {
	Colony ColonyID
	Class  int // index in World.Classes
}

func (c AddShipOrder) apply(w *World) error {
	col, err := w.colony(c.Colony)
	if err != nil {
		return err
	}
	if col.Count(Shipyard, 0) == 0 {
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
	col.ShipQueue = append(col.ShipQueue, ShipOrder{Class: c.Class})
	return nil
}

// RemoveShipOrder removes an order from a colony's shipyard queue. Goods
// already paid are lost.
type RemoveShipOrder struct {
	Colony ColonyID
	Index  int
}

func (c RemoveShipOrder) apply(w *World) error {
	col, err := w.colony(c.Colony)
	if err != nil {
		return err
	}
	if c.Index < 0 || c.Index >= len(col.ShipQueue) {
		return fmt.Errorf("ship queue index out of range")
	}
	col.ShipQueue = slices.Delete(col.ShipQueue, c.Index, c.Index+1)
	return nil
}

// repairPerDay is the share of a ship's hit points a spaceport restores per day.
const repairPerDay = 0.1

// crewLossPerDay is the share of the crew, and of the colonists and
// passengers awake, lost each day without supplies.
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

// supplyShips runs the daily supply step: ships at a colony with a
// spaceport are serviced; ships away from colonies use one crew-day for
// each of the crew and of the colonists and passengers who are awake, and
// lose people when supplies run out.
// Ships at a spaceport are also repaired, and self-healing hulls repair
// themselves anywhere. Ships with a refinery or skimmer
// at a giant harvest it.
// TODO(M12): supply ships also resupply.
func (w *World) supplyShips() {
	for i := range w.Ships {
		s := &w.Ships[i]
		w.harvest(s, false)
		s.HP = min(s.Stats.HP, s.HP+s.Stats.Repair*s.Stats.HP)
		if s.Trip != nil && w.Time < s.Trip.Depart {
			continue // still loading at a colony
		}
		if s.Trip == nil {
			if c := w.ColonyAt(s.Body); c != nil {
				if c.Count(Spaceport, 0) > 0 && !c.Blockaded {
					w.service(s, c)
					s.HP = min(s.Stats.HP, s.HP+repairPerDay*s.Stats.HP)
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
	}
}

// Loading speed, t/day.
const (
	PortLoading = 1000 // per spaceport at full staff and power
	handLoading = 100  // without one
)

// LoadingRate returns how fast colony c loads and unloads a ship, t/day.
func (w *World) LoadingRate(c *Colony) float64 {
	rate := 0.0
	if i, ok := c.findFacility(Spaceport, 0); ok {
		f := c.Facilities[i]
		rate = PortLoading * float64(f.Count) * f.Staffed * c.powerFactor() * w.Modifier(ModLoading)
	}
	return max(rate, handLoading)
}

// handle keeps ship s at colony c for as long as moving t tonnes on or off
// it takes. The goods themselves change place at once.
func (w *World) handle(s *Ship, c *Colony, t float64) {
	s.ReadyAt = max(s.ReadyAt, w.Time) + Time(math.Ceil(t/w.LoadingRate(c)*float64(Day)))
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
