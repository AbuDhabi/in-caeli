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
	add("Survey ships", survey.Mode, surveyAutoTip, sim.SetSurveyMode{Mode: next(survey.Mode)}, len(survey.Proposals), "survey", sim.AcceptSurveyProposals{})
	add("Resettlement", settle.Mode, resettleAutoTip, sim.SetResettlementMode{Mode: next(settle.Mode)}, len(settle.Proposals), "resettlement", sim.AcceptResettlement{})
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
	for i := range w.Ships {
		sh, age := w.KnownShip(&w.Ships[i])
		id := sh.ID
		l.add(item{r: l.next(), text: shipLine(w, sh, age), tip: sh.Class, on: slices.Contains(sel, id), do: func() { g.clickShip(id) }})
	}
	return from
}

// allButton adds a button that gives each selected ship the command of mk.
func (s *fleetsScreen) allButton(l *rowList, text, tip string, mk func(*sim.Ship) sim.Command) {
	g := s.g
	l.add(item{r: l.next(), text: text, tip: tip, do: func() {
		var cmds []sim.Command
		for _, id := range g.selectedShips() {
			if sh := g.world.Ship(id); sh != nil {
				if cmd := mk(sh); cmd != nil {
					cmds = append(cmds, cmd)
				}
			}
		}
		g.guard(func() {
			if msg := orderAll(g.world, g.selectedShips(), mk); msg != "" {
				g.notify(msg)
			}
		}, cmds...)
	}})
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
	var bodies []sim.BodyID
	aboard, room := map[sim.BodyID]int64{}, map[sim.BodyID]int64{}
	for _, id := range s.g.selectedShips() {
		if sh := w.Ship(id); sh.Trip == nil && sh.Silent == nil {
			if !slices.Contains(bodies, sh.Body) {
				bodies = append(bodies, sh.Body)
			}
			aboard[sh.Body] += sh.Colonists
			room[sh.Body] += max(0, sh.Stats.PeopleCapacity()-sh.Colonists)
		}
	}
	for _, b := range bodies {
		here := func(o *sim.Ship) bool { return o.Trip == nil && o.Silent == nil && o.Body == b }
		for _, c := range w.OwnColonies(b) {
			id := c.ID
			if n := aboard[b]; n > 0 {
				s.orderButton(l, fmt.Sprintf("Settle %s people at %s", formatPeople(n), c.Name), "Moves the people into this colony. The ship stays.", func(o *sim.Ship) sim.Command {
					if !here(o) || o.Colonists == 0 {
						return nil
					}
					return sim.Settle{Ship: o.ID, Colony: id}
				})
			}
			if n := room[b]; n > 0 {
				s.orderButton(l, fmt.Sprintf("Load %s people from %s", formatPeople(n), c.Name), "Fills the free berths, if this colony has twice as many people.", func(o *sim.Ship) sim.Command {
					if !here(o) || o.Stats.PeopleCapacity() <= o.Colonists {
						return nil
					}
					return sim.LoadColonists{Ship: o.ID, Colony: id}
				})
			}
		}
	}
}

