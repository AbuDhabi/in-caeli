package game

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

// fleetsScreen (F7) lists ships, gives orders to the selected ship, builds
// ships and habitats and sets ship automation.
type fleetsScreen struct {
	g      *Game
	scroll [4]float64   // rows scrolled in each column's list
	open   map[int]bool // the fleets whose ships are listed, by number

	draft   *sim.ShipClass // the class being designed; nil when the designer is closed
	naming  bool           // typing the draft's name
	modules float64        // rows scrolled in the designer's module list
	// The player set these numbers of the draft; the designer leaves them.
	hullsByHand, automationByHand bool
}

// fleetShares are the column widths of the fleets screen, as shares.
var fleetShares = []float64{0.28, 0.24, 0.19, 0.29}

// items lays out the screen: ships and their automation, orders,
// destinations, building. top returns each column's scroll, clamped to its
// list, and cols the columns.
func (s *fleetsScreen) items() (its []item, top [4]float64, cols []ui.Rect) {
	g := s.g
	cols = splitShares(g.frame.main.Inset(g.p.Pad()), fleetShares, g.p.Pad())
	for i, fill := range []func(*rowList) int{s.shipsColumn, s.ordersColumn, s.targetsColumn, s.buildColumn} {
		l, bottom := g.rowsIn(cols[i]), cols[i].Y+cols[i].H
		var auto []item
		if i == 0 { // automation stays in view under the list
			auto = shipAutomation(g.world)
			bottom -= float64(len(auto)) * l.step
		}
		from := fill(l)
		top[i] = l.scroll(from, s.scroll[i], bottom)
		l.y = bottom + 2*g.scale
		for _, it := range auto {
			it.r = l.next()
			l.add(it)
		}
		its = append(its, l.its...)
	}
	return its, top, cols
}

// shipAutomation returns a button per area of ship automation that changes
// its mode, each followed by one that accepts its proposals, if any. They
// have no rectangles yet.
func shipAutomation(w *sim.World) (its []item) {
	next := func(m sim.AutoMode) sim.AutoMode { return (m + 1) % 3 }
	add := func(name string, m sim.AutoMode, tip string, set sim.Command, proposals int, trips string, accept sim.Command) {
		its = append(its, item{text: name + ": " + m.String(), tip: tip, cmd: set})
		if proposals > 0 {
			its = append(its, item{text: fmt.Sprintf("  Accept %d %s trips", proposals, trips), cmd: accept})
		}
	}
	survey, settle, defense, towing := &w.SurveyAuto, &w.Resettlement, &w.DefenseAuto, &w.TowingAuto
	trade := &w.TradeAuto
	add("Survey ships", survey.Mode, surveyAutoTip, sim.SetSurveyMode{Mode: next(survey.Mode)}, len(survey.Proposals), "survey", sim.AcceptSurveyProposals{})
	add("Resettlement", settle.Mode, resettleAutoTip, sim.SetResettlementMode{Mode: next(settle.Mode)}, len(settle.Proposals), "resettlement", sim.AcceptResettlement{})
	add("Trade", trade.Mode, tradeAutoTip, sim.SetTradeMode{Mode: next(trade.Mode)}, len(trade.Proposals), "trade", sim.AcceptTrade{})
	add("Defense", defense.Mode, defenseAutoTip, sim.SetDefenseMode{Mode: next(defense.Mode)}, len(defense.Proposals), "defense", sim.AcceptDefenseProposals{})
	add("Comet towing", towing.Mode, towingAutoTip, sim.SetTowingMode{Mode: next(towing.Mode)}, len(towing.Proposals), "towing", sim.AcceptTowingProposals{})
	return its
}

// shipJob says what ship sh is busy with, or returns "".
func shipJob(w *sim.World, sh *sim.Ship) string {
	switch sh.Task.Kind {
	case sim.TaskResettle:
		return "resettling"
	case sim.TaskScrap:
		return "to be scrapped"
	case sim.TaskHaul:
		return "towing a rock"
	case sim.TaskClone:
		return fmt.Sprintf("copying itself, %.0f%%", 100*sh.CloneProgress())
	case sim.TaskColonize:
		return "to colonize"
	case sim.TaskDeploy:
		return "to deploy its terraformer"
	case sim.TaskTrade:
		if sh.Cargo == 0 {
			return "to load goods"
		}
		return "trading"
	case sim.TaskSettle:
		return "to settle people"
	case sim.TaskBoard:
		return "to load people"
	case sim.TaskUnload:
		return "to unload goods"
	case sim.TaskLoadGoods:
		return "to load goods"
	case sim.TaskLand:
		return "to land soldiers"
	case sim.TaskLoadTroops:
		return "to load " + unitName(sh.Task.Unit)
	case sim.TaskCapture:
		return "to capture a rock"
	case sim.TaskCopy:
		return "to copy itself"
	case sim.TaskTow:
		return "to tow a habitat"
	case sim.TaskDrop:
		return "to attack"
	case sim.TaskRefuel:
		return "to refuel ships"
	}
	switch {
	case w.TowedHabitat(sh) != nil:
		return "towing " + w.TowedHabitat(sh).Name
	case sh.Trip != nil:
		return ""
	case len(sh.Queue) > 0:
		return "building"
	case sh.Stats.Survey > 0 && !w.Surveyed(sh.Body) && w.Bodies[sh.Body].Kind != sim.KindStar:
		return "surveying"
	}
	return ""
}

// shipLine is ship sh's text in the list: name, place, job, and whether it is
// manual or, for age hours, out of contact.
func shipLine(w *sim.World, sh *sim.Ship, age sim.Time) string {
	text := sh.Name + " at " + w.Bodies[sh.TripTarget()].Name
	if sh.Trip != nil && sh.Trip.Drift {
		text = sh.Name + " drifts out of " + w.Systems[w.SystemOf(sh.TripTarget())].Name
	} else if sh.Trip != nil {
		text = sh.Name + " → " + w.Bodies[sh.TripTarget()].Name
	}
	if job := shipJob(w, sh); job != "" {
		text += ", " + job
	}
	if sh.Manual {
		text += " (manual)"
	}
	if age > 0 {
		text += " (no contact, " + formatAge(age) + ")"
	}
	return text
}

// The columns return the index of the first item that scrolls.

func (s *fleetsScreen) shipsColumn(l *rowList) int {
	g, w := s.g, s.g.world
	l.head(fmt.Sprintf("Ships (%d)", len(w.Ships)), "Click selects a ship; Ctrl+click adds or removes one, Shift+click selects a range.")
	from, sel := len(l.its), g.selectedShips()
	fleet, whole := 0, wholeFleets(w, sel)
	for _, id := range shipOrder(w) {
		ship := w.Ship(id)
		if ship.Fleet != fleet {
			if fleet = ship.Fleet; fleet != 0 {
				s.fleetRow(l, fleet, slices.Contains(whole, fleet))
			}
		}
		if fleet != 0 && !s.open[fleet] {
			continue
		}
		sh, age := w.KnownShip(ship)
		r := l.next()
		if fleet != 0 {
			_, r = r.SplitLeft(r.H)
		}
		l.add(item{r: r, text: shipLine(w, sh, age), tip: sh.Class, on: slices.Contains(sel, id), do: func() { g.clickShip(id) }})
	}
	return from
}

