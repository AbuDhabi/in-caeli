package sim

import (
	"fmt"
	"math"
)

// Trade goods. See docs/design/economy.md#trade-goods.

const (
	goodsDays = 100 // days for which a ton of foreign goods doubles the output of a worker (human); a worker makes one in as many

	tradeFill  = 0.5 // of its hold that an automatic freighter wants to fill at one world
	tradeLeast = 0.1 // of its hold that a world must have room for to be worth a trip

	tradeWait   = 10 * Day // before a freighter that found nothing looks again: planning all those trips takes time
	tradeNotice = 0.001    // share of a world's workers that a load must be enough for to be worth a trip
)

// GoodsLimit returns how many tons of its own goods colony c stores at most, and
// as many foreign ones: one of each per inhabitant (human).
func (c *Colony) GoodsLimit() float64 { return float64(c.Population()) }

// GoodsMade returns the trade goods, t a day, that colony c's economy makes on
// the side: in proportion to its workers, so that two equal worlds make just
// what they can use of each other. A habitat away from any world makes none.
func (w *World) GoodsMade(c *Colony) float64 {
	if w.Adrift(c) {
		return 0
	}
	n := w.Workers(c) * unrestOutput[c.Unrest] / goodsDays
	if c.Uprising != nil {
		n *= 1 - c.Uprising.Held
	}
	return n
}

// GoodsBoost returns the share of colony c's workers whose output foreign goods
// double, 0 to 1.
func (w *World) GoodsBoost(c *Colony) float64 {
	if c.Foreign <= 0 {
		return 0
	}
	return min(1, c.Foreign/w.Workers(c))
}

// goodsStep runs daily: colony c makes goods and uses up foreign ones, each
// ton over goodsDays.
func (w *World) goodsStep(c *Colony) {
	most := c.GoodsLimit()
	c.Goods = min(c.Goods+w.GoodsMade(c), most)
	c.Foreign = min(c.Foreign-min(c.Foreign, w.Workers(c))/goodsDays, most)
}

// GoodsPartner returns the colony that shares the surface of its world with c and
// exchanges goods with it, or nil: one of another species under the same
// government (human: due to conquest or uplift).
func (w *World) GoodsPartner(c *Colony) *Colony {
	if c.Type != Surface || w.alienRun(c) {
		return nil
	}
	return w.biggest(c.Body, func(o *Colony) bool { return o.Type == Surface && o.Owner == c.Owner && o.Species != c.Species })
}

// exchangeGoods runs daily: each of two colonies on one world gives the other
// goods of its own, as many as make up its full boost. The rest is for export.
func (w *World) exchangeGoods() {
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if o := w.GoodsPartner(c); o != nil {
			n := min(c.Goods, max(0, w.Workers(o)-o.Foreign))
			c.Goods -= n
			o.Foreign += n
		}
	}
}

// LoadGoods fills the cargo holds of a ship with goods made in player colony
// Colony at the same body. A ship carries the goods of one world at a time.
type LoadGoods struct {
	Ship   ShipID
	Colony ColonyID
}

func (c LoadGoods) apply(w *World) error {
	s := w.Ship(c.Ship)
	if s == nil {
		return fmt.Errorf("no ship %d", c.Ship)
	}
	col, err := w.docked(s, c.Colony)
	if err != nil {
		return err
	}
	n := min(s.Stats.Cargo-s.Cargo, col.Goods)
	switch {
	case s.Stats.Cargo == 0:
		return fmt.Errorf("%s has no cargo hold", s.Name)
	case s.Cargo > 0 && s.CargoFrom != s.Body:
		return fmt.Errorf("%s still carries goods from %s", s.Name, w.Bodies[s.CargoFrom].Name)
	case n <= 0 && col.Goods <= 0:
		return fmt.Errorf("%s has no goods to load", col.Name)
	case n <= 0:
		return fmt.Errorf("the holds of %s are full", s.Name)
	}
	col.Goods -= n
	s.Cargo, s.CargoFrom = s.Cargo+n, s.Body
	return nil
}

// UnloadGoods moves the cargo of a ship to player colony Colony at the same
// body, as far as it has room. Goods from that body go back to its own.
type UnloadGoods struct {
	Ship   ShipID
	Colony ColonyID
}

