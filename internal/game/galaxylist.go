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
	// The first choice of each filter lets every body pass.
	surveyFilters = []string{"any", "unsurveyed", "orbital only", "orbital or landed", "landed"}
	habFilters    = []string{"any", "unimprovable 0", "improvable 0", "≥1"}
	richFilters   = []float64{0, 0.5, 0.9}
	colonyFilters = []string{"any", "none", "has any", "has ours"}
	listColumns   = ui.Table{Columns: []string{"Name", "Kind", "Survey", "Hab.", "Richness"},
		Widths: []float64{3, 1.6, 1.4, 0.8, 0.8},
		Tips: []string{"Click an arrow to collapse or expand a system.", "", "Observed: orbit and size. Orbital: richness, life hints. Landed: confirmed life.",
			"Habitability 0 to 100: how little life support people need.", "What mines get from the body for their work; 1 is typical of rocky worlds. With a ?: typical of its kind, not surveyed yet."}}
)

// listFilter is the galaxy list's filter state.
type listFilter struct {
	survey int // index into surveyFilters
	hab    int // index into habFilters
	rich   int // index into richFilters, the least richness
	colony int // index into colonyFilters
	text   string
}

// active reports whether a filter other than the text narrows the list.
// Unexplored systems have no bodies to match, so they hide then.
func (f listFilter) active() bool { return f.survey != 0 || f.hab != 0 || f.rich != 0 || f.colony != 0 }

// match reports whether body id passes all filters but the text. An unsurveyed
// body counts as typical of its kind. A star has nothing to survey or settle: it
// passes only for a colony adrift in its system. colonies has the bodies with
// colonies that we know of, true for ours.
func (f listFilter) match(w *sim.World, id sim.BodyID, colonies map[sim.BodyID]bool) bool {
	b := &w.Bodies[id]
	ours, settled := colonies[id]
	if b.Kind == sim.KindStar && f.active() && (f.survey != 0 || f.hab != 0 || f.rich != 0 || !settled) {
		return false
	}
	lv := w.SurveyOf(id).Level
	switch {
	case f.survey == 1 && lv >= sim.OrbitalSurvey,
		f.survey == 2 && lv != sim.OrbitalSurvey,
		f.survey == 3 && lv < sim.OrbitalSurvey,
		f.survey == 4 && lv != sim.LandedSurvey:
		return false
	}
	switch {
	case f.colony == 1 && settled, f.colony == 2 && !settled, f.colony == 3 && !ours:
		return false
	}
	rich := b.Richness
	if !w.Surveyed(id) {
		rich = b.Kind.TypicalRichness()
	}
	if rich < richFilters[f.rich] {
		return false
	}
	switch f.hab {
	case 1, 2:
		return b.Habitability == 0 && w.Improvable(id) == (f.hab == 2)
	case 3:
		return b.Habitability >= 1
	}
	return true
}

// settledBodies returns the bodies with colonies that we know of, true for ours.
func settledBodies(w *sim.World) map[sim.BodyID]bool {
	at := map[sim.BodyID]bool{}
	for i := range w.Colonies {
		switch c := &w.Colonies[i]; {
		case c.Ours():
			at[c.Body] = true
		case !c.Gone() && w.Polities[c.Owner-1].Contact != sim.NoContact:
			at[c.Body] = at[c.Body] // not over one of ours
		}
	}
	return at
}

// listEvery is how many Updates apart the list follows the world, at the latest.
const listEvery = 10

// listSource is what the rows of the list were made from.
type listSource struct {
	w *sim.World
	f listFilter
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
	colonies := settledBodies(w)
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
			bodies[at].match = (whole || has(w.Bodies[b].Name)) && f.match(w, b, colonies)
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
	return []string{name, b.Kind.String(), sv, fmt.Sprint(b.Habitability), richnessText(w, id)}
}

