package game

import (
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
	scroll [4]float64 // rows scrolled in each column's list

	draft   *sim.ShipClass // the class being designed; nil when the designer is closed
	naming  bool           // typing the draft's name
	modules float64        // rows scrolled in the designer's module list
	// The player set these numbers of the draft; the designer leaves them.
	hullsByHand, automationByHand bool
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
		sh, age := w.KnownShip(&w.Ships[i])
		where := "-> " + w.Bodies[sh.TripTarget()].Name
		if sh.Trip == nil {
			where = "at " + w.Bodies[sh.Body].Name
		}
		if sh.Manual {
			where += "  (manual)"
		}
		if age > 0 {
			where += "  (no contact, " + formatAge(age) + ")"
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
		known, age := w.KnownShip(anchor)
		here := w.ShipPlace(known, w.Time-age).System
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
	case sh.Silent != nil:
		label("Orders: " + sh.Name)
		its = append(its, item{r: row(), text: "  No contact for " + formatAge(w.Time-sh.Silent.Since) + ": no orders", tip: shipSilentTip, dim: true, clr: colorHardship})
		sh = nil
	default:
		label("Orders: " + sh.Name)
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
		case sim.TaskHaul:
			label("  pushing an asteroid")
		case sim.TaskClone:
			label(fmt.Sprintf("  copying itself: %.0f%%", 100*sh.CloneProgress()))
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
			if w.SurfaceColony(sh.Body) == nil && w.Bodies[sh.Body].Kind.IsSolid() && sh.Stats.Colonists > 0 { // only colony modules found colonies
				its = append(its, item{r: row(), text: "Found colony here", cmd: sim.FoundColony{Ship: sh.ID}, tip: foundColonyTip})
			}
			for _, c := range w.OwnColonies(sh.Body) {
				if sh.Colonists > 0 {
					its = append(its, item{r: row(), text: fmt.Sprintf("Settle %d people at %s", sh.Colonists, c.Name), cmd: sim.Settle{Ship: sh.ID, Colony: c.ID},
						tip: "Moves the people into this colony. The ship stays."})
				}
				if sh.Colonists < sh.Stats.PeopleCapacity() {
					its = append(its, item{r: row(), text: "Load people from " + c.Name, cmd: sim.LoadColonists{Ship: sh.ID, Colony: c.ID},
						tip: "Takes people from this colony up to the free berths, if it has twice as many."})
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
				mark, tip := " (galaxy map selection)", "Warps to the system selected on F2."
				if !w.KnownGiant(g.star) {
					mark += ", no known giant"
					tip += "\nWarning: we know of no gas or ice giant there to refuel at. The ship may not get back."
				}
				if !w.ContactAt(sh, g.star, sim.NoBody) {
					mark += ", no contact"
					tip += silentTargetTip
				}
				its = append(its, item{r: row(), text: w.Systems[g.star].Name + mark,
					cmd: sim.SendToSystem{Ship: sh.ID, System: g.star}, tip: tip})
			}
			if here != w.HomeSystem() {
				its = append(its, item{r: row(), text: "Home: " + w.Bodies[w.Home].Name, cmd: sim.MoveShip{Ship: sh.ID, Target: w.Home}})
			}
		}
		from := len(its)
		for _, b := range w.Bodies {
			// Only construction ships have business at a star: habitats in open space.
			if b.Kind == sim.KindStar && sh.Stats.Build == 0 || b.ID == sh.Body || b.System != here {
				continue
			}
			mark, tip := "", ""
			if b.Kind != sim.KindStar && !w.Surveyed(b.ID) {
				mark, tip = " (unsurveyed)", "Richness unknown until an orbital survey."
			}
			if !w.ContactAt(sh, b.System, b.ID) {
				mark += " (no contact)"
				tip = strings.TrimPrefix(tip+silentTargetTip, "\n")
			}
			its = append(its, item{r: row(), text: b.Name + mark, cmd: sim.MoveShip{Ship: sh.ID, Target: b.ID}, tip: tip})
		}
		scroll(2, from)
	}

	// Column 4: automation, then what the selected construction ship or the
	// shipyard builds.
	setCol(3, shares)
	next := func(m sim.AutoMode) sim.AutoMode { return (m + 1) % 3 }
	its = append(its, item{r: row(), text: "Survey ships: " + w.SurveyAuto.Mode.String(), cmd: sim.SetSurveyMode{Mode: next(w.SurveyAuto.Mode)},
		tip: surveyAutoTip})
	if len(w.SurveyAuto.Proposals) > 0 {
		its = append(its, item{r: row(), text: fmt.Sprintf("Accept %d survey trips", len(w.SurveyAuto.Proposals)), cmd: sim.AcceptSurveyProposals{}})
	}
	its = append(its, item{r: row(), text: "Defense: " + w.DefenseAuto.Mode.String(), cmd: sim.SetDefenseMode{Mode: next(w.DefenseAuto.Mode)},
		tip: defenseAutoTip})
	if len(w.DefenseAuto.Proposals) > 0 {
		its = append(its, item{r: row(), text: fmt.Sprintf("Accept %d defense trips", len(w.DefenseAuto.Proposals)), cmd: sim.AcceptDefenseProposals{}})
	}
	its = append(its, item{r: row(), text: "Comet towing: " + w.TowingAuto.Mode.String(), cmd: sim.SetTowingMode{Mode: next(w.TowingAuto.Mode)},
		tip: towingAutoTip})
	if len(w.TowingAuto.Proposals) > 0 {
		its = append(its, item{r: row(), text: fmt.Sprintf("Accept %d towing trips", len(w.TowingAuto.Proposals)), cmd: sim.AcceptTowingProposals{}})
	}
	its = append(its, item{r: row(), text: "Resettlement: " + w.Resettlement.Mode.String(), cmd: sim.SetResettlementMode{Mode: next(w.Resettlement.Mode)},
		tip: resettleAutoTip})
	if len(w.Resettlement.Proposals) > 0 {
		its = append(its, item{r: row(), text: fmt.Sprintf("Accept %d resettlement trips", len(w.Resettlement.Proposals)), cmd: sim.AcceptResettlement{}})
	}
	its = append(its, item{r: row(), text: "Design a ship class", do: func() { s.design(sim.ShipClass{Name: "New class"}) },
		tip: "Opens the class designer."})
	var (
		colony sim.ColonyID // the builder is this colony, or the ship if it is not 0
		ship   sim.ShipID
		at     sim.BodyID
		rate   float64 // industry points a day
		queue  []sim.BuildItem
	)
	if sh != nil && sh.Stats.Build > 0 {
		ship, at, rate, queue = sh.ID, sh.Body, w.ShipBuildPoints(sh), sh.Queue
		its = append(its, item{r: row(), text: "Build with " + sh.Name, tip: builderTip})
	} else {
		c := g.selectedColony()
		if c == nil {
			return its, top
		}
		colony, at, rate, queue = c.ID, c.Body, w.IndustryPoints(c), c.Queue
		its = append(its, colonySwitcher(row(), "Build at "+c.Name, g.stepBuildColony)...)
		if text := noContact(w, c.ID); text != "" {
			its = append(its, item{r: row(), text: "  " + text, tip: noContactTip, dim: true, clr: colorHardship})
			return its, top
		}
		if !c.Has(sim.Shipyard) {
			label("  No shipyard here")
			label("  (build one on F4)")
			return its, top
		}
	}
	from = len(its)
	if at == sim.NoBody {
		its = append(its, item{r: row(), text: "Builds once it has arrived", dim: true})
	} else {
		for i, cl := range w.Classes {
			if cl.Retired || !w.ClassAvailable(&cl) || ship != 0 && !w.CanCrew(&cl, at) {
				continue
			}
			its = append(its, item{r: row(), text: "+ " + cl.Name + " (" + formatBuildTime(w.OrbitalDays(cl.Stats().Points, rate)) + ")",
				cmd: sim.AddShipOrder{Colony: colony, Ship: ship, Class: i}, tip: classTip(w, &cl)})
		}
		for t := sim.StandardHabitat; t < sim.NumColonyTypes; t++ {
			if w.SuitsHabitat(t, at) != nil {
				continue
			}
			its = append(its, item{r: row(), text: "+ " + t.String() + " (" + formatBuildTime(w.OrbitalDays(w.HabitatPoints(t, at), rate)) + ")",
				cmd: sim.AddHabitatOrder{Colony: colony, Ship: ship, Type: t}, tip: habitatTip(w, t, at)})
		}
	}
	for i, q := range queue {
		if !q.Ship && q.Habitat == sim.Surface {
			continue
		}
		text, tip := "x "+w.ItemName(&q), ""
		if at != sim.NoBody {
			total := w.ItemPoints(at, &q)
			text += fmt.Sprintf(" %.0f%%", min(100, 100*q.Progress/total))
			tip = fmt.Sprintf("%s of %s industry points. ", formatNumber(q.Progress), formatNumber(total))
		}
		tip = fmt.Sprintf("Project %d of %d here. %sClick to remove; points spent on it are lost.", i+1, len(queue), tip)
		its = append(its, item{r: row(), text: text, cmd: sim.RemoveBuildItem{Colony: colony, Ship: ship, Index: i}, tip: tip})
	}
	scroll(3, from)
	return its, top
}