// fleetRow adds the row of fleet n, which selects its ships, with a button
// that lists or hides them. on marks it as selected.
func (s *fleetsScreen) fleetRow(l *rowList, n int, on bool) {
	g := s.g
	r := l.next()
	name, button := r.SplitLeft(r.W - 2.8*r.H)
	verb := "show"
	if s.open[n] {
		verb = "hide"
	}
	l.add(item{r: name, text: fleetLine(g.world, n), tip: fleetTip(g.world, n), on: on, do: func() { g.clickFleet(n) }},
		item{r: button, text: verb, do: func() {
			if s.open == nil {
				s.open = map[int]bool{}
			}
			s.open[n] = !s.open[n]
		}})
}

// fleetLine is fleet n's text in the list: its number, size, and where its
// ships are or fly to if that is the same place for all.
func fleetLine(w *sim.World, n int) string {
	ids := w.FleetShips(n)
	text := fmt.Sprintf("Fleet %d (%d)", n, len(ids))
	to, flying, silent := sim.NoBody, 0, 0
	for i, id := range ids {
		sh, age := w.KnownShip(w.Ship(id))
		if i == 0 {
			to = sh.TripTarget()
		} else if sh.TripTarget() != to {
			to = sim.NoBody
		}
		if sh.Trip != nil {
			flying++
		}
		if age > 0 {
			silent++
		}
	}
	switch {
	case to == sim.NoBody || flying > 0 && flying < len(ids):
		text += ", apart"
	case flying > 0:
		text += " → " + w.Bodies[to].Name
	default:
		text += " at " + w.Bodies[to].Name
	}
	if silent > 0 {
		text += fmt.Sprintf(" (%d no contact)", silent)
	}
	return text
}

// fleetTip lists the ships of fleet n.
func fleetTip(w *sim.World, n int) string {
	var names []string
	for _, id := range w.FleetShips(n) {
		names = append(names, w.Ship(id).Name)
	}
	return strings.Join(names, ", ") + ".\n" + fleetOrderTip
}

// shipOrder returns the ships in the order of the list: fleet by fleet, then
// those in none.
func shipOrder(w *sim.World) []sim.ShipID {
	ids := make([]sim.ShipID, len(w.Ships))
	for i := range w.Ships {
		ids[i] = w.Ships[i].ID
	}
	slices.SortStableFunc(ids, func(a, b sim.ShipID) int {
		return cmp.Compare(uint(w.Ship(a).Fleet-1), uint(w.Ship(b).Fleet-1)) // 0 wraps to the end
	})
	return ids
}

// wholeFleets returns the fleets all of whose ships are in sel.
func wholeFleets(w *sim.World, sel []sim.ShipID) []int {
	count := map[int]int{}
	for i := range w.Ships {
		count[w.Ships[i].Fleet]++
	}
	var fleets []int
	for _, id := range sel {
		n := w.Ship(id).Fleet
		if count[n]--; n != 0 && count[n] == 0 {
			fleets = append(fleets, n)
		}
	}
	return fleets
}

// allButton adds a button that gives each selected ship the command of mk.
func (s *fleetsScreen) allButton(l *rowList, text, tip string, mk func(*sim.Ship) sim.Command) {
	l.add(item{r: l.next(), text: text, tip: tip, do: func() { s.g.orderShips(mk, func(int, string) {}) }})
}

// orderShips gives each selected ship the command of mk, after a confirmation
// if that cuts colonies off, and then calls done with how many obeyed
// and the notice about the others, or "".
func (g *Game) orderShips(mk func(*sim.Ship) sim.Command, done func(obeyed int, notice string)) {
	var cmds []sim.Command
	for _, id := range g.selectedShips() {
		if cmd := mk(g.world.Ship(id)); cmd != nil {
			cmds = append(cmds, cmd)
		}
	}
	g.guard(func() {
		obeyed, msg := orderAll(g.world, g.selectedShips(), mk)
		if msg != "" {
			g.notify(msg)
		}
		done(obeyed, msg)
	}, cmds...)
}

// orderButton adds a button that gives the selected ship, or each of them if
// there are several, the command of mk.
func (s *fleetsScreen) orderButton(l *rowList, text, tip string, mk func(*sim.Ship) sim.Command) {
	if sel := s.g.selectedShips(); len(sel) == 1 {
		l.button(text, tip, mk(s.g.world.Ship(sel[0])))
		return
	}
	s.allButton(l, text, tip, mk)
}

// peopleRows adds the buttons that settle or load people, with the totals of
// the selected ships, for each colony of ours that some of them orbit.
func (s *fleetsScreen) peopleRows(l *rowList) {
	w := s.g.world
	fleets := wholeFleets(w, s.g.selectedShips())
	var bodies []sim.BodyID
	for _, id := range s.g.selectedShips() {
		if sh := w.Ship(id); sh.Trip == nil && sh.Silent == nil && !slices.Contains(bodies, sh.Body) {
			bodies = append(bodies, sh.Body)
		}
	}
	// Species live apart: ships with others aboard have nothing to do there.
	settles := func(o *sim.Ship, c *sim.Colony) bool { return o.Colonists > 0 && w.Accepts(c, o.Settlers) == nil }
	loads := func(o *sim.Ship, c *sim.Colony) bool {
		return o.Stats.PeopleCapacity() > o.Colonists && (o.Colonists == 0 || o.Settlers == c.Species)
	}
	for _, b := range bodies {
		// skip leaves ships out that have nothing to do. A fleet leaves out only
		// those that have done it already: the others must be able to.
		skip := func(o *sim.Ship, done bool) bool {
			here := o.Trip == nil && o.Silent == nil && o.Body == b
			if slices.Contains(fleets, o.Fleet) {
				return here && done && o.Stats.PeopleCapacity() > 0
			}
			return !here || done
		}
		for _, c := range w.OwnColonies(b) {
			id := c.ID
			aboard, room := int64(0), int64(0)
			for _, sid := range s.g.selectedShips() {
				sh := w.Ship(sid)
				if sh.Trip != nil || sh.Silent != nil || sh.Body != b {
					continue
				}
				if settles(sh, c) {
					aboard += sh.Colonists
				}
				if loads(sh, c) {
					room += sh.Stats.PeopleCapacity() - sh.Colonists
				}
			}
			if n := aboard; n > 0 {
				s.orderButton(l, fmt.Sprintf("Settle %s people at %s", formatPeople(n), c.Name), "Moves the people into this colony. The ship stays.", func(o *sim.Ship) sim.Command {
					if skip(o, !settles(o, &w.Colonies[id])) {
						return nil
					}
					return sim.Settle{Ship: o.ID, Colony: id}
				})
			}
			if n := room; n > 0 {
				s.orderButton(l, fmt.Sprintf("Load %s people from %s", formatPeople(n), c.Name), "Fills the free berths, if this colony has twice as many people.", func(o *sim.Ship) sim.Command {
					if skip(o, !loads(o, &w.Colonies[id])) {
						return nil
					}
					return sim.LoadColonists{Ship: o.ID, Colony: id}
				})
			}
		}
	}
}

