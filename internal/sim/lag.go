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
	destination(w *World) (x, y float64, relay, ok bool)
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
	"FoundColony":             func() remote { return &FoundColony{} },
	"BuildFromShip":           func() remote { return &BuildFromShip{} },
	"LoadCargo":               func() remote { return &LoadCargo{} },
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
	if w.ignores(cmd) {
		w.event(EventOrderIgnored, -1, false, "The government ignored the order: %s", typeName(cmd))
		return errIgnored
	}
	r, ok := cmd.(remote)
	if !ok {
		return cmd.apply(w)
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
	x, y, relay, ok := r.destination(w)
	if !ok {
		return 0
	}
	cx, cy, capRelay := w.capitalPosition()
	if relay && capRelay {
		return 0
	}
	return lightTime(math.Hypot(x-cx, y-cy))
}

// lightTime returns how long light takes over d m, in whole seconds.
func lightTime(d float64) Time { return Time(math.Ceil(d / SpeedOfLight)) }

// nextTick returns the first tick time at or after t.
func nextTick(t Time) Time { return (t + Hour - 1) / Hour * Hour }

// capitalPosition returns where the capital is now and whether it has a relay.
func (w *World) capitalPosition() (x, y float64, relay bool) {
	c := w.capital()
	if c == nil {
		return 0, 0, false
	}
	x, y = w.BodyPosition(c.Body, w.Time)
	return x, y, c.Count(RelayStation, 0) > 0
}

// ReportAge returns how old the player's information about a place at
// (x, y) is: the light time back to the capital, or 0 with relays at both
// ends.
func (w *World) ReportAge(x, y float64, relay bool) Time {
	cx, cy, capRelay := w.capitalPosition()
	if relay && capRelay {
		return 0
	}
	return lightTime(math.Hypot(x-cx, y-cy))
}

// ShipReportAge returns how old the player's information about ship s is.
func (w *World) ShipReportAge(s *Ship) Time {
	x, y := w.ShipPosition(s, w.Time)
	return w.ReportAge(x, y, s.Stats.Relay)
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

func (w *World) shipDestination(id ShipID) (x, y float64, relay, ok bool) {
	s := w.Ship(id)
	if s == nil {
		return 0, 0, false, false
	}
	x, y = w.ShipPosition(s, w.Time)
	return x, y, s.Stats.Relay, true
}

func (w *World) colonyDestination(id ColonyID) (x, y float64, relay, ok bool) {
	c, err := w.colony(id)
	if err != nil {
		return 0, 0, false, false
	}
	x, y = w.BodyPosition(c.Body, w.Time)
	return x, y, c.Count(RelayStation, 0) > 0, true
}

func (c MoveShip) destination(w *World) (float64, float64, bool, bool) {
	return w.shipDestination(c.Ship)
}
func (c FoundColony) destination(w *World) (float64, float64, bool, bool) {
	return w.shipDestination(c.Ship)
}
func (c BuildFromShip) destination(w *World) (float64, float64, bool, bool) {
	return w.shipDestination(c.Ship)
}
func (c LoadCargo) destination(w *World) (float64, float64, bool, bool) {
	return w.shipDestination(c.Ship)
}
func (c AddBuildItem) destination(w *World) (float64, float64, bool, bool) {
	return w.colonyDestination(c.Colony)
}
func (c RemoveBuildItem) destination(w *World) (float64, float64, bool, bool) {
	return w.colonyDestination(c.Colony)
}
func (c MoveBuildItem) destination(w *World) (float64, float64, bool, bool) {
	return w.colonyDestination(c.Colony)
}
func (c AcceptProposal) destination(w *World) (float64, float64, bool, bool) {
	return w.colonyDestination(c.Colony)
}
func (c SetConstructionMode) destination(w *World) (float64, float64, bool, bool) {
	return w.colonyDestination(c.Colony)
}
func (c SetConstructionPriority) destination(w *World) (float64, float64, bool, bool) {
	return w.colonyDestination(c.Colony)
}
func (c AddShipOrder) destination(w *World) (float64, float64, bool, bool) {
	return w.colonyDestination(c.Colony)
}
func (c RemoveShipOrder) destination(w *World) (float64, float64, bool, bool) {
	return w.colonyDestination(c.Colony)
}