// habitatTip is the tooltip of the build button of a habitat of type t at
// body b.
func habitatTip(w *sim.World, t sim.ColonyType, b sim.BodyID) string {
	tip := fmt.Sprintf("Costs %s industry points. Room for %s people", formatNumber(w.HabitatPoints(t, b)), formatNumber(sim.Habitats[t].People))
	if t == sim.StandardHabitat {
		tip += ", whose health suffers without gravity"
	}
	tip += fmt.Sprintf(". It works with half of the richness of %s, or 75%% with a space elevator.\nIt starts empty: bring people by ship, or mark it as a destination and a colony at the same body as a source on F4.", w.Bodies[b].Name)
	return tip
}

// Tooltips of the fleets screen.
const (
	shipSilentTip   = "Outside the capital's system a ship needs a relay module in range of the capital, a colony's relay or another ship in contact, or a colony's relay at its body. What you see is the last known state. The ship finishes its job; an automatic one with nothing to do then flies back into contact."
	silentTargetTip = "\nWarning: out of contact there. The ship would take no orders."
	autoModesTip    = "Manual: off. Advised: proposes trips to accept. Automatic: sends ships. Ships set to manual are left alone."
	foundColonyTip  = "Uses up the ship: its colonists and crew become the people; an automated ship without colonists founds an empty colony. Bodies without a solid surface take habitats instead, from a shipyard or a construction ship. A relay on board becomes the entanglement relay of the colony."
	builderTip      = "This ship builds where it is, with its construction modules and a queue of its own. Under way, or next to an enemy fleet, the work stops. Ships that need a crew take it from a colony of ours at the same body."
	surveyAutoTip   = "Idle survey ships fly to the nearest unsurveyed body they can reach, restocking at a colony when low, and refuelling at a refinery or, with fuel scoops, at a giant. Warp scouts fill up on helium-3 first. FTL scouts then scout detected systems they can survey and get back from.\n" + autoModesTip
	defenseAutoTip  = "Idle armed ships fly to the nearest blockaded colony in their system.\n" + autoModesTip
	towingAutoTip   = "Idle ships with a tug module bring comets or asteroids, whichever gives more water for the time, to your worlds in their system that have an atmospheric processor and less than 40% water.\n" + autoModesTip
	resettleAutoTip = "Idle passenger liners carry people from source colonies to destinations (set on F4).\n" + autoModesTip
	scrapTip        = "Flies to the nearest shipyard it can reach and is taken apart there: half its industry points go to the project at the front of the queue."
)