// goodsRows adds the buttons that unload or load trade goods, with the totals of
// the selected ships, for each colony of ours that some of them orbit.
func (s *fleetsScreen) goodsRows(l *rowList) {
	w := s.g.world
	var bodies []sim.BodyID
	aboard, room := map[sim.BodyID]float64{}, map[sim.BodyID]float64{}
	for _, id := range s.g.selectedShips() {
		if sh := w.Ship(id); sh.Trip == nil && sh.Silent == nil && sh.Stats.Cargo > 0 {
			if !slices.Contains(bodies, sh.Body) {
				bodies = append(bodies, sh.Body)
			}
			aboard[sh.Body] += sh.Cargo
			room[sh.Body] += sh.Stats.Cargo - sh.Cargo
		}
	}
	for _, b := range bodies {
		at := func(o *sim.Ship) bool { return o.Trip == nil && o.Silent == nil && o.Body == b && o.Stats.Cargo > 0 }
		for _, c := range w.OwnColonies(b) {
			id := c.ID
			if n := aboard[b]; n > 0 {
				s.orderButton(l, fmt.Sprintf("Unload %s t of goods at %s", ui.Compact(n), c.Name), "As many as it has room for. Goods made at this body are of no use there and go back into its own store.", func(o *sim.Ship) sim.Command {
					if !at(o) || o.Cargo == 0 {
						return nil
					}
					return sim.UnloadGoods{Ship: o.ID, Colony: id}
				})
			}
			if n := min(room[b], c.Goods); n >= 1 {
				s.orderButton(l, fmt.Sprintf("Load %s t of goods from %s", ui.Compact(n), c.Name), "Goods made there. A ship carries those of one world at a time.\n"+goodsTip, func(o *sim.Ship) sim.Command {
					if !at(o) || o.Cargo >= o.Stats.Cargo {
						return nil
					}
					return sim.LoadGoods{Ship: o.ID, Colony: id}
				})
			}
		}
	}
}

// troopRows adds the buttons that land or load soldiers for each colony of ours
// that some of the selected ships with troop bays or soldiers orbit, and those
// that send marines back from captured ships.
func (s *fleetsScreen) troopRows(l *rowList) {
	w := s.g.world
	var bodies []sim.BodyID
	aboard, room, army := map[sim.BodyID]float64{}, map[sim.BodyID]float64{}, map[sim.BodyID]bool{}
	spare, crew := map[sim.BodyID]float64{}, map[sim.BodyID]float64{} // marines on captured ships
	for _, id := range s.g.selectedShips() {
		if sh := w.Ship(id); sh.Trip == nil && sh.Silent == nil && sh.Stats.Troops+sh.Soldiers() > 0 {
			if !slices.Contains(bodies, sh.Body) {
				bodies = append(bodies, sh.Body)
			}
			free := max(0, sh.Stats.Troops-sh.Soldiers()) // a captured ship has no bays for its marines
			aboard[sh.Body] += sh.Soldiers()
			spare[sh.Body] += sh.SpareMarines()
			crew[sh.Body] += sh.PrizeCrew()
			room[sh.Body] += free
			army[sh.Body] = army[sh.Body] || free >= sim.ArmySize
		}
	}
	for _, b := range bodies {
		at := func(o *sim.Ship) bool {
			return o.Trip == nil && o.Silent == nil && o.Body == b && o.Stats.Troops+o.Soldiers() > 0
		}
		back := func(text, tip string, all bool, n func(*sim.Ship) float64) {
			s.orderButton(l, text, tip, func(o *sim.Ship) sim.Command {
				if !at(o) || n(o) == 0 {
					return nil
				}
				return sim.ReturnMarines{Ship: o.ID, All: all}
			})
		}
		if n := spare[b]; n > 0 {
			back(fmt.Sprintf("Send %s spare marines back", formatNumber(n)), returnTip+" Enough stay to crew this one.", false, (*sim.Ship).SpareMarines)
		}
		if n := crew[b]; n > spare[b] {
			back(fmt.Sprintf("Send all %s marines back", formatNumber(n)), returnTip+" Nobody stays to crew this one: it cannot fly or fight until a colony of ours gives it a crew.", true, (*sim.Ship).PrizeCrew)
		}
		for _, c := range w.OwnColonies(b) {
			id := c.ID
			if n := aboard[b]; n > 0 {
				s.orderButton(l, fmt.Sprintf("Land %s soldiers at %s", formatPeople(int64(n)), c.Name), "Stations them there to defend it.", func(o *sim.Ship) sim.Command {
					if !at(o) || o.Soldiers() == 0 {
						return nil
					}
					return sim.LandTroops{Ship: o.ID, Colony: id}
				})
			}
			load := func(text, tip string, cmd sim.LoadTroops, need float64) {
				s.orderButton(l, text, tip, func(o *sim.Ship) sim.Command {
					if !at(o) || o.Stats.Troops-o.Soldiers() < need {
						return nil
					}
					cmd.Ship, cmd.Colony = o.ID, id
					return cmd
				})
			}
			if c.Marines > 0 && room[b] >= sim.MarineSize {
				load("Load marines from "+c.Name, "As many as fit of "+formatForce(c.Marines, false)+" there. F4 mobilizes more.", sim.LoadTroops{}, sim.MarineSize)
			}
			if c.Army > 0 && army[b] {
				load("Load an army from "+c.Name, "Whole armies, as many as fit of "+formatForce(c.Army, true)+" there. F4 mobilizes more.", sim.LoadTroops{Unit: sim.UnitArmy}, sim.ArmySize)
			}
			if c.RobotArmy > 0 && army[b] {
				load("Load a robot army from "+c.Name, "Whole armies, as many as fit of "+formatRobots(c.RobotArmy, true)+" there. They use no supplies. F4 builds more.", sim.LoadTroops{Unit: sim.UnitRobotArmy}, sim.ArmySize)
			}
			if c.RobotMarines > 0 && room[b] >= sim.MarineSize {
				load("Load robot marines from "+c.Name, "As many as fit of "+formatRobots(c.RobotMarines, false)+" there. They use no supplies. F4 builds more.", sim.LoadTroops{Unit: sim.UnitRobotMarines}, sim.MarineSize)
			}
			if c.Marines+c.Army+c.RobotArmy+c.RobotMarines == 0 && room[b] > 0 {
				l.line("No soldiers at "+c.Name+"; F4 mobilizes them", "", nil)
			}
		}
	}
}

// fleetButtons adds the buttons that put the selected ships sel into a fleet
// or take them out.
func (s *fleetsScreen) fleetButtons(l *rowList, sel []sim.ShipID) {
	w := s.g.world
	fleets := wholeFleets(w, sel)
	rest := len(sel) // ships that are not in a wholly selected fleet
	inFleet := false
	for _, id := range sel {
		n := w.Ship(id).Fleet
		inFleet = inFleet || n != 0
		if slices.Contains(fleets, n) {
			rest--
		}
	}
	if len(sel) > 1 && (rest > 0 || len(fleets) > 1) {
		l.button("Form a new fleet", fleetOrderTip, sim.SetFleet{Ships: sel, Fleet: w.FreeFleet()})
		for _, n := range fleets {
			l.button(fmt.Sprintf("Add to Fleet %d", n), "", sim.SetFleet{Ships: sel, Fleet: n})
		}
	}
	if len(fleets) == 1 && rest == 0 {
		l.button(fmt.Sprintf("Disband Fleet %d", fleets[0]), "The ships stay as they are.", sim.SetFleet{Ships: sel})
	} else if inFleet {
		l.button("Leave the fleet", "", sim.SetFleet{Ships: sel})
	}
}

// bombModes are the buttons for what ships bombard, mildest first.
var bombModes = [...]struct {
	mode      sim.BombardMode
	text, tip string
}{
	{sim.BombardNothing, "Nothing", "They bombard no colony."},
	{sim.BombardMilitary, "Military", "Only soldiers, fortifications, defense lasers and munitions factories, until none are left. Militia are no target. A tenth of the harm that bombarding everything does still hits people, infrastructure, other facilities and the living space of habitats, for a tenth of its political price.\nNew ships are set to this."},
	{sim.BombardAll, "All", "Everything, until nobody is left."},
}

