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
type politicsScreen struct {
	g      *Game
	scroll float64 // rows scrolled in the policy list
}

// items lays out the screen. top is the policy list's scroll, clamped to it.
func (s *politicsScreen) items() (its []item, top float64) {
	g, p, w := s.g, &s.g.p, s.g.world
	pol := &w.Politics
	if !pol.Active() {
		return nil, 0
	}
	area := g.frame.main.Inset(p.Pad())
	rowH := p.RowHeight() + 2*g.scale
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
	note := func(t, tip string) { its = append(its, item{r: row(), text: t, dim: true, tip: tip}) }
	button := func(t string, cmd sim.Command, tip string) {
		its = append(its, item{r: row(), text: t, cmd: cmd, tip: tip})
	}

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
	note(fmt.Sprintf("Coalition loyalty %.0f", gov.Support), "The coalition factions' loyalty, weighted by power. Below 25, most forms replace the leader.")
	if c := w.CoupChance(); c > 0 {
		note(fmt.Sprintf("Coup risk %.1f%% a month", 100*c), "Military loyalty below 35, scaled by its power; up to double while a reform runs.")
	}
	if a := w.IdleAnger(); a > 0 {
		note(fmt.Sprintf("Idle workers %.0f%%: labor target −%.0f", 100*w.Idle(), a), "Workers no facility needs, over all our colonies. Above 25%, labor's target falls by 0.4 per 1%.")
	}
	if gov.Progress > 0 {
		note(fmt.Sprintf("Reform toward %v: %.0f%%", gov.Reform, gov.Progress), "At 100% the government changes form.")
	}
	if gov.Fatigue > 0 {
		note(fmt.Sprintf("Recent changes: next one %.0f%% as effective", 100/(1+gov.Fatigue)), "Reforms and leader changes tire the government; it recovers over months.")
	}
	head("Appoint a leader (coalition loses loyalty)")
	for i, l := range pol.Candidates {
		var ts []string
		for _, t := range l.Traits {
			ts = append(ts, t.String())
		}
		button(fmt.Sprintf("%s (%s)", l.Name, strings.Join(ts, ", ")), sim.ReplaceLeader{Candidate: i}, leaderTip(w, l.Traits, gov.Fatigue))
	}
	head("Push a reform (losers lose loyalty)")
	for f := range sim.NumGovForms {
		if f != gov.Form {
			button(fmt.Sprintf("Toward %v", f), sim.Reform{Form: f}, reformTip(pol.ReformLosers(f), w.ReformStep(), gov.Fatigue, w.FatigueDecay()))
		}
	}
	next := (pol.Auto.Mode + 1) % 3
	button("Politics automation: "+pol.Auto.Mode.String(), sim.SetPoliticsMode{Mode: next}, politicsAutoTip)
	if pol.Auto.Proposal != nil {
		button("Accept: "+pol.Auto.Proposal.String(), sim.AcceptPoliticsProposal{}, "Same as Please on that faction.")
	}

	// Column 2: factions, then policies in the space left.
	setCol(1)
	its = append(its, item{r: row(), text: "Factions (size, power, satisfaction, loyalty)", tip: factionsTip})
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
		note(fmt.Sprintf("%s  %.0f%%  %.0f%%  sat %.0f  loyal %.0f%s", title(f.Kind.String()),
			100*f.Size, 100*f.Power, f.Satisfaction, f.Loyalty, mark), factionsTip)
		r := row()
		bw := r.W / 3
		k := f.Kind
		fat := fatigueNote(f.Fatigue, w.FatigueDecay())
		for i, b := range []struct {
			t, tip string
			cmd    sim.Command
		}{
			{"Please", pleaseTip(w), sim.Propaganda{Faction: k, Up: true}},
			{"Smear", fmt.Sprintf("Satisfaction −%g ÷ (1 + fatigue). Loyalty −5 × (1 + fatigue).", w.PropagandaShift()), sim.Propaganda{Faction: k}},
			{"Suppress", "Power halved for 1 year. Satisfaction and loyalty −20 × (1 + fatigue).", sim.Suppress{Faction: k}},
		} {
			its = append(its, item{r: ui.Rect{X: r.X + float64(i)*bw, Y: r.Y, W: bw - p.Pad()/2, H: r.H}, text: b.t, cmd: b.cmd, tip: b.tip + "\n" + fat})
		}
	}
	head("Policies")
	from := len(its)
	for id := range sim.NumPolicies {
		if !w.PolicyAvailable(id) {
			continue
		}
		on := w.Policies[id]
		state := "off"
		if on {
			state = "on"
		}
		its = append(its, item{r: row(), text: fmt.Sprintf("%s: %s", title(id.String()), state), on: on,
			cmd: sim.SetPolicy{Policy: id, On: !on}, tip: policyTip(id)})
	}
	var rows []item
	rows, top = scrollRows(its[from:], s.scroll, col.Y+col.H, rowH)
	its = append(its[:from], rows...)

	// Column 3: colony stability.
	setCol(2)
	its = append(its, item{r: row(), text: "Stability", tip: stabilityTip})
	for i := range w.Colonies {
		c := &w.Colonies[i]
		if c.Owner != 0 {
			text(c.Name + ": seceded")
			continue
		}
		its = append(its, item{r: row(), text: fmt.Sprintf("%s: %.0f, %v", c.Name, c.Stability, c.Unrest), tip: stabilityTip})
		for _, part := range w.StabilityBreakdown(c) {
			text(fmt.Sprintf("  %+.0f %s", part.Value, part.Name))
		}
	}
	return its, top
}

