package game

import (
	"fmt"
	"image"
	"math"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

// navItem is a main screen with its key.
type navItem struct {
	key     ebiten.Key
	name    string
	tooltip string
}

// Indexes into navItems for the screens that exist.
const (
	navSystem     = 0
	navGalaxy     = 1
	navColonies   = 2
	navEconomy    = 3
	navResearch   = 4
	navPolitics   = 5
	navSpecies    = 7
	navFleets     = 6
	navAutomation = 8
	navEvents     = 9
)

var navItems = [...]navItem{
	{ebiten.KeyF1, "System", "System map: orbits and bodies of a star system"},
	{ebiten.KeyF2, "Galaxy", "Galaxy map: star systems and fleets in FTL transit"},
	{ebiten.KeyF3, "Colonies", "All colonies with population and output"},
	{ebiten.KeyF4, "Economy", "Stockpiles, production, facilities and construction"},
	{ebiten.KeyF5, "Research", "Research focus and known technologies"},
	{ebiten.KeyF6, "Politics", "Government, factions, stability and policies"},
	{ebiten.KeyF7, "Fleets", "Ships, fleets and orders"},
	{ebiten.KeyF8, "Species", "Known life and alien species"},
	{ebiten.KeyF9, "Automation", "All automation settings"},
	{ebiten.KeyF10, "Events", "Full history of events"},
}

func (g *Game) navButton(i int) ui.Rect {
	n := g.frame.nav.Inset(g.p.Pad())
	h := g.p.RowHeight() + 4*g.scale
	return ui.Rect{X: n.X, Y: n.Y + float64(i)*(h+2*g.scale), W: n.W, H: h}
}

// drawFrame draws the top bar, nav bar, details panel, event log, the
// tooltip under the cursor and the debug overlay.
func (g *Game) drawFrame(dst *ebiten.Image) {
	p, f, in := &g.p, &g.frame, g.in
	pad := p.Pad()
	var tip string

	// Top bar.
	p.Panel(dst, f.top)
	speed := fmt.Sprintf("speed %d", g.speed)
	if g.speed == 0 {
		speed = "PAUSED"
	}
	x := f.top.X + pad
	item := func(s, tooltip string) {
		w, h := p.Measure(s)
		r := ui.Rect{X: x, Y: f.top.Y, W: w, H: f.top.H}
		p.Label(dst, s, x, f.top.Y+(f.top.H-h)/2, colorText)
		if tooltip != "" && r.Contains(in.X, in.Y) {
			tip = tooltip
		}
		x += w + 4*pad
	}
	item(g.world.Time.String(), "")
	item(speed, "Space pauses; 1 to 4 set the speed")
	if c := g.selectedColony(); c != nil {
		pop := c.Population()
		needs := c.Pops[0].Needs
		item("Population "+formatPeople(pop), fmt.Sprintf(
			"Needs met last month: food %.0f%%, shelter %.0f%%, safety %.0f%%, consumer goods %.0f%%",
			100*needs[sim.NeedFood], 100*needs[sim.NeedShelter], 100*needs[sim.NeedSafety], 100*needs[sim.NeedGoods]))
		need := float64(pop) * sim.FoodPerPerson
		item(fmt.Sprintf("%s %.0f days", icon(sim.Food), c.Stock[sim.Food]/need), "Food in stock, in days of consumption")
		item(icon(sim.Alloys)+" "+formatTonnes(c.Stock[sim.Alloys]), "Alloys in stock here, for building facilities and ships")
		item(icon(sim.Components)+" "+formatTonnes(c.Stock[sim.Components]), "Components in stock here, for building facilities and ships")
	}

	// Nav bar.
	p.Panel(dst, f.nav)
	for i, n := range navItems {
		r := g.navButton(i)
		label := fmt.Sprintf("F%d %s", i+1, n.name)
		hover := r.Contains(in.X, in.Y)
		p.Button(dst, r, label, hover, i == g.current)
		if hover {
			tip = n.tooltip
		}
	}

	// Details panel: shown when something is selected, or always when there is room.
	if v := g.details(); v.key != nil || !f.overlay {
		p.Panel(dst, f.details)
		d := f.details.Inset(pad)
		if v.key == nil {
			p.Label(dst, "Nothing selected", d.X, d.Y, ui.ColorDim)
		} else {
			t := v.text
			clip := image.Rect(int(t.X), int(t.Y), int(math.Ceil(t.X+t.W)), int(math.Ceil(t.Y+t.H)))
			p.Mono(dst.SubImage(clip).(*ebiten.Image), strings.Join(v.lines, "\n"), t.X, t.Y, colorText)
			if v.fit < v.total {
				// Scroll bar in the right padding.
				bx := float32(f.details.X + f.details.W - pad/2 - g.scale)
				bw := float32(2 * g.scale)
				vector.FillRect(dst, bx, float32(t.Y), bw, float32(t.H), ui.ColorDim, false)
				y := t.Y + t.H*float64(v.first)/float64(v.total)
				h := t.H * float64(v.fit) / float64(v.total)
				vector.FillRect(dst, bx, float32(y), bw, float32(h), colorText, false)
			}
			g.drawItems(dst, g.renameItems())
		}
	}

	// Event log, newest first.
	p.Panel(dst, f.log)
	ev := g.world.Events
	rows := ui.VList(f.log.Inset(pad), len(ev), p.RowHeight())
	for i, r := range rows {
		e := ev[len(ev)-1-i]
		mark, clr := "   ", ui.ColorDim
		switch e.Kind.Severity() {
		case sim.Urgent:
			mark, clr = "[!]", ui.ColorUrgent
		case sim.Notable:
			mark, clr = "[*]", colorText
		}
		text := e.Text
		if e.Auto {
			text += " (auto)"
		}
		p.Mono(dst, fmt.Sprintf("%s %s %s", e.Time, mark, text), r.X, r.Y, clr)
		if r.Contains(in.X, in.Y) {
			tip = eventLogTip
		}
	}

	if tip == "" {
		tip = g.itemTip
	}
	if tip != "" && g.tooltipShown() && g.overlay == nil {
		p.Tooltip(dst, tip, in.X, in.Y, ui.Rect{W: float64(g.w), H: float64(g.h)})
	}

	if g.debug {
		lines := []string{
			fmt.Sprintf("TPS %.1f  FPS %.1f", ebiten.ActualTPS(), ebiten.ActualFPS()),
			fmt.Sprintf("%s  speed %d  seed %d", g.world.Time, g.speed, g.world.Seed),
		}
		if m, ok := g.screens[g.current].(*systemMap); ok {
			c := m.cam
			lines = append(lines, fmt.Sprintf("camera %.4f, %.4f AU", c.X/sim.AU, c.Y/sim.AU), fmt.Sprintf("zoom %.4g m/px", c.Zoom))
		}
		s := strings.Join(lines, "\n")
		w, h := p.MeasureMono(s)
		r := ui.Rect{X: f.main.X + pad, Y: f.main.Y + pad, W: w + 2*pad, H: h + 2*pad}
		p.Panel(dst, r)
		p.Mono(dst, s, r.X+pad, r.Y+pad, colorText)
	}
}

// eventLogTip explains the marks in the event log.
const eventLogTip = "[!] urgent, [*] notable. (auto): done by automation. F10 lists all events."

// selectedColony returns the colony F4 shows and F7 builds ships at.
func (g *Game) selectedColony() *sim.Colony {
	if int(g.colony) < len(g.world.Colonies) {
		return &g.world.Colonies[g.colony]
	}
	return nil
}

// colonySwitcher lays out a colony name with < and > buttons in r. F4 and F7
// share the selection.
func (g *Game) colonySwitcher(r ui.Rect, name string) []item {
	bw := r.H * 1.4
	return []item{
		{r: ui.Rect{X: r.X, Y: r.Y, W: r.W - 2*bw, H: r.H}, text: name},
		{r: ui.Rect{X: r.X + r.W - 2*bw, Y: r.Y, W: bw, H: r.H}, text: "<", do: func() { g.cycleColony(-1) }},
		{r: ui.Rect{X: r.X + r.W - bw, Y: r.Y, W: bw, H: r.H}, text: ">", do: func() { g.cycleColony(1) }},
	}
}

// cycleColony selects the next (step 1) or previous (step -1) player colony.
func (g *Game) cycleColony(step int) {
	n := len(g.world.Colonies)
	for i := 1; i <= n; i++ {
		id := ((int(g.colony)+step*i)%n + n) % n
		if g.world.Colonies[id].Owner == 0 {
			g.colony = sim.ColonyID(id)
			return
		}
	}
}

func formatPeople(n int64) string {
	f := float64(n)
	switch {
	case f >= 1e9:
		return fmt.Sprintf("%.2f billion", f/1e9)
	case f >= 1e6:
		return fmt.Sprintf("%.2f million", f/1e6)
	}
	return fmt.Sprintf("%d", n)
}

// formatTonnes formats a mass in t with a short scale suffix.
func formatTonnes(t float64) string {
	for _, u := range []struct {
		scale float64
		unit  string
	}{{1e18, "Et"}, {1e15, "Pt"}, {1e12, "Tt"}, {1e9, "Gt"}, {1e6, "Mt"}} {
		if t >= u.scale {
			return fmt.Sprintf("%.2f %s", t/u.scale, u.unit)
		}
	}
	if t >= 1e3 {
		return fmt.Sprintf("%.1f kt", t/1e3)
	}
	return fmt.Sprintf("%.0f t", t)
}

// detailsView is what the details panel shows: its text wrapped to the
// panel and scrolled, and the body it can rename.
type detailsView struct {
	key        any        // the object shown, or nil; the scroll resets when it changes
	lines      []string   // the lines shown
	first      int        // lines scrolled past at the top
	fit, total int        // lines shown and lines in all
	text       ui.Rect    // where the lines are drawn
	renameY    float64    // top of the rename rows
	renames    sim.BodyID // the body the rename rows rename, or sim.NoBody
}

// details lays out the details panel. It can rename the selected body, or
// the first star of the system selected on the galaxy map once it is
// generated.
func (g *Game) details() detailsView {
	w, p := g.world, &g.p
	v := detailsView{renames: sim.NoBody}
	var s string
	ship := w.Ship(g.ship)
	switch {
	case g.current == navGalaxy && g.star >= 0:
		v.key, s = g.star, systemDetails(w, g.star)
		if sys := &w.Systems[g.star]; sys.Generated {
			v.renames = sys.FirstBody
		}
	case g.selected != sim.NoBody:
		v.key, s, v.renames = g.selected, bodyDetails(w, g.selected), g.selected
	case ship != nil:
		v.key, s = g.ship, shipDetails(w, ship)
		if n := len(g.selectedShips()); n > 1 {
			s = fmt.Sprintf("%d ships selected\n\n", n) + s
		}
	default:
		return v
	}
	d := g.frame.details.Inset(p.Pad())
	cw, _ := p.MeasureMono("0")
	all := wrapDetails(s, max(int(d.W/cw), 10))
	lh := p.LineHeight()
	reserve := 0.0 // room for the rename row and the hint below it while typing
	if v.renames != sim.NoBody {
		reserve = 2 * (p.RowHeight() + p.Pad())
	}
	v.total, v.fit = len(all), len(all)
	if float64(v.total)*lh+reserve > d.H {
		v.fit = min(max(int((d.H-reserve)/lh), 1), v.total)
	}
	v.first = ui.ScrollStart(float64(g.detailsScroll), v.total, v.fit)
	v.lines = all[v.first : v.first+v.fit]
	v.text = ui.Rect{X: d.X, Y: d.Y, W: d.W, H: float64(v.fit) * lh}
	v.renameY = v.text.Y + v.text.H + p.Pad()
	return v
}

// detailsWheelLines is how many lines one wheel step scrolls the details panel.
const detailsWheelLines = 3

// updateDetails scrolls the details panel with the mouse wheel and resets
// the scroll when the panel shows something else.
func (g *Game) updateDetails() {
	v := g.details()
	if v.key != g.detailsKey {
		g.detailsKey, g.detailsScroll = v.key, 0
		return
	}
	if g.in.Wheel != 0 && v.fit < v.total && g.frame.details.Contains(g.in.X, g.in.Y) {
		g.detailsScroll = ui.ScrollStart(float64(v.first)-detailsWheelLines*g.in.Wheel, v.total, v.fit)
	}
}

// renameItems lays out the rename rows below the details text.
func (g *Game) renameItems() []item {
	v := g.details()
	id := v.renames
	if id == sim.NoBody {
		return nil
	}
	p := &g.p
	d := g.frame.details.Inset(p.Pad())
	y := v.renameY
	row := func() ui.Rect {
		r := ui.Rect{X: d.X, Y: y, W: d.W, H: p.RowHeight()}
		y += p.RowHeight() + p.Pad()
		return r
	}
	return g.nameRows(row, id, g.world.Bodies[id].Name, renameBody(id))
}

func renameBody(id sim.BodyID) func(string, bool) sim.Command {
	return func(name string, random bool) sim.Command {
		return sim.RenameBody{Body: id, Name: name, Random: random}
	}
}

// updateRename handles the body rename rows.
func (g *Game) updateRename() {
	id := g.details().renames
	if id == sim.NoBody {
		return
	}
	its := g.renameItems()
	g.updateName(id, renameBody(id), its)
	g.updateItems(its)
}

// dieRune is the random-name button's label: a die face, drawn through the
// DejaVu fallback font, which the Go fonts lack.
const dieRune = "⚄" // U+2684

// nameRows lays out the rows that rename the object key (a body or colony
// ID), taking rows from row: "Rename" and a die button that rolls a new
// name, or the name being typed. cmd makes the rename command.
func (g *Game) nameRows(row func() ui.Rect, key any, current string, cmd func(name string, random bool) sim.Command) []item {
	dieW, _ := g.p.Measure(dieRune)
	dieW += 2 * g.p.Pad()
	random := func(r ui.Rect) item {
		return item{r: r, text: dieRune, tip: "Random name", do: func() {
			g.renaming = nil
			if err := g.world.Apply(cmd("", true)); err != nil {
				g.notify(err.Error())
			}
		}}
	}
	r := row()
	pad := g.p.Pad()
	if g.renaming == key {
		return []item{
			{r: ui.Rect{X: r.X, Y: r.Y, W: r.W - dieW - pad, H: r.H}, text: g.newName, box: key},
			random(ui.Rect{X: r.X + r.W - dieW, Y: r.Y, W: dieW, H: r.H}),
			{r: row(), text: "Enter saves, Esc cancels", dim: true},
		}
	}
	return []item{
		{r: ui.Rect{X: r.X, Y: r.Y, W: r.W - dieW - pad, H: r.H}, text: "Rename", do: func() { g.renaming, g.newName = key, current }},
		random(ui.Rect{X: r.X + r.W - dieW, Y: r.Y, W: dieW, H: r.H}),
	}
}

// updateName handles typing a new name for the object key, if it is being
// renamed. Screens that show nameRows call it every Update; a rename whose
// rows are no longer shown is cancelled.
func (g *Game) updateName(key any, cmd func(name string, random bool) sim.Command, its []item) {
	if g.renaming != key {
		return
	}
	g.nameShown = true
	if i := slices.IndexFunc(its, func(it item) bool { return it.box == key }); i >= 0 {
		g.editText(key, its[i].r, &g.newName, 40, nil)
	}
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeyEnter) || inpututil.IsKeyJustPressed(ebiten.KeyNumpadEnter):
		if err := g.world.Apply(cmd(g.newName, false)); err != nil {
			g.notify(err.Error())
			return
		}
		g.renaming = nil
	case g.escape:
		g.renaming = nil
	}
}
