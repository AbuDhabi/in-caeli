package sim

import (
	"fmt"
	"math"
	"slices"
)

// Contact with ships and colonies. There is no light lag: they are either in
// contact, seen and commanded at once, or not at all. See
// docs/design/ships.md#contact.

// RelayRange is how far a ship's entanglement relay reaches before
// technology, ly (decision, human). The relay of a colony reaches any
// distance.
const RelayRange = 25.0

// Silence is what the player knows of a ship or colony that is out of
// contact.
type Silence[T any] struct {
	Since Time    // when contact was lost
	Known T       // its state then
	News  []Event // what happened to it since; told once contact is back
}

// remote is a command to a ship or colony. It is refused while the ship or
// colony is out of contact.
type remote interface {
	Command
	// target returns the colony and the ship the command goes to; -1 and 0
	// stand for none.
	target(w *World) (ColonyID, ShipID)
}

// Apply validates cmd and applies it at once.
func (w *World) Apply(cmd Command) error {
	if r, ok := cmd.(remote); ok {
		if err := w.reach(r.target(w)); err != nil {
			return err
		}
	}
	return cmd.apply(w)
}

// reach returns an error if ship s, or colony c when s is 0, is out of
// contact. Those that do not exist pass, so that the command itself fails with
// a clear error.
func (w *World) reach(c ColonyID, s ShipID) error {
	name, lost := "", false
	if s != 0 {
		if sh := w.Ship(s); sh != nil {
			name, lost = sh.Name, sh.Silent != nil
		}
	} else if c >= 0 && int(c) < len(w.Colonies) {
		name, lost = w.Colonies[c].Name, w.Colonies[c].Silent != nil
	}
	if lost {
		return fmt.Errorf("%s is out of contact", name)
	}
	return nil
}

// KnownShip returns ship s as the player knows it, and how old that knowledge
// is, s: s itself and 0 in contact.
func (w *World) KnownShip(s *Ship) (*Ship, Time) {
	if s.Silent == nil {
		return s, 0
	}
	return &s.Silent.Known, w.Time - s.Silent.Since
}

// KnownColony returns colony c as the player knows it, and how old that
// knowledge is, s: c itself and 0 in contact.
func (w *World) KnownColony(c *Colony) (*Colony, Time) {
	if c.Silent == nil {
		return c, 0
	}
	return &c.Silent.Known, w.Time - c.Silent.Since
}

// Ours reports whether c is the player's as far as they know: a colony that
// left while out of contact still counts.
func (c *Colony) Ours() bool { return c.Owner == 0 || c.Silent != nil }

// network is a piece of what relays connect. A relay links the whole system
// it is in.
type network struct {
	hubs    []Place // relays, and the capital in its piece; which system they are in or where in warp, not where in the system
	systems map[SystemID]bool
	ships   []bool // by index in World.Ships
}

// spread adds to n every relay on a ship that connects to it, and marks the
// ships in its systems. gone, unless nil, names ships to leave out.
func (w *World) spread(n *network, gone func(*Ship) bool) {
	n.ships = make([]bool, len(w.Ships))
	places := make([]Place, len(w.Ships))
	reach := w.shipRelayReach()
	add := func(i int) {
		n.ships[i] = true
		n.hubs = append(n.hubs, places[i])
		if !places[i].Warp {
			n.systems[places[i].System] = true
		}
	}
	relay := func(i int) bool {
		s := &w.Ships[i]
		return s.Stats.Relay && !n.ships[i] && (gone == nil || !gone(s))
	}
	for i := range w.Ships {
		if s := &w.Ships[i]; s.Trip == nil {
			places[i] = w.systemPlace(w.SystemOf(s.Body))
		} else {
			places[i] = w.ShipPlace(s, w.Time)
		}
		if relay(i) && n.systems[places[i].System] {
			add(i)
		}
	}
	for h := 0; h < len(n.hubs); h++ {
		for i := range w.Ships {
			if relay(i) && n.hubs[h].lightYears(places[i]) <= reach {
				add(i)
			}
		}
	}
	for i := range w.Ships {
		n.ships[i] = n.ships[i] || n.systems[places[i].System]
	}
}