// pleaseTip explains propaganda that pleases a faction.
func pleaseTip(w *sim.World) string {
	tip := fmt.Sprintf("Satisfaction +%g ÷ (1 + fatigue).", w.PropagandaShift())
	if a := w.FavoritismAnger(); a > 0 {
		tip += fmt.Sprintf(" Other factions: loyalty −%g × (1 + fatigue).", a)
	}
	return tip
}

// policyTip lists a policy's effects and what it does to the factions'
// satisfaction targets.
func policyTip(id sim.PolicyID) string {
	var lines, parts []string
	if e := policyEffects[id]; e != "" {
		lines = append(lines, e)
	}
	for k, v := range sim.Policies[id].Satisfaction {
		if v != 0 {
			parts = append(parts, fmt.Sprintf("%v %+.0f", sim.FactionKind(k), v))
		}
	}
	if len(parts) > 0 {
		lines = append(lines, "Satisfaction targets: "+strings.Join(parts, ", ")+".")
	}
	if ex := sim.Policies[id].Excludes; len(ex) > 0 {
		names := make([]string, len(ex))
		for i, p := range ex {
			names[i] = p.String()
		}
		lines = append(lines, "Turning it on switches off "+strings.Join(names, " and ")+".")
	}
	return strings.Join(lines, "\n")
}

// fatigueNote ends the tooltip of an action that adds fatigue, which falls
// by decay a month.
func fatigueNote(f, decay float64) string {
	return fmt.Sprintf("Adds 1 fatigue; now %.2f, falls 1/%.0f a month.", f, 1/decay)
}

// leaderTip lists what a candidate's traits add to faction satisfaction
// targets.
func leaderTip(w *sim.World, traits []sim.Trait, fatigue float64) string {
	var b strings.Builder
	for _, t := range traits {
		var parts []string
		for k, v := range w.TraitSatisfaction(t) {
			if v != 0 {
				parts = append(parts, fmt.Sprintf("%v %+.0f", sim.FactionKind(k), v))
			}
		}
		if len(parts) == 0 {
			parts = []string{"no effect"}
		}
		fmt.Fprintf(&b, "%v: %s", t, strings.Join(parts, ", "))
		if t == sim.Corrupt && w.CorruptionHurts() {
			b.WriteString("; stability −5 in every colony")
		}
		b.WriteString("\n")
	}
	return b.String() + "Coalition: loyalty −10 × (1 + fatigue).\n" + fatigueNote(fatigue, w.FatigueDecay())
}