// colonizeModes are the buttons for where colony ships found colonies by
// themselves.
var colonizeModes = [...]struct {
	text, tip string
	width     float64 // share of the row
}{
	sim.ColonizeNever:    {"Never", "Only on order. New ships are set to this.", 0.28},
	sim.ColonizeSystem:   {"System", "In the system the ship is in.", 0.32},
	sim.ColonizeAnywhere: {"Anywhere", "In any explored system the ship can get to with its helium-3 and supplies. It fills its tanks first if a colony in its system has helium-3.", 0.4},
}

// colonizeRows adds where those of the selected ships sel that have colony
// modules found colonies by themselves.
func (s *fleetsScreen) colonizeRows(l *rowList, sel []sim.ShipID) {
	w := s.g.world
	var ships []*sim.Ship
	for _, id := range sel {
		if sh := w.Ship(id); sh.Stats.Colonists > 0 {
			ships = append(ships, sh)
		}
	}
	if len(ships) == 0 {
		return
	}
	if !slices.ContainsFunc(ships, func(o *sim.Ship) bool { return !o.Manual }) {
		l.line("Colonizes only if automatic", autoColonizeTip, nil)
		return
	}
	l.line("Colonize by itself:", autoColonizeTip, nil)
	r := l.next()
	for i, m := range colonizeModes {
		mode, x := sim.ColonizeMode(i), r.X
		r.X += m.width * r.W
		other := slices.ContainsFunc(ships, func(o *sim.Ship) bool { return o.Colonize != mode })
		l.add(item{r: ui.Rect{X: x, Y: r.Y, W: m.width*r.W - 2*s.g.scale, H: r.H}, text: m.text, tip: m.tip + "\n" + autoColonizeTip, on: !other, do: func() {
			s.g.orderShips(func(o *sim.Ship) sim.Command {
				if o.Stats.Colonists == 0 {
					return nil
				}
				return sim.SetColonize{Ship: o.ID, Mode: mode}
			}, func(int, string) {})
		}})
	}
}

// stanceRows adds what the selected ships sel do by themselves at an enemy
// colony: what those with weapons bombard, and whether the soldiers of those with
// troop bays land.
func (s *fleetsScreen) stanceRows(l *rowList, sel []sim.ShipID) {
	w := s.g.world
	var armed, bays []*sim.Ship
	for _, id := range sel {
		sh := w.Ship(id)
		if w.CanBombard(sh) == nil {
			armed = append(armed, sh)
		}
		if sh.Stats.Troops > 0 {
			bays = append(bays, sh)
		}
	}
	if len(armed) > 0 {
		l.line("Bombard from orbit:", bombardTip, nil)
		r := l.next()
		bw := r.W / float64(len(bombModes))
		for i, m := range bombModes {
			other := slices.ContainsFunc(armed, func(o *sim.Ship) bool { return o.Bombs != m.mode })
			l.add(item{r: ui.Rect{X: r.X + float64(i)*bw, Y: r.Y, W: bw - 2*s.g.scale, H: r.H}, text: m.text, tip: m.tip + "\n" + bombardTip, on: !other, do: func() {
				s.g.orderShips(func(o *sim.Ship) sim.Command {
					if w.CanBombard(o) != nil {
						return nil
					}
					return sim.SetBombard{Ship: o.ID, Mode: m.mode}
				}, func(int, string) {})
			}})
		}
	}
	if len(sel) == 1 && len(armed) == 1 {
		if c := w.Bombarding(armed[0]); c != nil {
			l.line("Bombarding "+c.Name, "", nil)
		} else if c, _ := w.DropSite(armed[0].Body); c != nil && armed[0].Bombs == sim.BombardMilitary {
			l.line("No military targets here", "An enemy fleet keeps our ships busy, or "+c.Name+" has no soldiers, fortifications, defense laser or munitions factory left.", nil)
		}
	}
	if len(bays) == 0 {
		return
	}
	hold := !slices.ContainsFunc(bays, func(o *sim.Ship) bool { return !o.HoldTroops })
	text := "Drop troops: by themselves"
	if hold {
		text = "Drop troops: only on order"
	}
	l.add(item{r: l.next(), text: text, tip: dropTip, do: func() {
		s.g.orderShips(func(o *sim.Ship) sim.Command {
			if o.Stats.Troops == 0 {
				return nil
			}
			return sim.SetTroopDrop{Ship: o.ID, Hold: !hold}
		}, func(int, string) {})
	}})
	// The colonies where they could fight, or do.
	var bodies []sim.BodyID
	for _, sh := range bays {
		if sh.Silent != nil || w.CanDrop(sh) != nil || slices.Contains(bodies, sh.Body) {
			continue
		}
		bodies = append(bodies, sh.Body)
		c, stop := w.DropSite(sh.Body)
		here := func(o *sim.Ship) bool { return o.Body == c.Body && o.Silent == nil && w.CanDrop(o) == nil }
		if slices.ContainsFunc(bays, func(o *sim.Ship) bool { return here(o) && (!o.HoldTroops || o.Drop) }) {
			if stop == "" {
				l.line("Fighting at "+c.Name, "", nil)
			} else {
				l.line("Cannot land at "+c.Name+" yet", "The troops land as soon as they can: "+stop+".", colorHardship)
			}
			s.orderButton(l, "Call the troops back", "They stay aboard until ordered to land.", func(o *sim.Ship) sim.Command {
				if !here(o) {
					return nil
				}
				return sim.SetTroopDrop{Ship: o.ID, Hold: true}
			})
		}
		if slices.ContainsFunc(bays, func(o *sim.Ship) bool { return here(o) && o.HoldTroops && !o.Drop }) {
			s.orderButton(l, "Drop troops on "+c.Name, dropTip, func(o *sim.Ship) sim.Command {
				if !here(o) || !o.HoldTroops || o.Drop {
					return nil
				}
				return sim.DropTroops{Ship: o.ID}
			})
		}
	}
}

