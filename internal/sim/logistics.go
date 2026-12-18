package sim

import (
	"fmt"
	"slices"
)

// DefaultKeepDays is how many days of food and consumer goods automated
// logistics keeps at each colony.
const DefaultKeepDays = 90

// Logistics is the automated logistics setting. See
// docs/design/economy.md#stockpiles-and-logistics.
type Logistics struct {
	Mode      AutoMode
	KeepDays  float64    // days of food and goods to keep at each colony
	Proposals []Delivery // Advised mode: deliveries the game proposes
}

// Delivery is goods for a freighter to take from the capital to a colony,
// or with Pickup set, a freighter flying empty to the colony to bring back
// its surplus, because the capital is short of Resource.
type Delivery struct {
	Colony   ColonyID
	Resource Resource
	Tonnes   float64
	Pickup   bool
}

// TaskKind is what an automated ship is doing.
type TaskKind uint8

const (
	TaskNone     TaskKind = iota
	TaskDeliver           // carrying goods to Colony
	TaskReturn            // flying back to the capital
	TaskResettle          // a liner carrying passengers to Colony
	TaskScrap             // flying to Colony's shipyard to be scrapped
)

// Task is an automated ship's current job.
type Task struct {
	Kind   TaskKind
	Colony ColonyID
}

// DefaultLogistics returns the starting logistics setting (on by default,
// as economy.md says).
func DefaultLogistics() Logistics { return Logistics{Mode: Automatic, KeepDays: DefaultKeepDays} }

// capital returns the colony on the home world.
func (w *World) capital() *Colony {
	if c := w.ColonyAt(w.Home); c != nil && c.Owner == 0 {
		return c
	}
	return nil
}

// logisticsStep runs the daily logistics step: freighters finish their
// tasks, then the policy finds deliveries and, in Automatic mode, sends them.
// TODO(M5.10): send colony surplus to the capital.
func (w *World) logisticsStep() {
	capital := w.capital()
	if capital == nil || capital.Blockaded {
		return
	}
	for i := range w.Ships {
		s := &w.Ships[i]
		if s.Trip != nil {
			continue
		}
		switch {
		case s.Task.Kind == TaskDeliver && s.Body == w.Colonies[s.Task.Colony].Body:
			c := &w.Colonies[s.Task.Colony]
			for r, t := range s.Cargo {
				c.Stock.Add(Resource(r), t)
			}
			s.Cargo = Stockpile{}
			s.Task = Task{Kind: TaskReturn}
			if err := w.returnWithSurplus(s, c, capital, w.wanted(c)); err != nil {
				s.Task = Task{}
				w.event(EventLogistics, c.ID, true, "%s delivered to %s but cannot return: %v", s.Name, c.Name, err)
			}
		case s.Task.Kind == TaskReturn && s.Body == capital.Body:
			for r, t := range s.Cargo {
				capital.Stock.Add(Resource(r), t)
			}
			s.Cargo = Stockpile{}
			s.Task = Task{}
		}
	}
	l := &w.Logistics
	l.Proposals = l.Proposals[:0]
	if l.Mode == Manual {
		return
	}
	for _, d := range w.deliveriesNeeded() {
		if l.Mode == Advised {
			l.Proposals = append(l.Proposals, d)
			continue
		}
		w.dispatch(d)
	}
}

// returnWithSurplus loads colony c's surplus (everything but food, consumer
// goods, propellant and goods its construction queue needs) into freighter
// s and sends it to the capital. It loads resource first before the rest,
// unless first is NumResources. Heavy loads cost delta-v, so it carries
// less until the trip works.
func (w *World) returnWithSurplus(s *Ship, c *Colony, capital *Colony, first Resource) error {
	room := s.Stats.Cargo / tonne
	reserve := c.queueReserve()
	var load Stockpile
	order := []Resource{first}
	for r := range NumResources {
		order = append(order, r)
	}
	for _, r := range order {
		if r == NumResources || load[r] > 0 || !backhauled(r) {
			continue
		}
		load[r] = min(max(0, c.Stock[r]-reserve[r]), room)
		room -= load[r]
	}
	for share := 1.0; ; share /= 2 {
		for r := range load {
			s.Cargo[r] = load[r] * share
		}
		err := (MoveShip{Ship: s.ID, Target: capital.Body}).apply(w)
		if err == nil {
			for r, t := range s.Cargo {
				c.Stock.Take(Resource(r), t)
			}
			return nil
		}
		if s.Cargo.Total() < 1 {
			s.Cargo = Stockpile{}
			return err
		}
	}
}

