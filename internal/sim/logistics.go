package sim

import (
	"fmt"
	"math"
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
	Days     float64 // estimated trip; slower freighters than Days + KeepDays stay home
}

// TaskKind is what an automated ship is doing.
type TaskKind uint8

const (
	TaskNone       TaskKind = iota
	TaskDeliver             // carrying goods to Colony
	TaskReturn              // flying back to the capital
	TaskResettle            // a liner carrying passengers to Colony
	TaskScrap               // flying to Colony's shipyard to be scrapped
	TaskFetch               // flying empty to Colony to load surplus facilities
	TaskSkim                // a skimmer flying to or scooping helium-3 at a giant
	TaskSkimReturn          // a skimmer bringing helium-3 to Colony's spaceport
	TaskHaul                // pushing a captured asteroid
	TaskClone               // building a copy of itself at a belt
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
	var fetched []ShipID
	for i := range w.Ships {
		s := &w.Ships[i]
		if s.Trip != nil {
			continue
		}
		switch {
		case s.Task.Kind == TaskDeliver && s.Body == w.Colonies[s.Task.Colony].Body:
			c := &w.Colonies[s.Task.Colony]
			w.handle(s, c, s.Load())
			for r, t := range s.Cargo {
				c.Stock.Add(Resource(r), t)
			}
			s.Cargo = Stockpile{}
			unloadKits(s, c)
			s.Task = Task{Kind: TaskReturn}
			if err := w.returnWithSurplus(s, c, capital, w.wanted(c)); err != nil {
				s.Task = Task{}
				w.event(EventLogistics, c.ID, true, "%s delivered to %s but cannot return: %v", s.Name, c.Name, err)
			}
		case s.Task.Kind == TaskReturn && s.Body == capital.Body:
			w.handle(s, capital, s.Load())
			for r, t := range s.Cargo {
				capital.Stock.Add(Resource(r), t)
			}
			s.Cargo = Stockpile{}
			s.Task = Task{}
		case s.Task.Kind == TaskFetch && s.Body == w.Colonies[s.Task.Colony].Body:
			fetched = append(fetched, s.ID) // kept from goods deliveries until facilities load

		}
	}
	l := &w.Logistics
	l.Proposals = l.Proposals[:0]
	if l.Mode != Manual {
		for _, d := range w.deliveriesNeeded() {
			if l.Mode == Advised {
				l.Proposals = append(l.Proposals, d)
				continue
			}
			w.dispatch(d)
		}
	}
	for _, id := range fetched {
		w.Ship(id).Task = Task{}
	}
	if l.Mode == Automatic {
		w.shipFacilities()
	}
	// A freighter that came to fetch facilities no longer there goes home
	// with the colony's surplus goods.
	for _, id := range fetched {
		if s := w.Ship(id); s != nil && s.Task.Kind == TaskNone && s.Trip == nil {
			c := w.ColonyAt(s.Body)
			if c == capital {
				continue
			}
			s.Task = Task{Kind: TaskReturn}
			if w.returnWithSurplus(s, c, capital, NumResources) != nil {
				s.Task = Task{}
			}
		}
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
	ready := s.ReadyAt
	for share := 1.0; ; share /= 2 {
		for r := range load {
			s.Cargo[r] = load[r] * share
		}
		s.ReadyAt = ready
		w.handle(s, c, s.Cargo.Total())
		err := (MoveShip{Ship: s.ID, Target: capital.Body}).apply(w)
		if err == nil {
			for r, t := range s.Cargo {
				c.Stock.Take(Resource(r), t)
			}
			return nil
		}
		if s.Cargo.Total() < 1 {
			s.Cargo, s.ReadyAt = Stockpile{}, ready
			return err
		}
	}
}

// batchDays is how many days of a colony's net use automated logistics
// adds to each delivery, and the smallest delivery it sends unless a full
// hold is smaller, so freighters do not fly a day's goods each day.
const batchDays = 30

// deliveriesNeeded returns what each player colony needs so that goods a
// freighter leaving today brings still leave it KeepDays of its net use of
// every good on arrival, batched as freightLoad says, plus the goods its
// construction queue still needs, counting goods already on the way. The
// capital keeps KeepDays of its own net use. See
// docs/design/economy.md#stockpiles-and-logistics.
func (w *World) deliveriesNeeded() []Delivery {
	var ds []Delivery
	capital := w.capital()
	keep := w.Logistics.KeepDays
	var spare Stockpile // what the capital can send beyond its own needs, t
	for r := range NumResources {
		spare[r] = capital.Stock[r] - keep*capital.netUse(r)
	}
	// Food and consumer goods go first when freighters are few.
	order := []Resource{Food, ConsumerGoods}
	for r := range NumResources {
		if r != Food && r != ConsumerGoods {
			order = append(order, r)
		}
	}
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if c == capital || c.Owner != 0 || c.Blockaded {
			continue
		}
		days, hold := w.freightTrip(c)
		reserve := c.queueReserve()
		for _, r := range order {
			urgent, extra := freightLoad(c.netUse(r), days+keep, hold, c.Stock[r]+w.inTransit(c.ID, r), reserve[r])
			extra = min(extra, max(0, spare[r]))
			spare[r] -= extra
			if t := urgent + extra; t > 1 {
				ds = append(ds, Delivery{Colony: c.ID, Resource: r, Tonnes: t, Days: days})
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

// freightLoad returns how much of a good to send to a colony that uses
// use t/day net, has have t in stock and on the way, and needs queue t for
// its construction queue: urgent is what the queue lacks now; extra fills
// cover+batchDays days of use on top of the queue, once it is batchDays of
// use or a full hold (hold t), whichever is smaller, or a freighter goes
// anyway; in full holds when a hold is smaller. Waiting for the batch never
// takes stock below cover days.
func freightLoad(use, cover, hold, have, queue float64) (urgent, extra float64) {
	urgent = max(0, queue-have)
	extra = max(0, use*(cover+batchDays)+queue-have) - urgent
	if urgent <= 1 && extra < min(batchDays*use, hold) {
		return urgent, 0
	}
	if urgent <= 1 && hold < batchDays*use {
		extra = hold * math.Floor(extra/hold) // full holds; the rest waits
	}
	return urgent, extra
}

// netUse returns what colony c used of r yesterday beyond what it made,
// not counting construction and ship building, in t/day. Food and consumer
// goods count what its people need even if they went short.
func (c *Colony) netUse(r Resource) float64 {
	use := c.Consumed[r] - c.Spent[r]
	switch r {
	case Food:
		use = max(use, float64(c.Population())*FoodPerPerson)
	case ConsumerGoods:
		use = max(use, float64(c.Population())*GoodsPerPerson)
	}
	return max(0, use-c.Produced[r])
}

// freightTrip estimates the trip of a freighter leaving the capital for
// colony c today: the days the fastest freighter class takes to load and
// fly with a full hold, fuelled and supplied, rounded up because freighters unload at the
// daily step, and its hold in t. Busy freighters count, so the estimate
// does not depend on which ones happen to be idle. Without freighters it
// returns 0 days and an unlimited hold.
func (w *World) freightTrip(c *Colony) (days, hold float64) {
	capital := w.capital()
	days, hold = math.Inf(1), math.Inf(1)
	seen := map[string]bool{}
	for i := range w.Ships {
		s := w.Ships[i]
		if s.Stats.Cargo == 0 || s.Stats.Colonists > 0 || s.Stats.Skim > 0 || seen[s.Class] {
			continue
		}
		seen[s.Class] = true
		s.Body, s.Trip, s.Cargo, s.Kits, s.Towing, s.TowedBy = capital.Body, nil, Stockpile{}, nil, 0, 0
		s.ReadyAt = 0
		s.Propellant, s.WarpFuel, s.Supplies = s.Stats.Propellant, s.Stats.WarpFuel, s.Stats.Supplies
		tr, _, err := w.planLoaded(&s, c.Body, Food, s.Stats.Cargo/tonne)
		if d := float64(tr.Arrive-tr.Depart)/float64(Day) + s.Stats.Cargo/tonne/w.LoadingRate(capital); err == nil && d < days {
			days, hold = d, s.Stats.Cargo/tonne
		}
	}
	if math.IsInf(days, 1) {
		return 0, hold
	}
	return math.Ceil(days), hold
}

// planLoaded plans empty freighter s's trip to target with load t of r,
// halving the load until the trip fits its delta-v and supplies, and
// returns the trip and the load. It leaves s empty.
func (w *World) planLoaded(s *Ship, target BodyID, r Resource, load float64) (Trip, float64, error) {
	err := fmt.Errorf("nothing to carry")
	for ; load >= 1; load /= 2 {
		s.Cargo[r] = load
		var tr Trip
		tr, _, err = w.PlanTrip(s, target)
		s.Cargo[r] = 0
		if err == nil {
			return tr, load, nil
		}
	}
	return Trip{}, 0, err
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
// surplus. Colonies keep their food, consumer goods, propellant and the
// fissiles that fuel their nuclear plants.
func backhauled(r Resource) bool {
	return r != Food && r != ConsumerGoods && r != Propellant && r != Fissiles
}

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
		if !s.idleFreighter(capital.Body) {
			continue
		}
		tr, load, err := w.planLoaded(s, target.Body, d.Resource, min(d.Tonnes, s.Stats.Cargo/tonne, capital.Stock[d.Resource]))
		if err != nil || d.Days > 0 && float64(tr.Arrive-tr.Depart)/float64(Day) > d.Days+w.Logistics.KeepDays {
			continue
		}
		s.Cargo[d.Resource] = load
		ready := s.ReadyAt
		w.handle(s, capital, load)
		if (MoveShip{Ship: s.ID, Target: target.Body}).apply(w) != nil {
			s.Cargo, s.ReadyAt = Stockpile{}, ready
			continue
		}
		capital.Stock.Take(d.Resource, load)
		s.Task = Task{Kind: TaskDeliver, Colony: d.Colony}
		d.Tonnes -= load
		w.event(EventLogistics, d.Colony, true, "%s: %s carries %.0f t of %v from %s", target.Name, s.Name, load, d.Resource, capital.Name)
	}
}

// idleFreighter reports whether s is an empty automatic freighter with no
// task at body at.
func (s *Ship) idleFreighter(at BodyID) bool {
	return !s.Manual && s.Task.Kind == TaskNone && s.Trip == nil && s.Body == at && s.Stats.Cargo > 0 && s.Stats.Colonists == 0 && s.Stats.Skim == 0 && s.Load() == 0
}

// pickup fetches d's surplus for the capital. An idle freighter at the
// colony loads it and flies to the capital; otherwise one idle, empty
// freighter flies from the capital, delivers nothing and comes back with
// the colony's surplus.
func (w *World) pickup(d Delivery) {
	capital := w.capital()
	target := &w.Colonies[d.Colony]
	for i := range w.Ships {
		s := &w.Ships[i]
		if !s.idleFreighter(target.Body) {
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
		if !s.idleFreighter(capital.Body) {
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
		w.handle(s, col, c.Tonnes)
		return nil
	}
	if -c.Tonnes > s.Cargo[c.Resource] {
		return fmt.Errorf("%s carries only %.0f t of %v", s.Name, s.Cargo[c.Resource], c.Resource)
	}
	col.Stock.Add(c.Resource, s.Cargo.Take(c.Resource, -c.Tonnes))
	w.handle(s, col, -c.Tonnes)
	return nil
}

// LoadFacility dismantles Parts hundredths of a facility at the colony a
// ship orbits into its hold (negative Parts unloads and reassembles them).
// Both are free and take only loading time; a partial facility does not
// work.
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
	if Facilities[c.Type].Excavate > 0 {
		return fmt.Errorf("a %s cannot be moved", name)
	}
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
	w.handle(s, col, c.Type.Mass()*math.Abs(float64(c.Parts))/100)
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
