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

// seat returns the colony contact is counted from: the capital or, if that
// has fallen, the player's most populous colony, where the government moved.
// It is nil if the player has no colony.
func (w *World) seat() *Colony {
	if c := w.capital(); c != nil {
		return c
	}
	var best *Colony
	for i := range w.Colonies {
		if c := &w.Colonies[i]; c.Owner == 0 && (best == nil || c.Population() > best.Population()) {
			best = c
		}
	}
	return best
}

// updateContact finds out which ships and colonies are in contact. It runs
// at the end of every tick.
func (w *World) updateContact() {
	seat := w.seat()
	if seat == nil {
		return
	}
	home := w.SystemOf(seat.Body)
	// Colonies: those in the capital's system and those with a relay.
	hubs := []Place{w.bodyPlace(seat.Body, w.Time)} // relays in contact
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if c.Owner != 0 {
			c.Silent = nil
			continue
		}
		if c.Has(Relay) {
			hubs = append(hubs, w.bodyPlace(c.Body, w.Time))
		}
		if ok := c.Has(Relay) || w.SystemOf(c.Body) == home; ok != (c.Silent == nil) {
			if ok {
				news := c.Silent.News
				c.Silent = nil
				w.tell(news)
				continue
			}
			known := *c
			known.Pops, known.Queue, known.Proposals = slices.Clone(c.Pops), slices.Clone(c.Queue), slices.Clone(c.Proposals)
			if c.Uprising != nil {
				u := *c.Uprising
				known.Uprising = &u
			}
			c.Silent = &Silence[Colony]{Since: w.Time, Known: known}
		}
	}

	// Ships: near a colony in contact, or through relays in a chain.
	contact := make([]bool, len(w.Ships))
	places := make([]Place, len(w.Ships))
	for i := range w.Ships {
		s := &w.Ships[i]
		places[i] = w.ShipPlace(s, w.Time)
		if contact[i] = places[i].System == home || w.atRelay(s.Body, places[i].System); contact[i] && s.Stats.Relay {
			hubs = append(hubs, places[i])
		}
	}
	reach := w.shipRelayReach()
	for h := 0; h < len(hubs); h++ {
		for i := range w.Ships {
			if !contact[i] && w.Ships[i].Stats.Relay && hubs[h].lightYears(places[i]) <= reach {
				contact[i] = true
				hubs = append(hubs, places[i])
			}
		}
	}
	for i := range w.Ships {
		s := &w.Ships[i]
		if contact[i] == (s.Silent == nil) {
			continue
		}
		if contact[i] {
			w.tell(s.Silent.News)
			s.Silent = nil
			continue
		}
		known := *s // trips never change, only end
		known.Queue = slices.Clone(s.Queue)
		s.Silent = &Silence[Ship]{Since: w.Time, Known: known}
	}
}

// ContactAt reports whether ship s would be in contact at body b of system
// sys, or anywhere in the system if b is NoBody, with the relays there are
// now.
func (w *World) ContactAt(s *Ship, sys SystemID, b BodyID) bool {
	seat := w.seat()
	if seat == nil || sys == w.SystemOf(seat.Body) || w.atRelay(b, sys) {
		return true
	}
	if !s.Stats.Relay {
		return false
	}
	var p Place
	p.GX, p.GY = w.GalaxyPosition(sys)
	reach := w.shipRelayReach()
	for i := range w.Colonies {
		if c := &w.Colonies[i]; c.Owner == 0 && (c == seat || c.Has(Relay)) && p.lightYears(w.bodyPlace(c.Body, w.Time)) <= reach {
			return true
		}
	}
	for i := range w.Ships {
		if o := &w.Ships[i]; o.ID != s.ID && o.Stats.Relay && o.Silent == nil && p.lightYears(w.ShipPlace(o, w.Time)) <= reach {
			return true
		}
	}
	return false
}

// lightYears returns the distance between the systems of p and q, or their
// places in warp, ly.
func (p Place) lightYears(q Place) float64 { return math.Hypot(p.GX-q.GX, p.GY-q.GY) }

// atRelay reports whether the relay of a colony of the player's keeps a ship
// at body b of system sys in contact: at the same body or, with multiplexed
// entanglement, in the same system. In flight b is NoBody, in warp sys is -1.
func (w *World) atRelay(b BodyID, sys SystemID) bool {
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if c.Owner == 0 && c.Has(Relay) &&
			(b == c.Body || w.Research.Known[TechRelayBandwidth] && sys == w.SystemOf(c.Body)) {
			return true
		}
	}
	return false
}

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
		w.event(e.Kind, e.Colony, e.Auto, "%s (on %v)", e.Text, e.Time)
	}
}

// returnToContact sends s, which has nothing to do, to the nearest place
// where it has contact if it has none now, for automation a. It reports
// whether s was out of contact.
//
// ponytail: that place is always a colony. A ship with a relay regains
// contact on the way there, as soon as it is in range.
func (w *World) returnToContact(s *Ship, a *ShipAutomation) bool {
	if s.Silent == nil {
		return false
	}
	p := w.ShipPlace(s, w.Time)
	to, best := NoBody, math.Inf(1)
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if c.Owner != 0 || c.Silent != nil {
			continue
		}
		if d := distance(p, w.bodyPlace(c.Body, w.Time)); d < best {
			to, best = c.Body, d
		}
	}
	if to != NoBody && to != s.Body {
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
func (c AddHabitatOrder) target(*World) (ColonyID, ShipID)     { return c.Colony, c.Ship }
func (c MoveShip) target(*World) (ColonyID, ShipID)            { return -1, c.Ship }
func (c SendToSystem) target(*World) (ColonyID, ShipID)        { return -1, c.Ship }
func (c FoundColony) target(*World) (ColonyID, ShipID)         { return -1, c.Ship }
func (c Settle) target(*World) (ColonyID, ShipID)              { return -1, c.Ship }
func (c LoadColonists) target(*World) (ColonyID, ShipID)       { return -1, c.Ship }
func (c TowShip) target(*World) (ColonyID, ShipID)             { return -1, c.Tug }
func (c TowHabitat) target(*World) (ColonyID, ShipID)          { return c.Colony, c.Tug }
func (c ReleaseTow) target(*World) (ColonyID, ShipID)          { return -1, c.Tug }
func (c ScrapShip) target(*World) (ColonyID, ShipID)           { return -1, c.Ship }
func (c ScuttleShip) target(*World) (ColonyID, ShipID)         { return -1, c.Ship }
func (c SetShipManual) target(*World) (ColonyID, ShipID)       { return -1, c.Ship }
func (c SetBombard) target(*World) (ColonyID, ShipID)          { return -1, c.Ship }
func (c CaptureAsteroid) target(*World) (ColonyID, ShipID)     { return -1, c.Ship }
func (c ReleaseAsteroid) target(*World) (ColonyID, ShipID)     { return -1, c.Ship }
func (c CloneShip) target(*World) (ColonyID, ShipID)           { return -1, c.Ship }
