package game

import (
	"fmt"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

// automationScreen (F9) gathers every automation mode and pending proposal.
// Policies stay on the screens named in each row.
type automationScreen struct {
	g      *Game
	scroll float64 // rows scrolled in the colony list
}

func (s *automationScreen) items() (its []item, top float64) {
	g, p, w := s.g, &s.g.p, s.g.world
	area := g.frame.main.Inset(p.Pad())
	rowH := p.RowHeight() + 2*g.scale
	cols := ui.HSplit(area, 2)
	col, y := cols[0], area.Y
	row := func() ui.Rect {
		r := ui.Rect{X: col.X, Y: y, W: col.W - p.Pad(), H: p.RowHeight()}
		y += rowH
		return r
	}
	label := func(t string) { its = append(its, item{r: row(), text: t}) }
	button := func(t string, c sim.Command, tip ...string) {
		its = append(its, item{r: row(), text: t, cmd: c, tip: strings.Join(tip, "")})
	}
	next := func(m sim.AutoMode) sim.AutoMode { return (m + 1) % 3 }
	accept := func(n int, what string, c sim.Command) {
		if n > 0 {
			button(fmt.Sprintf("  Accept %d %s", n, what), c)
		}
	}

	label("Empire-wide (click to change the mode)")
	button("Research focus (F5): "+w.Research.Auto.String(), sim.SetResearchMode{Mode: next(w.Research.Auto)}, researchModeTip)
	if f, ok := w.ProposedFocus(); ok {
		button("  Accept: "+focusName(f), sim.AcceptResearchProposal{}, proposalTip(f))
	}
	if w.Politics.Active() {
		pa := &w.Politics.Auto
		button("Politics (F6): "+pa.Mode.String(), sim.SetPoliticsMode{Mode: next(pa.Mode)}, politicsAutoTip)
		if pa.Proposal != nil {
			button("  Accept: "+pa.Proposal.String(), sim.AcceptPoliticsProposal{})
		}
	}
	button("Ship design (F7 designer): "+w.DesignAuto.String(), sim.SetDesignMode{Mode: next(w.DesignAuto)}, designAutoTip)
	button("Survey ships (F7): "+w.SurveyAuto.Mode.String(), sim.SetSurveyMode{Mode: next(w.SurveyAuto.Mode)}, surveyAutoTip)
	accept(len(w.SurveyAuto.Proposals), "survey trips", sim.AcceptSurveyProposals{})
	button("Defense (F7): "+w.DefenseAuto.Mode.String(), sim.SetDefenseMode{Mode: next(w.DefenseAuto.Mode)}, defenseAutoTip)
	accept(len(w.DefenseAuto.Proposals), "defense trips", sim.AcceptDefenseProposals{})
	button("Comet towing (F7): "+w.TowingAuto.Mode.String(), sim.SetTowingMode{Mode: next(w.TowingAuto.Mode)}, towingAutoTip)
	accept(len(w.TowingAuto.Proposals), "towing trips", sim.AcceptTowingProposals{})
	button("Resettlement (F7): "+w.Resettlement.Mode.String(), sim.SetResettlementMode{Mode: next(w.Resettlement.Mode)}, resettleAutoTip)
	accept(len(w.Resettlement.Proposals), "resettlement trips", sim.AcceptResettlement{})

	col, y = cols[1], area.Y
	label("Construction per colony (job allocation on F4)")
	var own []*sim.Colony
	for i := range w.Colonies {
		if c, _ := w.KnownColony(&w.Colonies[i]); c.Owner == 0 {
			own = append(own, c)
		}
	}
	if len(own) == 0 {
		return its, 0
	}
	all := next(own[0].Construction)
	its = append(its, item{r: row(), text: "Set all colonies to " + all.String(), do: func() {
		for _, c := range own {
			_ = w.Apply(sim.SetConstructionMode{Colony: c.ID, Mode: all})
		}
	}})
	from := len(its)
	for _, c := range own {
		r := row()
		bw := r.H * 3.2
		id := c.ID
		its = append(its,
			item{r: ui.Rect{X: r.X, Y: r.Y, W: r.W - 2*bw - p.Pad(), H: r.H}, text: c.Name + ": " + c.Construction.String(),
				cmd: sim.SetConstructionMode{Colony: c.ID, Mode: next(c.Construction)}, tip: constructionTip},
			item{r: ui.Rect{X: r.X + r.W - 2*bw, Y: r.Y, W: bw, H: r.H}, text: "Body", tip: "Select the colony's body",
				do: func() { g.selectColony(id) }},
			item{r: ui.Rect{X: r.X + r.W - bw, Y: r.Y, W: bw, H: r.H}, text: "Economy", tip: "Open the colony on F4",
				do: func() { g.selectColony(id); g.current = navEconomy }})
		for i, q := range c.Proposals {
			button("  Accept "+q.Type.String(), sim.AcceptProposal{Colony: c.ID, Index: i})
		}
	}
	var rows []item
	rows, top = scrollRows(its[from:], s.scroll, area.Y+area.H, rowH)
	return append(its[:from], rows...), top
}

func (s *automationScreen) Update() error {
	its, top := s.items()
	s.scroll = max(0, top-s.g.in.Wheel)
	s.g.updateItems(its)
	return nil
}

func (s *automationScreen) Draw(dst *ebiten.Image) {
	its, _ := s.items()
	s.g.drawItems(dst, its)
}

// eventsScreen (F10) is the full event history as a table: newest first,
// sortable, filtered by any text (a kind's severity, "auto", a colony's name).
type eventsScreen struct {
	g      *Game
	table  ui.TableView
	rows   ui.Table // built in Update when events were added
	n      int      // events in rows
	clicks clicks
}

// eventTable returns the events as table rows, newest first.
func eventTable(evs []sim.Event) ui.Table {
	t := ui.Table{Columns: []string{"Date", "Level", "Event"}, Widths: []float64{1.4, 0.8, 7},
		Tips: []string{"", "urgent, notable or routine; the filter matches it too.", "(auto): done by automation."}}
	for i := len(evs) - 1; i >= 0; i-- {
		e := evs[i]
		d := e.Time.Date()
		text := e.Text
		if e.Auto {
			text += " (auto)"
		}
		t.Rows = append(t.Rows, []string{fmt.Sprintf("Y%04d M%02d D%02d", d.Year, d.Month, d.Day), e.Kind.Severity().String(), text})
	}
	return t
}

func (s *eventsScreen) area() ui.Rect { return s.g.frame.main.Inset(2 * s.g.p.Pad()) }

func (s *eventsScreen) Update() error {
	g := s.g
	if n := len(g.world.Events); n != s.n || s.rows.Columns == nil {
		s.rows, s.n = eventTable(g.world.Events), n
	}
	s.table.Update(&g.p, s.area(), &s.rows, g.in, g.keys)
	g.typing = g.typing || s.table.Focused
	if tip := g.p.Tip(s.area(), &s.rows, &s.table, g.in.X, g.in.Y); tip != "" {
		g.itemTip = tip
	}
	if i := g.clickedRow(s.area(), &s.rows, &s.table); i >= 0 {
		if c := g.world.Events[s.n-1-i].Colony; c >= 0 && int(c) < len(g.world.Colonies) {
			g.pickColony(&s.clicks, c)
		}
	}
	return nil
}

func (s *eventsScreen) Draw(dst *ebiten.Image) {
	// ponytail: the table filters and sorts every frame; cache the view if
	// long games make F10 slow.
	s.g.p.Table(dst, s.area(), s.rows, &s.table)
}
