package game

import (
	"fmt"
	"image"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/AbuDhabi/in-caeli/internal/gen"
	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

// Overlay screens (menus and dialogs) cover the whole window and stop the
// game while open.

const defaultEmpire = "Terran Union"

// column returns a centered column w px wide and rows rows high, plus the
// row rectangles.
func (g *Game) column(w float64, rows int) []ui.Rect {
	p := &g.p
	h := p.RowHeight() + 4*g.scale
	gap := p.Pad()
	total := float64(rows)*(h+gap) - gap
	x, y := (float64(g.w)-w)/2, (float64(g.h)-total)/2
	rs := make([]ui.Rect, rows)
	for i := range rs {
		rs[i] = ui.Rect{X: x, Y: y + float64(i)*(h+gap), W: w, H: h}
	}
	return rs
}

// titleChars is how many characters of a menu's title fit on a line.
const titleChars = 42

// menuItem is one button of a menu.
type menuItem struct {
	label string
	do    func()
}

// menu is a title and a column of buttons.
type menu struct {
	g     *Game
	title string
	items []menuItem
	back  func() // Escape; nil ignores Escape
}

func (m *menu) rows() []ui.Rect { return m.g.column(320*m.g.scale, len(m.items)+len(m.lines())) }

// lines returns the title wrapped to the menu's width.
func (m *menu) lines() []string { return wrap(m.title, titleChars) }

func (m *menu) Update() error {
	rs := m.rows()
	n := len(m.lines())
	for i, it := range m.items {
		if m.g.in.Clicked(rs[n+i]) {
			it.do()
			return nil
		}
	}
	if m.back != nil && m.g.escape {
		m.back()
	}
	return nil
}

func (m *menu) Draw(dst *ebiten.Image) {
	p, in := &m.g.p, m.g.in
	rs := m.rows()
	panel := ui.Rect{X: rs[0].X, Y: rs[0].Y, W: rs[0].W, H: rs[len(rs)-1].Y + rs[0].H - rs[0].Y}.Inset(-2 * p.Pad())
	if m.g.world == nil {
		m.g.drawHalo(dst, panel)
	}
	p.Panel(dst, panel)
	lines := m.lines()
	for i, s := range lines {
		_, h := p.Measure(s)
		p.Label(dst, s, rs[i].X, rs[i].Y+(rs[i].H-h)/2, ui.ColorAccent)
	}
	for i, it := range m.items {
		r := rs[len(lines)+i]
		p.Button(dst, r, it.label, r.Contains(in.X, in.Y), false)
	}
}

func (g *Game) mainMenu() Screen {
	return &menu{g: g, title: "In Caeli", items: []menuItem{
		{"New game", func() { g.overlay = newNewGame(g) }},
		{"Load game", func() { g.overlay = newLoadScreen(g) }},
		{"Settings", func() { g.overlay = &settingsScreen{g: g} }},
		{"Quit", func() { g.quit = true }},
	}}
}

func (g *Game) gameMenu() Screen {
	return &menu{g: g, title: "Game menu", back: g.closeOverlay, items: []menuItem{
		{"Resume", g.closeOverlay},
		{"Save", func() {
			d := g.world.Time.Date()
			g.save(fmt.Sprintf("save-Y%04d-M%02d-D%02d", d.Year, d.Month, d.Day))
			g.closeOverlay()
		}},
		{"Load game", func() { g.overlay = newLoadScreen(g) }},
		{"Settings", func() { g.overlay = &settingsScreen{g: g} }},
		{"Main menu", func() {
			g.confirm("Leave this game? Unsaved progress is lost.", func() { g.world, g.overlay = nil, g.mainMenu() })
		}},
		{"Quit", func() { g.confirm("Quit? Unsaved progress is lost.", func() { g.quit = true }) }},
	}}
}

// confirm opens a yes/no dialog that returns to the current overlay on no.
func (g *Game) confirm(question string, yes func()) {
	prev := g.overlay
	no := func() { g.overlay = prev }
	g.overlay = &menu{g: g, title: question, back: no, items: []menuItem{
		{"Yes", yes},
		{"No", no},
	}}
}

// menuBack returns to the game menu in a game, else the main menu.
func (g *Game) menuBack() {
	if g.world != nil {
		g.overlay = g.gameMenu()
	} else {
		g.overlay = g.mainMenu()
	}
}

func (g *Game) closeOverlay() { g.overlay = nil }

// setup is the game setup chosen on the new game screen.
type setup struct {
	Seed      uint64
	Empire    string
	Luck      sim.TechLuck
	Disasters sim.Disasters
	Unrest    sim.Difficulty
	Aliens    sim.Difficulty
	Faction   sim.Faction
	Galaxy    gen.Options // zero means the defaults
}

// newWorld generates the world for s.
func (s setup) newWorld() *sim.World {
	opt := s.Galaxy
	if opt.Systems == 0 {
		opt = gen.DefaultOptions()
	}
	w := gen.NewWorld(s.Seed, opt)
	w.Empire = s.Empire
	w.Research.Luck = s.Luck
	w.Disasters, w.Unrest, w.Aliens = s.Disasters, s.Unrest, s.Aliens
	w.SetStartFaction(s.Faction)
	return w
}

var luckNames = [...]string{sim.LuckNormal: "normal", sim.LuckHarsh: "harsh", sim.LuckKind: "kind", sim.LuckAll: "all"}

// systemCounts are the galaxy sizes the new game screen cycles through.
var systemCounts = []int{50, 100, 300, 600, 1000, 2000}

// civCounts are the life.civilizations values the new game screen cycles
// through.
var civCounts = []int{0, 1, 2, 4, 8, 12, 20}

// newGame is the new game setup screen.
type newGame struct {
	g      *Game
	seed   string
	empire string
	setup  setup // Seed and Empire come from the text boxes
	galaxy gen.Options
	focus  int // 0 none, 1 seed, 2 empire name
}

func newNewGame(g *Game) *newGame {
	return &newGame{g: g, seed: strconv.FormatUint(rand.Uint64(), 10), empire: defaultEmpire, galaxy: gen.DefaultOptions()}
}

// rows: title, seed label, seed box + random, empire label, empire box,
// the options in two columns, start, back.
func (s *newGame) rows() []ui.Rect {
	return s.g.column(840*s.g.scale, 7+(len(s.options())+1)/2)
}

// option is one setting the new game screen cycles through.
type option struct {
	label string
	next  func()
	tip   string
}

// cycle returns a function that steps v to the next of n values.
func cycle[T ~uint8](v *T, n T) func() { return func() { *v = (*v + 1) % n } }

func (s *newGame) options() []option {
	o, st := &s.galaxy, &s.setup
	return []option{
		{"Star systems: " + strconv.Itoa(o.Systems), func() {
			o.Systems = systemCounts[(slices.Index(systemCounts, o.Systems)+1)%len(systemCounts)]
		}, "Notable stars on the galaxy map."},
		{"Home world: " + o.Home.String(), cycle(&o.Home, gen.NumHomeQualities), "Earthlike: habitability 85 or more, oceans 50 to 80%. Marginal: 65 to 85, near an edge of the habitable zone, with thin or thick air. Harsh: 55 to 75, high gravity or strong seasons, little ocean. All breathable."},
		{"Galaxy shape: " + o.Shape.String(), cycle(&o.Shape, sim.NumShapes), "Layout of the systems on the galaxy map."},
		{"Start system: " + map[bool]string{false: "generated", true: "Sol"}[o.Sol], func() { o.Sol = !o.Sol }, "Sol: the real Solar System, with Earth as the home world."},
		{"Galaxy density: " + o.Density.String(), cycle(&o.Density, sim.NumDensities), "Typical distance to the nearest system: 10 (sparse), 6 or 4 (dense) light-years."},
		{"In power: " + st.Faction.String(), cycle(&st.Faction, sim.BaseFactions), "Faction in power in the central government, where it forbids some policies, and on the home world, where it limits what you can allocate. Coups can change each. Populists: life support and indulgences at the need or above. Militarists: indulgences at half the need or below. Moralists: indulgences at the need or below, research at life support or below."},
		{"Galaxy age: " + o.Era.Age.String(), cycle(&o.Era.Age, sim.NumGalaxyAges), "Young: more massive stars, fewer white dwarfs. Old: the reverse."},
		{"Tech luck: " + luckNames[st.Luck], cycle(&st.Luck, sim.TechLuck(len(luckNames))), "Chance that a breakthrough unlocks a non-core tech instead of missing it for good: harsh 35%, normal 50%, kind 65%, all 100% (every tech unlocks). Misses raise the chance; at least half of all techs unlock."},
		{"Metallicity: " + o.Era.Metal.String(), cycle(&o.Era.Metal, sim.NumMetallicities), "Heavy elements: more and larger planets, and more giants, when high."},
		{"Unrest: " + sim.UnrestNames[st.Unrest], cycle(&st.Unrest, sim.NumDifficulties), "How hard everything hits that hurts stability and loyalty: half, full, or one and a half times."},
		{"Alien life: " + o.Abundance.String(), cycle(&o.Abundance, sim.NumAbundances), "Chance that a suitable body has life."},
		{"Aliens: " + sim.AlienNames[st.Aliens], cycle(&st.Aliens, sim.NumDifficulties), "Passive: never declare war. Aggressive: twice the chance of war and 1.5 times the fleets."},
		{"Alien civilizations: " + strconv.Itoa(o.Civilizations), func() {
			o.Civilizations = civCounts[(slices.Index(civCounts, o.Civilizations)+1)%len(civCounts)]
		}, "Target number of alien civilizations; fewer if host stars are lacking."},
		{"Disasters: " + st.Disasters.String(), cycle(&st.Disasters, sim.NumDisasters), "Chance of accidents and natural disasters: x0.5, x1 or x2."},
		{"Most advanced aliens: " + sim.LevelName(o.MaxLevel), func() { o.MaxLevel = 4 + (o.MaxLevel-3)%4 }, "Highest level an alien civilization may start at. Interstellar ones may be far ahead of you."},
	}
}

// optionRect returns the rectangle of option i: two columns under the
// empire name.
func (s *newGame) optionRect(rs []ui.Rect, i int) ui.Rect {
	r := rs[5+i/2]
	r.W = (r.W - s.g.p.Pad()) / 2
	if i%2 == 1 {
		r.X += r.W + s.g.p.Pad()
	}
	return r
}

func (s *newGame) Update() error {
	g := s.g
	rs := s.rows()
	seedBox, random := rs[2].SplitLeft(rs[2].W * 0.7)
	random.X += g.p.Pad()
	random.W -= g.p.Pad()
	switch {
	case g.in.Clicked(seedBox):
		s.focus = 1
	case g.in.Clicked(rs[4]):
		s.focus = 2
	case g.in.Pressed:
		s.focus = 0
	}
	switch s.focus {
	case 1:
		g.editText(&s.seed, seedBox, &s.seed, 20, func(r rune) bool { return r >= '0' && r <= '9' })
	case 2:
		g.editText(&s.empire, rs[4], &s.empire, 40, nil)
	}
	for i, o := range s.options() {
		r := s.optionRect(rs, i)
		if r.Contains(g.in.X, g.in.Y) {
			g.itemTip = o.tip
		}
		if g.in.Clicked(r) {
			o.next()
		}
	}
	start, back := rs[len(rs)-2], rs[len(rs)-1]
	switch {
	case g.in.Clicked(random):
		s.seed = strconv.FormatUint(rand.Uint64(), 10)
	case g.in.Clicked(start):
		seed, err := strconv.ParseUint(s.seed, 10, 64)
		if err != nil {
			g.notify("The seed must be a whole number from 0 to 18446744073709551615.")
			return nil
		}
		empire := s.empire
		if empire == "" {
			empire = defaultEmpire
		}
		st := s.setup
		st.Seed, st.Empire, st.Galaxy = seed, empire, s.galaxy
		g.startGame(st.newWorld())
	case g.in.Clicked(back) || (g.escape && s.focus == 0):
		g.menuBack()
	}
	if g.escape {
		s.focus = 0
	}
	return nil
}

func (s *newGame) Draw(dst *ebiten.Image) {
	p, in := &s.g.p, s.g.in
	rs := s.rows()
	p.Panel(dst, ui.Rect{X: rs[0].X, Y: rs[0].Y, W: rs[0].W, H: rs[len(rs)-1].Y + rs[len(rs)-1].H - rs[0].Y}.Inset(-2*p.Pad()))
	_, h := p.Measure("Ag")
	text := func(r ui.Rect, t string) { p.Label(dst, t, r.X, r.Y+(r.H-h)/2, ui.ColorDim) }
	p.Label(dst, "New game", rs[0].X, rs[0].Y+(rs[0].H-h)/2, ui.ColorAccent)
	text(rs[1], "Seed (same seed and settings, same galaxy)")
	seedBox, random := rs[2].SplitLeft(rs[2].W * 0.7)
	random.X += p.Pad()
	random.W -= p.Pad()
	p.TextBox(dst, seedBox, s.seed, "seed", s.g.editing(&s.seed))
	p.Button(dst, random, "Random", random.Contains(in.X, in.Y), false)
	text(rs[3], "Empire name")
	p.TextBox(dst, rs[4], s.empire, defaultEmpire, s.g.editing(&s.empire))
	for i, o := range s.options() {
		r := s.optionRect(rs, i)
		p.Button(dst, r, o.label, r.Contains(in.X, in.Y), false)
	}
	start, back := rs[len(rs)-2], rs[len(rs)-1]
	p.Button(dst, start, "Start", start.Contains(in.X, in.Y), false)
	p.Button(dst, back, "Back", back.Contains(in.X, in.Y), false)
}

// loadScreen lists the saves with Load and Delete buttons.
type loadScreen struct {
	g      *Game
	saves  []saveInfo
	scroll int // saves scrolled past at the top
}

func newLoadScreen(g *Game) *loadScreen { return &loadScreen{g: g, saves: listSaves(g.saveDir())} }

// maxSaveRows is how many saves the load screen shows at a time.
const maxSaveRows = 12

func (s *loadScreen) rows() (title ui.Rect, saves []ui.Rect, back ui.Rect) {
	n := min(len(s.saves), maxSaveRows)
	rs := s.g.column(720*s.g.scale, n+2)
	return rs[0], rs[1 : n+1], rs[n+1]
}

// buttons splits a save row into its text, Load and Delete buttons.
func (s *loadScreen) buttons(r ui.Rect) (text, load, del ui.Rect) {
	bw := 80 * s.g.scale
	text, rest := r.SplitLeft(r.W - 2*bw)
	load, del = rest.SplitLeft(bw)
	load.W -= s.g.p.Pad()
	return
}

func (s *loadScreen) Update() error {
	g := s.g
	_, rows, back := s.rows()
	s.scroll = ui.ScrollStart(float64(s.scroll)-g.in.Wheel, len(s.saves), len(rows))
	for i, r := range rows {
		sv := s.saves[s.scroll+i]
		_, load, del := s.buttons(r)
		switch {
		case g.in.Clicked(load) && sv.Err == nil:
			load := func() { g.load(sv.Path) }
			if g.world != nil {
				g.confirm("Load "+sv.Name+"? Unsaved progress is lost.", load)
			} else {
				load()
			}
			return nil
		case g.in.Clicked(del):
			g.confirm("Delete "+sv.Name+"? This cannot be undone.", func() {
				if err := removeSave(sv.Path); err != nil {
					g.notify(err.Error())
				}
				g.overlay = newLoadScreen(g)
			})
			return nil
		}
	}
	if g.in.Clicked(back) || g.escape {
		g.menuBack()
	}
	return nil
}

func (s *loadScreen) Draw(dst *ebiten.Image) {
	p, in := &s.g.p, s.g.in
	title, rows, back := s.rows()
	p.Panel(dst, ui.Rect{X: title.X, Y: title.Y, W: title.W, H: back.Y + back.H - title.Y}.Inset(-2*p.Pad()))
	_, h := p.Measure("Ag")
	head := "Load game"
	if len(s.saves) == 0 {
		head = "Load game: no saves yet"
	} else if len(s.saves) > maxSaveRows {
		head = fmt.Sprintf("Load game: saves %d to %d of %d (scroll)", s.scroll+1, s.scroll+len(rows), len(s.saves))
	}
	p.Label(dst, head, title.X, title.Y+(title.H-h)/2, ui.ColorAccent)
	for i, r := range rows {
		sv := s.saves[s.scroll+i]
		text, load, del := s.buttons(r)
		clr := colorText
		if sv.Err != nil {
			clr = ui.ColorUrgent
		}
		p.Label(dst, p.Fit(sv.line(), text.W-p.Pad()), text.X, text.Y+(text.H-h)/2, clr)
		if sv.Err == nil {
			p.Button(dst, load, "Load", load.Contains(in.X, in.Y), false)
		}
		p.Button(dst, del, "Delete", del.Contains(in.X, in.Y), false)
	}
	p.Button(dst, back, "Back", back.Contains(in.X, in.Y), false)
}

// settingsScreen edits the application settings. Changes apply and save at
// once. The auto-pause page lists the event kinds in two columns.
type settingsScreen struct {
	g         *Game
	autopause bool
}

// settingRow is one setting: its label and value, and what the - and +
// (or toggle) buttons do.
type settingRow struct {
	label string
	value string
	dec   func() // nil for a toggle
	inc   func() // the toggle for a bool
	verb  string // the toggle button's text; "Toggle" if empty
}

func (s *settingsScreen) items() []settingRow {
	st := &s.g.settings
	onOff := func(b bool) string {
		if b {
			return "on"
		}
		return "off"
	}
	if s.autopause {
		var rows []settingRow
		for k := range sim.NumEventKinds {
			rows = append(rows, settingRow{label: strings.ReplaceAll(k.Key(), "_", " "), value: onOff(s.g.pauses(k)),
				inc: func() {
					if st.UI.Autopause == nil {
						st.UI.Autopause = map[string]bool{}
					}
					st.UI.Autopause[k.Key()] = !s.g.pauses(k)
				}})
		}
		return rows
	}
	return []settingRow{
		{"Fullscreen", onOff(st.Display.Fullscreen), nil, func() { st.Display.Fullscreen = !st.Display.Fullscreen }, ""},
		{"Vertical sync", onOff(st.Display.VSync), nil, func() { st.Display.VSync = !st.Display.VSync }, ""},
		{"UI scale", fmt.Sprintf("%.2f", st.Display.UIScale),
			func() { st.Display.UIScale = max(0.75, st.Display.UIScale-0.25) },
			func() { st.Display.UIScale = min(2, st.Display.UIScale+0.25) }, ""},
		{"Autosave every (months, 0 is off)", strconv.Itoa(st.Saves.AutosaveMonths),
			func() { st.Saves.AutosaveMonths = max(0, st.Saves.AutosaveMonths-1) },
			func() { st.Saves.AutosaveMonths = min(120, st.Saves.AutosaveMonths+1) }, ""},
		{"Autosaves kept", strconv.Itoa(st.Saves.AutosaveKeep),
			func() { st.Saves.AutosaveKeep = max(1, st.Saves.AutosaveKeep-1) },
			func() { st.Saves.AutosaveKeep = min(50, st.Saves.AutosaveKeep+1) }, ""},
		{"Invert mouse wheel zoom", onOff(st.Controls.InvertZoom), nil, func() { st.Controls.InvertZoom = !st.Controls.InvertZoom }, ""},
		{"Zoom toward the cursor", onOff(st.UI.ZoomToCursor), nil, func() { st.UI.ZoomToCursor = !st.UI.ZoomToCursor }, ""},
		{"Pan at the window edge", onOff(st.UI.EdgeScroll), nil, func() { st.UI.EdgeScroll = !st.UI.EdgeScroll }, ""},
		{"Pan speed", fmt.Sprintf("%.2f", st.Controls.PanSpeed),
			func() { st.Controls.PanSpeed = max(0.25, st.Controls.PanSpeed-0.25) },
			func() { st.Controls.PanSpeed = min(4, st.Controls.PanSpeed+0.25) }, ""},
		{"Tooltip delay (ms)", strconv.Itoa(st.UI.TooltipDelayMS),
			func() { st.UI.TooltipDelayMS = max(0, st.UI.TooltipDelayMS-100) },
			func() { st.UI.TooltipDelayMS = min(2000, st.UI.TooltipDelayMS+100) }, ""},
		{"Master volume", percent(st.Audio.Master),
			func() { st.Audio.Master = step(st.Audio.Master, -0.1) },
			func() { st.Audio.Master = step(st.Audio.Master, 0.1) }, ""},
		{"Music volume", percent(st.Audio.Music),
			func() { st.Audio.Music = step(st.Audio.Music, -0.1) },
			func() { st.Audio.Music = step(st.Audio.Music, 0.1) }, ""},
		{"Auto-pause", "per event type", nil, func() { s.autopause = true }, "Open"},
	}
}

// percent formats a 0 to 1 volume.
func percent(v float64) string { return fmt.Sprintf("%.0f%%", 100*v) }

// step moves a 0 to 1 volume by d, rounded to tenths so steps do not drift.
func step(v, d float64) float64 { return min(max(math.Round((v+d)*10)/10, 0), 1) }

// rows returns the title row, one rectangle per setting and the Back row.
func (s *settingsScreen) rows() []ui.Rect {
	n := len(s.items())
	if !s.autopause {
		return s.g.column(480*s.g.scale, n+2)
	}
	col := s.g.column(960*s.g.scale, (n+1)/2+2)
	rs := []ui.Rect{col[0]}
	pad := s.g.p.Pad()
	for i := range n {
		r := col[1+i/2]
		r.W = (r.W - 2*pad) / 2
		if i%2 == 1 {
			r.X += r.W + 2*pad
		}
		rs = append(rs, r)
	}
	return append(rs, col[len(col)-1])
}

// controls splits a setting row into its label, - and + (or toggle) buttons.
func (s *settingsScreen) controls(r ui.Rect, toggle bool) (label, dec, inc ui.Rect) {
	bw := 36 * s.g.scale
	if toggle {
		label, inc = r.SplitLeft(r.W - 2*bw)
		return
	}
	label, rest := r.SplitLeft(r.W - 2*bw)
	dec, inc = rest.SplitLeft(bw)
	dec.W -= s.g.p.Pad() / 2
	return
}

func (s *settingsScreen) Update() error {
	g := s.g
	rs := s.rows()
	for i, it := range s.items() {
		_, dec, inc := s.controls(rs[i+1], it.dec == nil)
		switch {
		case it.dec != nil && g.in.Clicked(dec):
			it.dec()
			g.applySettings()
		case g.in.Clicked(inc):
			it.inc()
			g.applySettings()
		}
	}
	if g.in.Clicked(rs[len(rs)-1]) || g.escape {
		if s.autopause {
			s.autopause = false
		} else {
			g.menuBack()
		}
	}
	return nil
}

func (s *settingsScreen) Draw(dst *ebiten.Image) {
	p, in := &s.g.p, s.g.in
	rs := s.rows()
	last := rs[len(rs)-1]
	p.Panel(dst, ui.Rect{X: rs[0].X, Y: rs[0].Y, W: rs[0].W, H: last.Y + last.H - rs[0].Y}.Inset(-2*p.Pad()))
	_, h := p.Measure("Ag")
	title := "Settings"
	if s.autopause {
		title = "Auto-pause: which events pause the game"
	}
	p.Label(dst, title, rs[0].X, rs[0].Y+(rs[0].H-h)/2, ui.ColorAccent)
	for i, it := range s.items() {
		label, dec, inc := s.controls(rs[i+1], it.dec == nil)
		p.Label(dst, it.label+": "+it.value, label.X, label.Y+(label.H-h)/2, colorText)
		if it.dec == nil {
			verb := it.verb
			if verb == "" {
				verb = "Toggle"
			}
			p.Button(dst, inc, verb, inc.Contains(in.X, in.Y), false)
			continue
		}
		p.Button(dst, dec, "-", dec.Contains(in.X, in.Y), false)
		p.Button(dst, inc, "+", inc.Contains(in.X, in.Y), false)
	}
	p.Button(dst, last, "Back", last.Contains(in.X, in.Y), false)
}

// haloDownscale is how much smaller than the screen the halo image is made;
// linear filtering smooths it back up.
const haloDownscale = 4

// drawHalo lightens the menu background around panel r with a white glow,
// fading out over a margin, so the panel stands out from the picture.
func (g *Game) drawHalo(dst *ebiten.Image, r ui.Rect) {
	key := [2]int{int(r.W), int(r.H)}
	if g.halo == nil || g.haloKey != key {
		if g.halo != nil {
			g.halo.Deallocate()
		}
		g.halo, g.haloKey = ebiten.NewImageFromImage(haloImage(r.W/haloDownscale, r.H/haloDownscale, haloMargin/haloDownscale*g.scale)), key
	}
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(haloDownscale, haloDownscale)
	op.GeoM.Translate(r.X-haloMargin*g.scale, r.Y-haloMargin*g.scale)
	dst.DrawImage(g.halo, op)
}

// haloMargin is how far the halo reaches beyond a panel, px at UI scale 1.
const haloMargin = 140

// haloImage returns a white image of a w×h box plus margin m on each side:
// nearly opaque inside the box, fading smoothly to clear at the edge.
func haloImage(w, h, m float64) *image.RGBA {
	iw, ih := int(w+2*m), int(h+2*m)
	img := image.NewRGBA(image.Rect(0, 0, iw, ih))
	for y := range ih {
		for x := range iw {
			dx := max(m-float64(x), float64(x)-(m+w), 0)
			dy := max(m-float64(y), float64(y)-(m+h), 0)
			t := max(0, 1-math.Hypot(dx, dy)/m)
			a := uint8(220 * t * t * (3 - 2*t)) // smoothstep
			// Ebitengine reads *image.RGBA pixels as premultiplied alpha, so
			// white must be stored premultiplied too: R=G=B=A, not RGB=255.
			o := img.PixOffset(x, y)
			img.Pix[o], img.Pix[o+1], img.Pix[o+2], img.Pix[o+3] = a, a, a, a
		}
	}
	return img
}