// listLayout returns the galaxy list's buttons (toggle, then the survey,
// habitability, richness and colony filters in a row of their own), text filter,
// header and row area.
func (m *galaxyMap) listLayout() (bar []ui.Rect, text, header, body ui.Rect) {
	g := m.g
	r := g.frame.main.Inset(g.p.Pad())
	line := g.p.RowHeight() + g.p.Pad()
	top, rest := r.SplitTop(line)
	filters, rest := rest.SplitTop(line)
	top.H, filters.H = g.p.RowHeight(), g.p.RowHeight()
	toggle, text := top.SplitLeft(60 * g.scale)
	toggle.W -= g.p.Pad()
	text.W = min(text.W, 240*g.scale)
	header, body = rest.SplitTop(g.p.RowHeight())
	return append([]ui.Rect{toggle}, splitShares(filters, []float64{0.3, 0.26, 0.2, 0.24}, g.p.Pad())...), text, header, body
}

// listItems returns the buttons: in map mode only the toggle.
func (m *galaxyMap) listItems() []item {
	bar, _, _, _ := m.listLayout()
	if !m.list {
		return []item{{r: bar[0], text: "List", tip: "Known bodies as a tree (L)", do: m.toggleList}}
	}
	f := &m.filter
	rich := "any"
	if v := richFilters[f.rich]; v > 0 {
		rich = fmt.Sprintf("≥%g", v)
	}
	cycle := func(i int, text, tip string, at *int, n int) item {
		return item{r: bar[i], text: text, tip: tip, on: *at > 0, do: func() { *at = (*at + 1) % n }}
	}
	return []item{
		{r: bar[0], text: "Map", tip: "Back to the map (L)", do: m.toggleList},
		cycle(1, "Survey: "+surveyFilters[f.survey], "How well a body is surveyed. An orbital survey shows its richness, a landed one confirms life.", &f.survey, len(surveyFilters)),
		cycle(2, "Hab.: "+habFilters[f.hab], "Habitability. An improvable 0 is a world that an atmospheric processor could raise above 0, automatically or with targets set by hand; no processor helps the unimprovable ones.", &f.hab, len(habFilters)),
		cycle(3, "Richness: "+rich, "Least richness; unsurveyed bodies count as typical of their kind.", &f.rich, len(richFilters)),
		cycle(4, "Colonies: "+colonyFilters[f.colony], "Colonies on the surface and in orbit: none, those of anyone we know, or ours.", &f.colony, len(colonyFilters)),
	}
}

func (m *galaxyMap) toggleList() { m.list = !m.list }

// updateList handles the galaxy list: filters, scrolling, and clicks on
// rows. A click on a system's arrow collapses or expands it.
func (m *galaxyMap) updateList(mouseIn bool) {
	g := m.g
	_, text, _, body := m.listLayout()
	if g.in.Pressed {
		m.focused = text.Contains(g.in.X, g.in.Y)
	}
	if m.focused {
		g.editText(&m.filter, text, &m.filter.text, 100, nil)
	}
	// Building the tree of thousands of bodies takes milliseconds.
	if from := (listSource{g.world, m.filter}); from != m.rowsFrom || m.folded || g.updates%listEvery == 0 {
		m.rows, m.rowsFrom, m.folded = bodyTree(g.world, m.filter, m.collapsed), from, false
	}
	if _, _, header, _ := m.listLayout(); header.Contains(g.in.X, g.in.Y) {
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
		case row.body != sim.NoBody && g.picking:
			g.pickBody(row.body)
		case row.body != sim.NoBody:
			g.showBody(row.body, double)
		case g.in.X < r.X+2*g.p.RowHeight():
			if m.collapsed == nil {
				m.collapsed = map[sim.SystemID]bool{}
			}
			m.collapsed[row.sys] = !m.collapsed[row.sys]
			m.folded = true
			m.lastClick = -doubleClickUpdates
		case double && g.picking:
			g.pickSystem(row.sys)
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
	_, text, header, body := m.listLayout()
	p.TextBox(dst, text, m.filter.text, "filter by name", g.editing(&m.filter))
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