// deliveriesNeeded returns what each player colony lacks to have KeepDays
// of food and consumer goods and to pay for its construction queue,
// counting goods already on the way.
func (w *World) deliveriesNeeded() []Delivery {
	var ds []Delivery
	capital := w.capital()
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if c == capital || c.Owner != 0 || c.Blockaded {
			continue
		}
		pop := float64(c.Population())
		for _, r := range []Resource{Food, ConsumerGoods} {
			perDay := pop * FoodPerPerson
			if r == ConsumerGoods {
				perDay = pop * GoodsPerPerson
			}
			need := w.Logistics.KeepDays*perDay - c.Stock[r] - w.inTransit(c.ID, r)
			if need > 1 {
				ds = append(ds, Delivery{Colony: c.ID, Resource: r, Tonnes: need})
			}
		}
		reserve := c.queueReserve()
		for r, t := range reserve {
			if need := t - c.Stock[r] - w.inTransit(c.ID, Resource(r)); need > 1 {
				ds = append(ds, Delivery{Colony: c.ID, Resource: Resource(r), Tonnes: need})
			}
		}
		// Fetch what the capital is short of, if no freighter is bound
		// for this colony already: it brings the surplus back.
		if w.freighterBound(c.ID) {
			continue
		}
		if r := w.wanted(c); r != NumResources {
			ds = append(ds, Delivery{Colony: c.ID, Resource: r, Tonnes: c.Stock[r] - reserve[r], Pickup: true})
		}
	}
	return ds
}

// wanted returns the first resource the capital is short of that colony c
// can spare, or NumResources.
func (w *World) wanted(c *Colony) Resource {
	capital := w.capital()
	reserve := c.queueReserve()
	for r := range NumResources {
		if capital.Short[r] && backhauled(r) && c.Stock[r]-reserve[r] > 1 {
			return r
		}
	}
	return NumResources
}

// backhauled reports whether freighters bring r back to the capital as
// surplus. Colonies keep their food, consumer goods and propellant.
func backhauled(r Resource) bool { return r != Food && r != ConsumerGoods && r != Propellant }

// freighterBound reports whether a freighter is delivering to colony c.
func (w *World) freighterBound(c ColonyID) bool {
	for _, s := range w.Ships {
		if s.Task.Kind == TaskDeliver && s.Task.Colony == c {
			return true
		}
	}
	return false
}

// inTransit returns how much of r freighters are carrying to colony c.
func (w *World) inTransit(c ColonyID, r Resource) float64 {
	t := 0.0
	for _, s := range w.Ships {
		if s.Task.Kind == TaskDeliver && s.Task.Colony == c {
			t += s.Cargo[r]
		}
	}
	return t
}

// dispatch loads idle freighters at the capital with d and sends them.
func (w *World) dispatch(d Delivery) {
	capital := w.capital()
	target := &w.Colonies[d.Colony]
	if d.Pickup {
		w.pickup(d)
		return
	}
	for i := range w.Ships {
		if d.Tonnes <= 1 || capital.Stock[d.Resource] <= 0 {
			return
		}
		s := &w.Ships[i]
		if s.Task.Kind != TaskNone || s.Trip != nil || s.Body != capital.Body || s.Stats.Cargo == 0 || s.Stats.Colonists > 0 || s.Load() > 0 {
			continue
		}
		// Heavy loads cost delta-v; halve the load until the trip works.
		load := min(d.Tonnes, s.Stats.Cargo/tonne, capital.Stock[d.Resource])
		err := fmt.Errorf("nothing to carry")
		for ; load >= 1; load /= 2 {
			s.Cargo[d.Resource] = load
			if err = (MoveShip{Ship: s.ID, Target: target.Body}).apply(w); err == nil {
				break
			}
		}
		if err != nil {
			s.Cargo = Stockpile{}
			continue
		}
		capital.Stock.Take(d.Resource, load)
		s.Task = Task{Kind: TaskDeliver, Colony: d.Colony}
		d.Tonnes -= load
		w.event(EventLogistics, d.Colony, true, "%s: %s carries %.0f t of %v from %s", target.Name, s.Name, load, d.Resource, capital.Name)
	}
}

// pickup fetches d's surplus for the capital. An idle freighter at the
// colony loads it and flies to the capital; otherwise one idle, empty
// freighter flies from the capital, delivers nothing and comes back with
// the colony's surplus.
func (w *World) pickup(d Delivery) {
	capital := w.capital()
	target := &w.Colonies[d.Colony]
	idle := func(s *Ship, at BodyID) bool {
		return s.Task.Kind == TaskNone && s.Trip == nil && s.Body == at && s.Stats.Cargo > 0 && s.Stats.Colonists == 0 && s.Load() == 0
	}
	for i := range w.Ships {
		s := &w.Ships[i]
		if !idle(s, target.Body) {
			continue
		}
		s.Task = Task{Kind: TaskReturn}
		if w.returnWithSurplus(s, target, capital, d.Resource) != nil {
			s.Task = Task{}
			continue
		}
		w.event(EventLogistics, d.Colony, true, "%s: %s brings %v and other surplus to %s", target.Name, s.Name, d.Resource, capital.Name)
		return
	}
	for i := range w.Ships {
		s := &w.Ships[i]
		if !idle(s, capital.Body) {
			continue
		}
		if (MoveShip{Ship: s.ID, Target: target.Body}).apply(w) != nil {
			continue
		}
		s.Task = Task{Kind: TaskDeliver, Colony: d.Colony}
		w.event(EventLogistics, d.Colony, true, "%s: %s goes to fetch %v for %s", target.Name, s.Name, d.Resource, capital.Name)
		return
	}
}

