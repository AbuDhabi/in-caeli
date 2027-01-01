package game

import (
	"fmt"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

// designShares are the column widths of the class designer, as shares.
var designShares = []float64{0.3, 0.36, 0.34}

// designItems lays out the class designer that replaces the fleets screen
// while s.draft is set: classes to start from and suggestions, modules
// with counts, and the draft's derived numbers. top is the scroll of the
// module list, clamped to it.
func (s *fleetsScreen) designItems() (its []item, top float64) {
	g, p, w := s.g, &s.g.p, s.g.world
	area := g.frame.main.Inset(p.Pad())
	rowH := p.RowHeight() + 2*g.scale
	var col ui.Rect
	y := 0.0
	setCol := func(i int) {
		x := area.X
		for _, sh := range designShares[:i] {
			x += sh * area.W
		}
		col = ui.Rect{X: x, Y: area.Y, W: designShares[i]*area.W - p.Pad(), H: area.H}
		y = col.Y
	}
	row := func() ui.Rect { r := ui.Rect{X: col.X, Y: y, W: col.W, H: p.RowHeight()}; y += rowH; return r }
	label := func(t string) { its = append(its, item{r: row(), text: t}) }
	text := func(t string) { its = append(its, item{r: row(), text: t, dim: true}) }
	d := s.draft

	// Column 1: start from a class or a suggestion; retire classes.
	setCol(0)
	label("Start from a class")
	for i, cl := range w.Classes {
		if !w.ClassAvailable(&cl) {
			continue
		}
		r := row()
		bw := r.W * 0.3
		name, parts := cl.Name, slices.Clone(cl.Parts)
		retire, tip := "Retire", "Hide it from build lists. Ships of the class keep flying, and orders for it stay. Once there are none, the design is deleted."
		if cl.Retired {
			retire, tip = "Restore", "Show it in build lists again. Otherwise the design is deleted once it has no ships and no orders."
		} else if !w.ClassInUse(i) {
			retire, tip = "Delete", "Delete the design. It has no ships and no orders."
		}
		its = append(its,
			item{r: ui.Rect{X: r.X, Y: r.Y, W: r.W - bw - p.Pad()/2, H: r.H}, text: name, dim: cl.Retired,
				do: func() { s.design(sim.ShipClass{Name: name + " variant", Parts: parts}) }, tip: "Start a new design from a copy of it."},
			item{r: ui.Rect{X: r.X + r.W - bw, Y: r.Y, W: bw, H: r.H}, text: retire,
				cmd: sim.RetireClass{Class: i, Retired: !cl.Retired}, tip: tip})
	}
	next := (w.DesignAuto + 1) % 3
	its = append(its, item{r: row(), text: "Design automation: " + w.DesignAuto.String(), cmd: sim.SetDesignMode{Mode: next}, tip: designAutoTip})
	if sg := w.SuggestedClasses(); w.DesignAuto != sim.Manual && len(sg) > 0 {
		label("Suggested upgrades")
		for _, c := range sg {
			its = append(its, item{r: row(), text: c.Name, do: func() { s.design(c) }, tip: "Start from this suggestion."})
		}
	}

	// Column 2: modules.
	setCol(1)
	its = append(its, item{r: row(), text: "Modules", tip: "Hold Shift to add or remove 10 at a time, Ctrl for 100."})
	from := len(its)
	for t := range sim.NumComponents {
		if !w.ComponentAvailable(t) {
			continue
		}
		n := d.Count(t)
		r := row()
		bw := r.H * 1.4
		name := r.W - 3*bw
		if sim.HasOptimal(t) {
			ow, _ := p.Measure("Optimal")
			ow += 2 * p.Pad()
			name -= ow
			its = append(its, item{r: ui.Rect{X: r.X + name, Y: r.Y, W: ow, H: r.H}, text: "Optimal", do: func() { s.optimize(t) }, tip: optimalTips[t]})
		}
		if t != sim.CompHull { // a ship always has some
			its = append(its, item{r: ui.Rect{X: r.X + r.W - 3*bw, Y: r.Y, W: bw, H: r.H}, text: "0", do: func() { s.setModule(t, 0) }, tip: "Remove all of them."})
		}
		its = append(its,
			item{r: ui.Rect{X: r.X, Y: r.Y, W: name, H: r.H}, text: fmt.Sprintf("%d  %s", n, sim.ShipComponents[t].Name), dim: n == 0,
				tip: componentTip(&sim.ShipComponents[t])},
			item{r: ui.Rect{X: r.X + r.W - 2*bw, Y: r.Y, W: bw, H: r.H}, text: "-", do: func() { s.setModule(t, n-moduleStep()) }},
			item{r: ui.Rect{X: r.X + r.W - bw, Y: r.Y, W: bw, H: r.H}, text: "+", do: func() { s.setModule(t, n+moduleStep()) }})
	}
	rows, top := scrollRows(its[from:], s.modules, col.Y+col.H, rowH)
	its = append(its[:from], rows...)

	// Column 3: name, numbers, save.
	setCol(2)
	if s.naming {
		its = append(its, item{r: row(), text: d.Name, box: &s.naming})
	} else {
		its = append(its, item{r: row(), text: "Name: " + d.Name, do: func() { s.naming = true }, tip: "Click to rename."})
	}
	lines := classLines(w, d)
	if c := g.selectedColony(); c != nil {
		st := d.Stats()
		lines = append(lines, "Build time  "+formatBuildTime(w.OrbitalDays(st.Points, w.IndustryPoints(c)))+" at "+c.Name)
	}
	for _, l := range lines {
		text(l)
		for prefix, tip := range classLineTips {
			if strings.HasPrefix(l, prefix) {
				its[len(its)-1].tip = tip
			}
		}
	}
	if st := d.Stats(); st.WarpSpeed > 0 && !st.Relay {
		its = append(its, item{r: row(), text: noRelay, clr: colorHardship, dim: true, tip: noRelayTip})
	}
	if st := d.Stats(); st.Terraforms && st.Crew > 0 {
		its = append(its, item{r: row(), text: stranded, clr: colorHardship, dim: true, tip: strandedTip})
	}
	if err := w.ValidateClass(d); err != nil {
		text("Cannot save: " + err.Error())
	} else if i := w.ClassIndex(d.Name); i >= 0 {
		text("Saving overwrites " + w.Classes[i].Name)
	}
	its = append(its, item{r: row(), text: "Save class", tip: "Adds it to the classes shipyards can build.", do: func() {
		if err := g.world.Apply(sim.AddClass{Class: *d}); err != nil {
			g.notify(err.Error())
			return
		}
		s.draft, s.naming = nil, false
	}})
	its = append(its, item{r: row(), text: "Close designer", do: func() { s.draft, s.naming = nil, false }})
	return its, top
}

// noRelay warns about a warp ship that will be out of contact on its own, and
// stranded about a terraformer with a crew.
const (
	noRelay     = "Warning: warp drive, but no relay"
	noRelayTip  = "In warp, and in systems without a relay of ours, the ship is out of contact and takes no orders. An entanglement relay module keeps it in contact while another relay of ours is in range: 25 ly, more with technology. The class can be saved without one."
	stranded    = "Warning: terraformer strands its crew"
	strandedTip = "Deployed on an empty world, it leaves the crew without means to live. Enough automation modules make a crew needless. At a colony of ours the crew joins the people there. The class can be saved like this."
)

// Tooltips of the class designer.
const designAutoTip = "Suggests a \"Mk N\" of each class with every module swapped for the best known one in its line.\nManual: none. Advised: listed here. Automatic: added as classes monthly."

// optimalTips explains the Optimal button of the modules that have one.
var optimalTips = map[sim.ComponentType]string{
	sim.CompHull:         "As many as the ship's mass needs. They follow the rest of the design from then on.",
	sim.CompAutomation:   "As many as the ship needs to fly without a crew. They follow the rest of the design from then on.",
	sim.CompQuarters:     "Berths for the whole crew; none on an automated ship.",
	sim.CompSupplies:     "Two years of supplies for the crew that waste recycling does not feed; none on an automated ship. Modules for colonists, passengers and soldiers bring their own.",
	sim.CompRecycling:    "Enough to feed the whole crew; none on an automated ship. Modules for colonists, passengers and soldiers bring supplies of their own.",
	sim.CompReactor:      "Enough for all modules, less what the solar reactors make at 1 AU from a Sun-like star.",
	sim.CompSolarReactor: "Enough for all modules at 1 AU from a Sun-like star, less what the nuclear reactors make. Farther out they make less.",
}

// classLineTips explains the designer's numbers, by line prefix.
var classLineTips = map[string]string{
	"Hulls":    "One hull carries 125 t of other modules, more with kilometer-scale trusses, and adds 50 hull points. The designer keeps as many hulls as the ship needs, and as many automation modules (one per 1 000 t of dry mass) if it has any. Set a number by hand to overrule that, or set it to 0 to hand it back.",
	"Delta-v":  "Total speed change the propellant allows: with full tanks. A trip may use half of it.",
	"Accel.":   "Acceleration with full tanks; sets trip times.",
	"Crew":     "The people who run the ship and its modules, construction modules too. With enough automation modules it has none, and crew quarters do nothing. Colonists, passengers and soldiers come aboard all the same; their modules house them.",
	"Supplies": "Days the crew and a full load of colonists, passengers and soldiers can go before restocking at a colony of ours. People in cryo modules use none, and neither do those whom waste recycling feeds.",
	"Warp":     "Light-years a day between systems, burning helium-3 from the warp fuel tanks: 1 t to start and 0.5 t per light-year. Only giants supply it, to fuel scoops or to a refinery of ours in orbit.",
	"Power":    "Kilowatts the modules use, and what nuclear reactors (anywhere) and solar reactors (at 1 AU from a Sun-like star) make. Farther out, solar reactors make less, and survey instruments, fuel scoops, construction modules, weapons and defenses slow down.",
	"Price":    "Industry points to build one. In-orbit additive manufacturing and other technologies make each point count for more.",
}

// componentTip lists what a ship module adds to a ship.
func componentTip(c *sim.Component) string {
	var ls []string
	add := func(ok bool, format string, args ...any) {
		if ok {
			ls = append(ls, fmt.Sprintf(format, args...))
		}
	}
	add(true, "Mass %g t, %s industry points.", c.Mass/1000, formatNumber(c.Points))
	add(c.Thrust > 0, "Thrust %g kN, exhaust %g km/s.", c.Thrust/1000, c.ExhaustVelocity/1000)
	add(c.Propellant > 0, "Propellant %g t.", c.Propellant/1000)
	add(c.Crew > 0, "Crew %d, or none on an automated ship.", c.Crew)
	add(c.Berths > 0, "Berths for %d crew. An automated ship has no use for them.", c.Berths)
	add(c.Supplies > 0, "Supplies %g person-days.", c.Supplies)
	add(c.Recycles > 0, "Feeds %d people awake aboard from their own waste, so they use no supplies.", c.Recycles)
	add(c.Automates > 0, "Flies %g t of dry ship mass without a crew. The designer adds as many as the ship needs.", c.Automates/1000)
	add(c.Survey > 0, "Survey %g points a day.", c.Survey)
	add(c.Colonists > 0, "Colonists %d, who can found a colony.", c.Colonists)
	add(c.Terraforms, "Deploys the ship on an empty world as an atmospheric processor that needs no people, or gives a colony one at once.")
	add(c.Passengers > 0, "Passengers %d, between colonies only.", c.Passengers)
	add(c.Cryo, "They sleep and use no supplies.")
	add(c.Relay, "Keeps its system in contact with the capital, also through other relays.")
	add(c.Sail, "Halves the propellant for leaving or reaching a body with a propulsion laser of ours.")
	add(c.WarpSpeed > 0, "Warp %g ly/day.", c.WarpSpeed)
	add(c.WarpFuel > 0, "Warp fuel %g t.", c.WarpFuel)
	add(c.Attack > 0, "Firepower %g, range %s km.", c.Attack, formatNumber(c.Range/1000))
	add(c.Salvos > 0, "Missiles for %d hours of fire, restocked at a munitions factory. Better sublight drives make them hit more often.", c.Salvos)
	add(c.HP > 0, "Hull %g points.", c.HP)
	add(c.Intercept > 0, "Stops %g damage of missiles an hour at the body it orbits; all together at most 80%% of them. No help against projectiles and beams.", c.Intercept)
	add(c.Jamming > 0, "Makes %g%% of the enemy's shots and missiles miss at the body it orbits; each further suite takes its share of what is left, down to half.", 100*c.Jamming)
	add(c.Troops > 0, "Room for %g soldiers: a marine battalion, or a part of an army if there are 1,000 such bays.", c.Troops)
	add(c.Cargo > 0, "Holds %g t of trade goods. Their mass slows the ship.", c.Cargo)
	add(c.Tow, "Tows another ship, or an asteroid or comet out of its belt.")
	add(c.Build > 0, "Builds ships and habitats at the body it orbits or in its belt, with %g industry points a day and a queue of its own (F7). Repairs ships there by 10%% a day.", c.Build)
	add(c.Repair > 0, "Repairs %g%% of the ship's hull points a day, anywhere; more of them do not add up.", 100*c.Repair)
	add(c.Replicate > 0, "At an asteroid or comet belt, copies its ship from the belt's rocks with %g industry points a day; the ship needs enough automation modules.", c.Replicate)
	add(c.Scoop > 0, "Collects %g t of propellant and as much helium-3 a day at a gas or ice giant into the ship's own tanks.", c.Scoop)
	add(c.Refuels, "Fills the tanks of other ships at the same body from the ship's own, which keep 10%% of each fuel. One is enough.")
	add(c.Power > 0, "Uses %g kW.", c.Power/1000)
	add(c.Reactor > 0, "Makes %g kW anywhere.", c.Reactor/1000)
	add(c.Solar > 0, "Makes %g kW at 1 AU from a Sun-like star, less farther out (with the square of the distance).", c.Solar/1000)
	return strings.Join(ls, "\n")
}

// moduleStep is how many modules a click on - or + changes: 10 with Shift, 100
// with Ctrl.
func moduleStep() int {
	if ebiten.IsKeyPressed(ebiten.KeyControl) {
		return 100
	}
	if ebiten.IsKeyPressed(ebiten.KeyShift) {
		return 10
	}
	return 1
}

// design opens the class designer on class c. Hulls and automation modules
// follow the rest of the design, unless c has another number of them than it
// needs.
func (s *fleetsScreen) design(c sim.ShipClass) {
	fit := sim.ShipClass{Parts: slices.Clone(c.Parts)}
	s.g.world.FitStructure(&fit, true, true)
	byHand := func(t sim.ComponentType) bool { return c.Count(t) > 0 && c.Count(t) != fit.Count(t) }
	s.draft, s.hullsByHand, s.automationByHand = &c, byHand(sim.CompHull), byHand(sim.CompAutomation)
	s.g.world.FitStructure(s.draft, !s.hullsByHand, !s.automationByHand)
}

// setModule gives the draft n modules of type t. The hulls and automation
// modules follow, unless the player set them by hand; setting them to 0
// hands them back to the designer.
func (s *fleetsScreen) setModule(t sim.ComponentType, n int) {
	switch t {
	case sim.CompHull:
		s.hullsByHand = n > 0
	case sim.CompAutomation:
		s.automationByHand = n > 0 && s.draft.Count(t) > 0
	}
	s.draft.Set(t, n)
	s.g.world.FitStructure(s.draft, !s.hullsByHand, !s.automationByHand)
}

// optimize gives the draft the number of modules of type t that the rest of it
// needs. Hulls and automation modules follow the design again after that.
func (s *fleetsScreen) optimize(t sim.ComponentType) {
	switch t {
	case sim.CompHull:
		s.hullsByHand = false
	case sim.CompAutomation:
		s.automationByHand = false
	}
	s.g.world.Optimize(s.draft, t, !s.hullsByHand, !s.automationByHand)
}

// classLines describes a class's derived numbers for the designer, with the
// drive bonuses known in w.
func classLines(w *sim.World, c *sim.ShipClass) []string {
	base := c.Stats()
	st := w.DriveStats(&base)
	ls := []string{
		fmt.Sprintf("Dry mass    %.0f t", st.DryMass/1000),
		fmt.Sprintf("Hulls       %d of %d needed", c.Count(sim.CompHull), w.HullsNeeded(c)),
		fmt.Sprintf("Delta-v     %.1f km/s", st.DeltaV(st.Propellant, 0)/1e3),
		fmt.Sprintf("Accel.      %.2f m/s² full", st.Acceleration(st.Propellant, 0)),
	}
	add := func(ok bool, format string, v ...any) {
		if ok {
			ls = append(ls, fmt.Sprintf(format, v...))
		}
	}
	replaced := 0 // crew the modules would need without automation
	for _, p := range c.Parts {
		replaced += sim.ShipComponents[p.Component].Crew * p.Count
	}
	add(!st.Automated, "Crew        %d (berths %d)", st.Crew, st.Berths)
	add(st.Automated, "Crew        0, automation replaces %d", replaced)
	add(st.Automated && st.Berths > 0, "  %d berths unused", st.Berths)
	add(st.Colonists > 0, "Colonists   up to %d", st.Colonists)
	add(st.Passengers > 0, "Passengers  up to %d", st.Passengers)
	add(st.Troops > 0, "Soldiers    up to %.0f", st.Troops)
	switch n := st.AwakeAboard(); {
	case st.Eaters() > 0:
		add(true, "Supplies    %.0f days for %d awake", st.SupplyDays(), n)
		add(st.Recycles > 0, "  Recycling feeds %d of them", st.Recycles)
	case n > 0:
		add(true, "Supplies    unused, recycling feeds all %d awake", n)
	default:
		add(st.Supplies > 0, "Supplies    unused, nobody aboard is awake")
	}
	asleep := st.Asleep + int64(st.TroopsAsleep)
	add(asleep > 0, "  %d in cryo use none", asleep)
	add(st.Cargo > 0, "Cargo       %s t", formatNumber(st.Cargo))
	add(st.Cargo > 0, "  Delta-v loaded %.1f km/s", st.DeltaV(st.Propellant, 1000*st.Cargo)/1e3)
	add(st.Survey > 0, "Survey      %g points a day", st.Survey)
	add(st.Attack > 0, "Firepower   %.0f", st.Attack)
	add(st.Attack > 0, "Reach       %s km", formatNumber(st.Reach()/1000))
	add(st.HP > 0, "Hull        %.0f points", st.HP)
	add(st.Intercept > 0, "Interception %g missile damage an hour", st.Intercept)
	add(st.Jamming > 0, "Jamming     %.0f%% of enemy fire", 100*min(st.Jamming, 0.5))
	add(st.Build > 0, "Builds      %g points a day", st.Build)
	add(st.Repair > 0, "Self-repair %g%% a day", 100*st.Repair)
	add(st.Replicate > 0, "Copies itself with %g points a day", st.Replicate)
	add(st.Scoop > 0, "Scoops      %g t/day of each fuel at a giant", st.Scoop)
	add(st.Refuels, "Refuels other ships")
	if use, nuclear, solar := w.Power(&base); use+nuclear+solar > 0 {
		ls = append(ls, fmt.Sprintf("Power       %.0f of %.0f kW", use/1e3, (nuclear+solar)/1e3))
	}
	add(st.WarpSpeed > 0, "Warp        %.2f ly/day", st.WarpSpeed)
	add(st.WarpFuel > 0, "Warp fuel   %.0f t", st.WarpFuel)
	return append(ls, "Price       "+formatNumber(st.Points)+" industry points")
}