func (s *fleetsScreen) ordersColumn(l *rowList) int {
	g, w := s.g, s.g.world
	if sel := g.selectedShips(); len(sel) > 1 {
		l.head(fmt.Sprintf("Orders: %d ships", len(sel)), "")
		s.allButton(l, "All automatic", "Automation may give them jobs.", func(o *sim.Ship) sim.Command { return sim.SetShipManual{Ship: o.ID} })
		s.allButton(l, "All manual", "Automation gives them no new jobs.", func(o *sim.Ship) sim.Command { return sim.SetShipManual{Ship: o.ID, Manual: true} })
		s.allButton(l, "Scrap all at the nearest shipyard", scrapTip, func(o *sim.Ship) sim.Command { return sim.ScrapShip{Ship: o.ID} })
		from := len(l.its)
		s.peopleRows(l)
		return from
	}
	sh := w.Ship(g.ship)
	if sh == nil {
		l.head("Select a ship", "")
		return len(l.its)
	}
	l.head("Orders: "+sh.Name, "")
	if sh.Silent != nil {
		l.line("No contact for "+formatAge(w.Time-sh.Silent.Since)+": no orders", shipSilentTip, colorHardship)
		return len(l.its)
	}
	auto := "Automatic: on"
	if sh.Manual {
		auto = "Automatic: off"
	}
	l.button(auto, "Off: automation gives this ship no new jobs. It finishes its current one.", sim.SetShipManual{Ship: sh.ID, Manual: !sh.Manual})
	if w.CanBombard(sh) == nil {
		bombard := "Bombard: off"
		if sh.Bombard {
			bombard = "Bombard: on"
		}
		l.button(bombard, bombardTip, sim.SetBombard{Ship: sh.ID, On: !sh.Bombard})
	}
	if job := shipJob(w, sh); job != "" {
		l.line("Now "+job, "", nil)
	}
	if t := w.Tug(sh); t != nil {
		l.line("In tow by "+t.Name, "", nil)
	} else if sh.Task.Kind != sim.TaskScrap {
		l.button("Scrap at the nearest shipyard", scrapTip, sim.ScrapShip{Ship: sh.ID})
	}
	id, name, people := sh.ID, sh.Name, sh.People()
	l.add(item{r: l.next(), text: "Scuttle", tip: scuttleTip, do: func() {
		cmd := sim.ScuttleShip{Ship: id}
		g.confirm(fmt.Sprintf("Scuttle %s with %d aboard?", name, people)+cutWarning(w, cmd), func() {
			g.overlay = nil
			g.apply(cmd)
		})
	}})
	from := len(l.its)
	if sh.Trip != nil {
		return from
	}
	if w.SurfaceColony(sh.Body) == nil && w.Bodies[sh.Body].Kind.IsSolid() && sh.Stats.Colonists > 0 { // only colony modules found colonies
		l.button("Found colony here", foundColonyTip, sim.FoundColony{Ship: sh.ID})
	}
	s.peopleRows(l)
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

func (s *fleetsScreen) targetsColumn(l *rowList) int {
	g, w := s.g, s.g.world
	sel := g.selectedShips()
	sh := w.Ship(g.ship)
	many := len(sel) > 1
	switch {
	case many && sh == nil:
		sh = w.Ship(sel[0])
	case sh == nil || !many && sh.Silent != nil:
		return len(l.its)
	}
	// With several ships selected each plans its own trip, in the system of
	// the last one picked.
	known, age := w.KnownShip(sh)
	here := w.ShipPlace(known, w.Time-age).System
	moveTo := func(b sim.BodyID) func(*sim.Ship) sim.Command {
		return func(o *sim.Ship) sim.Command {
			if many && o.Trip == nil && o.Body == b {
				return nil // already there
			}
			return sim.MoveShip{Ship: o.ID, Target: b}
		}
	}
	head, colonize := "Send to", 0
	if many {
		head = "Send all to"
	} else {
		colonize = g.colonizeRows(l, known, here)
	}
	l.head(head, "Bodies in the ship's system. The trip is planned from its delta-v and supplies; a refusal says why.")
	if known.Stats.WarpSpeed > 0 || many {
		if star := g.star; star >= 0 && star != here {
			mark, tip := warpWarning(w, known, star)
			s.orderButton(l, w.Systems[star].Name+mark, "Warps to the system selected on F2."+tip, func(o *sim.Ship) sim.Command {
				return sim.SendToSystem{Ship: o.ID, System: star}
			})
		}
		if here != w.HomeSystem() {
			s.orderButton(l, "Home: "+w.Bodies[w.Home].Name, "", moveTo(w.Home))
		}
	}
	from := len(l.its)
	for _, b := range w.Bodies {
		// Only construction ships have business at a star: habitats in open space.
		if b.System != here || b.Kind == sim.KindStar && (many || known.Stats.Build == 0) || !many && b.ID == known.Body {
			continue
		}
		mark, tip := "", ""
		if b.Kind != sim.KindStar && !w.Surveyed(b.ID) {
			mark, tip = " (unsurveyed)", "Richness unknown until an orbital survey."
		}
		s.orderButton(l, b.Name+mark, tip, moveTo(b.ID))
	}
	if colonize > 0 {
		return colonize // a long list: all under its heading scrolls
	}
	return from
}

// colonizeRows lists the bodies that colony ship sh can be sent to colonize,
// and returns the index of the first, or 0 if there are none.
func (g *Game) colonizeRows(l *rowList, sh *sim.Ship, here sim.SystemID) int {
	w := g.world
	from := 0
	systems := colonySystems(w, sh, here, g.star)
	for _, b := range w.Bodies {
		if !slices.Contains(systems, b.System) || b.ID == sh.Body || w.CanColonize(sh, b.ID) != nil {
			continue
		}
		if from == 0 {
			l.head("Go and colonize", colonizeTip)
			from = len(l.its)
		}
		mark, tip := "", ""
		if !w.Surveyed(b.ID) {
			mark, tip = " (unsurveyed)", "Richness unknown until an orbital survey."
		}
		if b.System != here {
			warn, more := warpWarning(w, sh, b.System)
			mark, tip = mark+warn, strings.TrimPrefix(tip+more, "\n")
		}
		it := item{r: l.next(), text: b.Name + mark, tip: tip, cmd: sim.Colonize{Ship: sh.ID, Target: b.ID}}
		if sh.Task.Kind == sim.TaskColonize && sh.TripTarget() == b.ID {
			it.on, it.cmd = true, sim.Colonize{Ship: sh.ID, Target: sim.NoBody}
			it.tip = "Founds a colony on arrival. Click to call it off: the ship flies on and waits in orbit."
		}
		l.add(it)
	}
	return from
}

// colonySystems returns the systems whose bodies colony ship sh can be sent to:
// here, and if they have been visited, the one it is flying to and, with a warp
// drive, star, the one selected on the galaxy map.
func colonySystems(w *sim.World, sh *sim.Ship, here, star sim.SystemID) []sim.SystemID {
	ids := []sim.SystemID{here}
	if to := w.SystemOf(sh.TripTarget()); w.Systems[to].Visited {
		ids = append(ids, to)
	}
	if sh.Stats.WarpSpeed > 0 && star >= 0 && w.Systems[star].Visited {
		ids = append(ids, star)
	}
	return ids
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
	shipSilentTip   = "Outside the capital's system a ship needs a relay in its system, a colony's or another ship's, or a relay module of its own. Ships' relays need the capital, a colony's relay or another ship's relay in range. What you see is the last known state. The ship finishes its job; an automatic one with nothing to do then flies back into contact."
	silentTargetTip = "\nWarning: out of contact there. The ship would take no orders."
	autoModesTip    = "Manual: off. Advised: proposes trips to accept. Automatic: sends ships. Ships set to manual are left alone."
	colonizeTip     = "Sends the ship there, where it founds a colony as soon as it arrives. A ship already on its way there keeps its course. Uses up the ship.\nBodies in this system, and with a warp drive in the visited system selected on F2."
	foundColonyTip  = "Uses up the ship: its colonists and crew become the people; an automated ship without colonists founds an empty colony. Bodies without a solid surface take habitats instead, from a shipyard or a construction ship. The colony module includes an entanglement relay for the colony."
	builderTip      = "This ship builds where it is, with its construction modules and a queue of its own. Under way, or next to an enemy fleet, the work stops. Ships that need a crew take it from a colony of ours at the same body."
	surveyAutoTip   = "Idle survey ships fly to the nearest unsurveyed body they can reach, restocking at a colony when low, and refuelling at a refinery or, with fuel scoops, at a giant. Warp scouts fill up on helium-3 first. FTL scouts then scout detected systems they can survey and get back from.\n" + autoModesTip
	defenseAutoTip  = "Idle armed ships fly to the nearest blockaded colony in their system.\n" + autoModesTip
	towingAutoTip   = "Idle ships with a tug module bring comets or asteroids, whichever gives more water for the time, to your worlds in their system that have an atmospheric processor and less than 40% water.\n" + autoModesTip
	resettleAutoTip = "Idle passenger liners carry people from source colonies to destinations (set on F4).\n" + autoModesTip
	scrapTip        = "Flies to the nearest shipyard it can reach and is taken apart there: half its industry points go to the project at the front of the queue."
)

const bombardTip = "On: whenever it orbits a colony of a polity we are at war with, and no enemy fleet is there, each point of firepower kills 10 soldiers of the garrison and 100 civilians a day.\n" +
	"Each day of it: relation −1 with them and −0.2 with every other polity we have met; if there are people, every world of ours but the capital becomes a little less loyal.\n" +
	"In a machine uprising at our own colony it kills 10 machines and 100 of our civilians instead, destroys a facility with a chance of 1% a day per 1,000 firepower, and costs the same loyalty. A world that machines hold can be bombarded without any political price."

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