// contactNetwork returns the piece with the capital, which is all that is in
// contact, without the ships gone names (nil: with all) and without the relay
// of colony torn (-1: with all).
func (w *World) contactNetwork(gone func(*Ship) bool, torn ColonyID) *network {
	n := &network{systems: map[SystemID]bool{}}
	add := func(b BodyID) {
		if sys := w.SystemOf(b); !n.systems[sys] { // one relay does for a system
			n.hubs, n.systems[sys] = append(n.hubs, w.systemPlace(sys)), true
		}
	}
	if capital := w.Capital(); capital != nil {
		add(capital.Body)
		for i := range w.Colonies {
			if c := &w.Colonies[i]; c.Owner == 0 && c.Has(Relay) && c.ID != torn {
				add(c.Body) // reaches the capital from anywhere
			}
		}
	}
	w.spread(n, gone)
	return n
}

// updateContact finds out which ships and colonies are in contact. It runs
// at the end of every tick.
func (w *World) updateContact() {
	if w.Capital() == nil {
		return
	}
	n := w.contactNetwork(nil, -1)
	for i := range w.Colonies {
		c := &w.Colonies[i]
		switch linked := n.systems[w.SystemOf(c.Body)]; {
		case linked && c.Silent != nil:
			news := c.Silent.News
			c.Silent = nil
			w.reveal(w.polity(c.Owner))
			w.tell(news)
		case !linked && c.Silent == nil && c.Owner == 0:
			known := *c
			known.Pops, known.Queue, known.Proposals = slices.Clone(c.Pops), slices.Clone(c.Queue), slices.Clone(c.Proposals)
			known.Training = slices.Clone(c.Training)
			if c.Uprising != nil {
				u := *c.Uprising
				known.Uprising = &u
			}
			if c.CivilWar != nil {
				cw := *c.CivilWar
				known.CivilWar = &cw
			}
			if c.Population() > 0 && !c.Outpost {
				w.event(EventContactLost, c.ID, false, "Contact with %s is lost. Without a relay in its system it will govern itself from next month on", c.Name)
			}
			c.Silent = &Silence[Colony]{Since: w.Time, Known: known}
		}
	}
	for i := range w.Ships {
		s := &w.Ships[i]
		if n.ships[i] == (s.Silent == nil) {
			continue
		}
		if n.ships[i] {
			w.tell(s.Silent.News)
			s.Silent = nil
			continue
		}
		known := *s // trips never change, only end
		known.Queue = slices.Clone(s.Queue)
		s.Silent = &Silence[Ship]{Since: w.Time, Known: known}
	}
}

// ContactAt reports whether ship s would be in contact in system sys, with
// the other relays there are now.
func (w *World) ContactAt(s *Ship, sys SystemID) bool {
	n := w.contactNetwork(func(o *Ship) bool { return o.ID == s.ID }, -1)
	if n.systems[sys] {
		return true
	}
	if !s.Stats.Relay {
		return false
	}
	p := w.systemPlace(sys)
	reach := w.shipRelayReach()
	return slices.ContainsFunc(n.hubs, func(h Place) bool { return h.lightYears(p) <= reach })
}

// CutOff returns the player's colonies with people that lose contact when
// ships ss leave their systems. Ships already on their way out do not help.
func (w *World) CutOff(ss ...*Ship) []*Colony {
	others := func(o *Ship) bool {
		return !slices.Contains(ss, o) && o.Trip != nil && (o.Trip.Drift || w.SystemOf(o.Trip.Target) != w.ShipPlace(o, w.Time).System)
	}
	if !slices.ContainsFunc(ss, func(s *Ship) bool { return s.Stats.Relay && s.Silent == nil && !w.replaced(s, ss) }) {
		return nil // quick to see, and finding the networks is slow
	}
	return w.cut(w.contactNetwork(others, -1),
		w.contactNetwork(func(o *Ship) bool { return slices.Contains(ss, o) || others(o) }, -1))
}

// replaced reports whether a relay other than those of ships ss stays in the
// system where s is in orbit, so that nothing changes when s leaves.
func (w *World) replaced(s *Ship, ss []*Ship) bool {
	if s.Trip != nil {
		return false
	}
	sys := w.SystemOf(s.Body)
	for i := range w.Ships {
		if o := &w.Ships[i]; o.Stats.Relay && o.Trip == nil && w.SystemOf(o.Body) == sys && !slices.Contains(ss, o) {
			return true
		}
	}
	for i := range w.Colonies {
		if c := &w.Colonies[i]; c.Owner == 0 && c.Has(Relay) && w.SystemOf(c.Body) == sys {
			return true
		}
	}
	return false
}

