package game

import (
	"cmp"
	"fmt"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"

	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

// The galaxy list is the F2 subview that shows the detected systems as a
// tree of their known bodies, with filters.

var (
	surveyFilters = []string{"any", "unsurveyed", "orbital+", "landed"}
	habFilters    = []int{0, 1, sim.SettlementHabitability} // minimum habitability
	// Deposit filters: any, any known deposit, then one raw resource each.
	numDepositFilters = 2 + int(sim.Biomass) + 1
	listColumns       = ui.Table{Columns: []string{"Name", "Kind", "Survey", "Hab.", "Deposits"},
		Widths: []float64{3, 1.6, 1.4, 0.6, 3},
		Tips: []string{"Click an arrow to collapse or expand a system.", "", "Observed: orbit and size. Orbital: deposits, life hints. Landed: deposit details, confirmed life.",
			fmt.Sprintf("Habitability 0 to 100; settlements need %d.", sim.SettlementHabitability), "Known deposits."}}
)

// listFilter is the galaxy list's filter state.
type listFilter struct {
	survey  int // index into surveyFilters
	hab     int // index into habFilters
	deposit int // 0 any, 1 any known deposit, 2+ raw resource deposit-2
	text    string
}

// active reports whether a filter other than the text narrows the list.
// Unexplored systems have no bodies to match, so they hide then.
func (f listFilter) active() bool { return f.survey != 0 || f.hab != 0 || f.deposit != 0 }

// match reports whether body id passes the survey, habitability and
// deposit filters. Deposits count only once known.
func (f listFilter) match(w *sim.World, id sim.BodyID) bool {
	b := &w.Bodies[id]
	lv := w.SurveyOf(id).Level
	switch {
	case f.survey == 1 && lv >= sim.OrbitalSurvey,
		f.survey == 2 && lv < sim.OrbitalSurvey,
		f.survey == 3 && lv != sim.LandedSurvey,
		b.Habitability < habFilters[f.hab]:
		return false
	}
	if f.deposit == 0 {
		return true
	}
	if !w.DepositsKnown(id) || len(b.Deposits) == 0 {
		return false
	}
	return f.deposit == 1 || slices.ContainsFunc(b.Deposits, func(d sim.Deposit) bool { return d.Resource == sim.Resource(f.deposit-2) })
}

// treeRow is one line of the galaxy list.
type treeRow struct {
	sys   sim.SystemID
	body  sim.BodyID // sim.NoBody on the system's own row
	match bool       // false for a body shown only as a parent of matches
	cells []string
}

// bodyTree returns the galaxy list: detected systems nearest home first,
// each followed (unless collapsed) by its bodies in a tree, star, planets,
// moons. Bodies that fail f show only as parents of bodies that pass, and
// a system shows only with a body that passes; unexplored systems show
// only while no filter but the text is set. The text matches body names,
// or a system name for the whole system.
func bodyTree(w *sim.World, f listFilter, collapsed map[sim.SystemID]bool) []treeRow {
	home := w.HomeSystem()
	var ids []sim.SystemID
	for i := range w.Systems {
		if w.Systems[i].Detected {
			ids = append(ids, sim.SystemID(i))
		}
	}
	slices.SortStableFunc(ids, func(a, b sim.SystemID) int {
		return cmp.Compare(w.SystemDistance(a, home), w.SystemDistance(b, home))
	})
	q := strings.ToLower(strings.TrimSpace(f.text))
	has := func(s string) bool { return strings.Contains(strings.ToLower(s), q) }
	var rows, bodies []treeRow
	for _, id := range ids {
		s := &w.Systems[id]
		head := treeRow{sys: id, body: sim.NoBody, match: true,
			cells: []string{"▾ " + s.Name, fmt.Sprintf("%.1f ly", w.SystemDistance(id, home)), "", "", ""}}
		if collapsed[id] {
			head.cells[0] = "▸ " + s.Name
		}
		if !s.Visited || !s.Generated {
			if !f.active() && has(s.Name) {
				head.cells[2] = "unexplored"
				rows = append(rows, head)
			}
			continue
		}
		first, n := s.FirstBody, s.NumBodies
		kids := make([][]sim.BodyID, n+1) // by body index in the system; [n] holds the roots
		for i := range n {
			b := first + sim.BodyID(i)
			k := n
			if p := w.Bodies[b].Parent; p != sim.NoBody {
				k = int(p - first)
			}
			kids[k] = append(kids[k], b)
		}
		whole := has(s.Name)
		bodies = bodies[:0]
		var walk func(b sim.BodyID, depth int) bool
		walk = func(b sim.BodyID, depth int) bool {
			at := len(bodies)
			bodies = append(bodies, treeRow{sys: id, body: b, cells: bodyCells(w, b, depth)})
			kept := false
			for _, c := range kids[b-first] {
				kept = walk(c, depth+1) || kept
			}
			bodies[at].match = f.match(w, b) && (whole || has(w.Bodies[b].Name))
			if !kept && !bodies[at].match {
				bodies = bodies[:at]
				return false
			}
			return true
		}
		for _, b := range kids[n] {
			walk(b, 1)
		}
		if len(bodies) == 0 {
			continue
		}
		rows = append(rows, head)
		if !collapsed[id] {
			rows = append(rows, bodies...)
		}
	}
	return rows
}

// bodyCells returns the list cells of body id at tree depth depth.
func bodyCells(w *sim.World, id sim.BodyID, depth int) []string {
	b := &w.Bodies[id]
	name := strings.Repeat("   ", depth) + b.Name
	sv := w.SurveyOf(id).Level.String()
	if b.Star != nil {
		return []string{name, b.Star.Spectral(b.Temperature), sv, "", ""}
	}
	dep := "?"
	if w.DepositsKnown(id) {
		var names []string
		for _, d := range b.Deposits {
			names = append(names, d.Resource.String())
		}
		dep = strings.Join(names, ", ")
		if dep == "" {
			dep = "none"
		}
	}
	return []string{name, b.Kind.String(), sv, fmt.Sprint(b.Habitability), dep}
}

// listLayout returns the galaxy list's button bar (toggle, survey,
// habitability and deposit filters, text filter), header and row area.
func (m *galaxyMap) listLayout() (bar []ui.Rect, header, body ui.Rect) {
	g := m.g
	r := g.frame.main.Inset(g.p.Pad())
	top, rest := r.SplitTop(g.p.RowHeight() + g.p.Pad())
	top.H -= g.p.Pad()
	for _, w := range []float64{60, 160, 120, 190} {
		var b ui.Rect
		b, top = top.SplitLeft(w * g.scale)
		b.W -= g.p.Pad()
		bar = append(bar, b)
	}
	top.W = min(top.W, 240*g.scale)
	bar = append(bar, top)
	header, body = rest.SplitTop(g.p.RowHeight())
	return bar, header, body
}

// listItems returns the bar buttons: in map mode only the toggle.
func (m *galaxyMap) listItems() []item {
	bar, _, _ := m.listLayout()
	if !m.list {
		return []item{{r: bar[0], text: "List", tip: "Known bodies as a tree (L)", do: m.toggleList}}
	}
	f := &m.filter
	dep := "any"
	switch {
	case f.deposit == 1:
		dep = "known"
	case f.deposit > 1:
		dep = sim.Resource(f.deposit - 2).String()
	}
	hab := "any"
	if f.hab > 0 {
		hab = fmt.Sprintf("≥%d", habFilters[f.hab])
	}
	return []item{
		{r: bar[0], text: "Map", tip: "Back to the map (L)", do: m.toggleList},
		{r: bar[1], text: "Survey: " + surveyFilters[f.survey], on: f.survey > 0,
			tip: "Survey level; orbital+ = deposits known",
			do:  func() { f.survey = (f.survey + 1) % len(surveyFilters) }},
		{r: bar[2], text: "Hab.: " + hab, on: f.hab > 0,
			tip: fmt.Sprintf("Minimum habitability; settlements need %d", sim.SettlementHabitability),
			do:  func() { f.hab = (f.hab + 1) % len(habFilters) }},
		{r: bar[3], text: "Deposit: " + dep, on: f.deposit > 0,
			tip: "Known deposits: any, or one resource",
			do:  func() { f.deposit = (f.deposit + 1) % numDepositFilters }},
	}
}

func (m *galaxyMap) toggleList() { m.list = !m.list }

// updateList handles the galaxy list: filters, scrolling, and clicks on
// rows. A click on a system's arrow collapses or expands it.
func (m *galaxyMap) updateList(mouseIn bool) {
	g := m.g
	bar, _, body := m.listLayout()
	if g.in.Pressed {
		m.focused = bar[4].Contains(g.in.X, g.in.Y)
	}
	if m.focused {
		g.editText(&m.filter, bar[4], &m.filter.text, 100, nil)
	}
	m.rows = bodyTree(g.world, m.filter, m.collapsed)
	if _, header, _ := m.listLayout(); header.Contains(g.in.X, g.in.Y) {
		for i, c := range listColumns.Cells(header) {
			if c.Contains(g.in.X, g.in.Y) {
				g.itemTip = listColumns.Tips[i]
			}
		}
	}
	fit := len(ui.VList(body, len(m.rows), g.p.RowHeight()))
	wheel := 0.0
	if mouseIn && body.Contains(g.in.X, g.in.Y) {
		wheel = g.in.Wheel
	}
	m.scroll = ui.ScrollStart(float64(m.scroll)-wheel, len(m.rows), fit)
	if !g.in.Pressed || !mouseIn {
		return
	}
	for i, r := range ui.VList(body, len(m.rows)-m.scroll, g.p.RowHeight()) {
		if !r.Contains(g.in.X, g.in.Y) {
			continue
		}
		row := m.rows[m.scroll+i]
		double := row.sys == m.lastRow.sys && row.body == m.lastRow.body && m.frame-m.lastClick <= doubleClickUpdates
		m.lastRow, m.lastClick = row, m.frame
		switch {
		case row.body != sim.NoBody:
			g.showBody(row.body, double)
		case g.in.X < r.X+2*g.p.RowHeight():
			if m.collapsed == nil {
				m.collapsed = map[sim.SystemID]bool{}
			}
			m.collapsed[row.sys] = !m.collapsed[row.sys]
			m.lastClick = -doubleClickUpdates
		case double:
			g.openSystem(row.sys)
		default:
			g.star = row.sys
		}
		return
	}
}

// showBody selects body id in the details panel and centers the system
// map on it; open also switches to the system map.
func (g *Game) showBody(id sim.BodyID, open bool) {
	cur := g.current
	g.openSystem(g.world.SystemOf(id))
	g.selected, g.star, g.ship, g.ships = id, -1, 0, nil
	if m, ok := g.screens[navSystem].(*systemMap); ok {
		m.cam.X, m.cam.Y = m.focus(id)
	}
	if !open {
		g.current = cur
	}
}

// drawList draws the galaxy list from the rows updateList built.
func (m *galaxyMap) drawList(dst *ebiten.Image) {
	g, p := m.g, &m.g.p
	bar, header, body := m.listLayout()
	p.TextBox(dst, bar[4], m.filter.text, "filter by name", g.editing(&m.filter))
	for i, c := range listColumns.Cells(header) {
		p.Label(dst, listColumns.Columns[i], c.X+p.Pad(), c.Y+2*g.scale, ui.ColorAccent)
	}
	if len(m.rows) == 0 {
		p.Label(dst, "No known body matches.", body.X+p.Pad(), body.Y+2*g.scale, ui.ColorDim)
	}
	for i, r := range ui.VList(body, len(m.rows)-m.scroll, p.RowHeight()) {
		row := m.rows[m.scroll+i]
		if (row.body == sim.NoBody && row.sys == g.star) || (row.body != sim.NoBody && row.body == g.selected && g.star < 0) {
			p.Button(dst, r, "", false, true)
		}
		for j, c := range listColumns.Cells(r) {
			clr := ui.ColorDim
			switch {
			case !row.match:
			case row.body == sim.NoBody && j == 0:
				clr = ui.ColorAccent
			case j == 0:
				clr = ui.ColorText
			}
			p.Label(dst, row.cells[j], c.X+p.Pad(), c.Y+2*g.scale, clr)
		}
	}
}

// listKey reports whether the list toggle key was pressed.
func (g *Game) listKey() bool {
	return !g.typing && !ebiten.IsKeyPressed(ebiten.KeyControl) && inpututil.IsKeyJustPressed(ebiten.KeyL)
}