func (s *fleetsScreen) ordersColumn(l *rowList) int {
	g, w := s.g, s.g.world
	sel := g.selectedShips()
	if len(sel) > 1 {
		head := fmt.Sprintf("Orders: %d ships", len(sel))
		if n := w.Ship(sel[0]).Fleet; len(sel) == len(w.FleetShips(n)) && slices.Contains(wholeFleets(w, sel), n) {
			head = fmt.Sprintf("Orders: Fleet %d, %d ships", n, len(sel))
		}
		l.head(head, "")
		s.allButton(l, "All automatic", "Automation may give them jobs.", func(o *sim.Ship) sim.Command { return sim.SetShipManual{Ship: o.ID} })
		s.allButton(l, "All manual", "Automation gives them no new jobs.", func(o *sim.Ship) sim.Command { return sim.SetShipManual{Ship: o.ID, Manual: true} })
		s.colonizeRows(l, sel)
		s.stanceRows(l, sel)
		s.refuelRows(l, sel)
		s.allButton(l, "Scrap all at the nearest shipyard", scrapTip, func(o *sim.Ship) sim.Command { return sim.ScrapShip{Ship: o.ID} })
		s.scuttleButton(l, sel)
		s.fleetButtons(l, sel)
		from := len(l.its)
		s.peopleRows(l)
		s.goodsRows(l)
		s.troopRows(l)
		return from
	}
	sh := w.Ship(g.ship)
	if sh == nil {
		l.head("Select a ship", "")
		return len(l.its)
	}
	l.head("Orders: "+sh.Name, "")
	s.fleetButtons(l, []sim.ShipID{sh.ID})
	if sh.Silent != nil {
		l.line("No contact for "+formatAge(w.Time-sh.Silent.Since)+": no orders", shipSilentTip, colorHardship)
		return len(l.its)
	}
	auto := "Automatic: on"
	if sh.Manual {
		auto = "Automatic: off"
	}
	l.button(auto, "On: automation may give this ship jobs, and when it is idle it fetches helium-3 from a colony in its system. Off: it gets no new jobs, but finishes its current one.", sim.SetShipManual{Ship: sh.ID, Manual: !sh.Manual})
	s.colonizeRows(l, sel)
	s.stanceRows(l, sel)
	if job := shipJob(w, sh); job != "" {
		l.line("Now "+job, "", nil)
	}
	if t := w.Tug(sh); t != nil {
		l.line("In tow by "+t.Name, "", nil)
	} else if sh.Task.Kind != sim.TaskScrap {
		s.refuelRows(l, sel)
		l.button("Scrap at the nearest shipyard", scrapTip, sim.ScrapShip{Ship: sh.ID})
	}
	s.scuttleButton(l, sel)
	from := len(l.its)
	if sh.Trip != nil {
		return from
	}
	if w.CanColonize(sh, sh.Body) == nil {
		l.button("Found colony here", foundColonyTip, sim.FoundColony{Ship: sh.ID})
	}
	if w.CanDeploy(sh, sh.Body) == nil {
		text := "Deploy the terraformer here"
		if c := w.DeploySite(sh.Body); c != nil {
			text = "Give " + c.Name + " an atmospheric processor"
		}
		l.button(text, deployTip, sim.DeployTerraformer{Ship: sh.ID})
	}
	s.peopleRows(l)
	s.goodsRows(l)
	s.troopRows(l)
	if w.CanCapture(sh) == nil {
		l.button("Capture an asteroid", captureTip, sim.CaptureAsteroid{Ship: sh.ID})
	}
	if w.CanClone(sh) == nil {
		l.button("Copy itself ("+formatBuildTime(w.CloneDays(sh))+")", cloneTip, sim.CloneShip{Ship: sh.ID})
	}
	if sh.Asteroid != 0 {
		l.button("Release the asteroid", "It stays in the belt.", sim.ReleaseAsteroid{Ship: sh.ID})
	}
	if t := w.Towed(sh); t != nil {
		l.button("Release "+t.Name, "", sim.ReleaseTow{Tug: sh.ID})
	} else if c := w.TowedHabitat(sh); c != nil {
		l.button("Release "+c.Name, "", sim.ReleaseTow{Tug: sh.ID})
	} else if sh.Stats.Tow {
		for _, c := range w.OwnColonies(sh.Body) {
			if w.CanTowHabitat(sh, c) == nil {
				l.button("Tow "+c.Name, fmt.Sprintf(towHabitatTip, formatNumber(sim.Habitats[c.Type].Mass/1000)), sim.TowHabitat{Tug: sh.ID, Colony: c.ID})
			}
		}
		for i := range w.Ships {
			if o := &w.Ships[i]; w.CanTow(sh, o) == nil {
				l.button("Tow "+o.Name, "Couples it to this ship, whose drive then moves both.", sim.TowShip{Tug: sh.ID, Target: o.ID})
			}
		}
	}
	return from
}

// tankerRows adds the buttons that have ships with refueling modules fill the
// tanks of others at the same body: those among the selected ships sel all
// others there, and any such ship those of sel.
func (s *fleetsScreen) tankerRows(l *rowList, sel []sim.ShipID) {
	w := s.g.world
	ready := func(o *sim.Ship) bool { return o.Silent == nil && w.CanRefuel(o) == nil }
	all := func(o *sim.Ship) sim.Command {
		if !ready(o) || len(w.Thirsty(o, nil)) == 0 {
			return nil
		}
		return sim.RefuelShips{From: o.ID}
	}
	if slices.ContainsFunc(sel, func(id sim.ShipID) bool { return all(w.Ship(id)) != nil }) {
		s.orderButton(l, "Refuel the ships here", tankerTip+"\nOther ships with refueling modules get nothing: select them to fill them.", all)
	}
	for i := range w.Ships {
		o := &w.Ships[i]
		if !ready(o) {
			continue
		}
		if to := w.Thirsty(o, sel); len(to) > 0 {
			text := "Refuel from " + o.Name
			if len(sel) > 1 {
				text = fmt.Sprintf("Refuel %d from %s", len(to), o.Name)
			}
			l.button(text, tankerTip, sim.RefuelShips{From: o.ID, To: slices.Clone(sel)})
		}
	}
}

// refuelRows adds the buttons that refuel the selected ships sel where they are,
// or send them to where they can.
func (s *fleetsScreen) refuelRows(l *rowList, sel []sim.ShipID) {
	s.tankerRows(l, sel)
	s.orderButton(l, "Refuel at the nearest refinery", refineryTip, func(o *sim.Ship) sim.Command { return sim.RefuelShip{Ship: o.ID} })
	if slices.ContainsFunc(sel, func(id sim.ShipID) bool { return s.g.world.Ship(id).Stats.Scoop > 0 }) {
		s.orderButton(l, "Refuel at the nearest giant", giantTip, func(o *sim.Ship) sim.Command { return sim.RefuelShip{Ship: o.ID, Giant: true} })
	}
}

// scuttleButton adds the button that scuttles the selected ships sel after a
// confirmation.
func (s *fleetsScreen) scuttleButton(l *rowList, sel []sim.ShipID) {
	g, w := s.g, s.g.world
	text, who := "Scuttle", w.Ship(sel[0]).Name
	if len(sel) > 1 {
		text, who = "Scuttle all", fmt.Sprintf("%d ships", len(sel))
	}
	people := int64(0)
	var cmds []sim.Command
	for _, id := range sel {
		people += w.Ship(id).People()
		cmds = append(cmds, sim.ScuttleShip{Ship: id})
	}
	l.add(item{r: l.next(), text: text, tip: scuttleTip, do: func() {
		g.confirm(fmt.Sprintf("Scuttle %s with %d aboard?", who, people)+cutWarning(w, cmds...), func() {
			g.overlay = nil
			if _, msg := orderAll(w, sel, func(o *sim.Ship) sim.Command { return sim.ScuttleShip{Ship: o.ID} }); msg != "" {
				g.notify(msg)
			}
		})
	}})
}

// warpWarning returns the marks and the tooltip lines about a warp trip of
// ship sh to system sys.
func warpWarning(w *sim.World, sh *sim.Ship, sys sim.SystemID) (mark, tip string) {
	if !w.KnownGiant(sys) {
		mark, tip = ", no known giant", "\nWarning: we know of no gas or ice giant there to refuel at. The ship may not get back."
	}
	if !w.ContactAt(sh, sys) {
		mark += ", no contact"
		tip += silentTargetTip
	}
	return mark, tip
}

