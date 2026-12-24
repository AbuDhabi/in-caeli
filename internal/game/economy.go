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
	t := ui.Table{Columns: []string{"Colony", "Body", "Type", "Population", "Food met", "Facilities"},
		Tips: []string{"", "", "", "", "Share of the food need met last month.", "Whole facilities of all types."}}
	for _, c := range w.Colonies {
		food := 1.0
		if len(c.Pops) > 0 {
			food = c.Pops[0].Needs[sim.NeedFood]
		}
		t.Rows = append(t.Rows, []string{c.Name, w.Bodies[c.Body].Name, c.Type.String(),
			formatNumber(float64(c.Population())), fmt.Sprintf("%.0f%%", 100*food), strconv.Itoa(facilityCount(&c))})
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

// economyScreen (F4) shows one colony's stockpile, facilities and construction.
type economyScreen struct {
	g                 *Game
	stock, facilities ui.TableView
	scroll            [2]float64 // rows scrolled in the build list and the queue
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

// columns returns the three columns of the screen: stockpile, facilities,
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

func (s *economyScreen) stockTable(c *sim.Colony) ui.Table {
	t := ui.Table{Columns: []string{"Good", "Stock t", "Made/d", "Used/d"}, Widths: []float64{1.5, 1.8, 1.6, 1.6},
		Tips: []string{"Hover an icon for its name. ! marks a good that ran short last day.", "Tonnes in stock.", "Tonnes made last day.", "Tonnes used last day, construction included."}}
	for r := range sim.NumResources {
		if c.Stock[r] == 0 && c.Produced[r] == 0 && c.Consumed[r] == 0 {
			continue
		}
		name := icon(r)
		if c.Short[r] {
			name += " !"
		}
		t.Rows = append(t.Rows, []string{name, ui.Compact(c.Stock[r]), ui.Compact(c.Produced[r]), ui.Compact(c.Consumed[r])})
		tip := ""
		if c.Short[r] {
			tip = "Short last day: a facility input or a need lacked it."
		}
		t.RowTips = append(t.RowTips, tip)
	}
	return t
}

// needLines is how many rows the summary under the stock table takes: a
// gap, the needs heading and one line each for power and the four needs,
// then a gap, the local effects heading and one line each for free
// workers, society and gravity strain.
const needLines = 12

// splitStock splits column r into the stock table, sized for rows rows,
// and the needs summary under it. The table keeps at least half of r and
// scrolls when its rows do not fit.
func (s *economyScreen) splitStock(r ui.Rect, rows int) (table, needs ui.Rect) {
	p := &s.g.p
	rowH := p.RowHeight() + 2*s.g.scale
	h := p.RowHeight() + p.Pad() + float64(1+rows)*p.RowHeight()
	h = max(min(h, r.H-needLines*rowH), r.H/2)
	return r.SplitTop(h)
}

// Colors of the needs summary.
var (
	colorHardship   = ui.ColorUrgent
	colorProsperous = color.RGBA{0x5c, 0xc8, 0x7a, 0xff}
)

// needColor returns the color of a need met by share v: hardship below
// sim.HardshipNeeds, prosperous from sim.ProsperousNeeds, else plain text.
func needColor(v float64) color.Color {
	switch {
	case v < sim.HardshipNeeds:
		return colorHardship
	case v >= sim.ProsperousNeeds:
		return colorProsperous
	}
	return colorText
}

// needItems lays out the summary of colony c in r: power now and the needs
// met last month, then the local effects on the workforce.
func (s *economyScreen) needItems(c *sim.Colony, r ui.Rect) []item {
	w := s.g.world
	rowH := s.g.p.RowHeight() + 2*s.g.scale
	y := r.Y + rowH/2
	var its []item
	line := func(text, tip string, clr color.Color) {
		its = append(its, item{r: ui.Rect{X: r.X, Y: y, W: r.W, H: s.g.p.RowHeight()}, text: text, tip: tip, dim: true, clr: clr})
		y += rowH
	}
	thresholds := fmt.Sprintf("Red below %.0f%% (hardship), green from %.0f%% (prosperity: every need at least this).",
		100*sim.HardshipNeeds, 100*sim.ProsperousNeeds)
	heading := func(text, tip string) {
		its = append(its, item{r: ui.Rect{X: r.X, Y: y, W: r.W, H: s.g.p.RowHeight()}, text: text, tip: tip})
		y += rowH
	}
	heading("Needs met", "Power is the last day's; the needs are last month's, which drive growth, prosperity and decadence.\n"+thresholds)
	pm := c.PowerMet()
	line("Power: "+formatPercent(pm), fmt.Sprintf("Plants supplied %s of %s MW the staffed facilities wanted. Every facility works at this share.",
		formatNumber(c.PowerSupply), formatNumber(c.PowerDemand)), needColor(pm))
	needs := [sim.NumNeeds]float64{1, 1, 1, 1}
	if len(c.Pops) > 0 {
		needs = c.Pops[0].Needs
	}
	for _, n := range []struct {
		i         int
		name, tip string
	}{
		{sim.NeedFood, "Food", "Food eaten against what people need. Hunger kills."},
		{sim.NeedShelter, "Housing", fmt.Sprintf("Homes against people; now %s homes for %s people. Crowding stops births.",
			formatPeople(int64(w.Housing(c))), formatPeople(c.Population()))},
		{sim.NeedSafety, "Safety", "Comes from stability."},
		{sim.NeedGoods, "Consumer goods", "Consumer goods used against what people want."},
	} {
		line(n.name+": "+formatPercent(needs[n.i]), n.tip, needColor(needs[n.i]))
	}
	y += rowH / 2
	heading("Local effects", "What acts on this colony's people and workforce.")
	free := w.FreeWorkers(c)
	clr := colorText
	if free < sim.MinFreeWorkers {
		clr = colorHardship
	}
	line("Free workers: "+formatPeople(int64(max(0, free))), fmt.Sprintf("Workers no facility took on the last day. Below %s, automation builds only to fix food and power.",
		formatPeople(sim.MinFreeWorkers)), clr)
	society := "Society: " + sim.SocietyHint(c)
	if w.BirthsBelowDeaths(c) {
		society += ", births below deaths"
	}
	line(society, societyTip, colorText)
	line(fmt.Sprintf("Gravity strain: ×%.2f", w.GravityStrain(c)), gravityTip, colorText)
	return its
}

// uprisingText returns the line and the tooltip about the uprising at c.
func uprisingText(w *sim.World, c *sim.Colony) (text, tip string) {
	u := c.Uprising
	return fmt.Sprintf("Uprising: machines hold %.0f%%", 100*u.Held),
		fmt.Sprintf("%s, day %d. Strength: machines %s, ours %s (garrison and landed troops, with technology).\n"+
			"What the machines hold makes nothing for us, and people die there. The longer it lasts, the more is destroyed.\n"+
			"Ships with troops here join the fight. Armed ships here ordered to bombard kill machines, but civilians too.",
			sim.Techs[u.Tech].Name, u.Days, formatNumber(u.Machines), formatNumber(w.UprisingDefense(c)))
}

const shutdownTip = "Closed ones make nothing, with or without staff, and the machines get no reinforcements from them."

// facilityTable lists colony c's facilities and the ones it could get, row
// i for rows[i]. Mines show what is left of their deposit, and deposits that
// cannot be mined yet get a row with 0 mines after them.
func facilityTable(w *sim.World, c *sim.Colony) (t ui.Table, rows []sim.Facility) {
	rows = w.FacilityRows(c)
	t = ui.Table{Columns: []string{"Facility", "Product", "Count", "Staff", "Weight", "Target"}, Widths: []float64{2.4, 2.9, 1.1, 1.2, 2.1, 2.1},
		Tips: []string{"", "What it makes. Mines: deposit left.", "Facilities here; a fraction is a partial one, which works only once whole.",
			"Share of full staff last day.", staffingTip, targetTip}}
	deposits := w.Bodies[c.Body].Deposits
	left := func(r sim.Resource) string {
		t := 0.0
		for _, d := range deposits {
			if d.Resource == r {
				t += d.Amount
			}
		}
		if t == 0 {
			return icon(r) + " (none)"
		}
		return fmt.Sprintf("%s (%s)", icon(r), formatTonnes(t))
	}
	mined := map[sim.Resource]bool{}
	for _, f := range rows {
		product := ""
		switch {
		case f.Type.IsMine():
			product, mined[f.Product] = left(f.Product), true
		case len(sim.Facilities[f.Type].Products) > 0:
			product = icon(f.Product)
		}
		weight := ""
		if hasWeight(f) {
			weight = strconv.FormatFloat(f.Weight, 'g', 3, 64)
		}
		staff := formatPercent(f.Staffed)
		if f.Count == 0 {
			staff = "" // a partial facility has no staff
		}
		t.Rows = append(t.Rows, []string{f.Type.String(), product, strconv.FormatFloat(f.Amount(), 'f', -1, 64), staff, weight, strconv.Itoa(f.Target)})
	}
	for _, d := range deposits {
		if !mined[d.Resource] && d.Amount > 0 {
			mined[d.Resource] = true
			t.Rows = append(t.Rows, []string{sim.Mine.String(), left(d.Resource), "0", "", "", ""})
		}
	}
	return t, rows
}

// hasWeight reports whether row f shows a staffing weight: power plants
// have none, and a row without facilities has nothing to staff.
func hasWeight(f sim.Facility) bool { return !f.Type.IsPower() && f.Amount() > 0 }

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
	if len(c.Pops) > 0 {
		needs := c.Pops[0].Needs
		its[len(its)-3].tip = fmt.Sprintf("Needs met last month: food %.0f%%, shelter %.0f%%, safety %.0f%%, consumer goods %.0f%%",
			100*needs[sim.NeedFood], 100*needs[sim.NeedShelter], 100*needs[sim.NeedSafety], 100*needs[sim.NeedGoods])
	}
	if u := c.Uprising; u != nil {
		text, tip := uprisingText(s.g.world, c)
		its = append(its, item{r: row(), text: text, tip: tip, dim: true, clr: colorHardship})
		shut := "Close"
		if u.Shutdown {
			shut = "Reopen"
		}
		its = append(its, item{r: row(), text: fmt.Sprintf("%s every %v", shut, u.Source), cmd: sim.SetShutdown{Colony: c.ID, On: !u.Shutdown}, tip: shutdownTip})
	}
	a := c.Construction
	next := sim.AutoMode((int(a.Mode) + 1) % 3)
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
	// stepper adds a row: text, then - and + buttons running minus and plus.
	stepper := func(text, tip string, minus, plus sim.Command) {
		r := row()
		bw := r.H * 1.4
		its = append(its,
			item{r: ui.Rect{X: r.X, Y: r.Y, W: r.W - 2*bw, H: r.H}, text: text, tip: tip},
			item{r: ui.Rect{X: r.X + r.W - 2*bw, Y: r.Y, W: bw, H: r.H}, text: "-", cmd: minus},
			item{r: ui.Rect{X: r.X + r.W - bw, Y: r.Y, W: bw, H: r.H}, text: "+", cmd: plus})
	}
	toggled("Construction: "+a.Mode.String(), constructionTip, sim.SetConstructionMode{Colony: c.ID, Mode: next},
		c.HideConstruction, sim.ShowConstruction{Colony: c.ID, Show: c.HideConstruction})
	if !c.HideConstruction {
		for k := range sim.NumCategories {
			stepper(fmt.Sprintf("  %v: %g", k, a.Priority[k]), "Weight of "+k.String()+" in automatic construction, against the other categories. 0: never.",
				sim.SetConstructionPriority{Colony: c.ID, Category: k, Weight: max(0, a.Priority[k]-1)},
				sim.SetConstructionPriority{Colony: c.ID, Category: k, Weight: a.Priority[k] + 1})
		}
	}
	its = append(its, item{r: row(), text: "Resettlement: " + c.Migration.String(), cmd: sim.SetMigrationRole{Colony: c.ID, Role: sim.NextMigrationRole(c.Migration)}, tip: migrationTip})
	staffing := "Staffing: automatic"
	if c.StaffManual {
		staffing = "Staffing: manual"
	}
	its = append(its, item{r: row(), text: staffing, cmd: sim.SetStaffMode{Colony: c.ID, Manual: !c.StaffManual}, tip: staffingTip})
	targets := "Facility targets: automatic"
	if c.TargetManual {
		targets = "Facility targets: manual"
	}
	its = append(its, item{r: row(), text: targets, cmd: sim.SetTargetMode{Colony: c.ID, Manual: !c.TargetManual}, tip: targetTip})
	if w := s.g.world; w.FacilityAvailable(sim.Terraformer) && sim.Terraformable(&w.Bodies[c.Body]) {
		toggled("Terraforming (weights)", "Terraformers share their work by these weights among the options that can work now.",
			nil, c.HideTerraform, sim.ShowTerraform{Colony: c.ID, Show: c.HideTerraform})
	}
	if w := s.g.world; w.FacilityAvailable(sim.Terraformer) && sim.Terraformable(&w.Bodies[c.Body]) && !c.HideTerraform {
		for o := range sim.NumTerraformOptions {
			wt := c.Terraform[o]
			text, tip := fmt.Sprintf("  %v: %g (%s)", o, wt, w.TerraformStatus(c, o)), o.Describe()+"\n"+sim.TerraformStatusHelp
			if err := w.CanTerraform(c, o); err != nil {
				tip += "\nIdle: " + err.Error() + "."
			}
			stepper(text, tip, sim.SetTerraformWeight{Colony: c.ID, Option: o, Weight: max(0, wt-1)},
				sim.SetTerraformWeight{Colony: c.ID, Option: o, Weight: wt + 1})
		}
		t := c.TargetPressure()
		stepper(fmt.Sprintf("  target %.2f atm", t), "Target pressure of the atmosphere option.",
			sim.SetAtmTarget{Colony: c.ID, Atm: max(0, t-atmStep)}, sim.SetAtmTarget{Colony: c.ID, Atm: min(sim.MaxAtmTarget, t+atmStep)})
	}
	// Build buttons in the upper half of what is left, then the queue. Either
	// list collapses with its header's show/hide button; the other then takes
	// the space.
	bottom := col.Y + col.H
	toggled("Build", "Click a facility to add it to the end of the queue.", nil, c.HideBuild,
		sim.ShowBuild{Colony: c.ID, Show: c.HideBuild})
	from := len(its)
	listTop := y
	if !c.HideBuild {
		for t := range sim.NumFacilityTypes {
			if !s.g.world.FacilityAvailable(t) {
				continue
			}
			products := sim.Facilities[t].Products
			if len(products) == 0 {
				products = []sim.Resource{0}
			}
			for _, pr := range products {
				if s.g.world.SuitsSite(c, t, pr) != nil {
					continue
				}
				tip := facilityTip(t, pr)
				if t.IsPower() {
					mw := s.g.world.PlantOutput(t, c.Body)
					tip += fmt.Sprintf("\nHere: %s MW before technology.", formatNumber(mw))
				}
				if staff, use := s.g.world.StaffNeed(), s.g.world.Modifier(sim.ModPowerUse); staff < 1 || use < 1 {
					f := &sim.Facilities[t]
					tip += fmt.Sprintf("\nWith technology: staff %s, power %s MW.", formatPeople(int64(float64(f.Workers)*staff)), formatNumber(f.Power*use))
				}
				if t == sim.RelayStation || t == sim.CompactRelay {
					n := s.g.world.RelayServes(t)
					tip += fmt.Sprintf("\nNow: one serves %s people; %s needs %.0f.", formatPeople(int64(n)), c.Name, math.Ceil(float64(c.Population())/n))
					if lag := s.g.world.RelayLag(c); lag > 0 {
						tip += fmt.Sprintf(" Too few: %d h of lag.", lag/sim.Hour)
					}
				}
				its = append(its, item{r: row(), text: "+ " + itemName(t, pr), cmd: sim.AddBuildItem{Colony: c.ID, Type: t, Product: pr},
					tip: tip})
			}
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
			pct := 100 * q.Progress / sim.Facilities[q.Type].Work
			text := fmt.Sprintf("%s %.0f%%", itemName(q.Type, q.Product), pct)
			if !q.Paid {
				text += " (waiting)"
			}
			tip := ""
			if !q.Paid {
				tip = "Waiting for its goods: " + costText(sim.Facilities[q.Type].Cost) + "."
			}
			its = append(its, item{r: ui.Rect{X: r.X, Y: r.Y, W: r.W - 2*bw, H: r.H}, text: text, tip: tip})
			if i > 0 {
				its = append(its, item{r: ui.Rect{X: r.X + r.W - 2*bw, Y: r.Y, W: bw, H: r.H}, text: "^", tip: "Move up",
					cmd: sim.MoveBuildItem{Colony: c.ID, From: i, To: i - 1}})
			}
			remove := "Remove"
			if q.Paid {
				remove = "Remove; paid goods are lost"
			}
			its = append(its, item{r: ui.Rect{X: r.X + r.W - bw, Y: r.Y, W: bw, H: r.H}, text: "x", tip: remove, cmd: sim.RemoveBuildItem{Colony: c.ID, Index: i}})
		}
		for _, o := range s.g.world.OrdersTo(c.ID, false) {
			its = append(its, item{r: row(), text: inTransit(s.g.world, o), dim: true})
		}
		if len(c.Proposals) > 0 {
			its = append(its, item{r: row(), text: "Proposed", tip: "Advised construction proposes; Accept adds to the queue."})
			for i, q := range c.Proposals {
				its = append(its, item{r: row(), text: "Accept " + itemName(q.Type, q.Product), cmd: sim.AcceptProposal{Colony: c.ID, Index: i}})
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
	st := s.stockTable(c)
	ft, fs := facilityTable(g.world, c)
	var needs ui.Rect
	cols[0], needs = s.splitStock(cols[0], len(st.Rows))
	s.stock.Update(&g.p, cols[0], &st, g.in, g.keys)
	s.facilities.Update(&g.p, cols[1], &ft, g.in, g.keys)
	g.typing = g.typing || s.stock.Focused || s.facilities.Focused
	for i, t := range []*ui.Table{&st, &ft} {
		v := []*ui.TableView{&s.stock, &s.facilities}[i]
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
	its = append(its, s.needItems(c, needs)...)
	g.updateItems(append(its, s.weightItems(c, &ft, fs, cols[1])...))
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
	st := s.stockTable(c)
	var needs ui.Rect
	cols[0], needs = s.splitStock(cols[0], len(st.Rows))
	g.p.Table(dst, cols[0], st, &s.stock)
	ft, fs := facilityTable(g.world, c)
	g.p.Table(dst, cols[1], ft, &s.facilities)
	its, _, _ := s.items(c)
	its = append(its, s.needItems(c, needs)...)
	g.drawItems(dst, append(its, s.weightItems(c, &ft, fs, cols[1])...))
}

// formatPercent formats share v (0 to 1) as a percentage, with two
// significant digits below 1% so a small colony's staffing does not read 0%.
func formatPercent(v float64) string {
	p := 100 * v
	if p == 0 || p >= 1 {
		return fmt.Sprintf("%.0f%%", p)
	}
	return fmt.Sprintf("%.2g%%", p)
}

// formatNumber formats v rounded to an integer with thousands separators.
// Tooltips of the construction column.
const (
	societyTip      = "Hint of decadence, which rises in long prosperous peace and falls in hardship or war, fastest during ground combat here. Higher: fewer workers, weaker defense."
	gravityTip      = "Divides births and multiplies deaths. Settlements: surface gravity away from 1 g. Habitats: ×1.65 on any world until rotating habitats are known, then none."
	constructionTip = "Manual: you queue. Advised: proposals to accept. Automatic: queues by the category weights below."
	migrationTip    = "Resettlement automation: passenger liners carry people from sources to destinations that have housing, food and stability."
	queueTip        = "Built in order with the colony's construction points. An item takes its goods when it starts; one whose goods are missing waits and lets later items go first."
)

// staffingTip explains staffing weights on the mode button.
const staffingTip = "Workers go to facilities in proportion to their weight; a facility that cannot use more passes its share on. Weight 0: only leftover workers.\nAutomatic: farms 100, consumer goods 5, anything short 4, 90 days of output or use in stock 0.5, others 1; set daily.\nManual: your weights. Changing a weight switches to manual."

// targetTip explains facility targets on the mode button and the column.
const targetTip = "Facilities the colony wants. Automatic logistics moves whole facilities above the target to colonies below theirs, by freighter; construction automation waits for a shipment when one can come. A target only brings facilities, it does not build them. Administrative centers stay.\nAutomatic: where workers run out, what the staff uses (facilities idle for lack of inputs or a full stock stay); with free workers, all, a first construction yard, and what construction would queue next if another colony can spare it. Habitat modules: only what housing the people with 25% headroom needs, except at a resettlement destination. Set daily.\nManual: your targets; facilities the colony builds raise them. Changing a target switches to manual."

// weightItems returns - and + buttons in the weight and target cells of
// the facility table t in r, whose rows are fs, for the rows shown.
func (s *economyScreen) weightItems(c *sim.Colony, t *ui.Table, fs []sim.Facility, r ui.Rect) []item {
	var its []item
	idx, rows := s.g.p.Shown(r, t, &s.facilities)
	for k, i := range idx {
		if i >= len(fs) {
			continue // a deposit that cannot be mined yet
		}
		f := fs[i]
		if f.Type != sim.AdminCenter {
			cell := t.Cells(rows[k])[5]
			bw := cell.H
			set := func(n int) sim.Command {
				return sim.SetFacilityTarget{Colony: c.ID, Type: f.Type, Product: f.Product, Target: max(0, n)}
			}
			its = append(its,
				item{r: ui.Rect{X: cell.X + cell.W - 2*bw, Y: cell.Y, W: bw, H: cell.H}, text: "-", cmd: set(f.Target - 1), tip: "Target -1; switches targets to manual"},
				item{r: ui.Rect{X: cell.X + cell.W - bw, Y: cell.Y, W: bw, H: cell.H}, text: "+", cmd: set(f.Target + 1), tip: "Target +1; switches targets to manual"})
		}
		if !hasWeight(f) {
			continue
		}
		cell := t.Cells(rows[k])[4]
		bw := cell.H
		set := func(wt float64) sim.Command {
			return sim.SetStaffWeight{Colony: c.ID, Type: f.Type, Product: f.Product, Weight: max(0, wt)}
		}
		its = append(its,
			item{r: ui.Rect{X: cell.X + cell.W - 2*bw, Y: cell.Y, W: bw, H: cell.H}, text: "-", cmd: set(f.Weight - 1), tip: "Staffing weight -1; switches staffing to manual"},
			item{r: ui.Rect{X: cell.X + cell.W - bw, Y: cell.Y, W: bw, H: cell.H}, text: "+", cmd: set(math.Floor(f.Weight) + 1), tip: "Staffing weight +1; switches staffing to manual"})
	}
	return its
}

// atmStep is how much one target pressure button moves, atm.
const atmStep = 0.25

// facilityRoles says what each facility type does, beyond its recipe.
var facilityRoles = [sim.NumFacilityTypes]string{
	sim.Farm:              fmt.Sprintf("Feeds %s people. Needs habitability 1 or more.", formatPeople(int64(sim.Facilities[sim.Farm].Recipes[sim.Food].Output/sim.FoodPerPerson))),
	sim.SelfContainedFarm: fmt.Sprintf("Feeds %s people. Works on bodies with habitability 0, and volcanic winters do not touch it. Needs 5 times a farm's power for lights and climate control.", formatPeople(int64(sim.Facilities[sim.SelfContainedFarm].Recipes[sim.Food].Output/sim.FoodPerPerson))),
	sim.NuclearPlant: fmt.Sprintf("Supplies %s MW anywhere. Burns %.2f t fissiles a day at full output until fusion reactors are known; runs only for the demand solar and renewable plants leave. Too little power slows every facility.",
		formatNumber(sim.PowerOutput), sim.FissionFuel),
	sim.SolarPlant:       fmt.Sprintf("Supplies %s MW in Earth's surface sunlight, more without air, less farther from the star or under thick air. No fuel.", formatNumber(sim.PowerOutput)),
	sim.RenewablePlant:   fmt.Sprintf("Wind and hydro: supplies %s MW on Earth. Needs at least a thin atmosphere; makes more with denser air (to 1 atm) and more ocean. No fuel.", formatNumber(sim.PowerOutput)),
	sim.Mine:             fmt.Sprintf("Extracts up to %s t/day from the body's deposit (fissiles and helium-3: %s); less where access is poor.", formatNumber(sim.MineOutput(sim.Metals)), formatNumber(sim.MineOutput(sim.Fissiles))),
	sim.ConstructionYard: "Runs one more project of the queue at a time. Spare yards join projects: n yards on one build it √n times as fast.",
	sim.ResearchLab:      fmt.Sprintf("%g research points/day.", sim.LabPoints),
	sim.School:           fmt.Sprintf("%g research point/day, 3 with universal higher education.", sim.SchoolPoints),
	sim.HabitatModule:    fmt.Sprintf("Houses %s people.", formatPeople(sim.HabitatCapacity)),
	sim.Shipyard:         "Builds one more ship at a time; spare shipyards join ships (n on one: √n times as fast). Scraps ships for half their cost.",
	sim.Spaceport:        fmt.Sprintf("Refuels, resupplies and repairs ships in orbit, from the colony's stock. Loads and unloads %s t/day; ships wait until it is done.", formatNumber(sim.PortLoading)),
	sim.Defense:          "Fights alien fleets at this body, adds a garrison against invasion, and polices unrest.",
	sim.AdminCenter:      "Cancels the stability penalty for distance from the capital. One per colony; it cannot be moved.",
	sim.RelayStation:     fmt.Sprintf("With enough at the capital too, orders and reports here have no light lag. Reaches any distance. One serves %s people; with too few for the population, signals take an hour or more (people over people served, in hours), but never longer than light. Automation adds more once there is one.", formatPeople(sim.RelayPeople)),
	sim.Terraformer:      "Works the terraforming option chosen on F4, using its inputs.",
	sim.CompactHabitat:   fmt.Sprintf("Houses %s people. Comes only in colony modules.", formatPeople(sim.HabitatCapacity/sim.CompactScale)),
	sim.CompactFarm:      fmt.Sprintf("Feeds %s people, at habitability 0 too. Comes only in colony modules.", formatPeople(int64(sim.Facilities[sim.CompactFarm].Recipes[sim.Food].Output/sim.FoodPerPerson))),
	sim.CompactNuclearPlant: fmt.Sprintf("Supplies %s MW anywhere, burning fissiles like a nuclear plant. Comes only in colony modules.",
		formatNumber(sim.PowerOutput/sim.CompactScale)),
	sim.CompactRelay: fmt.Sprintf("A relay that reaches %g ly, like a ship's, and serves %s people. Comes from a founding ship's relay. With long-coherence entanglement it replaces the relay station: it reaches any distance and serves as many.",
		sim.RelayRange, formatPeople(sim.RelayPeople/sim.CompactScale)),
	sim.AutomatedMine:    "A mine that needs no staff, only power.",
	sim.AutomatedFactory: "A factory that needs no staff, but 5 times the power.",
	sim.AutomatedLab:     fmt.Sprintf("%g research points/day without staff, for 5 times the power.", sim.LabPoints),
	sim.AutomatedYard:    "A construction yard that needs no staff, but 5 times the power.",
	sim.AutomatedNuclearPlant: fmt.Sprintf("Supplies %s MW anywhere without staff: half of a nuclear plant, for half the fuel.",
		formatNumber(sim.Facilities[sim.AutomatedNuclearPlant].Output)),
	sim.AutomatedSolarPlant: fmt.Sprintf("Supplies %s MW in Earth's surface sunlight without staff: half of a solar plant.",
		formatNumber(sim.Facilities[sim.AutomatedSolarPlant].Output)),
	sim.AutomatedRenewablePlant: fmt.Sprintf("Wind and hydro without staff: supplies %s MW on Earth, half of a renewable plant.",
		formatNumber(sim.Facilities[sim.AutomatedRenewablePlant].Output)),
	sim.InflatableHabitat: fmt.Sprintf("Houses %s people. Much cheaper and lighter than a habitat module.", formatPeople(sim.HabitatCapacity)),
	sim.HollowAsteroid:    fmt.Sprintf("Houses %s people. Belts only: carved out of %s of the belt's unmined deposits, with no other goods. Cannot be moved.", formatPeople(sim.HabitatCapacity), formatTonnes(sim.Facilities[sim.HollowAsteroid].Excavate)),
	sim.Arcology:          fmt.Sprintf("Houses %s people with half the staff habitat modules need.", formatPeople(int64(sim.Facilities[sim.Arcology].Housing))),
	sim.ONeillCylinder:    fmt.Sprintf("Houses and feeds %s people and makes its own power. Needs sunlight: within about 3 AU of a star like the Sun.", formatPeople(int64(sim.Facilities[sim.ONeillCylinder].Housing))),
	sim.FermentationPlant: fmt.Sprintf("Feeds %s people with a tenth of a farm's staff, but needs much power. Volcanic winters do not touch it.", formatPeople(int64(sim.Facilities[sim.FermentationPlant].Recipes[sim.Food].Output/sim.FoodPerPerson))),
	sim.LaserBattery:      "Fights alien fleets at this body with firepower 200 and 500 hit points (a defense installation: 50 and 500). No enemy troops land while it stands. No garrison or policing.",
	sim.OrbitalFortress:   "Fights alien fleets at this body with firepower 500 and 10,000 hit points, and is hit before anything else. No enemy troops land while it stands. Intercepts impactors like 5 defense installations. No garrison or policing.",
	sim.Minefield:         "Deals 250 damage to an enemy fleet when it arrives and is used up. Only as many go off as it takes to destroy the fleet.",
	sim.SailLaser:         "Pushes ships with a laser sail: they use half the propellant to leave or reach this body. Needs staff and power.",
}

// costText lists amounts of goods, such as "200 alloys, 50 components".
func costText(as []sim.Amount) string {
	var s []string
	for _, a := range as {
		s = append(s, formatNumber(a.Tonnes)+" "+a.Resource.String())
	}
	return strings.Join(s, ", ")
}

// facilityTip is the tooltip of a build button: what the facility does,
// what it needs to run and what it costs to build.
func facilityTip(t sim.FacilityType, p sim.Resource) string {
	f := &sim.Facilities[t]
	amounts := costText
	var lines []string
	if r, ok := f.Recipes[p]; ok {
		line := fmt.Sprintf("Makes %s t/day %v", formatNumber(r.Output), p)
		if len(r.Inputs) > 0 {
			line += " from " + amounts(r.Inputs)
		}
		lines = append(lines, line+".")
	}
	if role := facilityRoles[t]; role != "" {
		lines = append(lines, role)
	}
	run := "Staff " + formatPeople(f.Workers)
	if f.Power > 0 {
		run += fmt.Sprintf(", power %s MW", formatNumber(f.Power))
	}
	lines = append(lines, run+".")
	cost := amounts(f.Cost)
	if f.Excavate > 0 {
		cost = "no goods"
	}
	lines = append(lines, fmt.Sprintf("Build: %s; %s with one yard.", cost, formatBuildTime(f.Work)))
	return strings.Join(lines, "\n")
}

// formatBuildTime formats a build time in days as months or years.
func formatBuildTime(days float64) string {
	switch {
	case days < 60:
		return fmt.Sprintf("%.0f days", days)
	case days < 365*1.5:
		return fmt.Sprintf("%.0f months", days/30.44)
	}
	return fmt.Sprintf("%.1f years", days/365.25)
}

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

// inTransit describes an order still on its way at light speed.
func inTransit(w *sim.World, o sim.InTransit) string {
	return fmt.Sprintf("%s (in transit, arrives in %s)", o.Text, formatDuration(o.Arrive-w.Time))
}
