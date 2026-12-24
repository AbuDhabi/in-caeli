package sim

import (
	"encoding/json"
	"fmt"
	"math"
	"slices"
	"strings"
)

// LightSecondsPerAU is how long light takes to cross 1 AU, in s.
const LightSecondsPerAU = AU / SpeedOfLight

// Relays (decision, human).
const (
	// RelayRange is how far a ship's entanglement relay reaches before
	// technology, ly. The relay of a colony reaches any distance.
	RelayRange = 25.0
)

// remote is a command that goes to a ship or colony away from the capital.
// It travels at light speed unless both ends have an FTL relay in contact.
// If the capital has a relay, every player relay in contact with
// it retransmits it, so it travels at light speed only from the relay
// nearest the target.
type remote interface {
	Command
	// destination returns where the order goes and how far the relay
	// there reaches, m (0 without one). ok is false if the target does not
	// exist; such a command is applied at once so it fails with a clear
	// error.
	destination(w *World) (p Place, relay float64, ok bool)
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
	"MoveShip":            func() remote { return &MoveShip{} },
	"SendToSystem":        func() remote { return &SendToSystem{} },
	"SetBioPolicy":        func() remote { return &SetBioPolicy{} },
	"FoundColony":         func() remote { return &FoundColony{} },
	"Settle":              func() remote { return &Settle{} },
	"LoadColonists":       func() remote { return &LoadColonists{} },
	"AddBuildItem":        func() remote { return &AddBuildItem{} },
	"RemoveBuildItem":     func() remote { return &RemoveBuildItem{} },
	"MoveBuildItem":       func() remote { return &MoveBuildItem{} },
	"AcceptProposal":      func() remote { return &AcceptProposal{} },
	"SetConstructionMode": func() remote { return &SetConstructionMode{} },
	"SetAllocationMode":   func() remote { return &SetAllocationMode{} },
	"AcceptAllocation":    func() remote { return &AcceptAllocation{} },
	"SetJobTarget":        func() remote { return &SetJobTarget{} },
	"SetJobWeights":       func() remote { return &SetJobWeights{} },
	"AddShipOrder":        func() remote { return &AddShipOrder{} },
	"AddHabitatOrder":     func() remote { return &AddHabitatOrder{} },
	"TearDown":            func() remote { return &TearDown{} },
	"TowShip":             func() remote { return &TowShip{} },
	"ReleaseTow":          func() remote { return &ReleaseTow{} },
	"ScrapShip":           func() remote { return &ScrapShip{} },
	"ScuttleShip":         func() remote { return &ScuttleShip{} },
	"SetShipManual":       func() remote { return &SetShipManual{} },
	"SetBombard":          func() remote { return &SetBombard{} },
	"SetShutdown":         func() remote { return &SetShutdown{} },
	"CaptureAsteroid":     func() remote { return &CaptureAsteroid{} },
	"ReleaseAsteroid":     func() remote { return &ReleaseAsteroid{} },
	"CloneShip":           func() remote { return &CloneShip{} },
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
	if p, relay, ok := r.destination(w); ok && p.Warp && relay == 0 {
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

// orderLag returns how long (s) an order takes to r's destination; see
// ReportAge.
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

// ReportAge returns how old the player's information about place p is,
// given the reach of the relay there: the light time back to the capital or, if the
// capital has a relay and that is sooner, to the nearest player
// relay in contact with it (0 if p's relay is in contact).
func (w *World) ReportAge(p Place, relay float64) Time {
	c := w.capital()
	if c == nil {
		return 0
	}
	direct := lightTime(distance(p, w.bodyPlace(c.Body, w.Time)))
	net := w.relayNet()
	if net == nil || direct == 0 {
		return direct
	}
	d := math.Inf(1)
	for _, n := range net {
		dn := distance(p, n.p)
		if dn <= min(relay, n.r) {
			return 0
		}
		d = min(d, dn)
	}
	return min(direct, lightTime(d))
}

// relayNode is a player relay: where it is and how far it reaches, m.
type relayNode struct {
	p Place
	r float64
}

// relayNet returns the player's relays in contact with the capital, the
// capital first; nil if the capital has no relay. Two relays are
// in contact within the shorter one's reach, or through other relays in
// contact.
//
// ponytail: rebuilt on every call, O(relays²); cache it per tick if many
// relays make the map slow.
func (w *World) relayNet() []relayNode {
	c := w.capital()
	if c == nil || !math.IsInf(w.relayReach(c), 1) {
		return nil
	}
	net := []relayNode{{w.bodyPlace(c.Body, w.Time), math.Inf(1)}}
	var rest []relayNode
	for i := range w.Ships { // all the player's
		if s := &w.Ships[i]; s.Stats.Relay {
			rest = append(rest, relayNode{w.ShipPlace(s, w.Time), w.smallRelayReach()})
		}
	}
	for i := range w.Colonies {
		if o := &w.Colonies[i]; o.Owner == 0 && o != c {
			if r := w.relayReach(o); r > 0 {
				rest = append(rest, relayNode{w.bodyPlace(o.Body, w.Time), r})
			}
		}
	}
	for i := 0; i < len(net); i++ {
		for j := 0; j < len(rest); {
			if distance(net[i].p, rest[j].p) <= min(net[i].r, rest[j].r) {
				net = append(net, rest[j])
				rest = slices.Delete(rest, j, j+1)
			} else {
				j++
			}
		}
	}
	return net
}

// smallRelayReach returns how far relay modules on ships reach, m.
func (w *World) smallRelayReach() float64 {
	if w.Research.Known[TechLongCoherence] {
		return math.Inf(1)
	}
	return RelayRange * LightYear * w.Modifier(ModRelayRange)
}

// relayReach returns how far colony c's relay reaches, m: any distance, or 0
// without one.
func (w *World) relayReach(c *Colony) float64 {
	if c.Has(Relay) {
		return math.Inf(1)
	}
	return 0
}

// shipRelayReach returns how far ship s can be reached by relay, m; 0
// without one. With multiplexed entanglement the relay of a colony of the
// player's keeps all ships in its system in contact.
func (w *World) shipRelayReach(s *Ship) float64 {
	if w.Research.Known[TechRelayBandwidth] {
		sys := w.ShipPlace(s, w.Time).System // -1 in warp
		for i := range w.Colonies {
			if c := &w.Colonies[i]; c.Owner == 0 && c.Has(Relay) && w.SystemOf(c.Body) == sys {
				return math.Inf(1)
			}
		}
	}
	if s.Stats.Relay {
		return w.smallRelayReach()
	}
	return 0
}

// ShipReportAge returns how old the player's information about ship s is.
func (w *World) ShipReportAge(s *Ship) Time {
	return w.ReportAge(w.ShipPlace(s, w.Time), w.shipRelayReach(s))
}

// deliverOrders applies orders that have arrived. It runs every tick.
// An order still on its way arrives sooner if a relay is now closer to
// its target: the relay already holds it and retransmits it from there.
func (w *World) deliverOrders() {
	n := 0
	for _, o := range w.Orders {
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
		if o.DeliverAt > w.Time {
			if _, _, ok := cmd.destination(w); ok {
				o.DeliverAt = min(o.DeliverAt, nextTick(w.Time+w.orderLag(cmd)))
			}
		}
		if o.DeliverAt > w.Time {
			w.Orders[n] = o
			n++
			continue
		}
		if err := cmd.apply(w); err != nil {
			w.event(EventOrderFailed, -1, false, "Order %s failed on arrival: %v", o.Text, err)
		}
	}
	w.Orders = w.Orders[:n]
}

func (c TowShip) destination(w *World) (Place, float64, bool)     { return w.shipDestination(c.Tug) }
func (c ReleaseTow) destination(w *World) (Place, float64, bool)  { return w.shipDestination(c.Tug) }
func (c ScrapShip) destination(w *World) (Place, float64, bool)   { return w.shipDestination(c.Ship) }
func (c ScuttleShip) destination(w *World) (Place, float64, bool) { return w.shipDestination(c.Ship) }
func (c CaptureAsteroid) destination(w *World) (Place, float64, bool) {
	return w.shipDestination(c.Ship)
}
func (c ReleaseAsteroid) destination(w *World) (Place, float64, bool) {
	return w.shipDestination(c.Ship)
}
func (c CloneShip) destination(w *World) (Place, float64, bool) { return w.shipDestination(c.Ship) }
func (c SetShipManual) destination(w *World) (Place, float64, bool) {
	return w.shipDestination(c.Ship)
}
func (c SetBombard) destination(w *World) (Place, float64, bool) { return w.shipDestination(c.Ship) }

func (w *World) shipDestination(id ShipID) (Place, float64, bool) {
	s := w.Ship(id)
	if s == nil {
		return Place{}, 0, false
	}
	return w.ShipPlace(s, w.Time), w.shipRelayReach(s), true
}

func (w *World) colonyDestination(id ColonyID) (Place, float64, bool) {
	c, err := w.colony(id)
	if err != nil {
		return Place{}, 0, false
	}
	return w.bodyPlace(c.Body, w.Time), w.relayReach(c), true
}

// builderDestination is that of an order to the project queue of colony col
// or, if ship is not 0, of that ship.
func (w *World) builderDestination(col ColonyID, ship ShipID) (Place, float64, bool) {
	if ship != 0 {
		return w.shipDestination(ship)
	}
	return w.colonyDestination(col)
}

func (c SetBioPolicy) destination(w *World) (Place, float64, bool) {
	if int(c.Body) >= len(w.Bodies) || c.Body < 0 {
		return Place{}, 0, false
	}
	return w.bodyPlace(c.Body, w.Time), 0, true
}
func (c SendToSystem) destination(w *World) (Place, float64, bool) {
	return w.shipDestination(c.Ship)
}
func (c MoveShip) destination(w *World) (Place, float64, bool) {
	return w.shipDestination(c.Ship)
}
func (c FoundColony) destination(w *World) (Place, float64, bool) {
	return w.shipDestination(c.Ship)
}
func (c Settle) destination(w *World) (Place, float64, bool) {
	return w.shipDestination(c.Ship)
}
func (c LoadColonists) destination(w *World) (Place, float64, bool) {
	return w.shipDestination(c.Ship)
}
func (c AddBuildItem) destination(w *World) (Place, float64, bool) {
	return w.colonyDestination(c.Colony)
}
func (c RemoveBuildItem) destination(w *World) (Place, float64, bool) {
	return w.builderDestination(c.Colony, c.Ship)
}
func (c MoveBuildItem) destination(w *World) (Place, float64, bool) {
	return w.builderDestination(c.Colony, c.Ship)
}
func (c AcceptProposal) destination(w *World) (Place, float64, bool) {
	return w.colonyDestination(c.Colony)
}
func (c SetConstructionMode) destination(w *World) (Place, float64, bool) {
	return w.colonyDestination(c.Colony)
}
func (c SetShutdown) destination(w *World) (Place, float64, bool) {
	return w.colonyDestination(c.Colony)
}
func (c SetAllocationMode) destination(w *World) (Place, float64, bool) {
	return w.colonyDestination(c.Colony)
}
func (c AcceptAllocation) destination(w *World) (Place, float64, bool) {
	return w.colonyDestination(c.Colony)
}
func (c SetJobTarget) destination(w *World) (Place, float64, bool) {
	return w.colonyDestination(c.Colony)
}
func (c SetJobWeights) destination(w *World) (Place, float64, bool) {
	return w.colonyDestination(c.Colony)
}
func (c AddShipOrder) destination(w *World) (Place, float64, bool) {
	return w.builderDestination(c.Colony, c.Ship)
}
func (c AddHabitatOrder) destination(w *World) (Place, float64, bool) {
	return w.builderDestination(c.Colony, c.Ship)
}
func (c TearDown) destination(w *World) (Place, float64, bool) {
	return w.colonyDestination(c.Colony)
}

// InTransit is an order still on its way to a colony.
type InTransit struct {
	Text   string
	Arrive Time
}

// OrdersTo returns the orders in transit to colony c: those for ships and
// habitats if shipyard is set, otherwise those to its project queue and
// settings.
func (w *World) OrdersTo(c ColonyID, shipyard bool) []InTransit {
	var out []InTransit
	for _, o := range w.Orders {
		mk, ok := remoteTypes[o.Type]
		if !ok {
			continue
		}
		cmd := mk()
		if json.Unmarshal(o.Cmd, cmd) != nil {
			continue
		}
		var to ColonyID
		var ship ShipID
		var text string
		yard := false
		switch x := cmd.(type) {
		case *AddBuildItem:
			to, text = x.Colony, "+ "+x.Type.String()
		case *RemoveBuildItem:
			to, ship, text = x.Colony, x.Ship, fmt.Sprintf("remove item %d", x.Index+1)
		case *MoveBuildItem:
			to, ship, text = x.Colony, x.Ship, fmt.Sprintf("move item %d to %d", x.From+1, x.To+1)
		case *AcceptProposal:
			to, text = x.Colony, "accept a proposal"
		case *SetConstructionMode:
			to, text = x.Colony, "construction: "+x.Mode.String()
		case *SetAllocationMode:
			to, text = x.Colony, "workers: "+x.Mode.String()
		case *AcceptAllocation:
			to, text = x.Colony, "accept the proposed targets"
		case *SetJobTarget:
			to, text = x.Colony, fmt.Sprintf("%v target %.0f%%", x.Job, 100*x.Share)
		case *SetJobWeights:
			to, text = x.Colony, fmt.Sprintf("industry %g, research %g", x.Industry, x.Research)
		case *AddShipOrder:
			to, ship, text, yard = x.Colony, x.Ship, "+ ship", true
			if x.Class >= 0 && x.Class < len(w.Classes) {
				text = "+ " + w.Classes[x.Class].Name
			}
		case *AddHabitatOrder:
			to, ship, text, yard = x.Colony, x.Ship, "+ habitat", true
			if x.Type < NumColonyTypes {
				text = "+ " + x.Type.String()
			}
		case *TearDown:
			to, text = x.Colony, "tear down the "+x.Type.String()
		default:
			continue
		}
		if to == c && ship == 0 && yard == shipyard {
			out = append(out, InTransit{Text: text, Arrive: o.DeliverAt})
		}
	}
	return out
}