func (c UnloadGoods) apply(w *World) error {
	s := w.Ship(c.Ship)
	if s == nil {
		return fmt.Errorf("no ship %d", c.Ship)
	}
	col, err := w.docked(s, c.Colony)
	if err != nil {
		return err
	}
	if s.Cargo <= 0 {
		return fmt.Errorf("%s carries no goods", s.Name)
	}
	store := &col.Foreign
	if s.CargoFrom == s.Body {
		store = &col.Goods
	}
	n := min(s.Cargo, col.GoodsLimit()-*store)
	if n <= 0 {
		return fmt.Errorf("%s has no room for more goods", col.Name)
	}
	*store += n
	s.Cargo -= n
	return nil
}

// isFreighter reports whether s carries goods and does nothing else that
// automation manages.
func (w *World) isFreighter(s *Ship) bool {
	return s.Stats.Cargo > 0 && s.Stats.PeopleCapacity() == 0 && s.Stats.Survey == 0 && s.Stats.Attack == 0 && s.Stats.Build == 0 &&
		!(s.Stats.Tow && w.Research.Known[TechAsteroidCapture])
}

// trades reports whether freighters call at colony c on their own.
func (w *World) trades(c *Colony) bool { return c.Owner == 0 && !c.Blockaded && !w.UnderWay(c) }

// underWay returns the goods, t, that freighters are bringing to colony id, and
// those that empty ones are coming to load there.
func (w *World) underWay(id ColonyID) (coming, claimed float64) {
	for i := range w.Ships {
		s := &w.Ships[i]
		switch {
		case s.Task.Kind != TaskTrade || s.Task.Colony != id:
		case s.Cargo > 0:
			coming += s.Cargo
		default:
			claimed += s.Stats.Cargo
		}
	}
	return coming, claimed
}

// goodsRoom returns the foreign goods, t, that colony c has room for besides
// those on their way, or 0 if it is not worth a trip of a freighter for hold t.
func (w *World) goodsRoom(c *Colony, hold float64) float64 {
	if !w.trades(c) || c.Population() == 0 {
		return 0
	}
	coming, _ := w.underWay(c.ID)
	room := c.GoodsLimit() - c.Foreign - coming
	if room < tradeLeast*hold || min(hold, room) < tradeNotice*w.Workers(c) {
		return 0
	}
	return room
}

// market returns the colony where the cargo of s does the most for the time
// the trip takes, or nil. A ton does more in a small world, since output grows
// with the root of the workers, and where fewer are in store.
func (w *World) market(s *Ship) *Colony {
	var best *Colony
	most := 0.0
	for i := range w.Colonies {
		c := &w.Colonies[i]
		room := w.goodsRoom(c, s.Stats.Cargo)
		if room == 0 || c.Body == s.Body || c.Body == s.CargoFrom {
			continue
		}
		v := min(s.Cargo, room) * room / c.GoodsLimit() / math.Sqrt(w.Workers(c))
		if v <= most {
			continue // even if it were next door
		}
		if tr, ok := w.workTrip(s, c); ok && v/max(1, tr.days()) > most {
			best, most = c, v/max(1, tr.days())
		}
	}
	return best
}

// goodsSource returns the colony away from s where it can load the most goods
// for the time the trip takes and has a market for them, or nil.
func (w *World) goodsSource(s *Ship) *Colony {
	var best *Colony
	most := 0.0
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if !w.trades(c) || c.Body == s.Body || c.Goods < tradeFill*s.Stats.Cargo {
			continue
		}
		_, claimed := w.underWay(c.ID)
		n := min(s.Stats.Cargo, c.Goods-claimed)
		if n < tradeFill*s.Stats.Cargo || n <= most {
			continue
		}
		tr, ok := w.workTrip(s, c)
		v := n / max(1, tr.days())
		if !ok || v <= most {
			continue
		}
		there := *s // as it would leave again
		there.Body, there.Cargo, there.CargoFrom = c.Body, n, c.Body
		if tr.FTL != nil {
			there.WarpFuel -= tr.FTL.Fuel
		}
		if c.Has(Refinery) {
			there.Propellant = s.Stats.Propellant
			if w.Bodies[c.Body].Kind.IsGiant() {
				there.WarpFuel = s.Stats.WarpFuel
			}
		}
		if w.market(&there) != nil {
			best, most = c, v
		}
	}
	return best
}

