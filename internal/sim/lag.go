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

// Relays (decisions, human).
const (
	// RelayRange is how far a ship's entanglement relay or a compact relay
	// reaches before technology, ly. Relay stations reach any distance.
	RelayRange = 25.0
	// RelayPeople is how many people one relay station serves before
	// technology; a compact relay serves 1/CompactScale of that. A colony
	// with more people than its relays serve has relay lag (RelayLag).
	RelayPeople = 1e9
)

// remote is a command that goes to a ship or colony away from the capital.
// It travels at light speed unless both ends have an FTL relay in contact.
// If the capital has a relay station, every player relay in contact with
// it retransmits it, so it travels at light speed only from the relay
// nearest the target.
type remote interface {
	Command
	// destination returns where the order goes and the relay there. ok is false if the target does not
	// exist; such a command is applied at once so it fails with a clear
	// error.
	destination(w *World) (p Place, relay relayLink, ok bool)
}

// relayLink is the relay at one end of a signal's way.
type relayLink struct {
	reach float64 // m; 0 without a relay
	lag   Time    // s, for too few relays at a colony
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
	"LoadCargo":               func() remote { return &LoadCargo{} },
	"LoadFacility":            func() remote { return &LoadFacility{} },
	"Settle":                  func() remote { return &Settle{} },
	"LoadColonists":           func() remote { return &LoadColonists{} },
	"AddBuildItem":            func() remote { return &AddBuildItem{} },
	"RemoveBuildItem":         func() remote { return &RemoveBuildItem{} },
	"MoveBuildItem":           func() remote { return &MoveBuildItem{} },
	"AcceptProposal":          func() remote { return &AcceptProposal{} },
	"SetConstructionMode":     func() remote { return &SetConstructionMode{} },
	"SetConstructionPriority": func() remote { return &SetConstructionPriority{} },
	"SetStaffMode":            func() remote { return &SetStaffMode{} },
	"SetStaffWeight":          func() remote { return &SetStaffWeight{} },
	"SetTargetMode":           func() remote { return &SetTargetMode{} },
	"SetFacilityTarget":       func() remote { return &SetFacilityTarget{} },
	"AddShipOrder":            func() remote { return &AddShipOrder{} },
	"RemoveShipOrder":         func() remote { return &RemoveShipOrder{} },
	"TowShip":                 func() remote { return &TowShip{} },
	"ReleaseTow":              func() remote { return &ReleaseTow{} },
	"ScrapShip":               func() remote { return &ScrapShip{} },
	"ScuttleShip":             func() remote { return &ScuttleShip{} },
	"SetShipManual":           func() remote { return &SetShipManual{} },
	"SetBombard":              func() remote { return &SetBombard{} },
	"SetShutdown":             func() remote { return &SetShutdown{} },
	"CaptureAsteroid":         func() remote { return &CaptureAsteroid{} },
	"ReleaseAsteroid":         func() remote { return &ReleaseAsteroid{} },
	"CloneShip":               func() remote { return &CloneShip{} },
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
	if p, relay, ok := r.destination(w); ok && p.Warp && relay.reach == 0 {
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
// given the relay there: the light time back to the capital or, if the
// capital has a relay station and that is sooner, to the nearest player
// relay in contact with it (0 if p's relay is in contact) plus the relay lag
// of the capital or of p's colony, whichever is longer.
func (w *World) ReportAge(p Place, relay relayLink) Time {
	c := w.capital()
	if c == nil {
		return 0
	}
	direct := lightTime(distance(p, w.bodyPlace(c.Body, w.Time)))
	net := w.relayNet()
	if net == nil || direct == 0 {
		return direct
	}
	lag := w.RelayLag(c)
	d := math.Inf(1)
	for _, n := range net {
		dn := distance(p, n.p)
		if dn <= min(relay.reach, n.r) {
			return min(direct, max(lag, relay.lag))
		}
		d = min(d, dn)
	}
	return min(direct, lightTime(d)+lag)
}

// relayNode is a player relay: where it is and how far it reaches, m.
type relayNode struct {
	p Place
	r float64
}

// relayNet returns the player's relays in contact with the capital, the
// capital first; nil if the capital has no relay station. Two relays are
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

// longCoherence reports whether small relays reach any distance and replace
// relay stations.
func (w *World) longCoherence() bool { return w.Research.Known[TechLongCoherence] }

// smallRelayReach returns how far compact and ship relays reach, m.
func (w *World) smallRelayReach() float64 {
	if w.longCoherence() {
		return math.Inf(1)
	}
	return RelayRange * LightYear * w.Modifier(ModRelayRange)
}

// RelayRangeNow returns how far compact and ship relays reach, ly;
// infinite with long coherence.
func (w *World) RelayRangeNow() float64 { return w.smallRelayReach() / LightYear }

// RelayServes returns how many people one relay facility of type t serves.
// With long coherence a compact relay does the work of a station.
func (w *World) RelayServes(t FacilityType) float64 {
	n := RelayPeople / w.Modifier(ModRelayNeed)
	if t == CompactRelay && !w.longCoherence() {
		n /= CompactScale
	}
	return n
}

// relayShort reports whether colony c has more people than its relays serve.
func (w *World) relayShort(c *Colony) bool { return float64(c.Population()) > w.relayServed(c) }

// RelayLag returns how long signals wait at colony c for too few relays:
// one hour times its people over the people its relays serve, to the nearest
// hour, before technology; 0 with enough relays, or none (decision, human).
// TODO: too few relays should also have political consequences; see the
// open questions in docs/design/politics.md.
func (w *World) RelayLag(c *Colony) Time {
	served := w.relayServed(c)
	if served == 0 || !w.relayShort(c) {
		return 0
	}
	return Time(math.Round(float64(c.Population())/served) * float64(Hour) * w.Modifier(ModRelayLag))
}

// relayServed returns how many people colony c's relays serve.
func (w *World) relayServed(c *Colony) float64 {
	return float64(c.Count(RelayStation, 0))*w.RelayServes(RelayStation) +
		float64(c.Count(CompactRelay, 0))*w.RelayServes(CompactRelay)
}

// relayReach returns how far colony c's relays reach, m: any distance with
// a relay station, as far as small relays with only compact ones, else 0.
func (w *World) relayReach(c *Colony) float64 {
	switch {
	case c.Count(RelayStation, 0) > 0:
		return math.Inf(1)
	case c.Count(CompactRelay, 0) > 0:
		return w.smallRelayReach()
	}
	return 0
}

// relayHeadroom is how far ahead of population growth automation builds
// relays, so a growing colony does not lose contact.
const relayHeadroom = 1.05

// relayWanted returns the relay automation builds at colony c: only a
// colony that has relays, but too few for its people with headroom, wants
// more.
func (w *World) relayWanted(c *Colony) (FacilityType, bool) {
	if c.Count(RelayStation, 0)+c.Count(CompactRelay, 0) == 0 ||
		float64(c.Population())*relayHeadroom <= w.relayServed(c) {
		return 0, false
	}
	for _, t := range []FacilityType{RelayStation, CompactRelay} {
		if w.FacilityAvailable(t) {
			return t, true
		}
	}
	return 0, false
}

// convertRelays rebuilds the player's relay stations, built or queued, as
// compact relays, one for one, and refunds half the difference in goods. It
// runs daily with long coherence, so stations that freighters bring later
// are converted too.
func (w *World) convertRelays() {
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if c.Owner != 0 {
			continue
		}
		refund := func(n float64) {
			for _, a := range Facilities[RelayStation].Cost {
				c.Stock.Add(a.Resource, n*a.Tonnes*(1-1.0/CompactScale)/2)
			}
		}
		for j := range c.Queue {
			it := &c.Queue[j]
			if it.Type != RelayStation {
				continue
			}
			it.Type = CompactRelay
			it.Progress /= CompactScale
			if it.Paid {
				refund(1)
			}
		}
		j, ok := c.findFacility(RelayStation, 0)
		if !ok {
			continue
		}
		f := c.Facilities[j]
		c.Facilities = slices.Delete(c.Facilities, j, j+1)
		if f.Amount() == 0 {
			continue
		}
		c.addParts(CompactRelay, 0, 100*f.Count+f.Parts)
		c.Facilities[c.row(CompactRelay, 0)].Target += f.Target
		refund(f.Amount())
		w.event(EventConstructionDone, c.ID, false, "%s: relay stations rebuilt as compact relays", c.Name)
	}
}

// migrateRelayNeed gives colonies of a save from before relays served a
// limited population the relay stations they now need.
func (w *World) migrateRelayNeed() {
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if n := c.Count(RelayStation, 0); n > 0 && w.relayShort(c) {
			need := int(math.Ceil(float64(c.Population()) / w.RelayServes(RelayStation)))
			c.addFacilities(RelayStation, 0, max(0, need-n))
		}
	}
	w.RelayNeed = true
}

