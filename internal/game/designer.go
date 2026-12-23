package game

import (
	"fmt"
	"slices"
	"strings"

	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

// designShares are the column widths of the class designer, as shares.
var designShares = []float64{0.3, 0.36, 0.34}

// designItems lays out the class designer that replaces the fleets screen
// while s.draft is set: classes to start from and suggestions, components
// with counts, and the draft's derived numbers.
func (s *fleetsScreen) designItems() []item {
	g, p, w := s.g, &s.g.p, s.g.world
	area := g.frame.main.Inset(p.Pad())
	rowH := p.RowHeight() + 2*g.scale
	var its []item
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
		retire := "Retire"
		if cl.Retired {
			retire = "Restore"
		}
		its = append(its,
			item{r: ui.Rect{X: r.X, Y: r.Y, W: r.W - bw - p.Pad()/2, H: r.H}, text: name, dim: cl.Retired,
				do: func() { *d = sim.ShipClass{Name: name + " variant", Parts: parts} }, tip: "Start a new design from a copy of it."},
			item{r: ui.Rect{X: r.X + r.W - bw, Y: r.Y, W: bw, H: r.H}, text: retire,
				cmd: sim.RetireClass{Class: i, Retired: !cl.Retired}, tip: retireTip(cl.Retired)})
	}
	next := (w.DesignAuto + 1) % 3
	its = append(its, item{r: row(), text: "Design automation: " + w.DesignAuto.String(), cmd: sim.SetDesignMode{Mode: next}, tip: designAutoTip})
	if sg := w.SuggestedClasses(); w.DesignAuto != sim.Manual && len(sg) > 0 {
		label("Suggested upgrades")
		for _, c := range sg {
			its = append(its, item{r: row(), text: c.Name, do: func() { *d = c }, tip: "Start from this suggestion."})
		}
	}

	// Column 2: components.
	setCol(1)
	label("Components")
	for t := range sim.NumComponents {
		if !w.ComponentAvailable(t) {
			continue
		}
		n := 0
		if i := slices.IndexFunc(d.Parts, func(p sim.Part) bool { return p.Component == t }); i >= 0 {
			n = d.Parts[i].Count
		}
		r := row()
		bw := r.H * 1.4
		its = append(its,
			item{r: ui.Rect{X: r.X, Y: r.Y, W: r.W - 2*bw, H: r.H}, text: fmt.Sprintf("%d  %s", n, sim.ShipComponents[t].Name), dim: n == 0,
				tip: componentTip(&sim.ShipComponents[t])},
			item{r: ui.Rect{X: r.X + r.W - 2*bw, Y: r.Y, W: bw, H: r.H}, text: "-", do: func() { setPart(d, t, n-1) }},
			item{r: ui.Rect{X: r.X + r.W - bw, Y: r.Y, W: bw, H: r.H}, text: "+", do: func() { setPart(d, t, n+1) }})
	}

	// Column 3: name, numbers, save.
	setCol(2)
	if s.naming {
		its = append(its, item{r: row(), text: d.Name, box: &s.naming})
	} else {
		its = append(its, item{r: row(), text: "Name: " + d.Name, do: func() { s.naming = true }, tip: "Click to rename."})
	}
	for _, l := range classLines(g.world, d) {
		text(l)
		for prefix, tip := range classLineTips {
			if strings.HasPrefix(l, prefix) {
				its[len(its)-1].tip = tip
			}
		}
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
	return its
}

// Tooltips of the class designer.
const designAutoTip = "Suggests a \"Mk N\" of each class with every component swapped for the best known one in its line.\nManual: none. Advised: listed here. Automatic: added as classes monthly."

// classLineTips explains the designer's numbers, by line prefix.
var classLineTips = map[string]string{
	"Hull frames": "One frame carries 125 t of other components, more with kilometer-scale trusses. Colony modules and bulk tanks carry themselves.",
	"Delta-v":     "Total speed change the propellant allows: full with an empty hold, loaded with a full one. A trip may use half of it.",
	"Accel.":      "Acceleration with full tanks and an empty hold; sets trip times.",
	"Supplies":    "Days the crew and a full load of colonists or passengers can go before restocking at a spaceport. People in cryo modules use none.",
	"Warp":        "Light-years a day between systems, burning helium-3 warp fuel.",
	"Power":       "Kilowatts the components use, and what reactors (anywhere) and solar arrays (at 1 AU from a Sun-like star) make. Farther out, solar arrays make less, and instruments, skimmers, refineries and weapons slow down.",
	"Build":       "With one shipyard, before construction technologies. n shipyards on one ship build it √n times as fast.",
}

func retireTip(retired bool) string {
	if retired {
		return "Show it in build lists again."
	}
	return "Hide it from build lists. Ships of the class keep flying."
}

// componentTip lists what a ship component adds to a ship.
func componentTip(c *sim.Component) string {
	var ls []string
	add := func(ok bool, format string, args ...any) {
		if ok {
			ls = append(ls, fmt.Sprintf(format, args...))
		}
	}
	add(true, "Mass %g t. Cost %s.", c.Mass/1000, costText(c.Cost))
	add(c.Thrust > 0, "Thrust %g kN, exhaust %g km/s.", c.Thrust/1000, c.ExhaustVelocity/1000)
	add(c.Propellant > 0, "Propellant %g t.", c.Propellant/1000)
	add(c.Crew > 0, "Crew %d.", c.Crew)
	add(c.Berths > 0, "Berths %d.", c.Berths)
	add(c.Supplies > 0, "Supplies %g crew-days.", c.Supplies)
	add(c.Automation, "Ship needs no crew.")
	add(c.Survey > 0, "Survey %g points a day.", c.Survey)
	add(c.Cargo > 0, "Cargo %g t.", c.Cargo/1000)
	add(c.Colonists > 0, "Colonists %d, who can found a colony.", c.Colonists)
	add(c.Passengers > 0, "Passengers %d, between colonies only.", c.Passengers)
	add(c.Cryo, "They sleep and use no supplies.")
	add(c.Relay, "FTL communication.")
	add(c.Sail, "Halves the propellant for leaving or reaching a body with a laser sail station of ours.")
	add(c.WarpSpeed > 0, "Warp %g ly/day.", c.WarpSpeed)
	add(c.WarpFuel > 0, "Warp fuel %g t.", c.WarpFuel)
	add(c.Attack > 0, "Firepower %g.", c.Attack)
	add(c.HP > 0, "Hull %g points.", c.HP)
	add(c.Jamming > 0, "Cuts the damage enemy fleets deal at the body it orbits by %g%%; each further suite cuts what is left, down to half.", 100*c.Jamming)
	add(c.Troops > 0, "Troops %g.", c.Troops)
	add(c.Tow, "Can tow another ship, and asteroids once asteroid capture is known.")
	add(c.Yards > 0, "Works as %g construction yards for a colony of ours the ship orbits.", c.Yards)
	add(c.Repair > 0, "Repairs %g%% of the ship's hull points a day, anywhere; more of them do not add up.", 100*c.Repair)
	add(c.Replicate > 0, "At an asteroid or comet belt, copies its ship from the belt's rocks as fast as %g shipyards; the ship needs an autonomous probe core.", c.Replicate)
	add(c.SelfCarried, "Needs no hull frames to carry it.")
	add(c.Skim > 0, "Skims %g t of helium-3 a day from a giant at access 1, into the warp fuel tanks first, then the hold; with a cargo bay the ship skims on its own.", c.Skim)
	add(c.Power > 0, "Uses %g kW.", c.Power/1000)
	add(c.Reactor > 0, "Makes %g kW anywhere.", c.Reactor/1000)
	add(c.Solar > 0, "Makes %g kW at 1 AU from a Sun-like star, less farther out (with the square of the distance).", c.Solar/1000)
	add(c.Refine > 0, "Refines %g t of propellant a day from a giant's volatiles at access 1, into the propellant tanks first, then the hold.", c.Refine)
	return strings.Join(ls, "\n")
}

// setPart sets the count of component t in class d, removing it at 0.
func setPart(d *sim.ShipClass, t sim.ComponentType, n int) {
	i := slices.IndexFunc(d.Parts, func(p sim.Part) bool { return p.Component == t })
	switch {
	case n <= 0 && i >= 0:
		d.Parts = slices.Delete(d.Parts, i, i+1)
	case n > 0 && i >= 0:
		d.Parts[i].Count = n
	case n > 0:
		d.Parts = append(d.Parts, sim.Part{Component: t, Count: n})
	}
}

// classLines describes a class's derived numbers for the designer, with the
// drive bonuses known in w.
func classLines(w *sim.World, c *sim.ShipClass) []string {
	base := c.Stats()
	st := w.DriveStats(&base)
	ls := []string{
		fmt.Sprintf("Dry mass    %.0f t", st.DryMass/1000),
		fmt.Sprintf("Hull frames %d of %d needed", c.Frames(), w.FramesNeeded(c)),
		fmt.Sprintf("Delta-v     %.1f km/s full, %.1f km/s loaded", st.DeltaV(st.Propellant, 0)/1e3, st.DeltaV(st.Propellant, st.Cargo)/1e3),
		fmt.Sprintf("Accel.      %.2f m/s² full", st.Acceleration(st.Propellant, 0)),
	}
	if st.Automated {
		ls = append(ls, "Automated, no crew")
	} else {
		ls = append(ls, fmt.Sprintf("Crew        %d (berths %d)", st.Crew, st.Berths))
	}
	if st.Eaters() > 0 {
		ls = append(ls, fmt.Sprintf("Supplies    %.0f days", st.SupplyDays()))
	}
	add := func(ok bool, format string, v any) {
		if ok {
			ls = append(ls, fmt.Sprintf(format, v))
		}
	}
	add(st.Cargo > 0, "Cargo       %.0f t", st.Cargo/1000)
	add(st.Colonists > 0, "Colonists   %d", st.Colonists)
	add(st.Passengers > 0, "Passengers  %d", st.Passengers)
	add(st.Survey > 0, "Survey      %g points a day", st.Survey)
	add(st.Attack > 0, "Firepower   %.0f", st.Attack)
	add(st.HP > 0, "Hull        %.0f points", st.HP)
	add(st.Jamming > 0, "Jamming     %.0f%% of enemy damage", 100*min(st.Jamming, 0.5))
	add(st.Yards > 0, "Builds as   %g construction yards", st.Yards)
	add(st.Repair > 0, "Self-repair %g%% a day", 100*st.Repair)
	add(st.Replicate > 0, "Copies itself as %g shipyards", st.Replicate)
	add(st.Troops > 0, "Troops      %.0f", st.Troops)
	add(st.Skim > 0, "Skimming    %g t/day at access 1", st.Skim)
	add(st.Refine > 0, "Refining    %g t/day at access 1", st.Refine)
	if st.PowerUse > 0 || st.Reactor > 0 || st.Solar > 0 {
		ls = append(ls, fmt.Sprintf("Power       %.0f of %.0f kW", st.PowerUse/1e3, (st.Reactor+st.Solar)/1e3))
	}
	add(st.WarpSpeed > 0, "Warp        %.2f ly/day", st.WarpSpeed)
	add(st.WarpFuel > 0, "Warp fuel   %.0f t", st.WarpFuel)
	head := "Cost"
	for r, t := range st.Cost {
		if t > 0 {
			ls = append(ls, fmt.Sprintf("%-11s %.0f t %s", head, t, icon(sim.Resource(r))))
			head = ""
		}
	}
	ls = append(ls, "Build time  "+formatBuildTime(st.Work))
	return ls
}