const bombardTip = "On: whenever it orbits a colony of a polity we are at war with, and no enemy fleet is there, each point of firepower kills 10 soldiers of the garrison and 100 civilians a day.\n" +
	"Each day of it: relation −1 with them and −0.2 with every other polity we have met; labor and clergy loyalty −0.1.\n" +
	"In a machine uprising at our own colony it kills 10 machines and 100 of our civilians instead, destroys a facility with a chance of 1% a day per 1,000 firepower, and costs the same loyalty. A world that machines hold can be bombarded without any political price."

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
	}
	if st.Survey > 0 {
		lines = append(lines, fmt.Sprintf("Survey %g points a day.", st.Survey))
	}
	if use, nuclear, solar := w.Power(&base); use+nuclear+solar > 0 {
		lines = append(lines, fmt.Sprintf("Power %s kW used, %s kW from nuclear reactors, %s kW from solar reactors at 1 AU.",
			formatNumber(use/1e3), formatNumber(nuclear/1e3), formatNumber(solar/1e3)))
	}
	if st.Attack > 0 {
		lines = append(lines, fmt.Sprintf("Firepower %.0f.", st.Attack))
	}
	if n := st.PeopleCapacity(); n > 0 {
		lines = append(lines, fmt.Sprintf("Carries %s people.", formatNumber(float64(n))))
	}
	if st.Scoop > 0 {
		lines = append(lines, "Refuels at giants.")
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
		its, top := s.designItems()
		s.modules = top
		if _, wy := ebiten.Wheel(); wy != 0 && g.frame.main.Contains(g.in.X, g.in.Y) {
			s.modules = max(0, s.modules-wy)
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
		its, _ := s.designItems()
		s.g.drawItems(dst, its)
		return
	}
	its, _ := s.items()
	s.g.drawItems(dst, its)
}

// scuttleTip says what scuttling a ship with people aboard costs.
func scuttleTip(people int64) string {
	t := "Destroys the ship and everyone aboard. Nothing salvaged."
	if d := sim.ScuttleAnger(people); d > 0 {
		t += fmt.Sprintf("\n%d aboard: labor and military loyalty −%.0f (1 per 10, 2 to 20).", people, d)
	}
	return t
}