// shipRelayReach returns how far ship s's relay reaches, m; 0 without one.
func (w *World) shipRelayReach(s *Ship) float64 {
	if s.Stats.Relay {
		return w.smallRelayReach()
	}
	return 0
}

// ShipReportAge returns how old the player's information about ship s is.
func (w *World) ShipReportAge(s *Ship) Time {
	return w.ReportAge(w.ShipPlace(s, w.Time), relayLink{reach: w.shipRelayReach(s)})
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

func (c TowShip) destination(w *World) (Place, relayLink, bool)     { return w.shipDestination(c.Tug) }
func (c ReleaseTow) destination(w *World) (Place, relayLink, bool)  { return w.shipDestination(c.Tug) }
func (c ScrapShip) destination(w *World) (Place, relayLink, bool)   { return w.shipDestination(c.Ship) }
func (c ScuttleShip) destination(w *World) (Place, relayLink, bool) { return w.shipDestination(c.Ship) }
func (c CaptureAsteroid) destination(w *World) (Place, relayLink, bool) {
	return w.shipDestination(c.Ship)
}
func (c ReleaseAsteroid) destination(w *World) (Place, relayLink, bool) {
	return w.shipDestination(c.Ship)
}
func (c CloneShip) destination(w *World) (Place, relayLink, bool) { return w.shipDestination(c.Ship) }
func (c SetShipManual) destination(w *World) (Place, relayLink, bool) {
	return w.shipDestination(c.Ship)
}
func (c SetBombard) destination(w *World) (Place, relayLink, bool) { return w.shipDestination(c.Ship) }

func (w *World) shipDestination(id ShipID) (Place, relayLink, bool) {
	s := w.Ship(id)
	if s == nil {
		return Place{}, relayLink{}, false
	}
	return w.ShipPlace(s, w.Time), relayLink{reach: w.shipRelayReach(s)}, true
}

func (w *World) colonyDestination(id ColonyID) (Place, relayLink, bool) {
	c, err := w.colony(id)
	if err != nil {
		return Place{}, relayLink{}, false
	}
	return w.bodyPlace(c.Body, w.Time), relayLink{w.relayReach(c), w.RelayLag(c)}, true
}

func (c SetBioPolicy) destination(w *World) (Place, relayLink, bool) {
	if int(c.Body) >= len(w.Bodies) || c.Body < 0 {
		return Place{}, relayLink{}, false
	}
	return w.bodyPlace(c.Body, w.Time), relayLink{}, true
}
func (c SendToSystem) destination(w *World) (Place, relayLink, bool) {
	return w.shipDestination(c.Ship)
}
func (c MoveShip) destination(w *World) (Place, relayLink, bool) {
	return w.shipDestination(c.Ship)
}
func (c FoundColony) destination(w *World) (Place, relayLink, bool) {
	return w.shipDestination(c.Ship)
}
func (c LoadCargo) destination(w *World) (Place, relayLink, bool) {
	return w.shipDestination(c.Ship)
}
func (c LoadFacility) destination(w *World) (Place, relayLink, bool) {
	return w.shipDestination(c.Ship)
}
func (c Settle) destination(w *World) (Place, relayLink, bool) {
	return w.shipDestination(c.Ship)
}
func (c LoadColonists) destination(w *World) (Place, relayLink, bool) {
	return w.shipDestination(c.Ship)
}
func (c AddBuildItem) destination(w *World) (Place, relayLink, bool) {
	return w.colonyDestination(c.Colony)
}
func (c RemoveBuildItem) destination(w *World) (Place, relayLink, bool) {
	return w.colonyDestination(c.Colony)
}
func (c MoveBuildItem) destination(w *World) (Place, relayLink, bool) {
	return w.colonyDestination(c.Colony)
}
func (c AcceptProposal) destination(w *World) (Place, relayLink, bool) {
	return w.colonyDestination(c.Colony)
}
func (c SetConstructionMode) destination(w *World) (Place, relayLink, bool) {
	return w.colonyDestination(c.Colony)
}
func (c SetConstructionPriority) destination(w *World) (Place, relayLink, bool) {
	return w.colonyDestination(c.Colony)
}
func (c SetShutdown) destination(w *World) (Place, relayLink, bool) {
	return w.colonyDestination(c.Colony)
}
func (c SetStaffMode) destination(w *World) (Place, relayLink, bool) {
	return w.colonyDestination(c.Colony)
}
func (c SetStaffWeight) destination(w *World) (Place, relayLink, bool) {
	return w.colonyDestination(c.Colony)
}
func (c SetTargetMode) destination(w *World) (Place, relayLink, bool) {
	return w.colonyDestination(c.Colony)
}
func (c SetFacilityTarget) destination(w *World) (Place, relayLink, bool) {
	return w.colonyDestination(c.Colony)
}
func (c AddShipOrder) destination(w *World) (Place, relayLink, bool) {
	return w.colonyDestination(c.Colony)
}
func (c RemoveShipOrder) destination(w *World) (Place, relayLink, bool) {
	return w.colonyDestination(c.Colony)
}

// InTransit is an order still on its way to a colony.
type InTransit struct {
	Text   string
	Arrive Time
}

// OrdersTo returns the orders in transit to colony c: to its shipyard if
// shipyard is set, otherwise to its construction queue and settings.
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
		var text string
		yard := false
		switch x := cmd.(type) {
		case *AddBuildItem:
			to, text = x.Colony, "+ "+ItemName(x.Type, x.Product)
		case *RemoveBuildItem:
			to, text = x.Colony, fmt.Sprintf("remove item %d", x.Index+1)
		case *MoveBuildItem:
			to, text = x.Colony, fmt.Sprintf("move item %d to %d", x.From+1, x.To+1)
		case *AcceptProposal:
			to, text = x.Colony, "accept a proposal"
		case *SetConstructionMode:
			to, text = x.Colony, "construction: "+x.Mode.String()
		case *SetConstructionPriority:
			to, text = x.Colony, fmt.Sprintf("%v priority %g", x.Category, x.Weight)
		case *SetStaffMode:
			to, text = x.Colony, "staffing: automatic"
			if x.Manual {
				text = "staffing: manual"
			}
		case *SetStaffWeight:
			to, text = x.Colony, fmt.Sprintf("%v weight %g", x.Type, x.Weight)
		case *SetTargetMode:
			to, text = x.Colony, "targets: automatic"
			if x.Manual {
				text = "targets: manual"
			}
		case *SetFacilityTarget:
			to, text = x.Colony, fmt.Sprintf("%s target %d", ItemName(x.Type, x.Product), x.Target)
		case *AddShipOrder:
			to, text, yard = x.Colony, "+ ship", true
			if x.Class >= 0 && x.Class < len(w.Classes) {
				text = "+ " + w.Classes[x.Class].Name
			}
		case *RemoveShipOrder:
			to, text, yard = x.Colony, fmt.Sprintf("remove ship %d", x.Index+1), true
		default:
			continue
		}
		if to == c && yard == shipyard {
			out = append(out, InTransit{Text: text, Arrive: o.DeliverAt})
		}
	}
	return out
}
