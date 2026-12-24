package game

import (
	"fmt"
	"image/color"
	"math"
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

func (s *coloniesScreen) tableData() ui.Table {
	w := s.g.world
	t := ui.Table{Columns: []string{"Colony", "Body", "Type", "Population", "Life support", "Industry/d", "Research/d", "Facilities", "Contact"},
		Tips: []string{"", "", "", "", "Share of the life support need met; below 100% people die.", "Industry points a day.", "Research points a day.", "Facilities of all types.", "Without contact: how old the row is."}}
	for i := range w.Colonies {
		c, age := w.KnownColony(&w.Colonies[i])
		contact := "yes"
		if c.Owner != 0 {
			contact = "not ours"
		} else if age > 0 {
			contact = "no, " + formatAge(age)
		}
		t.Rows = append(t.Rows, []string{c.Name, w.Bodies[c.Body].Name, c.Type.String(),
			formatNumber(float64(c.Population())), formatMet(w, c, sim.JobLifeSupport), formatPoints(w.IndustryPoints(c)), formatPoints(w.ResearchPoints(c)), strconv.Itoa(c.FacilityCount()), contact})
	}
	return t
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
		g.pickColony(&s.clicks, sim.ColonyID(i))
	}
	return nil
}

func (s *coloniesScreen) Draw(dst *ebiten.Image) {
	s.g.p.Table(dst, s.area(), s.tableData(), &s.table)
}

// economyScreen (F4) shows one colony's jobs, society, facilities and
// construction.
type economyScreen struct {
	g                *Game
	jobs, facilities ui.TableView
	scroll           [2]float64 // rows scrolled in the build list and the queue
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
}

// updateItems runs the first clicked item's command or action.
// It also keeps the tooltip of the item under the cursor for drawFrame.
func (g *Game) updateItems(its []item) {
	for _, it := range its {
		if !it.r.Contains(g.in.X, g.in.Y) {
			continue
		}
		if it.tip != "" {
			g.itemTip = it.tip
		}
		if it.box == nil {
			x, y := g.itemText(it)
			if name := g.p.IconAt(it.text, x, y, g.in.X, g.in.Y); name != "" {
				g.itemTip = name
			}
		}
	}
	for _, it := range its {
		if (it.cmd != nil || it.do != nil) && g.in.Clicked(it.r) {
			if it.cmd != nil {
				// Some refusals depend on the trip or the state, so show them.
				if err := g.world.Apply(it.cmd); err != nil {
					g.notify(err.Error())
				}
			} else {
				it.do()
			}
			return
		}
	}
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
	n := line(rows[len(rows)-1]) + 1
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
		if it.box != nil {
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
			g.p.Label(dst, it.text, x, y, clr)
		} else {
			g.p.Button(dst, it.r, it.text, it.r.Contains(g.in.X, g.in.Y), it.on)
		}
	}
}

// columns returns the three columns of the screen: jobs, facilities,
// and construction (automation, build buttons, queue).
func (s *economyScreen) columns() []ui.Rect {
	r := s.g.frame.main.Inset(s.g.p.Pad())
	var cols []ui.Rect
	for _, share := range []float64{0.3, 0.4, 0.3} {
		var c ui.Rect
		c, r = r.SplitLeft(share * s.g.frame.main.W)
		c.W -= s.g.p.Pad()
		cols = append(cols, c)
	}
	return cols
}

// targetColumn is the column of the job table with the - and + buttons.
const targetColumn = 2

// jobTable lists colony c's jobs, one row each.
func jobTable(w *sim.World, c *sim.Colony) ui.Table {
	t := ui.Table{Columns: []string{"Job", "Workers", "Target", "Result"}, Widths: []float64{1.8, 1.3, 2.2, 2},
		Tips: []string{"", "Share of the workers in the job now.", allocationTip, "Needs: the share met. Industry and research: points a day."}}
	for j := range sim.NumJobs {
		result := ""
		switch j {
		case sim.JobIndustry:
			result = formatPoints(w.IndustryPoints(c)) + "/d"
		case sim.JobResearch:
			result = formatPoints(w.ResearchPoints(c)) + "/d"
		default:
			result = formatMet(w, c, j) + " met"
		}
		t.Rows = append(t.Rows, []string{j.String(), formatShare(c.Share[j]), formatShare(c.Target[j]), result})
		t.RowTips = append(t.RowTips, jobTip(w, c, j))
	}
	return t
}

