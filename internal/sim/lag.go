package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
)

// LightSecondsPerAU is how long light takes to cross 1 AU, in s.
const LightSecondsPerAU = AU / SpeedOfLight

// remote is a command that goes to a ship or colony away from the capital.
// It travels at light speed unless both ends have an FTL relay.
type remote interface {
	Command
	// destination returns where the order goes and whether that place has
	// a relay. ok is false if the target does not exist; such a command is
	// applied at once so it fails with a clear error.
	destination(w *World) (p Place, relay, ok bool)
}

// Order is a command on its way at light speed. The command is stored as
// JSON so saves can hold it.
type Order struct {
	DeliverAt Time
	Type      string // the command's type name, a key of remoteTypes
	Cmd       json.RawMessage
	Text      string // for the UI
}

// remoteTypes decodes queued orders by type name.
var remoteTypes = map[string]func() remote{
	"MoveShip":                func() remote { return &MoveShip{} },
	"SendToSystem":            func() remote { return &SendToSystem{} },
	"SetBioPolicy":            func() remote { return &SetBioPolicy{} },
	"FoundColony":             func() remote { return &FoundColony{} },
	"BuildFromShip":           func() remote { return &BuildFromShip{} },
	"LoadCargo":               func() remote { return &LoadCargo{} },
	"Settle":                  func() remote { return &Settle{} },
	"LoadColonists":           func() remote { return &LoadColonists{} },
	"AddBuildItem":            func() remote { return &AddBuildItem{} },
	"RemoveBuildItem":         func() remote { return &RemoveBuildItem{} },
	"MoveBuildItem":           func() remote { return &MoveBuildItem{} },
	"AcceptProposal":          func() remote { return &AcceptProposal{} },
	"SetConstructionMode":     func() remote { return &SetConstructionMode{} },
	"SetConstructionPriority": func() remote { return &SetConstructionPriority{} },
	"AddShipOrder":            func() remote { return &AddShipOrder{} },
	"RemoveShipOrder":         func() remote { return &RemoveShipOrder{} },
}

func typeName(c Command) string {
	_, n, _ := strings.Cut(fmt.Sprintf("%T", c), ".")
	return n
}

// Apply validates cmd and applies it. An order to a remote ship or colony
// waits until light carries it there; it is checked when it arrives, and a
// failure is reported in the event log.
func (w *World) Apply(cmd Command) error {
	r, ok := cmd.(remote)
	if !ok {
		return cmd.apply(w)
	}
	if p, relay, ok := r.destination(w); ok && p.Warp && !relay {
		return fmt.Errorf("out of contact in warp without a relay")
	}
	lag := w.orderLag(r)
	if lag == 0 {
		return cmd.apply(w)
	}
	data, err := json.Marshal(cmd)
	if err != nil {
		return fmt.Errorf("queue order: %w", err)
	}
	w.Orders = append(w.Orders, Order{DeliverAt: nextTick(w.Time + lag), Type: typeName(cmd), Cmd: data, Text: typeName(cmd)})
	return nil
}

// orderLag returns the light travel time (s) from the capital to r's
// destination; 0 with a relay at both ends.
func (w *World) orderLag(r remote) Time {
	p, relay, ok := r.destination(w)
	if !ok {
		return 0
	}
	return w.ReportAge(p, relay)
}

// lightTime returns how long light takes over d m, in whole seconds.
func lightTime(d float64) Time { return Time(math.Ceil(d / SpeedOfLight)) }

// nextTick returns the first tick time at or after t.
func nextTick(t Time) Time { return (t + Hour - 1) / Hour * Hour }

// ReportAge returns how old the player's information about place p is:
// the light time back to the capital, or 0 with relays at both ends.
func (w *World) ReportAge(p Place, relay bool) Time {
	c := w.capital()
	if c == nil || (relay && c.Count(RelayStation, 0) > 0) {
		return 0
	}
	return lightTime(distance(p, w.bodyPlace(c.Body, w.Time)))
}

// ShipReportAge returns how old the player's information about ship s is.
func (w *World) ShipReportAge(s *Ship) Time {
	return w.ReportAge(w.ShipPlace(s, w.Time), s.Stats.Relay)
}

// deliverOrders applies orders that have arrived. It runs every tick.
func (w *World) deliverOrders() {
	n := 0
	for _, o := range w.Orders {
		if o.DeliverAt > w.Time {
			w.Orders[n] = o
			n++
			continue
		}
		mk, ok := remoteTypes[o.Type]
		if !ok {
			w.event(EventOrderFailed, -1, false, "Order %s lost: unknown order type", o.Text)
			continue
		}
		cmd := mk()
		if err := json.Unmarshal(o.Cmd, cmd); err != nil {
			w.event(EventOrderFailed, -1, false, "Order %s lost: %v", o.Text, err)
			continue
		}
		if err := cmd.apply(w); err != nil {
			w.event(EventOrderFailed, -1, false, "Order %s failed on arrival: %v", o.Text, err)
		}
	}
	w.Orders = w.Orders[:n]
}

func (w *World) shipDestination(id ShipID) (Place, bool, bool) {
	s := w.Ship(id)
	if s == nil {
		return Place{}, false, false
	}
	return w.ShipPlace(s, w.Time), s.Stats.Relay, true
}

func (w *World) colonyDestination(id ColonyID) (Place, bool, bool) {
	c, err := w.colony(id)
	if err != nil {
		return Place{}, false, false
	}
	return w.bodyPlace(c.Body, w.Time), c.Count(RelayStation, 0) > 0, true
}

func (c SetBioPolicy) destination(w *World) (Place, bool, bool) {
	if int(c.Body) >= len(w.Bodies) || c.Body < 0 {
		return Place{}, false, false
	}
	return w.bodyPlace(c.Body, w.Time), false, true
}
func (c SendToSystem) destination(w *World) (Place, bool, bool) {
	return w.shipDestination(c.Ship)
}
func (c MoveShip) destination(w *World) (Place, bool, bool) {
	return w.shipDestination(c.Ship)
}
func (c FoundColony) destination(w *World) (Place, bool, bool) {
	return w.shipDestination(c.Ship)
}
func (c BuildFromShip) destination(w *World) (Place, bool, bool) {
	return w.shipDestination(c.Ship)
}
func (c LoadCargo) destination(w *World) (Place, bool, bool) {
	return w.shipDestination(c.Ship)
}
func (c Settle) destination(w *World) (Place, bool, bool) {
	return w.shipDestination(c.Ship)
}
func (c LoadColonists) destination(w *World) (Place, bool, bool) {
	return w.shipDestination(c.Ship)
}
func (c AddBuildItem) destination(w *World) (Place, bool, bool) {
	return w.colonyDestination(c.Colony)
}
func (c RemoveBuildItem) destination(w *World) (Place, bool, bool) {
	return w.colonyDestination(c.Colony)
}
func (c MoveBuildItem) destination(w *World) (Place, bool, bool) {
	return w.colonyDestination(c.Colony)
}
func (c AcceptProposal) destination(w *World) (Place, bool, bool) {
	return w.colonyDestination(c.Colony)
}
func (c SetConstructionMode) destination(w *World) (Place, bool, bool) {
	return w.colonyDestination(c.Colony)
}
func (c SetConstructionPriority) destination(w *World) (Place, bool, bool) {
	return w.colonyDestination(c.Colony)
}
func (c AddShipOrder) destination(w *World) (Place, bool, bool) {
	return w.colonyDestination(c.Colony)
}
func (c RemoveShipOrder) destination(w *World) (Place, bool, bool) {
	return w.colonyDestination(c.Colony)
}
