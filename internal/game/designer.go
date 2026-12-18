package game

import (
	"fmt"
	"slices"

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
				do: func() { *d = sim.ShipClass{Name: name + " variant", Parts: parts} }},
			item{r: ui.Rect{X: r.X + r.W - bw, Y: r.Y, W: bw, H: r.H}, text: retire,
				cmd: sim.RetireClass{Class: i, Retired: !cl.Retired}})
	}
	next := (w.DesignAuto + 1) % 3
	its = append(its, item{r: row(), text: "Design automation: " + w.DesignAuto.String(), cmd: sim.SetDesignMode{Mode: next}})
	if sg := w.SuggestedClasses(); w.DesignAuto != sim.Manual && len(sg) > 0 {
		label("Suggested upgrades")
		for _, c := range sg {
			its = append(its, item{r: row(), text: c.Name, do: func() { *d = c }})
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
			item{r: ui.Rect{X: r.X, Y: r.Y, W: r.W - 2*bw, H: r.H}, text: fmt.Sprintf("%d  %s", n, sim.ShipComponents[t].Name), dim: n == 0},
			item{r: ui.Rect{X: r.X + r.W - 2*bw, Y: r.Y, W: bw, H: r.H}, text: "-", do: func() { setPart(d, t, n-1) }},
			item{r: ui.Rect{X: r.X + r.W - bw, Y: r.Y, W: bw, H: r.H}, text: "+", do: func() { setPart(d, t, n+1) }})
	}

	// Column 3: name, numbers, save.
	setCol(2)
	if s.naming {
		its = append(its, item{r: row(), text: d.Name, box: &s.naming})
	} else {
		its = append(its, item{r: row(), text: "Name: " + d.Name, do: func() { s.naming = true }})
	}
	for _, l := range classLines(d) {
		text(l)
	}
	if err := w.ValidateClass(d); err != nil {
		text("Cannot save: " + err.Error())
	}
	its = append(its, item{r: row(), text: "Save class", do: func() {
		if err := g.world.Apply(sim.AddClass{Class: *d}); err != nil {
			g.notify(err.Error())
			return
		}
		s.draft, s.naming = nil, false
	}})
	its = append(its, item{r: row(), text: "Close designer", do: func() { s.draft, s.naming = nil, false }})
	return its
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

// classLines describes a class's derived numbers for the designer.
func classLines(c *sim.ShipClass) []string {
	st := c.Stats()
	ls := []string{
		fmt.Sprintf("Dry mass    %.0f t", st.DryMass/1000),
		fmt.Sprintf("Delta-v     %.1f km/s full, %.1f km/s loaded", st.DeltaV(st.Propellant, 0)/1e3, st.DeltaV(st.Propellant, st.Cargo)/1e3),
		fmt.Sprintf("Accel.      %.2f m/s² full", st.Acceleration(st.Propellant, 0)),
	}
	if st.Automated {
		ls = append(ls, "Automated, no crew")
	} else {
		ls = append(ls, fmt.Sprintf("Crew        %d (berths %d)", st.Crew, st.Berths))
		if st.Crew > 0 {
			ls = append(ls, fmt.Sprintf("Supplies    %.0f days", st.Supplies/float64(st.Crew)))
		}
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
	add(st.Troops > 0, "Troops      %.0f", st.Troops)
	add(st.WarpSpeed > 0, "Warp        %.2f ly/day", st.WarpSpeed)
	add(st.WarpFuel > 0, "Warp fuel   %.0f t", st.WarpFuel)
	head := "Cost"
	for r, t := range st.Cost {
		if t > 0 {
			ls = append(ls, fmt.Sprintf("%-11s %.0f t %v", head, t, sim.Resource(r)))
			head = ""
		}
	}
	ls = append(ls, fmt.Sprintf("Build work  %.0f points", st.Work))
	return ls
}
