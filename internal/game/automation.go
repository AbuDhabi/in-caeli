package game

import (
	"fmt"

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
	g, w := s.g, s.g.world
	cols := splitShares(g.frame.main.Inset(g.p.Pad()), []float64{0.4, 0.6}, g.p.Pad())
	next := func(m sim.AutoMode) sim.AutoMode { return (m + 1) % 3 }

	l := g.rowsIn(cols[0])
	l.head("Empire-wide", "Click to change the mode.")
	l.button("Research focus (F5): "+w.Research.Auto.String(), researchModeTip, sim.SetResearchMode{Mode: next(w.Research.Auto)})
	if f, ok := w.ProposedFocus(); ok {
		l.button("  Accept: "+focusName(f), proposalTip(f), sim.AcceptResearchProposal{})
	}
	l.button("Answers to demands and offers (F6): "+w.PoliticsAuto.String(), politicsAutoTip, sim.SetPoliticsMode{Mode: next(w.PoliticsAuto)})
	if w.PoliticsAuto == sim.Advised && len(w.Demands())+len(w.Returns())+len(w.PeaceOffers()) > 0 {
		l.button("  Accept: deny demands, accept offers", "Offers to return, and of peace.", sim.AcceptPoliticsProposals{})
	}
	l.button("Ship design (F7 designer): "+w.DesignAuto.String(), designAutoTip, sim.SetDesignMode{Mode: next(w.DesignAuto)})
	l.head("Ships (F7)", "")
	for _, it := range shipAutomation(w) {
		it.r = l.next()
		l.add(it)
	}
	its = l.its

	l = g.rowsIn(cols[1])
	var own []*sim.Colony
	for _, id := range g.ownColonies() {
		c, _ := w.KnownColony(&w.Colonies[id])
		own = append(own, c)
	}
	// A row's cells: colony, workers, construction, and the two links.
	cells := func() []ui.Rect { return splitShares(l.next(), []float64{0.27, 0.23, 0.23, 0.11, 0.16}, 2*g.scale) }
	r := cells()
	l.add(item{r: r[0], text: "Colonies (F4)"}, item{r: r[1], text: "Workers", tip: allocationTip}, item{r: r[2], text: "Construction", tip: constructionTip})
	if len(own) == 0 {
		return append(its, l.its...), 0
	}
	workers, construction := next(own[0].Allocation), next(own[0].Construction)
	setAll := func(mk func(sim.ColonyID) sim.Command) func() {
		return func() {
			for _, c := range own {
				_ = w.Apply(mk(c.ID)) // colonies out of contact take no orders
			}
		}
	}
	r = cells()
	l.add(item{r: r[0], text: "All colonies", dim: true},
		item{r: r[1], text: "Set " + workers.String(), do: setAll(func(id sim.ColonyID) sim.Command { return sim.SetAllocationMode{Colony: id, Mode: workers} })},
		item{r: r[2], text: "Set " + construction.String(), do: setAll(func(id sim.ColonyID) sim.Command { return sim.SetConstructionMode{Colony: id, Mode: construction} })})
	from := len(l.its)
	for _, c := range own {
		id, r := c.ID, cells()
		row := []item{{r: r[0], text: c.Name, dim: true},
			{r: r[1], text: c.Allocation.String(), tip: allocationTip, cmd: sim.SetAllocationMode{Colony: id, Mode: next(c.Allocation)}},
			{r: r[2], text: c.Construction.String(), tip: constructionTip, cmd: sim.SetConstructionMode{Colony: id, Mode: next(c.Construction)}}}
		if c.Allocation == sim.Advised {
			row = append(row, item{r: l.next(), text: "  Accept workers " + proposedJobs(w, c), tip: "Life support, indulgences, industry, research.", cmd: sim.AcceptAllocation{Colony: id}})
		}
		for i, q := range c.Proposals {
			row = append(row, item{r: l.next(), text: "  Accept " + q.Type.String(), cmd: sim.AcceptProposal{Colony: id, Index: i}})
		}
		l.add(g.reachable(c, row)...)
		l.add(item{r: r[3], text: "Body", tip: "Select the colony's body", do: func() { g.selectColony(id) }},
			item{r: r[4], text: "Economy", tip: "Open the colony on F4", do: func() { g.selectColony(id); g.current = navEconomy }})
	}
	top = l.scroll(from, s.scroll, cols[1].Y+cols[1].H)
	return append(its, l.its...), top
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
