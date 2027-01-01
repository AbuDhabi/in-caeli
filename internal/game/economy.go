package game

import (
	"cmp"
	"fmt"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

// coloniesScreen (F3) lists all colonies.
type coloniesScreen struct {
	g      *Game
	table  ui.TableView
	clicks clicks
}

func (s *coloniesScreen) area() ui.Rect { return s.g.frame.main.Inset(s.g.p.Pad()) }

// ids returns the colonies in the rows of the table: ours and those that left
// us. The worlds of aliens are on F8.
func (s *coloniesScreen) ids() []sim.ColonyID {
	var ids []sim.ColonyID
	for i := range s.g.world.Colonies {
		if c := &s.g.world.Colonies[i]; !c.Gone() && (c.Ours() || c.Species == 0) {
			ids = append(ids, c.ID)
		}
	}
	return ids
}

func (s *coloniesScreen) tableData() ui.Table {
	w := s.g.world
	t := ui.Table{Columns: []string{"Colony", "Kind", "People", "Limit", "Hab.", "Rich."},
		Widths: []float64{96, 60, 44, 42, 34, 42}, // px in the default window
		Tips: []string{"Click selects its body; double click opens it on F4.", "", "", "How many people it houses.",
			"Habitability of the world, 0 to 100. Habitats have none: life support does everything.", "What industry and research here multiply with; a habitat gets half of its body's."}}
	for j := range sim.NumJobs {
		t.Columns, t.Widths = append(t.Columns, jobIcon(j)), append(t.Widths, 32)
		t.Tips = append(t.Tips, "Share of the workers in "+j.String()+".")
	}
	n := len(t.Columns)
	t.Columns = append(t.Columns, "Ind./d", "Res./d", "In power", "Stability", "Loyalty", "Contact")
	t.Widths = append(t.Widths, 42, 46, 69, 70, 64, 57)
	t.Tips = append(t.Tips, "Industry points a day.", "Research points a day.", "The faction in power there.", stabilityTip, loyaltyTip, "Without contact: how old the row is.")
	ids := s.ids()
	known := func(row int) *sim.Colony { c, _ := w.KnownColony(&w.Colonies[ids[row]]); return c }
	t.CellTip = func(row, col int) string { return worldTip(w, known(row), col-n-2) }
	t.SortBy = map[int][]float64{}
	for i, id := range ids {
		c, age := w.KnownColony(&w.Colonies[id])
		contact := "yes"
		if c.Owner != 0 {
			contact = "not ours"
		} else if age > 0 {
			contact = "no, " + formatAge(age)
		}
		row := []string{c.Name, colonyKind(c), ui.Compact(float64(c.Population())), ui.Compact(w.Housing(c)),
			"", colonyRichness(w, c)}
		if c.Type == sim.Surface {
			row[4] = strconv.Itoa(w.Habitability(c))
		}
		for _, v := range c.Share {
			row = append(row, fmt.Sprintf("%.0f%%", 100*v))
		}
		t.Rows = append(t.Rows, append(row, ui.Compact(w.IndustryPoints(c)), ui.Compact(w.ResearchPoints(c))))
		t.Rows[i] = append(append(t.Rows[i], worldWords(c)...), contact)
		t.SortBy[n+3] = append(t.SortBy[n+3], c.Stability)
		t.SortBy[n+4] = append(t.SortBy[n+4], c.Loyalty)
	}
	return t
}

// colonyKind returns the type of colony c for the table.
func colonyKind(c *sim.Colony) string {
	if c.Outpost {
		return "terraformer"
	}
	return strings.TrimSuffix(c.Type.String(), " colony")
}

// worldWords returns the faction in power, stability and loyalty of colony c as
// table cells, empty if it is not ours or has no people.
func worldWords(c *sim.Colony) []string {
	if c.Owner != 0 || c.Population() == 0 {
		return []string{"", "", ""}
	}
	return []string{c.Faction.String(), sim.StabilityWord(c.Stability), sim.LoyaltyWord(c.Loyalty)}
}

// worldTip returns the tooltip of cell i of worldWords.
func worldTip(w *sim.World, c *sim.Colony, i int) string {
	if i < 0 || i > 2 || c.Owner != 0 || c.Population() == 0 {
		return ""
	}
	return []func(*sim.World, *sim.Colony) string{factionTipOf, stabilityTipOf, loyaltyTipOf}[i](w, c)
}

// colonyRichness returns the richness colony c works with, or before an
// orbital survey what is typical of its body with a question mark.
func colonyRichness(w *sim.World, c *sim.Colony) string {
	if !w.Surveyed(c.Body) {
		return richnessText(w, c.Body)
	}
	return fmt.Sprintf("%.2f", w.Richness(c))
}

func (s *coloniesScreen) Update() error {
	g := s.g
	t := s.tableData()
	s.table.Update(&g.p, s.area(), &t, g.in, g.keys)
	if tip := g.p.Tip(s.area(), &t, &s.table, g.in.X, g.in.Y); tip != "" {
		g.itemTip = tip
	}
	g.typing = g.typing || s.table.Focused
	if i := g.clickedRow(s.area(), &t, &s.table); i >= 0 {
		g.pickColony(&s.clicks, s.ids()[i])
	}
	return nil
}

func (s *coloniesScreen) Draw(dst *ebiten.Image) {
	s.g.p.Table(dst, s.area(), s.tableData(), &s.table)
}

// economyScreen (F4) shows one colony's jobs and society, facilities and
// terraforming, and projects, a column each.
type economyScreen struct {
	g      *Game
	scroll [3]float64 // rows scrolled in each column
}

// item is a label or, with a command, a button on the construction panel.
type item struct {
	r    ui.Rect
	text string
	cmd  sim.Command
	do   func()      // a client action instead of a command
	tip  string      // tooltip shown while hovering, after the tooltip delay
	on   bool        // drawn as selected
	dim  bool        // a plain text line, not a heading
	box  any         // the editing key of a text box showing text, or nil
	clr  color.Color // a label's color in place of the default, or nil

	slider bool // a slider at v, 0 to 1, in place of the text
	v      float64
	slide  func(float64) sim.Command // what letting go of the slider does, or nil if it is fixed
	key    any                       // which slider it is, for Game.drag
	lo, hi float64                   // the limits of what it can be set to, marked if inside 0 to 1
}

// sliderStep is how finely sliders and their - and + buttons set a share.
const sliderStep = 0.01

// rowList lays out rows of items top down in r.
type rowList struct {
	r       ui.Rect
	y       float64 // top of the next row
	h, step float64 // height of a row, and with the gap to the next
	its     []item
}

func (g *Game) rowsIn(r ui.Rect) *rowList {
	return &rowList{r: r, y: r.Y, h: g.p.RowHeight(), step: g.p.RowHeight() + 2*g.scale}
}

// next returns the next row's rectangle.
func (l *rowList) next() ui.Rect {
	r := ui.Rect{X: l.r.X, Y: l.y, W: l.r.W, H: l.h}
	l.y += l.step
	return r
}

func (l *rowList) add(its ...item) { l.its = append(l.its, its...) }

// head adds a heading, line a line of text in color clr or the default (nil).
func (l *rowList) head(text, tip string) { l.add(item{r: l.next(), text: text, tip: tip}) }
func (l *rowList) line(text, tip string, clr color.Color) {
	l.add(item{r: l.next(), text: text, tip: tip, dim: true, clr: clr})
}

// button adds a button that runs cmd.
func (l *rowList) button(text, tip string, cmd sim.Command) {
	l.add(item{r: l.next(), text: text, tip: tip, cmd: cmd})
}

// toggle adds a heading with a button that shows or hides what is under it.
func (l *rowList) toggle(text, tip string, hidden bool, show sim.Command) {
	r := l.next()
	name, button := r.SplitLeft(r.W - 2.8*r.H)
	verb := "hide"
	if hidden {
		verb = "show"
	}
	l.add(item{r: name, text: text, tip: tip}, item{r: button, text: verb, cmd: show})
}

// scroll fits the items from index from on above bottom, scrolled by rows;
// see scrollRows.
func (l *rowList) scroll(from int, by, bottom float64) (top float64) {
	rows, top := scrollRows(l.its[from:], by, bottom, l.step)
	l.its = append(l.its[:from], rows...)
	return top
}

// fitText returns the text of item it cut to its width.
func (g *Game) fitText(it item) string {
	w := it.r.W + g.scale/2
	if it.cmd != nil || it.do != nil {
		w -= 2 * g.p.Pad()
	}
	return g.p.Fit(it.text, w)
}

// updateItems runs the first clicked item's command or action, and that of a
// slider let go. It also keeps the tooltip of the item under the cursor for
// drawFrame: with the whole text first if it is cut.
func (g *Game) updateItems(its []item) {
	for _, it := range its {
		if !it.r.Contains(g.in.X, g.in.Y) {
			continue
		}
		if it.tip != "" {
			g.itemTip = it.tip
		}
		if it.box == nil && !it.slider {
			if g.fitText(it) != it.text {
				g.itemTip = strings.TrimSuffix(it.text+"\n"+it.tip, "\n")
			}
			x, y := g.itemText(it)
			if name := g.p.IconAt(it.text, x, y, g.in.X, g.in.Y); name != "" {
				g.itemTip = name
			}
		}
	}
	for _, it := range its {
		switch {
		case it.slide != nil:
			if g.in.Clicked(it.r) {
				g.drag = it.key
			}
			if g.drag != it.key {
				continue
			}
			if g.in.Held || g.in.Pressed {
				g.dragTo = ui.SliderValue(it.r, g.in.X, 0, 1, sliderStep)
			}
			if g.in.Held {
				continue
			}
			g.drag = nil
			g.order(it.slide(g.dragTo))
			return
		case (it.cmd != nil || it.do != nil) && g.in.Clicked(it.r):
			if it.cmd != nil {
				g.order(it.cmd)
			} else {
				it.do()
			}
			return
		}
	}
}

// order carries out cmd, after a confirmation if it cuts colonies off.
func (g *Game) order(cmd sim.Command) {
	g.guard(func() { g.apply(cmd) }, cmd)
}

// guard runs do, which carries out cmds, after a confirmation if they cut
// colonies off.
func (g *Game) guard(do func(), cmds ...sim.Command) {
	warning := cutWarning(g.world, cmds...)
	if warning == "" {
		do()
		return
	}
	g.confirm("Go on?"+warning, func() {
		g.overlay = nil
		do()
	})
}

// apply carries out cmd; a refusal becomes a notice.
func (g *Game) apply(cmd sim.Command) {
	if err := g.world.Apply(cmd); err != nil {
		g.notify(err.Error())
	}
}

// cutWarning names the colonies that lose contact if cmds are carried out, or
// returns "".
func cutWarning(w *sim.World, cmds ...sim.Command) string {
	cut := w.CutOffBy(cmds...)
	if len(cut) == 0 {
		return ""
	}
	names := make([]string, len(cut))
	for i, c := range cut {
		names[i] = c.Name
	}
	return " This gives up the last relay for " + strings.Join(names, ", ") + ". Without contact worlds with people leave the polity at the next month."
}

// scrollRows fits rows (laid out top down from the first item, rowH
// apart; items on the same line, such as a row's buttons, form one row)
// above bottom, scrolled down by top rows. When they do not all fit, the
// last row says how many are hidden. It returns the items to show and top
// clamped to the list.
func scrollRows(rows []item, top, bottom, rowH float64) ([]item, float64) {
	if len(rows) == 0 {
		return rows, 0
	}
	y0 := rows[0].r.Y
	line := func(it item) int { return int(math.Round((it.r.Y - y0) / rowH)) }
	n := 0
	for _, it := range rows {
		n = max(n, line(it)+1)
	}
	fit := int((bottom - y0 + rowH - rows[0].r.H) / rowH)
	if n <= fit {
		return rows, 0
	}
	fit = max(fit-1, 1) // keep a row for the hidden count
	top = min(max(top, 0), float64(n-fit))
	first := int(top)
	var out []item
	x0, x1 := rows[0].r.X, rows[0].r.X+rows[0].r.W
	for _, it := range rows {
		x0, x1 = min(x0, it.r.X), max(x1, it.r.X+it.r.W)
		if l := line(it); l >= first && l < first+fit {
			it.r.Y -= float64(first) * rowH
			out = append(out, it)
		}
	}
	r := ui.Rect{X: x0, Y: y0 + float64(fit)*rowH, W: x1 - x0, H: rows[0].r.H}
	out = append(out, item{r: r, dim: true,
		text: fmt.Sprintf("%d above, %d below (scroll)", first, n-first-fit)})
	return out, top
}

// itemText returns where drawItems draws the text of item it.
func (g *Game) itemText(it item) (x, y float64) {
	if it.cmd == nil && it.do == nil {
		return it.r.X, it.r.Y + 2*g.scale
	}
	return g.p.ButtonText(it.r, it.text)
}

// drawItems draws labels and buttons that fit in the main view.
func (g *Game) drawItems(dst *ebiten.Image, its []item) {
	for _, it := range its {
		if it.r.Y+it.r.H > g.frame.main.Y+g.frame.main.H {
			continue
		}
		if it.slider {
			g.p.SliderMarks(dst, it.r, it.lo, it.hi, 0, 1)
			g.p.Slider(dst, it.r, it.v, 0, 1, it.slide != nil && (it.r.Contains(g.in.X, g.in.Y) || g.drag == it.key))
		} else if it.box != nil {
			g.p.TextBox(dst, it.r, it.text, "", g.editing(it.box))
		} else if it.cmd == nil && it.do == nil {
			var clr color.Color = ui.ColorAccent
			if it.dim {
				clr = colorText
			}
			if it.clr != nil {
				clr = it.clr
			}
			x, y := g.itemText(it)
			g.p.Label(dst, g.fitText(it), x, y, clr)
		} else {
			g.p.Button(dst, it.r, g.fitText(it), it.r.Contains(g.in.X, g.in.Y), it.on)
		}
	}
}

// jobTip explains job j at colony c and how its number comes about.
func jobTip(w *sim.World, c *sim.Colony, j sim.Job) string {
	tip := jobTips[j]
	switch n := w.JobNeed(c, j); {
	case j == sim.JobPatronage:
		tip += "\nHere: " + patronageText(w, c) + ". " + patronageExpected(w, c)
	case j == sim.JobIndustry || j == sim.JobResearch:
		points := w.IndustryPoints(c)
		if j == sim.JobResearch {
			points = w.ResearchPoints(c)
		}
		if root := math.Sqrt(w.Workers(c) * c.Share[j] / 1000); root > 0 {
			tip += fmt.Sprintf("\nHere: square root of %s thousand workers = %s, × %.2f = %s points a day.",
				formatNumber(root*root), formatPoints(root), points/root, formatPoints(points))
		}
	case n <= 1:
		tip += fmt.Sprintf("\nHere %s of the workers cover the need, and %s do the job.", formatShare(n), formatShare(c.Share[j]))
	default:
		tip += "\nHere all the workers together could not cover the need."
	}
	return tip
}

// patronageText says what patronage gives colony c.
func patronageText(w *sim.World, c *sim.Colony) string {
	if v := w.Patronage(c); math.Abs(v) >= 0.5 {
		return "loyalty " + mark(v)
	}
	return "as expected"
}

// patronageExpected says how much patronage colony c's government expects.
func patronageExpected(w *sim.World, c *sim.Colony) string {
	if n := w.ExpectedPatronage(c); n > 0 {
		return fmt.Sprintf("The local government expects %s of the workers here.", formatShare(n))
	}
	return "The local government expects none."
}

// jobTips says what each job does.
var jobTips = [sim.NumJobs]string{
	sim.JobLifeSupport: "Air, water, food and shelter. The need is small on habitable worlds; on hostile ones richness lowers it. Below 100% people die; a surplus raises births by up to 10%.",
	sim.JobIndulgences: "What people want beyond survival. The need rises with decadence and falls with richness. If the need is not met, stability falls; a surplus raises stability and decadence.",
	sim.JobIndustry:    "Industry points build ships and facilities. They grow with the square root of the workers and with richness. What the projects leave builds infrastructure, except in habitats, where it is lost.",
	sim.JobResearch:    "Research points for the whole empire. They grow with the square root of the workers and with richness.",
	sim.JobPatronage:   "Wealth for those who govern this world, who stay loyal to the central government for it. They expect some: up to 10% of the workers, less the more stable the world is. Less than that costs loyalty and makes coups likelier; more raises loyalty and makes them rarer. The effect grows with the square root of the workers and of richness. Uprights expect none, and any costs their loyalty.",
}

// formatShare formats a share of the workers with one decimal.
func formatShare(v float64) string { return fmt.Sprintf("%.1f%%", 100*v) }

// formatMet formats how much of its need for job j colony c covers, rounded
// down so that 100% always means enough.
func formatMet(w *sim.World, c *sim.Colony, j sim.Job) string {
	return fmt.Sprintf("%.0f%%", math.Floor(100*w.Met(c, j)+1e-9))
}

// formatPoints formats points a day, with a decimal for small colonies.
func formatPoints(v float64) string {
	if v < 100 {
		return fmt.Sprintf("%.1f", v)
	}
	return formatNumber(v)
}

// colorHardship marks what hurts a colony.
var colorHardship = ui.ColorUrgent

// stepper lays out in r text, then - and + buttons running minus and plus.
func stepper(r ui.Rect, text, tip string, minus, plus sim.Command) []item {
	bw := r.H * 1.4
	return []item{
		{r: ui.Rect{X: r.X, Y: r.Y, W: r.W - 2*bw, H: r.H}, text: text, tip: tip},
		{r: ui.Rect{X: r.X + r.W - 2*bw, Y: r.Y, W: bw, H: r.H}, text: "-", cmd: minus},
		{r: ui.Rect{X: r.X + r.W - bw, Y: r.Y, W: bw, H: r.H}, text: "+", cmd: plus},
	}
}

// jobKey is the slider of a job at a colony.
type jobKey struct {
	colony sim.ColonyID
	job    sim.Job
}

// jobRows lays out two rows per job of colony c: its name, workers, result
// and lock, then the slider of its target with the share now.
func (s *economyScreen) jobRows(l *rowList, c *sim.Colony) {
	g, w := s.g, s.g.world
	target := c.Target
	if k, ok := g.drag.(jobKey); ok && k.colony == c.ID {
		target = w.TargetWith(c, k.job, g.dragTo) // what letting go would set
	}
	obeyed := w.Obeyed(c)
	for j := range sim.NumJobs {
		tip := jobTip(w, c, j)
		result, clr := "", color.Color(nil)
		switch j {
		case sim.JobIndustry:
			result = formatPoints(w.IndustryPoints(c)) + "/d"
		case sim.JobResearch:
			result = formatPoints(w.ResearchPoints(c)) + "/d"
		case sim.JobPatronage:
			result = patronageText(w, c)
			if w.Patronage(c) <= -0.5 {
				clr = colorHardship
			}
		default:
			result = formatMet(w, c, j) + " met"
			if w.Met(c, j) < 1 {
				clr = colorHardship
			}
		}
		r := l.next()
		name, rest := r.SplitLeft(0.38 * r.W)
		text, lock := rest.SplitLeft(rest.W - 2.4*r.H)
		l.add(item{r: name, text: jobIcon(j) + " " + j.String(), tip: tip},
			item{r: text, text: ui.Compact(w.Workers(c)*c.Share[j]) + ", " + result, dim: true, clr: clr, tip: tip},
			item{r: lock, text: "lock", on: c.Locked[j], tip: lockTip, cmd: sim.LockJob{Colony: c.ID, Job: j, On: !c.Locked[j]}})

		r = l.next()
		bw := r.H * 1.4
		minus, rest := r.SplitLeft(bw)
		slider, rest := rest.SplitLeft(0.55*r.W - 2*bw)
		slider = ui.Rect{X: slider.X + r.H/2, Y: r.Y, W: slider.W - r.H, H: r.H} // room for the knob
		plus, rest := rest.SplitLeft(bw)
		rest.X += g.p.Pad()
		rest.W -= g.p.Pad()
		set := func(v float64) sim.Command {
			return sim.SetJobTarget{Colony: c.ID, Job: j, Share: min(max(v, 0), 1)}
		}
		lo, hi := w.JobLimits(c, target, j)
		tip = allocationTip
		if v := obeyed[j]; !w.Adrift(c) && math.Abs(v-c.Target[j]) >= 0.005 {
			tip = "Short of full stability, the people obey only in part and settle at " + formatShare(v) + ".\n" + tip
		}
		restTip := tip
		if lo > 0 || hi < 1 {
			tip = fmt.Sprintf("The %v allow %s to %s, between the marks.\n", c.Faction, formatShare(lo), formatShare(hi)) + tip
		}
		sl := item{r: slider, slider: true, v: target[j], key: jobKey{c.ID, j}, tip: tip, lo: lo, hi: hi}
		if !c.Locked[j] && !w.Adrift(c) {
			sl.slide = set
			l.add(item{r: minus, text: "-", cmd: set(c.Target[j] - sliderStep), tip: "Target -1%"},
				item{r: plus, text: "+", cmd: set(c.Target[j] + sliderStep), tip: "Target +1%"})
		}
		l.add(sl, item{r: rest, text: formatShare(target[j]) + ", now " + formatShare(c.Share[j]), dim: true, tip: restTip})
	}
}

// jobsColumn lays out how colony c's workers are allocated, then what acts on
// its people.
func (s *economyScreen) jobsColumn(l *rowList, c *sim.Colony) {
	w := s.g.world
	l.button("Workers: "+c.Allocation.String(), allocationTip, sim.SetAllocationMode{Colony: c.ID, Mode: (c.Allocation + 1) % 3})
	if c.Allocation == sim.Advised {
		l.button("Accept "+proposedJobs(w, c), "Proposed targets, in the order below.", sim.AcceptAllocation{Colony: c.ID})
	}
	s.jobRows(l, c)
	l.line("In power: "+c.Faction.String(), factionTipOf(w, c), nil)
	l.line(fmt.Sprintf("%.1f%% of the workers change jobs a month", 100*w.LaborSpeed(c)),
		"Faster with stability, under militarists and with some technologies; slowest under populists. For a need that is not covered they always move as fast as at full stability.", nil)
	a, b := c.IndustryWeight, c.ResearchWeight
	set := func(industry, research float64) sim.Command {
		return sim.SetJobWeights{Colony: c.ID, Industry: max(0, industry), Research: max(0, research)}
	}
	l.add(stepper(l.next(), fmt.Sprintf("Weight of industry: %g", a), weightTip, set(a-1, b), set(a+1, b))...)
	l.add(stepper(l.next(), fmt.Sprintf("Weight of research: %g", b), weightTip, set(a, b-1), set(a, b+1))...)

	society := "Society: " + sim.SocietyHint(c)
	if w.BirthsBelowDeaths(c) {
		society += ", births below deaths"
	}
	l.line(society, societyTip, nil)
	l.line(strainText(w, c))
	births, deaths := w.Growth(c)
	clr := color.Color(nil)
	if births < deaths {
		clr = colorHardship
	}
	people := float64(c.Population())
	l.line(fmt.Sprintf("Born %.1f%%, die %.1f%%: %+.1f%% a year", 100*births, 100*deaths, 100*(births-deaths)),
		fmt.Sprintf("%s born and %s dead a year. Births fall as a colony fills up and stop at its limit.", formatNumber(births*people), formatNumber(deaths*people)), clr)
	l.line("Stability: "+sim.StabilityWord(c.Stability), stabilityTipOf(w, c), nil)
	l.line("Loyalty: "+sim.LoyaltyWord(c.Loyalty), loyaltyTipOf(w, c), nil)
	if w.Time < c.VolcanoUntil {
		l.line("Volcanic winter until "+c.VolcanoUntil.String(), "Life support takes 10% more of the workers.", colorHardship)
	}
	if w.Time < c.FlareUntil {
		l.line("Stellar flare damage until "+c.FlareUntil.String(), "Industry and research are halved.", colorHardship)
	}
	forceRows(l, w, c)
	l.button("Resettlement: "+c.Migration.String(), migrationTip, sim.SetMigrationRole{Colony: c.ID, Role: sim.NextMigrationRole(c.Migration)})
}

// goodsRows adds the trade goods in store at colony c: its own, and foreign ones
// with what they do.
func goodsRows(l *rowList, w *sim.World, c *sim.Colony) {
	most := ui.Compact(c.GoodsLimit())
	own, foreign := "Useless on this world", "From other worlds."
	if o := w.GoodsPartner(c); o != nil {
		own = fmt.Sprintf("%s on this world gets what it needs for full effect, without freighters. Useless here otherwise", o.Name)
		foreign = fmt.Sprintf("From other worlds, and from %s on this one.", o.Name)
	}
	l.line(fmt.Sprintf("Goods to export: %s of %s t", ui.Compact(c.Goods), most),
		fmt.Sprintf("Made here on the side, %s t a day. %s; freighters take them to other worlds.\n", formatPoints(w.GoodsMade(c)), own)+goodsTip, nil)
	text := fmt.Sprintf("Foreign goods: %s t", ui.Compact(c.Foreign))
	boost := w.GoodsBoost(c)
	if boost > 0 {
		text += fmt.Sprintf(", output +%.0f%%", 100*boost)
	}
	l.line(text, foreign+fmt.Sprintf(" Used up here: %s t a day; for full effect it takes %s t in store.\nThere is room for %s t.\n", formatPoints(boost*w.Workers(c)/100), ui.Compact(w.Workers(c)), most)+goodsTip, nil)
}

// forceRows adds the armed forces of colony c, with buttons that mobilize and
// demobilize armies and marines.
func forceRows(l *rowList, w *sim.World, c *sim.Colony) {
	l.line("Militia: "+formatPeople(int64(w.Militia(c))), militiaTip, nil)
	add := func(name, tip string, soldiers float64, army bool) {
		unit := sim.UnitMarines
		if army {
			unit = sim.UnitArmy
		}
		text := name + ": " + formatNumber(units(soldiers, army))
		if soldiers > 0 {
			tip = title(formatForce(soldiers, army)) + ".\n" + tip
			if v := c.Offworld(unit); v > 0 {
				tip = fmt.Sprintf("Trained elsewhere: %.0f%%. They never join rebels here.\n", 100*v) + tip
			}
		}
		if n := c.InTraining(army); n > 0 {
			text += ", " + ui.Compact(n) + " in training"
		}
		if v := w.Prowess(c.Species); v != 1 {
			tip = fmt.Sprintf("The %s fight ×%.2g as well as humans, for their boldness and discipline.\n", w.SpeciesName(c.Species), v) + tip
		}
		if n := c.Reservists(army); n > 0 {
			tip = "Reservists: " + formatPeople(int64(n)) + ".\n" + tip
		}
		l.add(stepper(l.next(), text, tip, sim.Demobilize{Colony: c.ID, Army: army}, sim.Mobilize{Colony: c.ID, Army: army})...)
		for _, t := range c.Training {
			if t.Army != army {
				continue
			}
			who := "recruits"
			if t.Reserve {
				who = "reservists"
			}
			from, due := formatDay(t.Ordered), formatDay(t.Ready)
			l.line(fmt.Sprintf("%s: %s, due %s", ui.Compact(t.People), from, due),
				fmt.Sprintf("%s %s in training.\nOrdered on %s, due on %s. All of them train at the same time.", formatPeople(int64(t.People)), who, from, due), nil)
		}
	}
	if c.Type.TakesArmies() {
		add("Armies", armyTip, c.Army, true)
	}
	add("Marines", marineTip, c.Marines, false)
	if c.Type.TakesArmies() {
		robotRow(l, w, c, sim.UnitRobotArmy)
	}
	robotRow(l, w, c, sim.UnitRobotMarines)
}

// robotRow adds the robot armies or marines of colony c, with a button that adds
// a unit of them to the projects. Without the technology or robots there is none.
func robotRow(l *rowList, w *sim.World, c *sim.Colony, unit sim.Unit) {
	army := unit == sim.UnitRobotArmy
	name, tip, n := "Robot marines", robotMarineTip, c.RobotMarines
	if army {
		name, tip, n = "Robot armies", robotArmyTip, c.RobotArmy
	}
	known := w.Research.Known[sim.TechSwarmRobotics]
	if !known && n == 0 {
		return
	}
	if v := c.Offworld(unit); v > 0 {
		tip = fmt.Sprintf("Built elsewhere: %.0f%%. They never join rebels here.\n", 100*v) + tip
	}
	if n > 0 {
		tip = title(formatRobots(n, army)) + ".\n" + tip
	}
	left, right := l.next().SplitLeft(0.58 * l.r.W)
	l.add(item{r: left, text: name + ": " + formatNumber(units(n, army)), dim: true, tip: tip})
	if known {
		points := sim.RobotPoints(army)
		days := formatBuildTime(points / w.IndustryPoints(c))
		l.add(item{r: right, text: ui.Compact(points) + ", " + days, cmd: sim.AddRobots{Colony: c.ID, Army: army},
			tip: fmt.Sprintf("Build one more: %s industry points, %s alone at today's output. It joins the projects.", formatNumber(points), days)})
	}
}

// formatRobots formats soldiers as a number of robot armies or marine
// battalions, and how many robots they are if some have losses.
func formatRobots(soldiers float64, army bool) string {
	n, one, more, size := units(soldiers, army), "robot marine battalion", "robot marine battalions", float64(sim.MarineSize)
	if army {
		one, more, size = "robot army", "robot armies", sim.ArmySize
	}
	text := formatNumber(n) + " " + more
	if n == 1 {
		text = "1 " + one
	}
	if soldiers < n*size {
		text += " (" + formatPeople(int64(soldiers)) + " robots)"
	}
	return text
}

// formatDay formats the date of t without the time of day.
func formatDay(t sim.Time) string {
	d := t.Date()
	return fmt.Sprintf("Y%d M%02d D%02d", d.Year, d.Month, d.Day)
}

// units returns how many armies or marine battalions soldiers make up, those with
// losses included.
func units(soldiers float64, army bool) float64 {
	if army {
		return math.Ceil(soldiers / sim.ArmySize)
	}
	return math.Ceil(soldiers / sim.MarineSize)
}

// formatForce formats soldiers as a number of armies or marine battalions, and
// their people if some units have losses.
func formatForce(soldiers float64, army bool) string {
	size, name := float64(sim.MarineSize), "battalions"
	if army {
		size, name = sim.ArmySize, "armies"
	}
	n := units(soldiers, army)
	switch {
	case n == 0:
		return "none"
	case n == 1:
		name = map[bool]string{true: "army", false: "battalion"}[army]
	}
	text := formatNumber(n) + " " + name
	if soldiers < n*size {
		text += " (" + formatPeople(int64(soldiers)) + " people)"
	}
	return text
}

// proposedJobs lists the targets automation proposes for colony c.
func proposedJobs(w *sim.World, c *sim.Colony) string {
	var shares []string
	for _, v := range w.AutoTarget(c) {
		shares = append(shares, fmt.Sprintf("%.0f%%", 100*v))
	}
	return strings.Join(shares, ", ")
}

// strainText returns the line about colony c's health strain with its causes,
// worst first, and its tooltip.
func strainText(w *sim.World, c *sim.Colony) (text, tip string, clr color.Color) {
	parts := slices.DeleteFunc(w.StrainParts(c), func(p sim.StrainPart) bool { return p.Amount < 0.005 })
	slices.SortStableFunc(parts, func(a, b sim.StrainPart) int { return cmp.Compare(b.Amount, a.Amount) })
	var names, amounts []string
	for _, p := range parts {
		names = append(names, p.Cause)
		amounts = append(amounts, fmt.Sprintf("%s +%.2f", p.Cause, p.Amount))
	}
	text, tip = fmt.Sprintf("Health strain: ×%.2f", w.HealthStrain(c)), strainTip
	if len(parts) > 0 {
		text += ", " + strings.Join(names, ", ")
		tip = "1 + " + strings.Join(amounts, ", ") + ".\n" + tip
	}
	return text, tip, nil
}

// uprisingText returns the line and the tooltip about the uprising at c.
func uprisingText(w *sim.World, c *sim.Colony) (text, tip string) {
	u := c.Uprising
	return fmt.Sprintf("Uprising: machines hold %.0f%%", 100*u.Held),
		fmt.Sprintf("%s, day %d. Strength: machines %s, ours %s (militia, armies and marines here and on ships in orbit, with technology).\n"+
			"What the machines hold makes nothing for us, and people die there. The longer it lasts, the more is destroyed.\n"+
			"Ships with soldiers here join the fight. Armed ships here kill machines, but some civilians too, unless they are set to bombard nothing.",
			title(u.Source.String()), u.Days, formatNumber(u.Machines), formatNumber(w.GroundDefense(c)))
}

// civilWarText returns the line and the tooltip about the civil war at c.
func civilWarText(w *sim.World, c *sim.Colony) (text, tip string) {
	cw := c.CivilWar
	return fmt.Sprintf("Civil war: rebels hold %.0f%%", 100*cw.Held),
		fmt.Sprintf("%s against the %v in power, day %d. Strength: rebels %s, ours %s (militia, armies and marines here and on ships in orbit).\n"+
			"The stronger side gains ground. What the rebels hold makes no industry and research for us. If they win, this world is an independent state at war with us.\n"+
			"Soldiers trained elsewhere are always on our side: land them here, or bring them into orbit.",
			title(cw.Faction.String()), c.Faction, cw.Days, formatNumber(w.RebelStrength(c)), formatNumber(w.GroundDefense(c)))
}

// groundWarText returns the line and the tooltip about the war that c fights
// against other colonies on its world, or nothing.
func groundWarText(w *sim.World, c *sim.Colony) (text, tip string) {
	foes := w.Foes(c)
	if c.Owner != 0 || len(foes) == 0 {
		return "", ""
	}
	return "Ground war with " + foes[0].Name,
		fmt.Sprintf("%s The two fight until one of them falls and is taken, or until there is peace. Everyone there takes part, militia included.\n"+
			"Soldiers on ships of ours in orbit land and join, once no enemy fleet and no working defense laser is there. Without more soldiers the stronger side wins.",
			groundOdds(w, c, foes[0]))
}

// groundOdds compares the strength of our colony with that of another on its
// world, as far as we know it.
func groundOdds(w *sim.World, ours, theirs *sim.Colony) string {
	strength := "unknown"
	if p := &w.Polities[theirs.Owner-1]; p.Level < 4 || p.Info >= sim.InfoPeople {
		strength = formatNumber(w.GroundStrength(theirs))
	}
	return fmt.Sprintf("Strength with technology: %s %s, %s %s.", ours.Name, formatNumber(w.GroundStrength(ours)), theirs.Name, strength)
}

const shutdownTip = "Closed, the job makes nothing, and the machines get no reinforcements from it."

const switchTip = "The rebels become the government of this world, with what they hold now, and the government becomes the rebels. Soldiers trained here change sides with them; those trained elsewhere stay ours. Costs much loyalty and some stability on every world."

const tearDown = "Tear down"

// facilityState returns the state of facility f at colony c as text with its
// tooltip, and whether it can be built there now.
func facilityState(w *sim.World, c *sim.Colony, f sim.FacilityType) (text, tip string, build bool) {
	if full, left := w.LaserHP(c); f == sim.DefenseLaser && c.Has(f) && left < full {
		return fmt.Sprintf("%.0f%% intact", 100*left/full), "", false
	}
	if c.Has(f) {
		return "built", "", false
	}
	for _, q := range c.Queue {
		if q.Builds(f) {
			return fmt.Sprintf("queued, %.0f%%", min(100, 100*q.Progress/w.ItemPoints(c.Body, &q))), "", false
		}
	}
	points, days := w.FacilityPoints(c, f), formatBuildTime(w.BuildDays(c, f))
	if err := w.SuitsSite(c, f); err != nil {
		text = "has its own field"
		if c.Type != sim.Surface {
			text = "surface only"
		}
		return text, title(err.Error()) + ".", false
	}
	return ui.Compact(points) + ", " + days, fmt.Sprintf("Build: %s industry points, %s alone at today's output.", formatNumber(points), days), true
}

// facilitiesColumn lays out a row per facility that is known or stands at
// colony c, then its terraforming.
func (s *economyScreen) facilitiesColumn(l *rowList, c *sim.Colony) {
	g, w := s.g, s.g.world
	l.head("Facilities", "A colony has each only once. A click on a price adds the facility to the end of the projects.")
	for f := range sim.NumFacilityTypes {
		if !w.FacilityAvailable(f) && !c.Has(f) {
			continue
		}
		text, tip, build := facilityState(w, c, f)
		name := facilityIcon(f) + " " + f.String()
		if f.Dangerous() {
			name += " ⚠"
		}
		r := l.next()
		left, right := r.SplitLeft(0.58 * r.W)
		it := item{r: right, text: text, tip: tip, dim: true}
		if build {
			it.cmd = sim.AddBuildItem{Colony: c.ID, Type: f}
		}
		if c.Has(f) {
			it.r, right = right.SplitLeft(right.W - 3.7*r.H)
			l.add(item{r: right, text: tearDown, tip: "Removes it at once. Nothing is refunded.", do: func() {
				cmd := sim.TearDown{Colony: c.ID, Type: f}
				g.confirm(fmt.Sprintf("Tear down the %v at %s? Nothing is refunded.", f, c.Name)+cutWarning(w, cmd), func() {
					g.overlay = nil
					g.apply(cmd)
				})
			}})
		}
		l.add(item{r: left, text: name, dim: true, tip: facilityRoles[f]}, it)
	}
	if c.Has(sim.Processor) || c.Has(sim.FieldGenerator) {
		l.toggle("Terraforming", terraformTip, c.HideTerraform, sim.ShowTerraform{Colony: c.ID, Show: c.HideTerraform})
		if !c.HideTerraform {
			s.terraformRows(l, c)
		}
	}
}

// terraformRows lists colony c's terraforming targets, water and magnetic
// field, one row each.
func (s *economyScreen) terraformRows(l *rowList, c *sim.Colony) {
	w := s.g.world
	b := &w.Bodies[c.Body]
	if c.Has(sim.Processor) {
		for t := range sim.NumAirTargets {
			now, goal, info := b.Air(t), w.AirGoal(c, t), &sim.AirTargets[t]
			mode, tip := "auto", "Set by automation. - and + set it by hand."
			if c.Air[t].Manual {
				mode, tip = "manual", "Set by hand. Click to give it back to automation."
			}
			rate := ""
			if err := w.CanChangeAir(c, t); err != nil {
				tip += "\nIdle: " + err.Error() + "."
			} else if v := w.AirRate(c, t); v != 0 {
				rate = ", " + airRate(t, v) + "/y"
				tip += "\nChanges " + airRate(t, v) + " a year."
			}
			set := func(d float64) sim.Command {
				step := airSteps[t]
				v := (math.Round(goal/step) + d) * step
				return sim.SetAirTarget{Colony: c.ID, Target: t, Value: min(max(v, info.Min), info.Max)}
			}
			row := stepper(l.next(), fmt.Sprintf("%v %s to %s%s, %s", t, strings.TrimSuffix(formatAir(t, now), " atm"), formatAir(t, goal), rate, mode), tip, set(-1), set(1))
			if c.Air[t].Manual {
				row[0].cmd, row[0].on = sim.SetAirTarget{Colony: c.ID, Target: t, Auto: true}, true
			}
			row[0].dim = true
			l.add(row...)
		}
		left := "All targets reached"
		if w.Terraforming(c) {
			left = "No surplus of life support"
			if y := w.TerraformYears(c); !math.IsInf(y, 1) {
				left = "Reached in " + formatBuildTime(y*365.25)
			}
		}
		tip := "At the present surplus of life support workers. Four times the surplus: twice as fast."
		if c.Outpost {
			tip = "It runs by itself, as if 50,000 people worked at it."
		}
		l.line(left, tip, nil)
		l.line(fmt.Sprintf("Habitability %d, at targets %d", w.Habitability(c), w.HabitabilityAtTargets(c)), "For the people here, with the water and magnetic field of today. Automatic targets suit the species of the biggest colony of ours on this world.", nil)
	}
	water := fmt.Sprintf("Water %.0f%%", 100*b.Water)
	if n := sim.CometsNeeded(b); n > 0 {
		water += fmt.Sprintf(", %d comets to 40%%", n)
	}
	l.line(water, "Ships with a tug module bring comets and asteroids (F7). An asteroid has a quarter of a comet's water.", nil)
	if c.Has(sim.FieldGenerator) {
		text := "Magnetic field: on"
		if c.FieldOff {
			text = "Magnetic field: off"
		} else if !b.Shielded() {
			text = "Magnetic field: no surplus"
		}
		l.button(text, facilityRoles[sim.FieldGenerator], sim.SetField{Colony: c.ID, On: c.FieldOff})
	}
}

// airRate formats a yearly change v of t with its sign.
func airRate(t sim.AirTarget, v float64) string {
	if t == sim.AirOxygen {
		v *= 100
	}
	text := fmt.Sprintf("%+.2g", v)
	if t == sim.AirOxygen {
		text += "%"
	}
	return text
}

// formatAir formats a value of t.
func formatAir(t sim.AirTarget, v float64) string {
	switch t {
	case sim.AirPressure:
		return fmt.Sprintf("%.3g atm", v)
	case sim.AirOxygen:
		return fmt.Sprintf("%.3g%%", 100*v)
	}
	return fmt.Sprintf("×%.3g", v)
}

// projectsColumn lays out colony c's uprising, civil or ground war, construction mode, project
// queue, and the ships and habitats it can build.
func (s *economyScreen) projectsColumn(l *rowList, c *sim.Colony) {
	g, w := s.g, s.g.world
	if u := c.Uprising; u != nil {
		text, tip := uprisingText(w, c)
		l.line(text, tip, colorHardship)
		shut := "Close"
		if u.Shutdown {
			shut = "Reopen"
		}
		l.button(fmt.Sprintf("%s %v", shut, u.Job()), shutdownTip, sim.SetShutdown{Colony: c.ID, On: !u.Shutdown})
	}
	if cw := c.CivilWar; cw != nil {
		text, tip := civilWarText(w, c)
		l.line(text, tip, colorHardship)
		l.add(item{r: l.next(), text: "Side with the " + cw.Faction.String(), tip: switchTip, do: func() {
			g.confirm(fmt.Sprintf("Side with the %v at %s? Every world loses much loyalty and some stability.", cw.Faction, c.Name), func() {
				g.apply(sim.SwitchSides{Colony: c.ID})
			})
		}})
	}
	if text, tip := groundWarText(w, c); text != "" {
		l.line(text, tip, colorHardship)
	}
	l.button("Construction: "+c.Construction.String(), constructionTip, sim.SetConstructionMode{Colony: c.ID, Mode: (c.Construction + 1) % 3})
	for i, q := range c.Proposals {
		l.button("Accept "+q.Type.String(), "Adds the proposed project to the queue.", sim.AcceptProposal{Colony: c.ID, Index: i})
	}
	if c.Type == sim.Surface {
		text, tip := infrastructureText(w, c)
		clr := color.Color(nil)
		if float64(c.Population()+1) > w.Housing(c) {
			clr = colorHardship
		}
		l.line(text, tip, clr)
	}
	goodsRows(l, w, c)
	l.toggle(fmt.Sprintf("Projects (%d)", len(c.Queue)), queueTip, c.HideQueue, sim.ShowQueue{Colony: c.ID, Show: c.HideQueue})
	if !c.HideQueue {
		g.queueRows(l, c.ID, 0, c.Body, c.Queue, w.QueueDays(c))
	}
	l.toggle("Build ships and habitats", "They join the projects.", c.HideBuild, sim.ShowBuild{Colony: c.ID, Show: c.HideBuild})
	switch {
	case c.HideBuild:
	case !c.Has(sim.Shipyard):
		l.line("Needs a shipyard", facilityRoles[sim.Shipyard], nil)
	default:
		g.orbitalRows(l, c.ID, 0, c.Body, w.IndustryPoints(c))
	}
}

// infrastructureText returns the line about the infrastructure of surface
// colony c, and its tooltip.
func infrastructureText(w *sim.World, c *sim.Colony) (text, tip string) {
	if c.Outpost {
		return "No infrastructure or room for people", "A terraformer was deployed here. Anyone here is stranded without life support unless the world is habitable. A colony ship makes this a proper colony and keeps the atmospheric processor."
	}
	people := func(v float64) string { return formatPeople(int64(v)) }
	if w.NeedsSpace(c) {
		text, tip = "Infrastructure for "+people(w.Housing(c)), spaceTip
	} else {
		text = fmt.Sprintf("Infrastructure %.0f%%, output +%.1f%%", 100*w.InfrastructureLevel(c), 100*(w.InfrastructureGain(c)-1))
		tip = fmt.Sprintf("%s\nHere it is enough for %s people.", infraTip, people(c.Infrastructure))
	}
	return text, tip + fmt.Sprintf("\nIt decays by %s a year; all the industry of the colony builds %s a year.", people(w.InfrastructureLoss(c)), people(w.InfrastructureBuilt(c)))
}

// queueRows lays out two rows per project in queue: its name with buttons to
// move and remove it, then its points and, if days is not nil, when it is
// done. The builder at body at is colony, or ship if that is not 0.
func (g *Game) queueRows(l *rowList, colony sim.ColonyID, ship sim.ShipID, at sim.BodyID, queue []sim.BuildItem, days []float64) {
	w := g.world
	for i, q := range queue {
		r := l.next()
		bw := r.H * 1.4
		name, buttons := r.SplitLeft(r.W - 3*bw)
		up, buttons := buttons.SplitLeft(bw)
		down, remove := buttons.SplitLeft(bw)
		l.add(item{r: name, text: fmt.Sprintf("%d. %s", i+1, w.ItemName(&q)), dim: true})
		if i > 0 {
			l.add(item{r: up, text: "^", tip: "Move up", cmd: sim.MoveBuildItem{Colony: colony, Ship: ship, From: i, To: i - 1}})
		}
		if i < len(queue)-1 {
			l.add(item{r: down, text: "v", tip: "Move down", cmd: sim.MoveBuildItem{Colony: colony, Ship: ship, From: i, To: i + 1}})
		}
		l.add(item{r: remove, text: "x", tip: "Remove; points spent on it are lost", cmd: sim.RemoveBuildItem{Colony: colony, Ship: ship, Index: i}})
		text := "Under way"
		if at != sim.NoBody && w.FreeHabitat(q.Habitat, at) {
			text = fmt.Sprintf("Free, %.0f%%", 100*q.Progress/w.ItemPoints(at, &q))
		} else if at != sim.NoBody {
			text = ui.Compact(q.Progress) + " of " + ui.Compact(w.ItemPoints(at, &q))
		}
		if days != nil && math.IsInf(days[i], 1) {
			text += ", waits"
		} else if days != nil {
			text += ", " + formatBuildTime(days[i])
		}
		l.line("    "+text, "Industry points spent of all, and when it is done at today's output, after the projects before it. A free habitat takes no points and goes on next to the others, one at a time.", ui.ColorDim)
	}
}

// orbitalRows lists the ship classes and habitats that the builder at body
// at, colony or ship if that is not 0, can build there with rate industry
// points a day: a button, with the price and time.
func (g *Game) orbitalRows(l *rowList, colony sim.ColonyID, ship sim.ShipID, at sim.BodyID, rate float64) {
	w := g.world
	row := func(name, tip string, points float64, free bool, cmd sim.Command) {
		cost := ui.Compact(points)
		if free {
			cost = "free"
		}
		r := l.next()
		button, price := r.SplitLeft(0.54 * r.W)
		price.X += g.p.Pad()
		price.W -= g.p.Pad()
		l.add(item{r: button, text: name, tip: tip, cmd: cmd},
			item{r: price, text: cost + ", " + formatBuildTime(w.OrbitalDays(points, rate)), dim: true, tip: "Industry points, and the time alone at today's output."})
	}
	for i, cl := range w.Classes {
		if cl.Retired || !w.ClassAvailable(&cl) || ship != 0 && !w.CanCrew(&cl, at) {
			continue
		}
		row(cl.Name, classTip(w, &cl), cl.Stats().Points, false, sim.AddShipOrder{Colony: colony, Ship: ship, Class: i})
	}
	for t := sim.StandardHabitat; t < sim.NumColonyTypes; t++ {
		if w.SuitsHabitat(t, at) == nil {
			row(t.String(), habitatTip(w, t, at), sim.Habitats[t].Points, w.FreeHabitat(t, at), sim.AddHabitatOrder{Colony: colony, Ship: ship, Type: t})
		}
	}
}

// columnShares are the widths of the economy screen's columns.
var columnShares = []float64{0.33, 0.37, 0.3}

// splitShares splits r into columns with the given shares of its width and
// pad between them.
func splitShares(r ui.Rect, shares []float64, pad float64) []ui.Rect {
	cols, x := make([]ui.Rect, len(shares)), r.X
	for i, sh := range shares {
		cols[i] = ui.Rect{X: x, Y: r.Y, W: sh*r.W - pad, H: r.H}
		x += sh * r.W
	}
	return cols
}

// headerText describes colony c in a line.
func headerText(w *sim.World, c *sim.Colony) string {
	b := &w.Bodies[c.Body]
	name, habitability := c.Name, fmt.Sprintf(", habitability %d", w.Habitability(c))
	if c.Type != sim.Surface {
		name, habitability = name+", "+c.Type.String()+" at "+b.Name, ""
	}
	return fmt.Sprintf("%s: %s of %s people%s, richness %s", name,
		formatPeople(c.Population()), formatPeople(int64(w.Housing(c))), habitability, colonyRichness(w, c))
}

// items lays out the screen for colony c: a header, tabs if its body has
// several colonies, and the columns, whose areas and clamped scrolls it
// returns too.
func (s *economyScreen) items(c *sim.Colony) (its []item, top [3]float64, cols []ui.Rect) {
	g := s.g
	area := g.frame.main.Inset(g.p.Pad())
	h := g.rowsIn(area)
	h.add(colonySwitcher(h.next(), headerText(g.world, c), g.stepSelectedColony)...)
	if own := g.world.OwnColonies(c.Body); len(own) > 1 {
		r := h.next()
		w := min(r.W/float64(len(own)), 180*g.scale)
		for i, o := range own {
			h.add(item{r: ui.Rect{X: r.X + float64(i)*w, Y: r.Y, W: w - 2*g.scale, H: r.H}, text: o.Name, on: o.ID == c.ID, tip: "Show this colony",
				do: func() { g.colony = o.ID }})
		}
	}
	if text := noContact(g.world, c.ID); text != "" {
		h.line(text, noContactTip, colorHardship)
	}
	if text := adrift(g.world, c); text != "" {
		h.line(text, "Away from any world a habitat has nothing to make indulgences, industry or research from. It keeps its people alive, and they return to their jobs at the next world.", colorHardship)
	}
	its = h.its
	_, rest := area.SplitTop(h.y - area.Y + g.p.Pad())
	cols = splitShares(rest, columnShares, 2*g.p.Pad())
	for i, fill := range []func(*rowList, *sim.Colony){s.jobsColumn, s.facilitiesColumn, s.projectsColumn} {
		l := g.rowsIn(cols[i])
		fill(l, c)
		top[i] = l.scroll(0, s.scroll[i], cols[i].Y+cols[i].H)
		its = append(its, l.its...)
	}
	return g.reachable(c, its), top, cols
}

// noColony lays out what F4 shows when the selected body has no colony of
// the player's: a message with < and > buttons, then a button per colony
// that selects it. top returns the list's scroll clamped.
func (s *economyScreen) noColony() (its []item, top float64) {
	g := s.g
	a := g.frame.main.Inset(g.p.Pad())
	text := "No body selected"
	if g.selected != sim.NoBody {
		text = "No colony of yours on " + g.world.Bodies[g.selected].Name
	}
	w, _ := g.p.Measure(text)
	rowH := g.p.RowHeight() + 2*g.scale
	r := ui.Rect{X: a.X, Y: a.Y, W: min(a.W, w+2*g.p.Pad()+2.8*g.p.RowHeight()), H: g.p.RowHeight()}
	its = colonySwitcher(r, text, g.stepSelectedColony)
	from := len(its)
	r = ui.Rect{X: a.X, Y: a.Y + 1.5*rowH, W: min(a.W, 400*g.scale), H: g.p.RowHeight()}
	for _, id := range g.ownColonies() {
		c := &g.world.Colonies[id]
		its = append(its, item{r: r, text: c.Name + ", " + formatPeople(c.Population()), tip: "Show this colony",
			do: func() { g.selectColony(id) }})
		r.Y += rowH
	}
	var rows []item
	rows, top = scrollRows(its[from:], s.scroll[0], a.Y+a.H, rowH)
	return append(its[:from], rows...), top
}

func (s *economyScreen) Update() error {
	g := s.g
	c := g.bodyColony(g.selected)
	if c == nil {
		its, top := s.noColony()
		s.scroll[0] = max(0, top-g.in.Wheel)
		g.updateItems(its)
		return nil
	}
	its, top, cols := s.items(c)
	for i, r := range cols {
		s.scroll[i] = top[i]
		if r.Contains(g.in.X, g.in.Y) {
			s.scroll[i] = max(0, top[i]-g.in.Wheel)
		}
	}
	g.updateItems(its)
	return nil
}

func (s *economyScreen) Draw(dst *ebiten.Image) {
	g := s.g
	c := g.bodyColony(g.selected)
	if c == nil {
		its, _ := s.noColony()
		g.drawItems(dst, its)
		return
	}
	its, _, _ := s.items(c)
	g.drawItems(dst, its)
}

// Tooltips of the economy screen.
const (
	goodsTip        = "A ton of foreign goods doubles the output of one worker, in every job, for 100 days. A world stores a ton of each kind per inhabitant. Automatic allocation and unruly people do not count on them for life support, so there they give a surplus."
	allocationTip   = "Share of the workers wanted in each job. Workers move toward it month by month; the less stable the world, the slower, and the more they keep to what they need of life support and indulgences instead.\nAutomatic: life support first, then indulgences, then patronage where loyalty, or the stability of the capital, would fall too low, the rest to industry and research by the weights below. Advised: proposes that for you to accept. Manual: your targets; changing one changes the others in proportion."
	lockTip         = "Locked, this target stays when another one changes. Automation ignores locks."
	weightTip       = "How automatic targets split the workers that the needs leave over. Both 0: evenly."
	societyTip      = "Hint of decadence. It rises slowly by itself and faster with a surplus of indulgences; it falls on harsh worlds, in want, and fastest during ground combat here. Higher: more indulgences needed, fewer births and workers, weaker defense."
	strainTip       = "Divides births and multiplies deaths. On a world: gravity away from 1 g, heat or cold, bad air, lack of water, radiation. In standard habitats: ×1.65 for lack of gravity. In all others: none."
	constructionTip = "Manual: you queue. Advised: proposals to accept. A colony out of contact turns automatic. Automatic: when nothing else is queued, queues the first it lacks of: entanglement relay (outside the capital's system, one per system), atmospheric processor (where the world can be improved), shipyard, fuel refinery, automated mine, fortifications, defense laser, munitions factory, magnetic field generator (where radiation costs habitability). It skips what takes more than 50 years, and never builds the rest."
	militiaTip      = "0.1% of the people, who work as usual and fight when enemies land, or machines or rebels rise. It regains 10% a day without a fight. Fortifications double the strength of all who defend the colony; decadence takes up to half."
	reserveTip      = " Soldiers sent home are reservists, who train six times as fast; a tenth of them is lost a year. At most a tenth of the people can be soldiers or in training."
	armyTip         = "An army is 1 million people, each as strong as 5 militia. They leave the workers, but need no life support. It takes 1,000 troop bays on one ship to move one.\n+ trains one for a year, however many train at the same time, or first fills up one with losses. - sends one home at once, those in training first." + reserveTip
	robotMarineTip  = "1,000 robots, as strong as a battalion of marines, also aboard ships. They take industry points instead of people, and use no supplies aboard ships. A battalion fits into a troop bay."
	robotArmyTip    = "1 million robots, as strong as an army of people. They take industry points instead of people, and use no supplies aboard ships. It takes 1,000 troop bays on one ship to move one."
	marineTip       = "A battalion is 1,000 people, each as strong as 5 militia, or 10 aboard ships and in small habitats, where armies cannot fight. One fits into a troop bay. Aboard ships they capture crippled enemy warships.\n+ trains one for two years, however many train at the same time, or first fills up one with losses. - sends one home at once, those in training first." + reserveTip
	migrationTip    = "People leave sources for destinations that have room, life support and order. Each species has its own colonies; an empty one goes to the first who come. Between colonies at the same body up to 0.5% a month move, without ships; others need passenger liners."
	terraformTip    = "The atmospheric processor changes the air toward these targets with the life support workers the colony does not need; automatic allocation gives it a fifth of the workers left over from the needs. The change is permanent. 10 K, melting or freezing water, or another class of air kill native life."
	spaceTip        = "Nobody can live in the open here, so the colony holds only as many people as it has infrastructure for. Full, it has no births and takes no one in.\nIndustry points that the projects leave over build more, up to what the world can hold. What the people use does not decay. The limit ends once habitability is above 0."
	infraTip        = "Raises life support, indulgences, industry and research, by 25% if it is enough for all the people the world can hold. Industry points that the projects leave over build it. It decays: slowly while there is little of it, fast near 100%."
	queueTip        = "Built in order with the colony's industry points; what one project leaves goes to the next. Ships and habitats (from F7) wait without a shipyard and during a blockade."
)

// airSteps is how much one button moves each terraforming target.
var airSteps = [sim.NumAirTargets]float64{sim.AirPressure: 0.25, sim.AirOxygen: 0.05, sim.AirGreenhouse: 0.1}

// facilityRoles says what each facility type does.
var facilityRoles = [sim.NumFacilityTypes]string{
	sim.Relay:            "Keeps everything in its system in contact at any distance; one per system is enough. Ships with a relay module connect to it from within their range. A world with people that loses contact leaves the polity at the next month.",
	sim.Shipyard:         "Lets the colony build ships and habitats (F7). Repairs ships in orbit by 10% a day, and scraps ships for half their points.",
	sim.Refinery:         "Fills the propellant tanks of ships in orbit for free, and at a gas or ice giant also their helium-3 tanks.",
	sim.Fortifications:   "The militia, armies and marines here fight with twice the strength. Policing makes the world more stable, and a coup succeeds less often.",
	sim.Processor:        "Changes the air of the world toward the targets on F4, with the life support workers the colony does not need.",
	sim.FieldGenerator:   "Shields the world from radiation. Takes life support workers, 5% of all before technology; without them to spare there is no field.",
	sim.PropulsionLaser:  "Pushes ships with a laser sail: they use half the propellant to leave or reach this body.",
	sim.AutomatedMine:    "Industry +25%.",
	sim.AutomatedLab:     "Research +25%. Dangerous: its machines may rise up.",
	sim.AutomatedFactory: "Industry +25%. Dangerous: its machines may rise up.",
	sim.DefenseLaser:     "Fights alien fleets within 200,000 km of this body with firepower 500 and 5,000 hit points, and is hit before the ships. No enemy troops land while it fires. Shot down it falls silent, and regains 10% a day once the enemy is gone. Stops half of all impactors.",
	sim.Munitions:        "Restocks the missiles of ships in orbit for free.",
}

// formatBuildTime formats a build time in days as months or years.
func formatBuildTime(days float64) string {
	switch {
	case math.IsInf(days, 1):
		return "never"
	case days < 60:
		return fmt.Sprintf("%.0f days", days)
	case days < 365*1.5:
		return fmt.Sprintf("%.0f months", days/30.44)
	}
	return fmt.Sprintf("%.1f years", days/365.25)
}

// formatNumber formats v rounded to an integer with thousands separators.
func formatNumber(v float64) string {
	s := strconv.FormatFloat(v, 'f', 0, 64)
	neg := s[0] == '-'
	if neg {
		s = s[1:]
	}
	var out []byte
	for i := range len(s) {
		if i > 0 && (len(s)-i)%3 == 0 {
			out = append(out, ',')
		}
		out = append(out, s[i])
	}
	if neg {
		return "-" + string(out)
	}
	return string(out)
}

// adrift says that habitat c is away from any world, and who tows it where,
// or returns "".
func adrift(w *sim.World, c *sim.Colony) string {
	if !w.Adrift(c) {
		return ""
	}
	text := "In open space"
	if w.UnderWay(c) {
		s := w.HabitatTug(c)
		text = fmt.Sprintf("In tow by %s to %s, there %v", s.Name, w.Bodies[s.Trip.Target].Name, s.Trip.Arrive)
	}
	return text + ": everybody works in life support"
}

// noContact says that colony id is out of contact and how old what we know of
// it is, or returns "" if it is in contact.
func noContact(w *sim.World, id sim.ColonyID) string {
	c := &w.Colonies[id]
	if c.Silent == nil {
		return ""
	}
	return "No contact: as of " + formatAge(w.Time-c.Silent.Since) + " ago"
}

const noContactTip = "Outside the capital's system a colony needs an entanglement relay. Until it has one it takes no orders, and its construction is automatic, to build one."

// reachable returns its, the items for colony c, without the orders if c is
// out of contact. Buttons that only change the display stay.
func (g *Game) reachable(c *sim.Colony, its []item) []item {
	if g.world.Colonies[c.ID].Silent == nil {
		return its
	}
	var out []item
	for _, it := range its {
		switch it.cmd.(type) {
		case nil, sim.ShowBuild, sim.ShowQueue, sim.ShowTerraform:
		case sim.LockJob:
			continue
		default:
			if len(it.text) == 1 {
				continue // -, +, x, ^ and v say nothing without their button
			}
			it.cmd, it.dim = nil, true
		}
		it.slide = nil
		if it.text != tearDown {
			out = append(out, it)
		}
	}
	return out
}