// cut returns the player's colonies with people that are in contact with
// network before, but not with network after.
func (w *World) cut(before, after *network) []*Colony {
	var cs []*Colony
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if sys := w.SystemOf(c.Body); c.Owner == 0 && c.Population() > 0 && before.systems[sys] && !after.systems[sys] {
			cs = append(cs, c)
		}
	}
	return cs
}

// CutOffBy returns the player's colonies with people that lose contact if cmds
// are carried out: when relays are torn down, or ships that carry them are
// destroyed or leave their system.
func (w *World) CutOffBy(cmds ...Command) []*Colony {
	var ships []*Ship
	gone := func(id ShipID, to SystemID) {
		s := w.Ship(id)
		if s == nil || to >= 0 && (s.Trip != nil || to == w.ShipPlace(s, w.Time).System) {
			return
		}
		ships = append(ships, s)
		if t := w.Towed(s); t != nil && to >= 0 {
			ships = append(ships, t)
		}
	}
	for _, cmd := range cmds {
		switch c := cmd.(type) {
		case TearDown:
			if c.Type == Relay {
				return w.cut(w.contactNetwork(nil, -1), w.contactNetwork(nil, c.Colony))
			}
		case ScuttleShip:
			gone(c.Ship, -1)
		case ScrapShip:
			gone(c.Ship, -1)
		case MoveShip:
			gone(c.Ship, w.SystemOf(c.Target))
		case SendToSystem:
			gone(c.Ship, c.System)
		case RefuelShip:
			if s := w.Ship(c.Ship); s != nil {
				if to, err := w.refuelStop(s, c.Giant); err == nil {
					gone(c.Ship, w.SystemOf(to))
				}
			}
		}
	}
	return w.CutOff(ships...)
}

// keepsLink reports whether automation must not send s to body target,
// because its relay is the last one of a system that it would leave.
func (w *World) keepsLink(s *Ship, target BodyID) bool {
	return w.SystemOf(target) != w.SystemOf(s.Body) && len(w.CutOff(s)) > 0
}

// systemPlace returns the place of system sys as a whole: its star's.
func (w *World) systemPlace(sys SystemID) Place {
	p := Place{System: sys}
	p.GX, p.GY = w.GalaxyPosition(sys)
	return p
}

// lightYears returns the distance between the systems of p and q, or their
// places in warp, ly.
func (p Place) lightYears(q Place) float64 { return math.Hypot(p.GX-q.GX, p.GY-q.GY) }

// shipRelayReach returns how far relay modules on ships reach, ly.
func (w *World) shipRelayReach() float64 {
	if w.Research.Known[TechLongCoherence] {
		return math.Inf(1)
	}
	return RelayRange * w.Modifier(ModRelayRange)
}

// tell records events that happened out of contact, now that they are known.
func (w *World) tell(news []Event) {
	for _, e := range news {
		e.Text, e.Time = fmt.Sprintf("%s (on %v)", e.Text, e.Time), w.Time
		w.log(e)
	}
}

// returnToContact sends s, which has nothing to do, to the nearest place
// where it has contact if it has none now, for automation a. It reports
// whether s was out of contact. A ship stays at a colony of ours, where its
// people are fed, if they would starve on the way.
//
// ponytail: that place is always a colony. A ship with a relay regains
// contact on the way there, as soon as it is in range.
func (w *World) returnToContact(s *Ship, a *ShipAutomation) bool {
	if s.Silent == nil {
		return false
	}
	p := w.ShipPlace(s, w.Time)
	var near *Colony
	best := math.Inf(1)
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if c.Owner != 0 || c.Silent != nil {
			continue
		}
		if d := distance(p, w.bodyPlace(c.Body, w.Time)); d < best {
			near, best = c, d
		}
	}
	if near == nil {
		return true
	}
	if to := w.haven(s, near, true).Body; to != s.Body && (w.ownAt(s.Body, nil) == nil || w.reachesFed(s, to)) {
		w.send(s, to, a, "to regain contact at")
	}
	return true
}

func (c SetBioPolicy) target(w *World) (ColonyID, ShipID) {
	if c.Body >= 0 && int(c.Body) < len(w.Bodies) {
		if col := w.SurfaceColony(c.Body); col != nil && col.Owner == 0 {
			return col.ID, 0
		}
	}
	return -1, 0
}