// targetsColumn picks where the selected ships go, and shows that and what they
// can do there.
func (s *fleetsScreen) targetsColumn(l *rowList) int {
	g, w := s.g, s.g.world
	sel := g.selectedShips()
	if len(sel) == 0 || len(sel) == 1 && w.Ship(sel[0]).Silent != nil {
		return len(l.its)
	}
	l.head("Go elsewhere", "")
	sys := g.shipsSystem()
	l.add(item{r: l.next(), text: "Pick on galaxy map", tip: pickSystemTip, do: func() { g.pickOn(navGalaxy, sys) }})
	switch {
	case sys < 0:
		l.line("In warp: no system map", "", nil)
	case w.Systems[sys].Visited:
		l.line("Now in "+w.Systems[sys].Name+":", "", nil)
		l.add(item{r: l.next(), text: "Pick on system map", tip: pickBodyTip, do: func() { g.pickOn(navSystem, sys) }})
	}

	var flying []*sim.Ship // those in contact
	same := true           // they fly to the same place
	for _, id := range sel {
		if o := w.Ship(id); o.Silent == nil && o.Trip != nil && !o.Trip.Drift {
			flying = append(flying, o)
			same = same && o.Trip.Target == flying[0].Trip.Target
		}
	}
	if len(flying) == 0 {
		l.line("No destination", "", nil)
		return len(l.its)
	}
	to := flying[0].Trip.Target
	if same {
		l.head("Destination: "+w.Bodies[to].Name, "")
		s.tripLines(l, flying)
	} else {
		l.head("Several destinations", "")
	}
	s.orderButton(l, "Cancel order", cancelTip, func(o *sim.Ship) sim.Command {
		if o.Trip == nil || o.Trip.Drift || w.Tug(o) != nil {
			return nil
		}
		return sim.CancelOrder{Ship: o.ID}
	})
	if !same {
		return len(l.its)
	}
	var tasks []sim.Task
	doing := map[sim.Task]int{} // ships by what they will do
	for _, o := range flying {
		doing[o.Task]++
		for _, t := range w.ArrivalTasks(o) {
			if !slices.Contains(tasks, t) {
				tasks = append(tasks, t)
			}
		}
	}
	if len(tasks) == 0 {
		return len(l.its)
	}
	l.head("On arrival", "What to do there. A new destination starts with just going there.")
	from, fleets := len(l.its), wholeFleets(w, sel)
	for _, t := range tasks {
		text, tip := taskText(w, t)
		s.orderButton(l, text, tip, func(o *sim.Ship) sim.Command {
			if o.Trip == nil {
				return nil
			}
			// A fleet does it together or not at all, but for those that have
			// done it already.
			if work, err := w.ArrivalWork(o, t); err == nil && !work || err != nil && !slices.Contains(fleets, o.Fleet) {
				return nil
			}
			return sim.OnArrival{Ship: o.ID, Task: t}
		})
		l.its[len(l.its)-1].on = doing[t] > 0
	}
	return from
}

// tripLines adds when ships ss, which fly to the same body, arrive, and the
// warnings about that place.
func (s *fleetsScreen) tripLines(l *rowList, ss []*sim.Ship) {
	w := s.g.world
	last := ss[0]
	for _, o := range ss {
		if o.Trip.Arrive > last.Trip.Arrive {
			last = o
		}
	}
	text := "Arrives "
	if len(ss) > 1 {
		text = "All there on "
	}
	l.line(text+last.Trip.Arrive.String(), "", nil)
	if sys := w.SystemOf(last.Trip.Target); sys != w.ShipPlace(last, w.Time).System {
		if mark, tip := warpWarning(w, last, sys); mark != "" {
			l.line("Warning"+strings.Replace(mark, ",", ":", 1), strings.TrimPrefix(tip, "\n"), colorHardship)
		}
	}
}

// unitName names a load of units u.
func unitName(u sim.Unit) string {
	return [...]string{"marines", "an army", "robot marines", "a robot army"}[u]
}

// taskText returns the button and tooltip of task t for the arrival.
func taskText(w *sim.World, t sim.Task) (text, tip string) {
	switch t.Kind {
	case sim.TaskColonize:
		return "Found a colony", colonizeTip
	case sim.TaskDeploy:
		return "Deploy the terraformer", deployTip
	case sim.TaskCapture:
		return "Capture an asteroid", captureTip
	case sim.TaskCopy:
		return "Copy itself", cloneTip
	case sim.TaskDrop:
		return "Drop troops on the enemy", dropTip
	case sim.TaskRefuel:
		return "Refuel the ships there", tankerTip
	case sim.TaskNone:
		return "Just go there", goThereTip
	}
	c := &w.Colonies[t.Colony]
	switch t.Kind {
	case sim.TaskSettle:
		return "Settle people at " + c.Name, "Moves the people aboard into this colony, if it has room for all of them. The ship stays."
	case sim.TaskBoard:
		return "Load people from " + c.Name, "Fills the free berths, if this colony has twice as many people then."
	case sim.TaskUnload:
		return "Unload goods at " + c.Name, "As many as it has room for."
	case sim.TaskLoadGoods:
		return "Load goods from " + c.Name, "As many as it has then. " + goodsTip
	case sim.TaskLand:
		return "Land soldiers at " + c.Name, "Stations them there to defend it."
	case sim.TaskLoadTroops:
		return "Load " + unitName(t.Unit) + " from " + c.Name, "As many as fit of those that are there then."
	case sim.TaskTow:
		return "Tow " + c.Name, fmt.Sprintf(towHabitatTip, formatNumber(sim.Habitats[c.Type].Mass/1000))
	}
	return "Be scrapped at " + c.Name, scrapTip
}

func (s *fleetsScreen) buildColumn(l *rowList) int {
	g, w := s.g, s.g.world
	l.add(item{r: l.next(), text: "Design a ship class", tip: "Opens the class designer.", do: func() { s.design(sim.ShipClass{Name: "New class"}) }})
	if sh := w.Ship(g.ship); sh != nil && len(g.selectedShips()) == 1 && sh.Silent == nil && sh.Stats.Build > 0 {
		l.head("Build with "+sh.Name, builderTip)
		from := len(l.its)
		if sh.Body == sim.NoBody {
			l.line("Builds once it has arrived", "", nil)
		} else {
			g.orbitalRows(l, 0, sh.ID, sh.Body, w.ShipBuildPoints(sh))
		}
		l.head(fmt.Sprintf("Projects (%d)", len(sh.Queue)), "")
		g.queueRows(l, 0, sh.ID, sh.Body, sh.Queue, nil)
		return from
	}
	c := g.selectedColony()
	if c == nil {
		return len(l.its)
	}
	l.add(colonySwitcher(l.next(), "Build at "+c.Name, g.stepBuildColony)...)
	from := len(l.its)
	if text := noContact(w, c.ID); text != "" {
		l.line(text, noContactTip, colorHardship)
		return from
	}
	if !c.Has(sim.Shipyard) {
		l.line("No shipyard here; F4 builds one", facilityRoles[sim.Shipyard], nil)
		return from
	}
	g.orbitalRows(l, c.ID, 0, c.Body, w.IndustryPoints(c))
	l.head(fmt.Sprintf("Projects (%d)", len(c.Queue)), queueTip)
	g.queueRows(l, c.ID, 0, c.Body, c.Queue, w.QueueDays(c))
	return from
}