// tradeAutomation runs daily: idle freighters unload where they are, load what
// that world makes, and take it to where it does the most; empty ones fly to
// where there is something to load. accepted runs the proposed trips: the
// player's orders, which do not reach freighters out of contact.
func (w *World) tradeAutomation(accepted bool) {
	a := &w.TradeAuto
	a.Proposals = a.Proposals[:0]
	if a.Mode == Manual {
		return
	}
	for i := range w.Ships {
		s := &w.Ships[i]
		if !w.isFreighter(s) || s.Trip != nil || !s.Flown() || w.Tug(s) != nil {
			continue
		}
		if s.Task.Kind == TaskTrade {
			s.Task, s.NextTrade = Task{}, 0 // it is there
		}
		if s.Task.Kind != TaskNone || s.Manual || s.Silent != nil && (accepted || a.Mode == Advised) {
			continue
		}
		if s.Cargo > 0 && s.CargoFrom != s.Body {
			for _, c := range w.OwnColonies(s.Body) {
				_ = UnloadGoods{Ship: s.ID, Colony: c.ID}.apply(w) // what does not fit goes on
			}
		}
		base := w.surveyBase(s, false)
		if w.refuel(s, base, a) {
			continue
		}
		wait := a.Mode == Automatic && !accepted && w.Time < s.NextTrade
		if !wait && w.trade(s, a) {
			continue
		}
		if !wait {
			s.NextTrade = w.Time + tradeWait
			if w.heliumForWork(s, base, a, func(full *Ship) bool { to, _, _ := w.tradeTrip(full); return to != nil }) {
				continue
			}
		}
		w.restock(s, base, a)
	}
}

// tradeTrip returns the next trip of idle freighter s: to colony to, or nil,
// with load tons aboard, which it takes from colony from unless it has them.
func (w *World) tradeTrip(s *Ship) (to, from *Colony, load float64) {
	full := *s // as it would leave
	from = w.ownAt(s.Body, func(c *Colony) bool { return !c.Blockaded && c.Goods >= tradeFill*s.Stats.Cargo })
	if s.Cargo == 0 && from != nil {
		full.Cargo, full.CargoFrom = min(s.Stats.Cargo, from.Goods), s.Body
	}
	if full.Cargo > 0 {
		to = w.market(&full)
	}
	if to == nil && s.Cargo == 0 { // nothing here that anyone wants
		full.Cargo, to = 0, w.goodsSource(s)
	}
	return to, from, full.Cargo
}

// trade sends idle freighter s on its next trip for automation a, and reports
// whether there is one.
func (w *World) trade(s *Ship, a *ShipAutomation) bool {
	to, from, load := w.tradeTrip(s)
	if to == nil || w.keepsLink(s, to.Body) {
		return to != nil
	}
	if a.Mode == Advised {
		a.propose(s, ShipProposal{Ship: s.ID, Target: to.Body})
		return true
	}
	if s.Cargo == 0 && load > 0 {
		_ = LoadGoods{Ship: s.ID, Colony: from.ID}.apply(w)
	}
	// No event: these trips are many, and short between moons.
	if (MoveShip{Ship: s.ID, Target: to.Body}).apply(w) == nil {
		s.Task = Task{Kind: TaskTrade, Colony: to.ID}
	}
	return true
}

// SetTradeMode sets the trade automation mode.
type SetTradeMode struct{ Mode AutoMode }

func (c SetTradeMode) apply(w *World) error {
	if c.Mode >= numAutoModes {
		return fmt.Errorf("unknown automation mode %d", c.Mode)
	}
	w.TradeAuto.Mode = c.Mode
	return nil
}

// AcceptTrade carries out the trips proposed in Advised mode, planned anew for
// now.
type AcceptTrade struct{}

func (AcceptTrade) apply(w *World) error {
	mode := w.TradeAuto.Mode
	w.TradeAuto.Mode = Automatic
	w.tradeAutomation(true)
	w.TradeAuto.Mode = mode
	return nil
}
