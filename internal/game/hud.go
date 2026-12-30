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
	{ebiten.KeyF4, "Economy", "Jobs, society, facilities and construction"},
	{ebiten.KeyF5, "Research", "Research focus and known technologies"},
	{ebiten.KeyF6, "Politics", "Policies, factions in power, stability and loyalty"},
	{ebiten.KeyF7, "Fleets", "Ships, fleets and orders; in brackets the number of ships selected"},
	{ebiten.KeyF8, "Species", "Known life and alien species"},
	{ebiten.KeyF9, "Automation", "All automation settings"},
	{ebiten.KeyF10, "Events", "Full history of events"},
}

func (g *Game) navButton(i int) ui.Rect {
	n := g.frame.nav.Inset(g.p.Pad())
	h := g.p.RowHeight() + 4*g.scale
	return ui.Rect{X: n.X, Y: n.Y + float64(i)*(h+2*g.scale), W: n.W, H: h}
}

// navLabel returns the text of button i of the nav bar; that of F7 has the
// number of selected ships (human).
func (g *Game) navLabel(i int) string {
	label := fmt.Sprintf("F%d %s", i+1, navItems[i].name)
	if n := len(g.selectedShips()); i == navFleets && n > 0 {
		label += fmt.Sprintf(" (%d)", n)
	}
	return label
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
	item("Population "+formatPeople(g.world.KnownPopulation()), "People in all your colonies; of those out of contact, the last known number")

	// Nav bar.
	p.Panel(dst, f.nav)
	for i, n := range navItems {
		r := g.navButton(i)
		hover := r.Contains(in.X, in.Y)
		p.Button(dst, r, g.navLabel(i), hover, i == g.current)
		if hover {
			tip = n.tooltip
		}
	}

	// Details panel: shown when something is selected, or always when there is room.
	if v := g.details(); f.details.W > 0 && (v.key != nil || !f.overlay) {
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

// selectedColony returns the colony F7 builds ships at: the player colony
// selected last, by selecting its body or with F7's < and >, as last known.
func (g *Game) selectedColony() *sim.Colony {
	if int(g.colony) < len(g.world.Colonies) {
		c, _ := g.world.KnownColony(&g.world.Colonies[g.colony])
		return c
	}
	return nil
}

// bodyColony returns the player's colony at body id, or nil: of several the
// one selected last, or else the first. Out of contact it is as last known.
func (g *Game) bodyColony(id sim.BodyID) *sim.Colony {
	own := g.world.OwnColonies(id)
	if len(own) == 0 {
		return nil
	}
	i := slices.IndexFunc(own, func(c *sim.Colony) bool { return c.ID == g.colony })
	c, _ := g.world.KnownColony(own[max(i, 0)])
	return c
}

// syncColony makes a newly selected body's colony the one F7 builds at.
func (g *Game) syncColony() {
	if g.selected == g.colonyOf {
		return
	}
	g.colonyOf = g.selected
	if c := g.bodyColony(g.selected); c != nil {
		g.colony = c.ID
	}
}

// selectColony selects colony id and its body, as a click on it would.
func (g *Game) selectColony(id sim.ColonyID) {
	g.colony = id
	g.showBody(g.world.Colonies[id].Body, false)
}

// ownColonies returns the IDs of the player's colonies: body by body in the
// order they were first settled, with habitats after the surface colony.
func (g *Game) ownColonies() []sim.ColonyID {
	var own []sim.ColonyID
	for i := range g.world.Colonies {
		if slices.Contains(own, sim.ColonyID(i)) {
			continue
		}
		if g.world.Colonies[i].Ours() {
			for _, c := range g.world.OwnColonies(g.world.Colonies[i].Body) {
				own = append(own, c.ID)
			}
		}
	}
	return own
}

// stepColony returns the colony step (1 or -1) after cur in own, wrapping
// around. When cur is not in own (a body without a colony of the
// player's), 1 gives the first colony and -1 the last. ok is false when
// own is empty.
func stepColony(own []sim.ColonyID, cur sim.ColonyID, step int) (id sim.ColonyID, ok bool) {
	n := len(own)
	if n == 0 {
		return 0, false
	}
	i := slices.Index(own, cur)
	if i < 0 && step < 0 {
		i = n
	}
	return own[((i+step)%n+n)%n], true
}

// colonySwitcher lays out a colony name with < and > buttons in r, which
// call step with -1 and 1.
func colonySwitcher(r ui.Rect, name string, step func(int)) []item {
	bw := r.H * 1.4
	return []item{
		{r: ui.Rect{X: r.X, Y: r.Y, W: r.W - 2*bw, H: r.H}, text: name},
		{r: ui.Rect{X: r.X + r.W - 2*bw, Y: r.Y, W: bw, H: r.H}, text: "<", tip: "Previous colony", do: func() { step(-1) }},
		{r: ui.Rect{X: r.X + r.W - bw, Y: r.Y, W: bw, H: r.H}, text: ">", tip: "Next colony", do: func() { step(1) }},
	}
}

// stepSelectedColony selects the body of the colony step after the
// selected body's, or the first or last colony from a body without one.
func (g *Game) stepSelectedColony(step int) {
	cur := sim.ColonyID(-1)
	if c := g.bodyColony(g.selected); c != nil {
		cur = c.ID
	}
	if id, ok := stepColony(g.ownColonies(), cur, step); ok {
		g.selectColony(id)
	}
}

// stepBuildColony picks the colony F7 builds ships at.
func (g *Game) stepBuildColony(step int) {
	if id, ok := stepColony(g.ownColonies(), g.colony, step); ok {
		g.colony = id
	}
}

// clicks detects double clicks: a second click on the same key within
// doubleClickUpdates Updates.
type clicks struct {
	key any
	at  uint64
}

// click records a click on key at Update now and reports whether it
// completes a double click. A double click does not start another.
func (c *clicks) click(key any, now uint64) bool {
	if c.key != nil && c.key == key && now-c.at <= doubleClickUpdates {
		c.key = nil
		return true
	}
	c.key, c.at = key, now
	return false
}

// clickedRow returns the index into t.Rows of the row of table t in r
// clicked this Update, or -1.
func (g *Game) clickedRow(r ui.Rect, t *ui.Table, v *ui.TableView) int {
	idx, rows := g.p.Shown(r, t, v)
	for k, row := range rows {
		if g.in.Clicked(row) {
			return idx[k]
		}
	}
	return -1
}

// pickColony selects colony id's body; a double click also opens F4.
func (g *Game) pickColony(c *clicks, id sim.ColonyID) {
	g.selectColony(id)
	if c.click(id, g.updates) {
		g.current = navEconomy
	}
}

// detailsShown reports whether screen i has a details panel.
func detailsShown(i int) bool { return i != navResearch && i != navPolitics }

// relayout lays out the frame for the window and the current screen.
func (g *Game) relayout() {
	g.frame = layoutFrame(float64(g.w), float64(g.h), g.scale)
	if g.world != nil && !detailsShown(g.current) {
		if !g.frame.overlay {
			g.frame.main.W += g.frame.details.W
		}
		g.frame.details = ui.Rect{}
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
	case !detailsShown(g.current):
		return v
	case g.selected != sim.NoBody && g.current != navFleets:
		v.key, s, v.renames = g.selected, bodyDetails(w, g.selected), g.selected
	case ship != nil && g.current != navEconomy:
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
	// Clicks first: updateName marks the rename a click starts as shown, or
	// Update would cancel it at once.
	g.updateItems(its)
	g.updateName(id, renameBody(id), its)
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