// habitatTip is the tooltip of the build button of a habitat of type t at
// body b.
func habitatTip(w *sim.World, t sim.ColonyType, b sim.BodyID) string {
	tip := fmt.Sprintf("Costs %s industry points", formatNumber(sim.Habitats[t].Points))
	if w.FreeHabitat(t, b) {
		tip = fmt.Sprintf("Free: made from local rock, next to the other projects. It takes as long as %s industry points would", formatNumber(sim.Habitats[t].Points))
	}
	tip += fmt.Sprintf(". Room for %s people", formatNumber(sim.Habitats[t].People))
	if t == sim.StandardHabitat {
		tip += ", whose health suffers without gravity"
	}
	tip += fmt.Sprintf(". It works with half of the richness of %s, or 75%% with a space elevator.\nIt starts empty: bring people by ship, or mark it as a destination and a colony at the same body as a source on F4.", w.Bodies[b].Name)
	return tip
}

// Tooltips of the fleets screen.
const (
	pickBodyTip     = "Opens the map of the system where the ship is now: a double click on a body or belt sends the selected ships there."
	pickSystemTip   = "Opens the galaxy map. A double click on a system opens its map, where a double click on a body sends the selected ships there; an unexplored system is a destination itself. In the list, click a body."
	goThereTip      = "The ship waits there for orders. It surveys, refuels and restocks by itself if it can."
	cancelTip       = "Calls off the trip and what the ship was to do there. A ship that got its order within this hour has not left yet; one under way turns back to where it came from, on its own propellant."
	refineryTip     = "Flies to the colony of ours with a fuel refinery that it reaches first, for propellant and, at a giant, helium-3."
	tankerTip       = "Fills the tanks of our ships there with propellant and helium-3 from its own, of which it keeps 10%. If it has too little for all, each gets the same share of what it lacks."
	giantTip        = "Flies to the gas or ice giant that it reaches first, where its fuel scoops fill its tanks with propellant and helium-3 day by day."
	fleetOrderTip   = "With all its ships selected, a fleet carries out an order only if every ship can. If they are all at the same place they travel together, as fast as the slowest."
	shipSilentTip   = "Outside the capital's system a ship needs a relay in its system, a colony's or another ship's, or a relay module of its own. Ships' relays need the capital, a colony's relay or another ship's relay in range. What you see is the last known state. The ship finishes its job; an automatic one with nothing to do then flies back into contact."
	silentTargetTip = "\nWarning: out of contact there. The ship would take no orders."
	autoModesTip    = "Manual: off. Advised: proposes trips to accept. Automatic: sends ships. Ships set to manual are left alone."
	colonizeTip     = "Founds a colony as soon as it arrives. Uses up the ship."
	autoColonizeTip = "An idle automatic ship flies to the most habitable world it can found a colony on, the nearest of equals, and is used up there. At habitability 0, worlds that an atmospheric processor could improve come first. It goes with or without colonists: without anyone aboard it founds an empty colony. It leaves worlds with known civilizations to you."
	foundColonyTip  = "Uses up the ship: its colonists and crew become the people; an automated ship without colonists founds an empty colony. Each species has its own colony on a world. Bodies without a solid surface take habitats instead, from a shipyard or a construction ship. The colony module includes an entanglement relay for the colony. A terraformer deployed here before becomes the atmospheric processor of the colony."
	deployTip       = "Uses up the ship, which becomes an atmospheric processor, with an entanglement relay if it has one. A colony of ours there gets both, and the crew joins its people.\nOn an empty world it runs by itself, as if 50,000 people worked at it, toward the targets on F4. Nobody can live there until a colony ship founds a colony, which keeps the processor: a crew would be stranded and die. Native life dies when its world changes too much."
	builderTip      = "This ship builds where it is, with its construction modules and a queue of its own. Under way, or next to an enemy fleet, the work stops. Ships that need a crew take it from a colony of ours at the same body."
	surveyAutoTip   = "Idle survey ships fly to the nearest unsurveyed body they can reach, restocking at a colony when low, and refuelling at a refinery or, with fuel scoops, at a giant. Warp scouts fill up on helium-3 first. FTL scouts then scout detected systems they can survey and get back from.\n" + autoModesTip
	defenseAutoTip  = "Idle armed ships fly to the nearest blockaded colony in their system, and to a munitions factory there once half of their missiles are gone. Automatic also sends marines whom a captured ship does not need as crew back to troop ships beside it.\n" + autoModesTip
	towingAutoTip   = "Idle ships with a tug module bring comets or asteroids, whichever gives more water for the time, to your worlds in their system that have an atmospheric processor and less than 40% water.\n" + autoModesTip
	resettleAutoTip = "Idle passenger liners carry people from source colonies to destinations (set on F4).\n" + autoModesTip
	tradeAutoTip    = "Idle freighters load goods at one world and take them to another where they do the most for the length of the trip: small worlds first, and those with few foreign goods. They refuel by themselves; without a refinery near their route that can take years.\n" + autoModesTip
	scrapTip        = "Flies to the nearest shipyard it can reach and is taken apart there: half its industry points go to the project at the front of the queue."
)

const returnTip = "They captured this ship and are its crew until it gets one at a colony. This moves them to ships of ours here with free troop bays."

const bombardTip = "Whenever they orbit a colony of a polity we are at war with, and no enemy fleet is there, their weapons hit it every day. That lays waste to a share of the world: soldiers, infrastructure, facilities (defenses three times as likely), and a tenth of that share of the people. It takes 200,000 firepower points for a day to ruin a world like Earth, but each point kills at least 10 soldiers or militia and 100 civilians. Kinetic bombardment doubles it all.\n" +
	"A small habitat takes a tenth of that. It also loses living space, and is destroyed once all of it is gone.\n" +
	"A defense laser there fires at the ships. That does not stop the bombardment.\n" +
	"Each day of bombarding everything: relation −1 with them and −0.2 with every other polity we have met; if there are people, the loyalty of every world of ours falls. That adds up over months, to a limit, and fades over years. Worlds ruled by xenophobes or militarists mind half as much.\n" +
	"In a machine uprising at our own colony each point kills 10 machines and 100 of our civilians instead, or 10 if they go for military targets. A world that machines hold can be bombarded without any political price."

const dropTip = "Soldiers aboard land at an enemy colony in orbit once no enemy fleet and no firing defense laser is there, and fight every day until one side has nobody left.\nBy themselves: whenever they can. Only on order: when told to here, or on arrival.\nThey fight machines and rebels at our own colonies in any case."

const towHabitatTip = "Couples this habitat of %s t to the ship. Then send the ship to another body in this system; it lets go there. The ship's drive moves the whole mass, so the trip can take years.\nUnder way everybody in the habitat works in life support: it makes no indulgences, industry or research, and no ship can reach it."

const captureTip = "Takes hold of an asteroid, or of a comet in a comet belt. Send the ship to a rocky world in this system to drop it there for its water: a comet covers 2% of an Earth-sized world, an asteroid 0.5%, smaller worlds more.\nThe trip takes 4 times as long for the usual propellant, since the rock throws out its own mass to move."

const cloneTip = "Builds one more ship of this class from the belt's rocks, with full propellant tanks but no helium-3.\nThe ship must stay here until it is done; if it leaves, the unfinished copy is lost."