// reformTip names the factions a reform angers. step is the progress of
// one push without fatigue.
func reformTip(losers []sim.FactionKind, step, fatigue, decay float64) string {
	names := "none"
	if len(losers) > 0 {
		ns := make([]string, len(losers))
		for i, k := range losers {
			ns[i] = k.String()
		}
		names = strings.Join(ns, ", ")
	}
	return fmt.Sprintf("Progress +%g%% ÷ (1 + fatigue); form changes at 100%%. New target resets progress. Raises coup risk.\n", step) +
		"Lose power, loyalty −5 × (1 + fatigue): " + names + ".\n" + fatigueNote(fatigue, decay)
}

// Tooltips of the politics screen.
const (
	factionsTip = "Size: share of the people. Power: share of political weight. Satisfaction: how well its wants are met. Loyalty follows satisfaction; below 50 its facilities lose output.\n" +
		"[tired]: actions on it work at that share."
	stabilityTip = "0 to 100, moving toward the sum below. Strikes below 50, riots below 35, insurgency below 20, secession below 10; output 90%, 75%, 50%, 30%."
)

const politicsAutoTip = "Manual: no actions. Advised: proposes one, accept below. Automatic: acts.\n" +
	"Any colony below 40 stability: pleases least satisfied faction. Else: pleases least loyal coalition faction below 40 loyalty.\n" +
	"Skips factions under 5% power or at 0.5+ fatigue."

// policyEffects says what each policy does apart from the factions'
// satisfaction, which policyTip adds; some do nothing else.
var policyEffects = [sim.NumPolicies]string{
	sim.PolicySafety:             "Dangerous technology accidents ×0.5; their bonuses ×0.5.",
	sim.PolicyPronatalism:        "Births ×1.5. Working share ×0.95.",
	sim.PolicyWombs:              "Fertility at least 0.5.",
	sim.PolicyPredictivePolicing: "Policing by defense installations ×2, up to the same limit.",
	sim.PolicyFiveYearPlans:      "Construction capacity +25%. Consumer goods output ×0.8.",
	sim.PolicyFederation:         "Colonies other than the capital: stability +5.",
	sim.PolicyHeritage:           "Decadence grows half as fast.",
	sim.PolicySurveillance:       "Policing limit ×2: up to +20 stability from defense installations. Coup chance ×0.5.",
	sim.PolicyBasicIncome:        "Consumer goods use +20%. Working share ×0.95.",
	sim.PolicyFrontierMyth:       "Colonies under 100 million people: births ×1.5.",
	sim.PolicySocialCredit:       "Every colony: stability +10.",
	sim.PolicyCharteredCompanies: "Mining and industry output +25% outside the capital.",
	sim.PolicyLiquidDemocracy:    "In a republic every faction's satisfaction target +5. Reforms progress ×2.",
	sim.PolicyLongevity:          "Deaths ×0.7. Births ×0.85.",
	sim.PolicySymbionts:          "Colonies on worlds with alien life: births ×1.25, farm output ×1.25.",
	sim.PolicyAgeless:            "Deaths ×0.25. Births ×0.5.",
	sim.PolicyNavy:               "Ship firepower ×1.25. Industry output ×0.95.",
	sim.PolicyDeterrence:         "Aliens declare war 75% less often while our ships have 1,000 firepower or more in all. Relations settle 5 lower.",
	sim.PolicyMobilization:       "Ship construction speed ×2, industry output ×1.25. Stability −15 everywhere; people get at most half the consumer goods they want. Ends with the last war.",
	sim.PolicySecureComms:        "Coup chance ×0.5.",
	sim.PolicyDataCommons:        "Research +10%.",
	sim.PolicyLedgers:            "A corrupt leader costs no stability or satisfaction.",
	sim.PolicyUploads:            "Deaths ×0.75. Working share ×1.1.",
	sim.PolicyMinisters:          "Leader traits have no effect.",
}

func title(s string) string { return strings.ToUpper(s[:1]) + s[1:] }

func (s *politicsScreen) Update() error {
	its, top := s.items()
	s.scroll = max(0, top-s.g.in.Wheel)
	s.g.updateItems(its)
	return nil
}

func (s *politicsScreen) Draw(dst *ebiten.Image) {
	its, _ := s.items()
	s.g.drawItems(dst, its)
}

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
