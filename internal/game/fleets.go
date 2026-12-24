package game

import (
	"fmt"
	"math"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

// fleetsScreen (F7) lists ships, gives orders to the selected ship, builds
// ships from classes and sets ship automation.
type fleetsScreen struct {
	g      *Game
	scroll [4]float64 // rows scrolled in each column's list

	draft  *sim.ShipClass // the class being designed; nil when the designer is closed
	naming bool           // typing the draft's name
}

// cargoStep is how much one load or unload button moves, in t.
const cargoStep = 100

// facilityStepParts are the hundredths of a facility the load and unload
// buttons move: 1%, 10% and one whole facility.
var facilityStepParts = []int{1, 10, 100}

// facilitySteps adds a line for one facility: its name and amount, then a
// button per step that moves up to most hundredths (sign +1 loads, -1
// unloads). It adds nothing when most is 0.
func facilitySteps(its *[]item, row func() ui.Rect, name, amount string, most, sign int, cmd func(n int) sim.Command) {
	if most <= 0 {
		return
	}
	r := row()
	bw := r.W * 0.14
	label, buttons := r.SplitLeft(r.W - 3*bw)
	*its = append(*its, item{r: label, text: name + " " + amount, dim: true,
		tip: "Hold space: build cost in t per facility. Partial facilities do not work."})
	for i, n := range facilityStepParts {
		n = min(n, most)
		if i > 0 && n == min(facilityStepParts[i-1], most) {
			break
		}
		b := ui.Rect{X: buttons.X + float64(i)*bw, Y: r.Y, W: bw - 2, H: r.H}
		*its = append(*its, item{r: b, text: fmt.Sprintf("%+g", float64(sign*n)/100), cmd: cmd(n)})
	}
}

// fleetShares are the column widths of the fleets screen, as shares.
var fleetShares = []float64{0.28, 0.26, 0.2, 0.26}

// items lays out the screen. top returns each column's scroll, clamped to
// its list.
func (s *fleetsScreen) items() (its []item, top [4]float64) {
	g, p, w := s.g, &s.g.p, s.g.world
	area := g.frame.main.Inset(p.Pad())
	rowH := p.RowHeight() + 2*g.scale
	var col ui.Rect
	y := 0.0
	setCol := func(i int, shares []float64) {
		x := area.X
		for _, sh := range shares[:i] {
			x += sh * area.W
		}
		col = ui.Rect{X: x, Y: area.Y, W: shares[i]*area.W - p.Pad(), H: area.H}
		y = col.Y
	}
	row := func() ui.Rect { r := ui.Rect{X: col.X, Y: y, W: col.W, H: p.RowHeight()}; y += rowH; return r }
	label := func(t string) { its = append(its, item{r: row(), text: t}) }
	shares := fleetShares
	// scroll fits the rows its[from:] of column i in the column.
	scroll := func(i, from int) {
		var rows []item
		rows, top[i] = scrollRows(its[from:], s.scroll[i], col.Y+col.H, rowH)
		its = append(its[:from], rows...)
	}

	// Column 1: ships. Ctrl+click adds or removes one, Shift+click a range.
	sel := g.selectedShips()
	setCol(0, shares)
	its = append(its, item{r: row(), text: fmt.Sprintf("Ships (%d)", len(w.Ships)), tip: "Click selects a ship; Ctrl+click adds or removes one, Shift+click selects a range."})
	from := len(its)
	for i := range w.Ships {
		sh := &w.Ships[i]
		where := "-> " + w.Bodies[sh.TripTarget()].Name
		if sh.Trip == nil {
			where = "at " + w.Bodies[sh.Body].Name
		}
		if sh.Manual {
			where += "  (manual)"
		}
		id := sh.ID
		its = append(its, item{r: row(), text: sh.Name + "  " + where, on: slices.Contains(sel, id),
			do: func() { g.clickShip(id) }})
	}
	scroll(0, from)

	// Column 2: orders for the selected ship.
	setCol(1, shares)
	sh := w.Ship(g.ship)
	switch {
	case len(sel) > 1:
		// Columns 2 and 3: orders the ships share, and destinations in the
		// anchor ship's system. Each ship plans its own trip.
		sh = nil
		order := func(text string, mk func(*sim.Ship) sim.Command) {
			its = append(its, item{r: row(), text: text, do: func() {
				if msg := orderAll(w, sel, mk); msg != "" {
					g.notify(msg)
				}
			}})
		}
		label(fmt.Sprintf("Orders: %d ships", len(sel)))
		for _, manual := range []bool{false, true} {
			text := "Set all automatic"
			if manual {
				text = "Set all manual"
			}
			order(text, func(o *sim.Ship) sim.Command { return sim.SetShipManual{Ship: o.ID, Manual: manual} })
		}
		order("Scrap all at the nearest shipyard", func(o *sim.Ship) sim.Command { return sim.ScrapShip{Ship: o.ID} })
		setCol(2, shares)
		label("Send all to")
		anchor := w.Ship(g.ship)
		if anchor == nil {
			anchor = w.Ship(sel[0])
		}
		here := w.ShipPlace(anchor, w.Time).System
		if g.star >= 0 && g.star != here {
			star := g.star
			order(w.Systems[star].Name+" (galaxy map selection)", func(o *sim.Ship) sim.Command {
				return sim.SendToSystem{Ship: o.ID, System: star}
			})
		}
		moveTo := func(b sim.BodyID) func(*sim.Ship) sim.Command {
			return func(o *sim.Ship) sim.Command {
				if o.Trip == nil && o.Body == b {
					return nil // already there
				}
				return sim.MoveShip{Ship: o.ID, Target: b}
			}
		}
		if here != w.HomeSystem() {
			order("Home: "+w.Bodies[w.Home].Name, moveTo(w.Home))
		}
		from := len(its)
		for _, b := range w.Bodies {
			if b.Kind != sim.KindStar && b.System == here {
				order(b.Name, moveTo(b.ID))
			}
		}
		scroll(2, from)
	case sh == nil:
		label("Select a ship")
	default:
		label("Orders: " + sh.Name)
		if age := w.ShipReportAge(sh); age > 0 {
			label("  orders arrive in " + formatDuration(age))
		}
		auto := "Automatic: on"
		if sh.Manual {
			auto = "Automatic: off"
		}
		its = append(its, item{r: row(), text: auto, cmd: sim.SetShipManual{Ship: sh.ID, Manual: !sh.Manual},
			tip: "Off: automation gives this ship no new jobs. It finishes its current one."})
		if w.CanBombard(sh) == nil {
			bombard := "Bombard: off"
			if sh.Bombard {
				bombard = "Bombard: on"
			}
			its = append(its, item{r: row(), text: bombard, cmd: sim.SetBombard{Ship: sh.ID, On: !sh.Bombard}, tip: bombardTip})
		}
		switch sh.Task.Kind {
		case sim.TaskSkim:
			label("  skimming helium-3")
		case sim.TaskHaul:
			label("  pushing an asteroid")
		case sim.TaskClone:
			label(fmt.Sprintf("  copying itself: %.0f%%", 100*sh.CloneProgress()))
		case sim.TaskSkimReturn:
			label("  bringing helium-3 to " + w.Colonies[sh.Task.Colony].Name)
		}
		// Before the docked orders, whose list can scroll out of view.
		if t := w.Tug(sh); t != nil {
			label("  in tow by " + t.Name)
		} else if sh.Task.Kind != sim.TaskScrap {
			its = append(its, item{r: row(), text: "Scrap at the nearest shipyard", cmd: sim.ScrapShip{Ship: sh.ID}, tip: scrapTip})
		} else {
			label("  going to be scrapped")
		}
		id, name, people := sh.ID, sh.Name, int64(sh.Crew)+sh.Colonists
		its = append(its, item{r: row(), text: "Scuttle", tip: scuttleTip(people), do: func() {
			q := fmt.Sprintf("Scuttle %s with %d aboard?", name, people)
			g.confirm(q, func() {
				g.overlay = nil
				if err := w.Apply(sim.ScuttleShip{Ship: id}); err != nil {
					g.notify(err.Error())
				}
			})
		}})
		if sh.Trip == nil {
			from := len(its)
			col := w.ColonyAt(sh.Body)
			ours := col != nil && col.Owner == 0
			if col == nil && sh.Stats.Colonists > 0 { // only colony modules found colonies
				its = append(its, item{r: row(), text: "Found colony here", cmd: sim.FoundColony{Ship: sh.ID}, tip: foundColonyTip})
			}
			if ours && sh.Colonists > 0 {
				its = append(its, item{r: row(), text: fmt.Sprintf("Settle %d colonists here", sh.Colonists), cmd: sim.Settle{Ship: sh.ID},
					tip: "Moves the colonists into this colony. The ship stays."})
			}
			if ours && sh.Colonists < sh.Stats.PeopleCapacity() {
				its = append(its, item{r: row(), text: "Load colonists", cmd: sim.LoadColonists{Ship: sh.ID},
					tip: "Takes people from this colony up to the free berths."})
			}
			if room := sh.Stats.Cargo/1000 - sh.Load(); ours && room >= 1 {
				for r := range sim.NumResources {
					if t := math.Floor(min(cargoStep, room, col.Stock[r])); t >= 1 {
						its = append(its, item{r: row(), text: fmt.Sprintf("Load %.0f t %s", t, icon(r)),
							cmd: sim.LoadCargo{Ship: sh.ID, Resource: r, Tonnes: t}})
					}
				}
			}
			for r, t := range sh.Cargo {
				if t > 0 {
					its = append(its, item{r: row(), text: fmt.Sprintf("Unload %.0f t %s", t, icon(sim.Resource(r))),
						cmd: sim.LoadCargo{Ship: sh.ID, Resource: sim.Resource(r), Tonnes: -t}})
				}
			}
			if ours {
				room := sh.Stats.Cargo/1000 - sh.Load()
				for _, f := range col.Facilities {
					if f.Type.Mass() == 0 {
						continue // carved out of the belt
					}
					have := f.Count*100 + f.Parts
					fit := int(math.Floor(room / f.Type.Mass() * 100))
					facilitySteps(&its, row, itemName(f.Type, f.Product), fmt.Sprintf("%g", f.Amount()), min(have, fit), 1,
						func(n int) sim.Command {
							return sim.LoadFacility{Ship: sh.ID, Type: f.Type, Product: f.Product, Parts: n}
						})
				}
				for _, k := range sh.Kits {
					facilitySteps(&its, row, itemName(k.Type, k.Product), fmt.Sprintf("%g aboard", float64(k.Parts)/100), k.Parts, -1,
						func(n int) sim.Command {
							return sim.LoadFacility{Ship: sh.ID, Type: k.Type, Product: k.Product, Parts: -n}
						})
				}
			}
			if w.CanCapture(sh) == nil {
				its = append(its, item{r: row(), text: "Capture an asteroid", cmd: sim.CaptureAsteroid{Ship: sh.ID}, tip: captureTip})
			}
			if w.CanClone(sh) == nil {
				its = append(its, item{r: row(), text: "Copy itself (" + formatBuildTime(w.CloneDays(sh)) + ")", cmd: sim.CloneShip{Ship: sh.ID},
					tip: cloneTip})
			}
			if sh.Asteroid != 0 {
				its = append(its, item{r: row(), text: "Release the asteroid", cmd: sim.ReleaseAsteroid{Ship: sh.ID}, tip: "It stays in the belt."})
			}
			if t := w.Towed(sh); t != nil {
				its = append(its, item{r: row(), text: "Release " + t.Name, cmd: sim.ReleaseTow{Tug: sh.ID}})
			} else if sh.Stats.Tow {
				for i := range w.Ships {
					if o := &w.Ships[i]; w.CanTow(sh, o) == nil {
						its = append(its, item{r: row(), text: "Tow " + o.Name, cmd: sim.TowShip{Tug: sh.ID, Target: o.ID},
							tip: "Couples it to this ship, whose drive then moves both."})
					}
				}
			}
			scroll(1, from)
		}
	}

	// Column 3: destinations for the selected ship.
	setCol(2, shares)
	if sh != nil {
		its = append(its, item{r: row(), text: "Send to", tip: "Bodies in the ship's system. The trip is planned from its delta-v and supplies; a refusal says why."})
		here := w.ShipPlace(sh, w.Time).System
		if sh.Stats.WarpSpeed > 0 {
			if g.star >= 0 && g.star != here {
				its = append(its, item{r: row(), text: w.Systems[g.star].Name + " (galaxy map selection)",
					cmd: sim.SendToSystem{Ship: sh.ID, System: g.star}, tip: "Warps to the system selected on F2."})
			}
			if here != w.HomeSystem() {
				its = append(its, item{r: row(), text: "Home: " + w.Bodies[w.Home].Name, cmd: sim.MoveShip{Ship: sh.ID, Target: w.Home}})
			}
		}
		from := len(its)
		for _, b := range w.Bodies {
			if b.Kind == sim.KindStar || b.ID == sh.Body || b.System != here {
				continue
			}
			mark, tip := "", ""
			if !w.Surveyed(b.ID) {
				mark, tip = " (unsurveyed)", "Richness unknown until an orbital survey."
			}
			its = append(its, item{r: row(), text: b.Name + mark, cmd: sim.MoveShip{Ship: sh.ID, Target: b.ID}, tip: tip})
		}
		scroll(2, from)
	}

	// Column 4: automation, shipyard.
	setCol(3, shares)
	next := func(m sim.AutoMode) sim.AutoMode { return (m + 1) % 3 }
	its = append(its, item{r: row(), text: "Survey ships: " + w.SurveyAuto.Mode.String(), cmd: sim.SetSurveyMode{Mode: next(w.SurveyAuto.Mode)},
		tip: surveyAutoTip})
	if len(w.SurveyAuto.Proposals) > 0 {
		its = append(its, item{r: row(), text: fmt.Sprintf("Accept %d survey trips", len(w.SurveyAuto.Proposals)), cmd: sim.AcceptSurveyProposals{}})
	}
	its = append(its, item{r: row(), text: "Logistics: " + w.Logistics.Mode.String(), cmd: sim.SetLogisticsMode{Mode: next(w.Logistics.Mode)},
		tip: logisticsAutoTip})
	if len(w.Logistics.Proposals) > 0 {
		its = append(its, item{r: row(), text: fmt.Sprintf("Accept %d deliveries", len(w.Logistics.Proposals)), cmd: sim.AcceptDeliveries{}})
	}
	its = append(its, item{r: row(), text: "Defense: " + w.DefenseAuto.Mode.String(), cmd: sim.SetDefenseMode{Mode: next(w.DefenseAuto.Mode)},
		tip: defenseAutoTip})
	if len(w.DefenseAuto.Proposals) > 0 {
		its = append(its, item{r: row(), text: fmt.Sprintf("Accept %d defense trips", len(w.DefenseAuto.Proposals)), cmd: sim.AcceptDefenseProposals{}})
	}
	its = append(its, item{r: row(), text: "Resettlement: " + w.Resettlement.Mode.String(), cmd: sim.SetResettlementMode{Mode: next(w.Resettlement.Mode)},
		tip: resettleAutoTip})
	if len(w.Resettlement.Proposals) > 0 {
		its = append(its, item{r: row(), text: fmt.Sprintf("Accept %d resettlement trips", len(w.Resettlement.Proposals)), cmd: sim.AcceptResettlement{}})
	}
	c := g.selectedColony()
	if c == nil {
		return its, top
	}
	its = append(its, item{r: row(), text: "Design a ship class", do: func() { s.draft = &sim.ShipClass{Name: "New class"} },
		tip: "Opens the class designer."})
	its = append(its, colonySwitcher(row(), "Build at "+c.Name, g.stepBuildColony)...)
	if c.Count(sim.Shipyard, 0) == 0 {
		label("  No shipyard here")
		label("  (needs orbital assembly)")
		return its, top
	}
	for i, cl := range w.Classes {
		if cl.Retired || !w.ClassAvailable(&cl) {
			continue
		}
		st := cl.Stats()
		its = append(its, item{r: row(), text: "+ " + cl.Name + " (" + formatBuildTime(w.ShipBuildDays(st.Work, float64(c.Count(sim.Shipyard, 0)))) + ")",
			cmd: sim.AddShipOrder{Colony: c.ID, Class: i}, tip: classTip(w, &cl)})
	}
	for i, o := range c.ShipQueue {
		st := w.Classes[o.Class].Stats()
		text := fmt.Sprintf("x %s %.0f%%", w.Classes[o.Class].Name, 100*o.Progress/st.Work)
		if !o.Paid {
			text += " (waiting)"
		}
		tip := "Remove from the queue"
		if o.Paid {
			tip += "; paid goods are lost"
		}
		its = append(its, item{r: row(), text: text, cmd: sim.RemoveShipOrder{Colony: c.ID, Index: i}, tip: tip})
	}
	for _, o := range w.OrdersTo(c.ID, true) {
		its = append(its, item{r: row(), text: inTransit(w, o), dim: true})
	}
	return its, top
}

// Tooltips of the fleets screen.
const (
	autoModesTip     = "Manual: off. Advised: proposes trips to accept. Automatic: sends ships. Ships set to manual are left alone."
	foundColonyTip   = "Uses up the ship: its cargo becomes the stock, its colonists and crew the people; an automated ship without colonists founds an empty colony. On a world with a solid surface people live on it, elsewhere in an orbital habitat. Each colony module, cryo or not, unpacks a compact farm and nuclear plant for 10 000 people, off a surface also a compact habitat; a relay on board becomes a compact relay, and facility kits in the hold are assembled."
	surveyAutoTip    = "Idle survey ships fly to the nearest unsurveyed body they can reach, restocking at a spaceport when low. FTL scouts then scout detected systems they can survey and get back from.\n" + autoModesTip
	logisticsAutoTip = "Idle freighters at the capital carry goods to colonies that will run short by the time they arrive.\n" + autoModesTip
	defenseAutoTip   = "Idle armed ships fly to the nearest blockaded colony in their system.\n" + autoModesTip
	resettleAutoTip  = "Idle passenger liners carry people from source colonies to destinations (set on F4).\n" + autoModesTip
	scrapTip         = "Flies to the nearest shipyard it can reach and is taken apart there for half its cost."
)

const bombardTip = "On: whenever it orbits a colony of a polity we are at war with, and no enemy fleet is there, each point of firepower kills 10 soldiers of the garrison and 100 civilians a day.\n" +
	"Each day of it: relation −1 with them and −0.2 with every other polity we have met; labor and clergy loyalty −0.1.\n" +
	"In a machine uprising at our own colony it kills 10 machines and 100 of our civilians instead, wrecks a facility per 1,000 firepower, and costs the same loyalty. A world that machines hold can be bombarded without any political price."

const captureTip = "Takes hold of an asteroid, or of a comet in a comet belt. Send the ship to a rocky world in this system to drop it there for its water: a comet covers 2% of an Earth-sized world, an asteroid 0.5%, smaller worlds more.\nThe trip takes 4 times as long for the usual propellant, since the rock throws out its own mass to move."

const cloneTip = "Builds one more ship of this class from the belt's rocks, with full propellant tanks but no cargo or helium-3.\nThe ship must stay here until it is done; if it leaves, the unfinished copy is lost."

// classTip is the tooltip of a ship class's build button: its cost and
// main numbers.
func classTip(w *sim.World, cl *sim.ShipClass) string {
	base := cl.Stats()
	st := w.DriveStats(&base)
	var cost []sim.Amount
	for r, t := range st.Cost {
		if t > 0 {
			cost = append(cost, sim.Amount{Resource: sim.Resource(r), Tonnes: t})
		}
	}
	lines := []string{"Build: " + costText(cost) + ".", fmt.Sprintf("Delta-v %.1f km/s.", st.DeltaV(st.Propellant, 0)/1e3)}
	if !st.Automated {
		lines = append(lines, fmt.Sprintf("Crew %d.", st.Crew))
	}
	if st.Survey > 0 {
		lines = append(lines, fmt.Sprintf("Survey %g points a day.", st.Survey))
	}
	if st.PowerUse > 0 || st.Reactor > 0 || st.Solar > 0 {
		lines = append(lines, fmt.Sprintf("Power %s kW used, %s kW from reactors, %s kW from solar arrays at 1 AU.",
			formatNumber(st.PowerUse/1e3), formatNumber(st.Reactor/1e3), formatNumber(st.Solar/1e3)))
	}
	if st.Attack > 0 {
		lines = append(lines, fmt.Sprintf("Firepower %.0f.", st.Attack))
	}
	if st.Cargo > 0 {
		lines = append(lines, fmt.Sprintf("Cargo %s t.", formatNumber(st.Cargo/1000)))
	}
	if n := st.PeopleCapacity(); n > 0 {
		lines = append(lines, fmt.Sprintf("Berths %s.", formatNumber(float64(n))))
	}
	if st.Skim > 0 && st.Cargo > 0 {
		lines = append(lines, "Skims helium-3.")
	}
	if st.Refine > 0 {
		lines = append(lines, "Refines propellant at giants.")
	}
	if st.Replicate > 0 {
		lines = append(lines, "Copies itself at belts.")
	}
	if st.WarpSpeed > 0 {
		lines = append(lines, "Warp drive.")
	}
	return strings.Join(lines, " ")
}

// orderAll applies mk's command to each ship in ids and returns a notice
// about the refusals, or "".
func orderAll(w *sim.World, ids []sim.ShipID, mk func(*sim.Ship) sim.Command) string {
	var first error
	failed, tried := 0, 0
	for _, id := range ids {
		sh := w.Ship(id)
		if sh == nil {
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
	if failed == 0 {
		return ""
	}
	return fmt.Sprintf("%d of %d ships refused: %v", failed, tried, first)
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
	order := make([]sim.ShipID, len(g.world.Ships))
	for i := range g.world.Ships {
		order[i] = g.world.Ships[i].ID
	}
	ctrl, shift := ebiten.IsKeyPressed(ebiten.KeyControl), ebiten.IsKeyPressed(ebiten.KeyShift)
	g.setShips(pickShips(order, g.selectedShips(), g.ship, id, ctrl, shift))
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
		its := s.designItems()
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
	its, top := s.items()
	s.scroll = top
	if _, wy := ebiten.Wheel(); wy != 0 && g.frame.main.Contains(g.in.X, g.in.Y) {
		area := g.frame.main.Inset(g.p.Pad())
		x := area.X
		for i, sh := range fleetShares {
			if g.in.X < x+sh*area.W {
				s.scroll[i] = max(0, s.scroll[i]-wy)
				break
			}
			x += sh * area.W
		}
	}
	g.updateItems(its)
	return nil
}

func (s *fleetsScreen) Draw(dst *ebiten.Image) {
	if s.draft != nil {
		s.g.drawItems(dst, s.designItems())
		return
	}
	its, _ := s.items()
	s.g.drawItems(dst, its)
}

// scuttleTip says what scuttling a ship with people aboard costs.
func scuttleTip(people int64) string {
	t := "Destroys the ship, cargo and everyone aboard. Nothing salvaged."
	if d := sim.ScuttleAnger(people); d > 0 {
		t += fmt.Sprintf("\n%d aboard: labor and military loyalty −%.0f (1 per 10, 2 to 20).", people, d)
	}
	return t
}