// classTip is the tooltip of a ship class's build button: its price and
// main numbers.
func classTip(w *sim.World, cl *sim.ShipClass) string {
	base := cl.Stats()
	st := w.DriveStats(&base)
	lines := []string{"Costs " + formatNumber(st.Points) + " industry points.", fmt.Sprintf("Delta-v %.1f km/s.", st.DeltaV(st.Propellant, 0)/1e3)}
	if !st.Automated {
		lines = append(lines, fmt.Sprintf("Crew %d.", st.Crew))
	} else {
		lines = append(lines, "Automated, needs no crew.")
	}
	if st.Survey > 0 {
		lines = append(lines, fmt.Sprintf("Survey %g points a day.", st.Survey))
	}
	if use, nuclear, solar := w.Power(&base); use+nuclear+solar > 0 {
		lines = append(lines, fmt.Sprintf("Power %s kW used, %s kW from nuclear reactors, %s kW from solar reactors at 1 AU.",
			formatNumber(use/1e3), formatNumber(nuclear/1e3), formatNumber(solar/1e3)))
	}
	if st.Attack > 0 {
		lines = append(lines, fmt.Sprintf("Firepower %.0f, up to %s km.", st.Attack, formatNumber(st.Reach()/1000)))
	}
	if n := st.PeopleCapacity(); n > 0 {
		lines = append(lines, fmt.Sprintf("Carries %s people.", formatNumber(float64(n))))
	}
	if st.Troops > 0 {
		lines = append(lines, fmt.Sprintf("Room for %s soldiers.", formatNumber(st.Troops)))
	}
	if st.Scoop > 0 {
		lines = append(lines, "Refuels at giants.")
	}
	if st.Refuels {
		lines = append(lines, "Refuels other ships.")
	}
	if st.Replicate > 0 {
		lines = append(lines, "Copies itself at belts.")
	}
	if st.WarpSpeed > 0 && st.Scoop == 0 {
		lines = append(lines, "Warp drive, but no fuel scoops: needs helium-3 from a refinery of ours at a gas or ice giant.")
	} else if st.WarpSpeed > 0 {
		lines = append(lines, "Warp drive.")
	}
	return strings.Join(lines, " ")
}

// orderAll applies mk's command to each ship in ids, except that a fleet whose
// ships are all in ids carries out its commands together or not at all. It
// returns how many obeyed and a notice about the refusals, or "".
func orderAll(w *sim.World, ids []sim.ShipID, mk func(*sim.Ship) sim.Command) (obeyed int, notice string) {
	var refused []string
	fleets := wholeFleets(w, ids)
	for _, n := range fleets {
		order := sim.FleetOrder{Fleet: n}
		for _, id := range w.FleetShips(n) {
			if cmd := mk(w.Ship(id)); cmd != nil {
				order.Orders = append(order.Orders, cmd)
			}
		}
		if err := w.Apply(order); err != nil {
			refused = append(refused, fmt.Sprintf("Fleet %d refused: %v", n, err))
		} else {
			obeyed += len(order.Orders)
		}
	}
	var first error
	failed, tried := 0, 0
	for _, id := range ids {
		sh := w.Ship(id)
		if sh == nil || slices.Contains(fleets, sh.Fleet) {
			continue
		}
		cmd := mk(sh)
		if cmd == nil {
			continue
		}
		tried++
		if err := w.Apply(cmd); err != nil {
			failed++
			if first == nil {
				first = err
			}
		}
	}
	if failed == 1 && tried == 1 {
		refused = append(refused, first.Error())
	} else if failed > 0 {
		refused = append(refused, fmt.Sprintf("%d of %d ships refused: %v", failed, tried, first))
	}
	return obeyed + tried - failed, strings.Join(refused, "; ")
}

// selectedShips returns the selected ships that still exist, in the
// order they were picked.
func (g *Game) selectedShips() []sim.ShipID {
	ids := g.ships
	if len(ids) == 0 {
		ids = []sim.ShipID{g.ship}
	}
	var out []sim.ShipID
	for _, id := range ids {
		if g.world.Ship(id) != nil {
			out = append(out, id)
		}
	}
	return out
}

// clickShip selects ship id as the click's modifiers say.
func (g *Game) clickShip(id sim.ShipID) {
	order := shipOrder(g.world)
	ctrl, shift := ebiten.IsKeyPressed(ebiten.KeyControl), ebiten.IsKeyPressed(ebiten.KeyShift)
	g.setShips(pickShips(order, g.selectedShips(), g.ship, id, ctrl, shift))
	g.selected = sim.NoBody
}

// clickFleet selects the ships of fleet n; Ctrl or Shift adds them to the
// selection, or takes them out if all are in it.
func (g *Game) clickFleet(n int) {
	var sel []sim.ShipID
	ids := g.world.FleetShips(n)
	if ebiten.IsKeyPressed(ebiten.KeyControl) || ebiten.IsKeyPressed(ebiten.KeyShift) {
		sel = g.selectedShips()
		if slices.Contains(wholeFleets(g.world, sel), n) {
			g.setShips(slices.DeleteFunc(sel, func(id sim.ShipID) bool { return slices.Contains(ids, id) }))
			return
		}
		sel = slices.DeleteFunc(sel, func(id sim.ShipID) bool { return slices.Contains(ids, id) })
	}
	g.setShips(append(sel, ids...))
	g.selected = sim.NoBody
}

// setShips makes sel the selection, with its last ship as the anchor.
func (g *Game) setShips(sel []sim.ShipID) {
	g.ship, g.ships = 0, nil
	if len(sel) > 0 {
		g.ship = sel[len(sel)-1]
	}
	if len(sel) > 1 {
		g.ships = sel
	}
}

// pickShips returns the selection after a click on ship id: alone, Ctrl
// toggles it in sel, Shift selects the ships in order from anchor to id.
// The last ship returned is the new anchor.
func pickShips(order, sel []sim.ShipID, anchor, id sim.ShipID, ctrl, shift bool) []sim.ShipID {
	a, b := slices.Index(order, anchor), slices.Index(order, id)
	switch {
	case shift && a >= 0 && b >= 0:
		var out []sim.ShipID
		if a <= b {
			out = slices.Clone(order[a : b+1])
		} else {
			out = slices.Clone(order[b : a+1])
			slices.Reverse(out)
		}
		return out
	case ctrl:
		if i := slices.Index(sel, id); i >= 0 {
			return slices.Delete(slices.Clone(sel), i, i+1)
		}
		return append(slices.Clone(sel), id)
	}
	return []sim.ShipID{id}
}

func (s *fleetsScreen) Update() error {
	g := s.g
	if s.draft != nil {
		its, top := s.designItems()
		s.modules = top
		if g.frame.main.Contains(g.in.X, g.in.Y) {
			s.modules = max(0, s.modules-g.in.Wheel)
		}
		if s.naming {
			i := slices.IndexFunc(its, func(it item) bool { return it.box != nil })
			g.editText(&s.naming, its[i].r, &s.draft.Name, 40, nil)
			if g.in.Pressed && !g.in.Clicked(its[i].r) {
				s.naming = false
			}
		}
		g.updateItems(its)
		return nil
	}
	its, top, cols := s.items()
	for i, r := range cols {
		s.scroll[i] = top[i]
		if r.Contains(g.in.X, g.in.Y) {
			s.scroll[i] = max(0, top[i]-g.in.Wheel)
		}
	}
	g.updateItems(its)
	return nil
}

func (s *fleetsScreen) Draw(dst *ebiten.Image) {
	if s.draft != nil {
		its, _ := s.designItems()
		s.g.drawItems(dst, its)
		return
	}
	its, _, _ := s.items()
	s.g.drawItems(dst, its)
}

const scuttleTip = "Destroys the ship and everyone aboard. Nothing salvaged. With people aboard, every world becomes less stable, the more the worse."