// jobTip explains job j at colony c.
func jobTip(w *sim.World, c *sim.Colony, j sim.Job) string {
	tip := jobTips[j]
	if j == sim.JobLifeSupport || j == sim.JobIndulgences {
		if n := w.JobNeed(c, j); n <= 1 {
			tip += fmt.Sprintf("\nHere %s of the workers cover the need.", formatShare(n))
		} else {
			tip += "\nHere all the workers together could not cover the need."
		}
	}
	return tip
}

// jobTips says what each job does.
var jobTips = [sim.NumJobs]string{
	sim.JobLifeSupport: "Air, water, food and shelter. The need is small on habitable worlds; on hostile ones richness lowers it. Below 100% people die; a surplus raises births by up to 10%.",
	sim.JobIndulgences: "What people want beyond survival. The need rises with decadence and falls with richness. Below 100% stability falls; a surplus raises stability and decadence.",
	sim.JobIndustry:    "Industry points build ships and facilities. They grow with the square root of the workers and with richness. Unused points are lost.",
	sim.JobResearch:    "Research points for the whole empire. They grow with the square root of the workers and with richness.",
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

// splitJobs splits column r into the job table and the society lines under it.
func (s *economyScreen) splitJobs(r ui.Rect) (table, society ui.Rect) {
	p := &s.g.p
	return r.SplitTop(p.RowHeight() + p.Pad() + float64(2+sim.NumJobs)*p.RowHeight())
}

// colorHardship marks what hurts a colony.
var colorHardship = ui.ColorUrgent

// societyItems lays out what acts on colony c's people in r: how its workers
// are allocated, then its society.
func (s *economyScreen) societyItems(c *sim.Colony, r ui.Rect) []item {
	w := s.g.world
	rowH := s.g.p.RowHeight() + 2*s.g.scale
	y := r.Y
	row := func() ui.Rect { r := ui.Rect{X: r.X, Y: y, W: r.W, H: s.g.p.RowHeight()}; y += rowH; return r }
	var its []item
	line := func(text, tip string, clr color.Color) {
		its = append(its, item{r: row(), text: text, tip: tip, dim: true, clr: clr})
	}
	its = append(its, item{r: row(), text: "Workers: " + c.Allocation.String(), tip: allocationTip,
		cmd: sim.SetAllocationMode{Colony: c.ID, Mode: (c.Allocation + 1) % 3}})
	if c.Allocation == sim.Advised {
		var shares []string
		for _, v := range w.AutoTarget(c) {
			shares = append(shares, formatShare(v))
		}
		its = append(its, item{r: row(), text: "Accept " + strings.Join(shares, ", "), tip: "Proposed targets, in the order of the table.",
			cmd: sim.AcceptAllocation{Colony: c.ID}})
	}
	a, b := c.IndustryWeight, c.ResearchWeight
	set := func(industry, research float64) sim.Command {
		return sim.SetJobWeights{Colony: c.ID, Industry: max(0, industry), Research: max(0, research)}
	}
	its = append(its, stepper(row(), fmt.Sprintf("  industry: %g", a), weightTip, set(a-1, b), set(a+1, b))...)
	its = append(its, stepper(row(), fmt.Sprintf("  research: %g", b), weightTip, set(a, b-1), set(a, b+1))...)
	line(fmt.Sprintf("%s workers; %.1f%% change jobs a month", formatPeople(int64(w.Workers(c))), 100*w.LaborSpeed(c)),
		"Faster with stability, under some governments and with some technologies.", colorText)
	y += rowH / 2
	its = append(its, item{r: row(), text: "Society", tip: "What acts on this colony's people."})
	clr := colorText
	if float64(c.Population()) > w.Housing(c) {
		clr = colorHardship
	}
	line(fmt.Sprintf("Room: %s of %s people", formatPeople(c.Population()), formatPeople(int64(w.Housing(c)))),
		"Births fall as a colony fills up and stop at the limit.", clr)
	line(fmt.Sprintf("Stability: %.0f", c.Stability), "See F6 for its parts.", colorText)
	society := "Society: " + sim.SocietyHint(c)
	if w.BirthsBelowDeaths(c) {
		society += ", births below deaths"
	}
	line(society, societyTip, colorText)
	line(fmt.Sprintf("Health strain: ×%.2f", w.HealthStrain(c)), strainTip, colorText)
	if w.Time < c.VolcanoUntil {
		line("Volcanic winter until "+c.VolcanoUntil.String(), "Life support takes 10% more of the workers.", colorHardship)
	}
	if w.Time < c.FlareUntil {
		line("Stellar flare damage until "+c.FlareUntil.String(), "Industry and research are halved.", colorHardship)
	}
	return its
}

// stepper lays out in r text, then - and + buttons running minus and plus.
func stepper(r ui.Rect, text, tip string, minus, plus sim.Command) []item {
	bw := r.H * 1.4
	return []item{
		{r: ui.Rect{X: r.X, Y: r.Y, W: r.W - 2*bw, H: r.H}, text: text, tip: tip},
		{r: ui.Rect{X: r.X + r.W - 2*bw, Y: r.Y, W: bw, H: r.H}, text: "-", cmd: minus},
		{r: ui.Rect{X: r.X + r.W - bw, Y: r.Y, W: bw, H: r.H}, text: "+", cmd: plus},
	}
}

// targetStep is how much one job target button moves, share of the workers.
const targetStep = 0.01

// targetItems returns - and + buttons in the target cells of the job table
// t in r, for the rows shown.
func (s *economyScreen) targetItems(c *sim.Colony, t *ui.Table, r ui.Rect) []item {
	var its []item
	idx, rows := s.g.p.Shown(r, t, &s.jobs)
	for k, i := range idx {
		cell := t.Cells(rows[k])[targetColumn]
		bw := cell.H
		set := func(d float64) sim.Command {
			return sim.SetJobTarget{Colony: c.ID, Job: sim.Job(i), Share: min(max(c.Target[i]+d, 0), 1)}
		}
		its = append(its,
			item{r: ui.Rect{X: cell.X + cell.W - 2*bw, Y: cell.Y, W: bw, H: cell.H}, text: "-", cmd: set(-targetStep), tip: "Target -1%; an automatic colony turns manual"},
			item{r: ui.Rect{X: cell.X + cell.W - bw, Y: cell.Y, W: bw, H: cell.H}, text: "+", cmd: set(targetStep), tip: "Target +1%; an automatic colony turns manual"})
	}
	return its
}

// uprisingText returns the line and the tooltip about the uprising at c.
func uprisingText(w *sim.World, c *sim.Colony) (text, tip string) {
	u := c.Uprising
	return fmt.Sprintf("Uprising: machines hold %.0f%%", 100*u.Held),
		fmt.Sprintf("%s, day %d. Strength: machines %s, ours %s (garrison and landed troops, with technology).\n"+
			"What the machines hold makes nothing for us, and people die there. The longer it lasts, the more is destroyed.\n"+
			"Ships with troops here join the fight. Armed ships here ordered to bombard kill machines, but civilians too.",
			title(u.Source.String()), u.Days, formatNumber(u.Machines), formatNumber(w.UprisingDefense(c)))
}

const shutdownTip = "Closed, the job makes nothing, and the machines get no reinforcements from it."

// tearColumn is the column of the facility table with the tear-down buttons.
const tearColumn = 1

// facilityTable lists the facilities of colony c.
func facilityTable(w *sim.World, c *sim.Colony) ui.Table {
	t := ui.Table{Columns: []string{"Facility", ""}, Widths: []float64{3, 1}, Tips: []string{"What stands here. Build more in the column to the right.", ""}}
	for _, f := range standing(c) {
		name := f.String()
		if full, left := w.LaserHP(c); f == sim.DefenseLaser && left < full {
			name += fmt.Sprintf(" (%.0f%% intact)", 100*left/full)
		}
		t.Rows = append(t.Rows, []string{name, ""})
		t.RowTips = append(t.RowTips, facilityRoles[f])
	}
	return t
}

// standing returns the facilities colony c has, in the order of the table.
func standing(c *sim.Colony) []sim.FacilityType {
	var fs []sim.FacilityType
	for f := range sim.NumFacilityTypes {
		if c.Has(f) {
			fs = append(fs, f)
		}
	}
	return fs
}

const tearDown = "Tear down"

// tearItems returns a tear-down button for each row of the facility table t
// shown in r.
func (s *economyScreen) tearItems(c *sim.Colony, t *ui.Table, r ui.Rect) []item {
	var its []item
	fs := standing(c)
	idx, rows := s.g.p.Shown(r, t, &s.facilities)
	for k, i := range idx {
		f := fs[i]
		its = append(its, item{r: t.Cells(rows[k])[tearColumn], text: tearDown, tip: "Removes it at once. Nothing is refunded.",
			do: func() {
				s.g.confirm(fmt.Sprintf("Tear down the %v at %s? Nothing is refunded.", f, c.Name), func() {
					s.g.overlay = nil
					if err := s.g.world.Apply(sim.TearDown{Colony: c.ID, Type: f}); err != nil {
						s.g.notify(err.Error())
					}
				})
			}})
	}
	return its
}

// terraformItems lists colony c's terraforming targets, water and magnetic
// field, one row each.
func (s *economyScreen) terraformItems(c *sim.Colony, row func() ui.Rect) (its []item) {
	w := s.g.world
	b := &w.Bodies[c.Body]
	label := func(text, tip string) { its = append(its, item{r: row(), text: text, tip: tip, dim: true}) }
	if c.Has(sim.Processor) {
		for t := range sim.NumAirTargets {
			now, goal, info := b.Air(t), w.AirGoal(c, t), &sim.AirTargets[t]
			tip := "Set by automation. - and + set it by hand."
			if c.Air[t].Manual {
				tip = "Set by hand. Click to give it back to automation."
			}
			if err := w.CanChangeAir(c, t); err != nil {
				tip += "\nIdle: " + err.Error() + "."
			} else {
				tip += "\nChanges " + formatAir(t, w.AirRate(c, t)) + " a year."
			}
			set := func(d float64) sim.Command {
				step := airSteps[t]
				v := (math.Round(goal/step) + d) * step
				return sim.SetAirTarget{Colony: c.ID, Target: t, Value: min(max(v, info.Min), info.Max)}
			}
			row := stepper(row(), fmt.Sprintf("%v %s to %s", t, strings.TrimSuffix(formatAir(t, now), " atm"), formatAir(t, goal)), tip, set(-1), set(1))
			if c.Air[t].Manual {
				row[0].cmd, row[0].on = sim.SetAirTarget{Colony: c.ID, Target: t, Auto: true}, true
			}
			its = append(its, row...)
		}
		left := "all targets reached"
		if w.Terraforming(c) {
			left = "no surplus of life support"
			if y := w.TerraformYears(c); !math.IsInf(y, 1) {
				left = fmt.Sprintf("%.0f years left", math.Ceil(y))
			}
		}
		label("  "+left, "At the present surplus of life support workers. Four times the surplus: twice as fast.")
		label(fmt.Sprintf("  habitability %d, at targets %d", b.Habitability, w.HabitabilityAtTargets(c)), "With the water and magnetic field of today.")
	}
	water := fmt.Sprintf("  water %.0f%%", 100*b.Water)
	if n := sim.CometsNeeded(b); n > 0 {
		water += fmt.Sprintf(", %d comets to 40%%", n)
	}
	label(water, "Ships with a tug module bring comets and asteroids (F7). An asteroid has a quarter of a comet's water.")
	if c.Has(sim.FieldGenerator) {
		text := "Magnetic field: on"
		if c.FieldOff {
			text = "Magnetic field: off"
		} else if !b.Shielded() {
			text = "Magnetic field: no surplus"
		}
		its = append(its, item{r: row(), text: text, cmd: sim.SetField{Colony: c.ID, On: c.FieldOff}, tip: facilityRoles[sim.FieldGenerator]})
	}
	return its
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

// items lays out the construction column for colony c: automation, then
// the build buttons and the queue, each a scrolling list. top returns the
// lists' scroll clamped, and lists their areas, for the mouse wheel.
func (s *economyScreen) items(c *sim.Colony) (its []item, top [2]float64, lists [2]ui.Rect) {
	p, cols := &s.g.p, s.columns()
	rowH := p.RowHeight() + 2*s.g.scale

	col := cols[2]
	y := col.Y
	row := func() ui.Rect { r := ui.Rect{X: col.X, Y: y, W: col.W, H: p.RowHeight()}; y += rowH; return r }
	its = append(its, colonySwitcher(row(), c.Name+", "+formatPeople(c.Population()), s.g.stepSelectedColony)...)
	if text := noContact(s.g.world, c.ID); text != "" {
		its = append(its, item{r: row(), text: text, tip: noContactTip, dim: true, clr: colorHardship})
	}
	if u := c.Uprising; u != nil {
		text, tip := uprisingText(s.g.world, c)
		its = append(its, item{r: row(), text: text, tip: tip, dim: true, clr: colorHardship})
		shut := "Close"
		if u.Shutdown {
			shut = "Reopen"
		}
		its = append(its, item{r: row(), text: fmt.Sprintf("%s %v", shut, u.Job()), cmd: sim.SetShutdown{Colony: c.ID, On: !u.Shutdown}, tip: shutdownTip})
	}
	a := c.Construction
	// toggled adds a row: a button running cmd, then a show/hide button.
	toggled := func(text, tip string, cmd sim.Command, hidden bool, show sim.Command) {
		r := row()
		bw := r.H * 2.8
		toggle := "hide"
		if hidden {
			toggle = "show"
		}
		its = append(its, item{r: ui.Rect{X: r.X, Y: r.Y, W: r.W - bw, H: r.H}, text: text, cmd: cmd, tip: tip},
			item{r: ui.Rect{X: r.X + r.W - bw, Y: r.Y, W: bw, H: r.H}, text: toggle, cmd: show})
	}
	its = append(its, item{r: row(), text: "Construction: " + a.String(), tip: constructionTip,
		cmd: sim.SetConstructionMode{Colony: c.ID, Mode: (a + 1) % 3}})
	its = append(its, item{r: row(), text: "Resettlement: " + c.Migration.String(), cmd: sim.SetMigrationRole{Colony: c.ID, Role: sim.NextMigrationRole(c.Migration)}, tip: migrationTip})
	if c.Has(sim.Processor) || c.Has(sim.FieldGenerator) {
		toggled("Terraforming", terraformTip, nil, c.HideTerraform, sim.ShowTerraform{Colony: c.ID, Show: c.HideTerraform})
		if !c.HideTerraform {
			its = append(its, s.terraformItems(c, row)...)
		}
	}
	// Build buttons in the upper half of what is left, then the queue. Either
	// list collapses with its header's show/hide button; the other then takes
	// the space.
	bottom := col.Y + col.H
	toggled("Build", "Click a facility to add it to the end of the queue. A colony has each only once. Ships and habitats: F7.", nil, c.HideBuild,
		sim.ShowBuild{Colony: c.ID, Show: c.HideBuild})
	from := len(its)
	listTop := y
	if !c.HideBuild {
		for t := range sim.NumFacilityTypes {
			w := s.g.world
			if !w.FacilityAvailable(t) || w.SuitsSite(c, t) != nil {
				continue
			}
			tip := facilityRoles[t] + fmt.Sprintf("\nCosts %s industry points: %s here, alone.", formatPoints(w.FacilityPoints(c, t)), formatBuildTime(w.BuildDays(c, t)))
			its = append(its, item{r: row(), text: "+ " + t.String(), cmd: sim.AddBuildItem{Colony: c.ID, Type: t}, tip: tip})
		}
	}
	mid := listTop + (bottom-listTop)/2
	if c.HideQueue {
		mid = bottom // the collapsed queue's space goes to the build list
	}
	var rows []item
	rows, top[0] = scrollRows(its[from:], s.scroll[0], mid, rowH)
	its = append(its[:from], rows...)
	lists[0] = ui.Rect{X: col.X, Y: listTop, W: col.W, H: mid - listTop}
	if c.HideBuild {
		lists[0].H = 0
	}
	y = its[len(its)-1].r.Y + rowH*1.5

	toggled("Queue", queueTip, nil, c.HideQueue, sim.ShowQueue{Colony: c.ID, Show: c.HideQueue})
	if !c.HideQueue {
		from = len(its)
		listTop = y
		for i, q := range c.Queue {
			r := row()
			bw := r.H * 1.4
			total := s.g.world.ItemPoints(c.Body, &q)
			text := fmt.Sprintf("%s %.0f%%", s.g.world.ItemName(&q), min(100, 100*q.Progress/total))
			tip := fmt.Sprintf("%s of %s industry points.", formatNumber(q.Progress), formatNumber(total))
			its = append(its, item{r: ui.Rect{X: r.X, Y: r.Y, W: r.W - 2*bw, H: r.H}, text: text, tip: tip})
			if i > 0 {
				its = append(its, item{r: ui.Rect{X: r.X + r.W - 2*bw, Y: r.Y, W: bw, H: r.H}, text: "^", tip: "Move up",
					cmd: sim.MoveBuildItem{Colony: c.ID, From: i, To: i - 1}})
			}
			its = append(its, item{r: ui.Rect{X: r.X + r.W - bw, Y: r.Y, W: bw, H: r.H}, text: "x", tip: "Remove; points spent on it are lost", cmd: sim.RemoveBuildItem{Colony: c.ID, Index: i}})
		}
		if len(c.Proposals) > 0 {
			its = append(its, item{r: row(), text: "Proposed", tip: "Advised construction proposes; Accept adds to the queue."})
			for i, q := range c.Proposals {
				its = append(its, item{r: row(), text: "Accept " + q.Type.String(), cmd: sim.AcceptProposal{Colony: c.ID, Index: i}})
			}
		}

		rows, top[1] = scrollRows(its[from:], s.scroll[1], bottom, rowH)
		its = append(its[:from], rows...)
		lists[1] = ui.Rect{X: col.X, Y: listTop, W: col.W, H: bottom - listTop}
	}
	return its, top, lists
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
	cols := s.columns()
	jt, ft := jobTable(g.world, c), facilityTable(g.world, c)
	var society ui.Rect
	cols[0], society = s.splitJobs(cols[0])
	s.jobs.Update(&g.p, cols[0], &jt, g.in, g.keys)
	s.facilities.Update(&g.p, cols[1], &ft, g.in, g.keys)
	g.typing = g.typing || s.jobs.Focused || s.facilities.Focused
	for i, t := range []*ui.Table{&jt, &ft} {
		v := []*ui.TableView{&s.jobs, &s.facilities}[i]
		if tip := g.p.Tip(cols[i], t, v, g.in.X, g.in.Y); tip != "" {
			g.itemTip = tip
		}
	}
	its, top, lists := s.items(c)
	for i, r := range lists {
		s.scroll[i] = top[i]
		if r.Contains(g.in.X, g.in.Y) {
			s.scroll[i] = max(0, top[i]-g.in.Wheel)
		}
	}
	its = append(its, s.societyItems(c, society)...)
	its = append(its, s.tearItems(c, &ft, cols[1])...)
	g.updateItems(g.reachable(c, append(its, s.targetItems(c, &jt, cols[0])...)))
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
	cols := s.columns()
	jt := jobTable(g.world, c)
	var society ui.Rect
	cols[0], society = s.splitJobs(cols[0])
	g.p.Table(dst, cols[0], jt, &s.jobs)
	ft := facilityTable(g.world, c)
	g.p.Table(dst, cols[1], ft, &s.facilities)
	its, _, _ := s.items(c)
	its = append(its, s.societyItems(c, society)...)
	its = append(its, s.tearItems(c, &ft, cols[1])...)
	g.drawItems(dst, g.reachable(c, append(its, s.targetItems(c, &jt, cols[0])...)))
}

// Tooltips of the economy screen.
const (
	allocationTip   = "Share of the workers wanted in each job. Workers move toward it month by month.\nAutomatic: life support first, then indulgences, the rest to industry and research by the weights below. Advised: proposes that for you to accept. Manual: your targets; changing one changes the others in proportion."
	weightTip       = "How automatic targets split the workers that the needs leave over. Both 0: evenly."
	societyTip      = "Hint of decadence. It rises slowly by itself and faster with a surplus of indulgences; it falls on harsh worlds, in want, and fastest during ground combat here. Higher: more indulgences needed, fewer births and workers, weaker defense."
	strainTip       = "Divides births and multiplies deaths. On a world: gravity away from 1 g, heat or cold, bad air, lack of water, radiation. In standard habitats: ×1.65 for lack of gravity. In all others: none."
	constructionTip = "Manual: you queue. Advised: proposals to accept. A colony out of contact turns automatic. Automatic: when nothing else is queued, queues the first it lacks of: entanglement relay (outside the capital's system), atmospheric processor (where the world can be improved), shipyard, fuel refinery, automated mine, fortifications, defense laser, magnetic field generator (where radiation costs habitability). It skips what takes more than 50 years, and never builds the rest."
	migrationTip    = "People leave sources for destinations that have room, life support and stability: up to 0.5% a month between colonies at the same body, without ships, and by passenger liner to others."
	terraformTip    = "The atmospheric processor changes the air toward these targets with the life support workers the colony does not need; automatic allocation gives it a fifth of the workers left over from the needs. The change is permanent. 10 K, melting or freezing water, or another class of air kill native life."
	queueTip        = "Built in order with the colony's industry points; what one project leaves goes to the next. Ships and habitats (from F7) wait without a shipyard and during a blockade."
)

// airSteps is how much one button moves each terraforming target.
var airSteps = [sim.NumAirTargets]float64{sim.AirPressure: 0.25, sim.AirOxygen: 0.05, sim.AirGreenhouse: 0.1}

// facilityRoles says what each facility type does.
var facilityRoles = [sim.NumFacilityTypes]string{
	sim.Relay:            "Keeps the colony in contact at any distance, and with it ships without a relay in orbit here and ships with one within its range. With planetary administration also no stability penalty for distance from the capital.",
	sim.Shipyard:         "Lets the colony build ships and habitats (F7). Repairs ships in orbit by 10% a day, and scraps ships for half their points.",
	sim.Refinery:         "Fills the propellant tanks of ships in orbit for free, and at a gas or ice giant also their helium-3 tanks.",
	sim.Fortifications:   "Garrison ×2 and +5 stability from policing.",
	sim.Processor:        "Changes the air of the world toward the targets on F4, with the life support workers the colony does not need.",
	sim.FieldGenerator:   "Shields the world from radiation. Takes life support workers, 5% of all before technology; without them to spare there is no field.",
	sim.PropulsionLaser:  "Pushes ships with a laser sail: they use half the propellant to leave or reach this body.",
	sim.AutomatedMine:    "Industry +25%.",
	sim.AutomatedLab:     "Research +25%. Dangerous: its machines may rise up.",
	sim.AutomatedFactory: "Industry +25%. Dangerous: its machines may rise up.",
	sim.DefenseLaser:     "Fights alien fleets at this body with firepower 500 and 5,000 hit points, and is hit before the ships. No enemy troops land while it fires. Shot down it falls silent, and regains 10% a day once the enemy is gone. Stops half of all impactors.",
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
		default:
			if len(it.text) == 1 {
				continue // -, +, x and ^ say nothing without their button
			}
			it.cmd, it.dim = nil, true
		}
		if it.text != tearDown {
			out = append(out, it)
		}
	}
	return out
}