// LoadCargo moves goods from the colony a ship orbits into its hold
// (negative Tonnes unloads).
type LoadCargo struct {
	Ship     ShipID
	Resource Resource
	Tonnes   float64
}

func (c LoadCargo) apply(w *World) error {
	s := w.Ship(c.Ship)
	if s == nil {
		return fmt.Errorf("no ship %d", c.Ship)
	}
	col := w.ColonyAt(s.Body)
	if s.Trip != nil || col == nil {
		return fmt.Errorf("%s is not at a colony", s.Name)
	}
	if c.Resource >= NumResources {
		return fmt.Errorf("unknown resource %d", c.Resource)
	}
	if c.Tonnes >= 0 {
		room := s.Stats.Cargo/tonne - s.Load()
		if c.Tonnes > room || c.Tonnes > col.Stock[c.Resource] {
			return fmt.Errorf("%s can take %.0f t; %s has %.0f t of %v", s.Name, room, col.Name, col.Stock[c.Resource], c.Resource)
		}
		s.Cargo[c.Resource] += col.Stock.Take(c.Resource, c.Tonnes)
		return nil
	}
	if -c.Tonnes > s.Cargo[c.Resource] {
		return fmt.Errorf("%s carries only %.0f t of %v", s.Name, s.Cargo[c.Resource], c.Resource)
	}
	col.Stock.Add(c.Resource, s.Cargo.Take(c.Resource, -c.Tonnes))
	return nil
}

// LoadFacility dismantles Parts hundredths of a facility at the colony a
// ship orbits into its hold (negative Parts unloads and reassembles them).
// Both are free and instant; a partial facility does not work.
type LoadFacility struct {
	Ship    ShipID
	Type    FacilityType
	Product Resource
	Parts   int // hundredths of a facility
}

func (c LoadFacility) apply(w *World) error {
	s := w.Ship(c.Ship)
	if s == nil {
		return fmt.Errorf("no ship %d", c.Ship)
	}
	col := w.ColonyAt(s.Body)
	if s.Trip != nil || col == nil || col.Owner != 0 {
		return fmt.Errorf("%s is not at one of our colonies", s.Name)
	}
	if c.Type >= NumFacilityTypes || !c.Type.validProduct(c.Product) {
		return fmt.Errorf("unknown facility %d/%d", c.Type, c.Product)
	}
	name := ItemName(c.Type, c.Product)
	k := slices.IndexFunc(s.Kits, func(k Kit) bool { return k.Type == c.Type && k.Product == c.Product })
	switch {
	case c.Parts > 0:
		have := 0
		if i, ok := col.findFacility(c.Type, c.Product); ok {
			have = col.Facilities[i].Count*100 + col.Facilities[i].Parts
		}
		room := s.Stats.Cargo/tonne - s.Load()
		if c.Parts > have || c.Type.Mass()*float64(c.Parts)/100 > room {
			return fmt.Errorf("%s has %.2f %s; %s has room for %.0f t", col.Name, float64(have)/100, name, s.Name, room)
		}
		col.addParts(c.Type, c.Product, -c.Parts)
		if k < 0 {
			s.Kits = append(s.Kits, Kit{Type: c.Type, Product: c.Product})
			k = len(s.Kits) - 1
		}
		s.Kits[k].Parts += c.Parts
	case c.Parts < 0:
		if k < 0 || -c.Parts > s.Kits[k].Parts {
			return fmt.Errorf("%s does not carry %.2f %s", s.Name, float64(-c.Parts)/100, name)
		}
		col.addParts(c.Type, c.Product, -c.Parts)
		if s.Kits[k].Parts += c.Parts; s.Kits[k].Parts == 0 {
			s.Kits = slices.Delete(s.Kits, k, k+1)
		}
	default:
		return fmt.Errorf("nothing to move")
	}
	return nil
}

// unloadKits reassembles every kit in s's hold at colony c.
func unloadKits(s *Ship, c *Colony) {
	for _, k := range s.Kits {
		c.addParts(k.Type, k.Product, k.Parts)
	}
	s.Kits = nil
}

// SetLogisticsMode sets the automated logistics mode.
type SetLogisticsMode struct{ Mode AutoMode }

func (c SetLogisticsMode) apply(w *World) error {
	if c.Mode >= numAutoModes {
		return fmt.Errorf("unknown automation mode %d", c.Mode)
	}
	w.Logistics.Mode = c.Mode
	return nil
}

// AcceptDeliveries sends the deliveries proposed in Advised mode.
type AcceptDeliveries struct{}

func (AcceptDeliveries) apply(w *World) error {
	for _, d := range w.Logistics.Proposals {
		w.dispatch(d)
	}
	w.Logistics.Proposals = nil
	return nil
}
