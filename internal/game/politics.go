package game

import (
	"fmt"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

// politicsScreen (F6) shows the government, factions and colony stability,
// and offers the government's actions.
type politicsScreen struct{ g *Game }

func (s *politicsScreen) items() []item {
	g, p, w := s.g, &s.g.p, s.g.world
	pol := &w.Politics
	if !pol.Active() {
		return nil
	}
	area := g.frame.main.Inset(p.Pad())
	rowH := p.RowHeight() + 2*g.scale
	var its []item
	var col ui.Rect
	y := 0.0
	shares := []float64{0.34, 0.42, 0.24}
	setCol := func(i int) {
		x := area.X
		for _, sh := range shares[:i] {
			x += sh * area.W
		}
		col = ui.Rect{X: x, Y: area.Y, W: shares[i]*area.W - p.Pad(), H: area.H}
		y = col.Y
	}
	row := func() ui.Rect { r := ui.Rect{X: col.X, Y: y, W: col.W, H: p.RowHeight()}; y += rowH; return r }
	head := func(t string) { its = append(its, item{r: row(), text: t}) }
	text := func(t string) { its = append(its, item{r: row(), text: t, dim: true}) }
	button := func(t string, cmd sim.Command) { its = append(its, item{r: row(), text: t, cmd: cmd}) }

	// Column 1: government.
	setCol(0)
	gov := &pol.Government
	head("Government")
	text(fmt.Sprintf("%s, led by %s", title(gov.Form.String()), gov.Leader.Name))
	var traits []string
	for _, t := range gov.Leader.Traits {
		traits = append(traits, t.String())
	}
	text("Traits: " + strings.Join(traits, ", "))
	text(fmt.Sprintf("Coalition loyalty %.0f", gov.Support))
	if c := w.CoupChance(); c > 0 {
		text(fmt.Sprintf("Coup risk %.1f%% a month", 100*c))
	}
	if gov.Progress > 0 {
		text(fmt.Sprintf("Reform toward %v: %.0f%%", gov.Reform, gov.Progress))
	}
	if gov.Fatigue > 0 {
		text(fmt.Sprintf("Recent changes: next one %.0f%% as effective", 100/(1+gov.Fatigue)))
	}
	head("Appoint a leader (coalition loses loyalty)")
	for i, l := range pol.Candidates {
		var ts []string
		for _, t := range l.Traits {
			ts = append(ts, t.String())
		}
		button(fmt.Sprintf("%s (%s)", l.Name, strings.Join(ts, ", ")), sim.ReplaceLeader{Candidate: i})
	}
	head("Push a reform (losers lose loyalty)")
	for f := range sim.NumGovForms {
		if f != gov.Form {
			button(fmt.Sprintf("Toward %v", f), sim.Reform{Form: f})
		}
	}
	next := (pol.Auto.Mode + 1) % 3
	button("Politics automation: "+pol.Auto.Mode.String(), sim.SetPoliticsMode{Mode: next})
	if pol.Auto.Proposal != nil {
		button("Accept: "+pol.Auto.Proposal.String(), sim.AcceptPoliticsProposal{})
	}
	head("Policies")
	for id := range sim.NumPolicies {
		if !w.PolicyAvailable(id) {
			continue
		}
		on := w.Policies[id]
		state := "off"
		if on {
			state = "on"
		}
		button(fmt.Sprintf("%s: %s", title(id.String()), state), sim.SetPolicy{Policy: id, On: !on})
	}

	// Column 2: factions.
	setCol(1)
	head("Factions (size, power, satisfaction, loyalty)")
	for _, f := range pol.Factions {
		mark := ""
		if pol.InCoalition(f.Kind) {
			mark = "  [coalition]"
		}
		if f.Suppressed > w.Time {
			mark += "  [suppressed]"
		}
		if f.Fatigue > 0 {
			mark += fmt.Sprintf("  [tired: %.0f%%]", 100/(1+f.Fatigue))
		}
		text(fmt.Sprintf("%s  %.0f%%  %.0f%%  sat %.0f  loyal %.0f%s", title(f.Kind.String()),
			100*f.Size, 100*f.Power, f.Satisfaction, f.Loyalty, mark))
		r := row()
		bw := r.W / 3
		k := f.Kind
		for i, b := range []struct {
			t   string
			cmd sim.Command
		}{
			{"Please", sim.Propaganda{Faction: k, Up: true}},
			{"Smear", sim.Propaganda{Faction: k}},
			{"Suppress", sim.Suppress{Faction: k}},
		} {
			its = append(its, item{r: ui.Rect{X: r.X + float64(i)*bw, Y: r.Y, W: bw - p.Pad()/2, H: r.H}, text: b.t, cmd: b.cmd})
		}
	}

	// Column 3: colony stability.
	setCol(2)
	head("Stability")
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if c.Owner != 0 {
			text(c.Name + ": seceded")
			continue
		}
		its = append(its, item{r: row(), text: fmt.Sprintf("%s: %.0f, %v", c.Name, c.Stability, c.Unrest)})
		for _, part := range w.StabilityBreakdown(c) {
			text(fmt.Sprintf("  %+.0f %s", part.Value, part.Name))
		}
	}
	return its
}

func title(s string) string { return strings.ToUpper(s[:1]) + s[1:] }

func (s *politicsScreen) Update() error {
	s.g.updateItems(s.items())
	return nil
}

func (s *politicsScreen) Draw(dst *ebiten.Image) { s.g.drawItems(dst, s.items()) }

// lossScreen shows the end summary.
type lossScreen struct{ g *Game }

func (s *lossScreen) lines() []string {
	l := s.g.world.Lost
	return []string{
		"The polity is gone",
		"It ended because " + l.Cause + ".",
		fmt.Sprintf("Years survived: %.1f", l.Years),
		"Peak population: " + formatPeople(l.PeakPopulation),
		fmt.Sprintf("Technologies found: %d", l.Technologies),
		fmt.Sprintf("Star systems reached: %d", l.Systems),
	}
}

func (s *lossScreen) rows() []ui.Rect { return s.g.column(520*s.g.scale, len(s.lines())+1) }

func (s *lossScreen) Update() error {
	rs := s.rows()
	if s.g.in.Clicked(rs[len(rs)-1]) {
		s.g.world, s.g.overlay = nil, s.g.mainMenu()
	}
	return nil
}

func (s *lossScreen) Draw(dst *ebiten.Image) {
	p, in := &s.g.p, s.g.in
	rs := s.rows()
	last := rs[len(rs)-1]
	p.Panel(dst, ui.Rect{X: rs[0].X, Y: rs[0].Y, W: rs[0].W, H: last.Y + last.H - rs[0].Y}.Inset(-2*p.Pad()))
	for i, l := range s.lines() {
		clr := colorText
		if i == 0 {
			clr = ui.ColorUrgent
		}
		p.Label(dst, l, rs[i].X, rs[i].Y, clr)
	}
	p.Button(dst, last, "Main menu", last.Contains(in.X, in.Y), false)
}