func (c AddBuildItem) target(*World) (ColonyID, ShipID)        { return c.Colony, 0 }
func (c RemoveBuildItem) target(*World) (ColonyID, ShipID)     { return c.Colony, c.Ship }
func (c MoveBuildItem) target(*World) (ColonyID, ShipID)       { return c.Colony, c.Ship }
func (c AcceptProposal) target(*World) (ColonyID, ShipID)      { return c.Colony, 0 }
func (c SetConstructionMode) target(*World) (ColonyID, ShipID) { return c.Colony, 0 }
func (c SetAllocationMode) target(*World) (ColonyID, ShipID)   { return c.Colony, 0 }
func (c AcceptAllocation) target(*World) (ColonyID, ShipID)    { return c.Colony, 0 }
func (c SetJobTarget) target(*World) (ColonyID, ShipID)        { return c.Colony, 0 }
func (c LockJob) target(*World) (ColonyID, ShipID)             { return c.Colony, 0 }
func (c SetJobWeights) target(*World) (ColonyID, ShipID)       { return c.Colony, 0 }
func (c SetShutdown) target(*World) (ColonyID, ShipID)         { return c.Colony, 0 }
func (c SetAirTarget) target(*World) (ColonyID, ShipID)        { return c.Colony, 0 }
func (c SetField) target(*World) (ColonyID, ShipID)            { return c.Colony, 0 }
func (c SetMigrationRole) target(*World) (ColonyID, ShipID)    { return c.Colony, 0 }
func (c TearDown) target(*World) (ColonyID, ShipID)            { return c.Colony, 0 }
func (c AddShipOrder) target(*World) (ColonyID, ShipID)        { return c.Colony, c.Ship }
func (c AddRobots) target(*World) (ColonyID, ShipID)           { return c.Colony, 0 }
func (c AddHabitatOrder) target(*World) (ColonyID, ShipID)     { return c.Colony, c.Ship }
func (c MoveShip) target(*World) (ColonyID, ShipID)            { return -1, c.Ship }
func (c SendToSystem) target(*World) (ColonyID, ShipID)        { return -1, c.Ship }
func (c FoundColony) target(*World) (ColonyID, ShipID)         { return -1, c.Ship }
func (c DeployTerraformer) target(*World) (ColonyID, ShipID)   { return -1, c.Ship }
func (c OnArrival) target(*World) (ColonyID, ShipID)           { return -1, c.Ship }
func (c CancelOrder) target(*World) (ColonyID, ShipID)         { return -1, c.Ship }
func (c RefuelShips) target(*World) (ColonyID, ShipID)         { return -1, c.From }
func (c RefuelShip) target(*World) (ColonyID, ShipID)          { return -1, c.Ship }
func (c Settle) target(*World) (ColonyID, ShipID)              { return -1, c.Ship }
func (c LoadColonists) target(*World) (ColonyID, ShipID)       { return -1, c.Ship }
func (c Mobilize) target(*World) (ColonyID, ShipID)            { return c.Colony, 0 }
func (c Demobilize) target(*World) (ColonyID, ShipID)          { return c.Colony, 0 }
func (c LoadTroops) target(*World) (ColonyID, ShipID)          { return -1, c.Ship }
func (c ReturnMarines) target(*World) (ColonyID, ShipID)       { return -1, c.Ship }
func (c LandTroops) target(*World) (ColonyID, ShipID)          { return -1, c.Ship }
func (c SetTroopDrop) target(*World) (ColonyID, ShipID)        { return -1, c.Ship }
func (c DropTroops) target(*World) (ColonyID, ShipID)          { return -1, c.Ship }
func (c TowShip) target(*World) (ColonyID, ShipID)             { return -1, c.Tug }
func (c TowHabitat) target(*World) (ColonyID, ShipID)          { return c.Colony, c.Tug }
func (c ReleaseTow) target(*World) (ColonyID, ShipID)          { return -1, c.Tug }
func (c ScrapShip) target(*World) (ColonyID, ShipID)           { return -1, c.Ship }
func (c ScuttleShip) target(*World) (ColonyID, ShipID)         { return -1, c.Ship }
func (c SetShipManual) target(*World) (ColonyID, ShipID)       { return -1, c.Ship }
func (c SetColonize) target(*World) (ColonyID, ShipID)         { return -1, c.Ship }
func (c SetBombard) target(*World) (ColonyID, ShipID)          { return -1, c.Ship }
func (c CaptureAsteroid) target(*World) (ColonyID, ShipID)     { return -1, c.Ship }
func (c ReleaseAsteroid) target(*World) (ColonyID, ShipID)     { return -1, c.Ship }
func (c CloneShip) target(*World) (ColonyID, ShipID)           { return -1, c.Ship }
