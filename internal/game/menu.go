package game

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"strconv"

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

func (m *menu) rows() []ui.Rect { return m.g.column(320*m.g.scale, len(m.items)+1) }

func (m *menu) Update() error {
	rs := m.rows()
	for i, it := range m.items {
		if m.g.in.Clicked(rs[i+1]) {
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
	p.Panel(dst, panel)
	_, h := p.Measure(m.title)
	p.Label(dst, m.title, rs[0].X, rs[0].Y+(rs[0].H-h)/2, ui.ColorAccent)
	for i, it := range m.items {
		p.Button(dst, rs[i+1], it.label, rs[i+1].Contains(in.X, in.Y), false)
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
	w.Disasters = s.Disasters
	return w
}

var luckNames = [...]string{sim.LuckNormal: "normal", sim.LuckHarsh: "harsh", sim.LuckKind: "kind"}

// systemCounts are the galaxy sizes the new game screen cycles through.
var systemCounts = []int{50, 100, 300, 600, 1000, 2000}

// civCounts are the life.civilizations values the new game screen cycles
// through.
var civCounts = []int{0, 1, 2, 4, 8, 12, 20}

// newGame is the new game setup screen.
type newGame struct {
	g         *Game
	seed      string
	empire    string
	luck      sim.TechLuck
	disasters sim.Disasters
	galaxy    gen.Options
	focus     int // 0 none, 1 seed, 2 empire name
}

func newNewGame(g *Game) *newGame {
	return &newGame{g: g, seed: strconv.FormatUint(rand.Uint64(), 10), empire: defaultEmpire, galaxy: gen.DefaultOptions()}
}

// rows: title, seed label, seed box + random, empire label, empire box,
// tech luck, systems, shape, density, life, civilizations, alien level,
// disasters, start, back.
func (s *newGame) rows() []ui.Rect { return s.g.column(420*s.g.scale, 15) }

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
		g.typing = true
		var digits []rune
		for _, r := range g.typed {
			if r >= '0' && r <= '9' {
				digits = append(digits, r)
			}
		}
		if v := ui.EditText(s.seed, digits, g.backspaces); len(v) <= 20 {
			s.seed = v
		}
	case 2:
		g.typing = true
		if v := ui.EditText(s.empire, g.typed, g.backspaces); len([]rune(v)) <= 40 {
			s.empire = v
		}
	}
	switch {
	case g.in.Clicked(random):
		s.seed = strconv.FormatUint(rand.Uint64(), 10)
	case g.in.Clicked(rs[5]):
		s.luck = (s.luck + 1) % sim.TechLuck(len(luckNames))
	case g.in.Clicked(rs[6]):
		i := slices.Index(systemCounts, s.galaxy.Systems)
		s.galaxy.Systems = systemCounts[(i+1)%len(systemCounts)]
	case g.in.Clicked(rs[7]):
		s.galaxy.Shape = (s.galaxy.Shape + 1) % sim.NumShapes
	case g.in.Clicked(rs[8]):
		s.galaxy.Density = (s.galaxy.Density + 1) % sim.NumDensities
	case g.in.Clicked(rs[9]):
		s.galaxy.Abundance = (s.galaxy.Abundance + 1) % sim.NumAbundances
	case g.in.Clicked(rs[10]):
		i := slices.Index(civCounts, s.galaxy.Civilizations)
		s.galaxy.Civilizations = civCounts[(i+1)%len(civCounts)]
	case g.in.Clicked(rs[11]):
		s.galaxy.MaxLevel = 4 + (s.galaxy.MaxLevel-3)%4
	case g.in.Clicked(rs[12]):
		s.disasters = (s.disasters + 1) % sim.NumDisasters
	case g.in.Clicked(rs[13]):
		seed, err := strconv.ParseUint(s.seed, 10, 64)
		if err != nil {
			g.notify("The seed must be a whole number from 0 to 18446744073709551615.")
			return nil
		}
		empire := s.empire
		if empire == "" {
			empire = defaultEmpire
		}
		g.startGame(setup{Seed: seed, Empire: empire, Luck: s.luck, Disasters: s.disasters, Galaxy: s.galaxy}.newWorld())
	case g.in.Clicked(rs[14]) || (g.escape && s.focus == 0):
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
	p.Panel(dst, ui.Rect{X: rs[0].X, Y: rs[0].Y, W: rs[0].W, H: rs[14].Y + rs[14].H - rs[0].Y}.Inset(-2*p.Pad()))
	_, h := p.Measure("Ag")
	text := func(r ui.Rect, t string) { p.Label(dst, t, r.X, r.Y+(r.H-h)/2, ui.ColorDim) }
	p.Label(dst, "New game", rs[0].X, rs[0].Y+(rs[0].H-h)/2, ui.ColorAccent)
	text(rs[1], "Seed (same seed and settings, same galaxy)")
	seedBox, random := rs[2].SplitLeft(rs[2].W * 0.7)
	random.X += p.Pad()
	random.W -= p.Pad()
	p.TextBox(dst, seedBox, s.seed, "seed", s.focus == 1)
	p.Button(dst, random, "Random", random.Contains(in.X, in.Y), false)
	text(rs[3], "Empire name")
	p.TextBox(dst, rs[4], s.empire, defaultEmpire, s.focus == 2)
	p.Button(dst, rs[5], "Tech luck: "+luckNames[s.luck], rs[5].Contains(in.X, in.Y), false)
	for i, t := range []string{
		fmt.Sprintf("Star systems: %d", s.galaxy.Systems),
		"Galaxy shape: " + s.galaxy.Shape.String(),
		"Galaxy density: " + s.galaxy.Density.String(),
		"Alien life: " + s.galaxy.Abundance.String(),
		fmt.Sprintf("Alien civilizations: %d", s.galaxy.Civilizations),
		"Most advanced aliens: " + sim.LevelName(s.galaxy.MaxLevel),
		"Disasters: " + s.disasters.String(),
	} {
		p.Button(dst, rs[6+i], t, rs[6+i].Contains(in.X, in.Y), false)
	}
	p.Button(dst, rs[13], "Start", rs[13].Contains(in.X, in.Y), false)
	p.Button(dst, rs[14], "Back", rs[14].Contains(in.X, in.Y), false)
}

// loadScreen lists the saves with Load and Delete buttons.
type loadScreen struct {
	g     *Game
	saves []saveInfo
}

func newLoadScreen(g *Game) *loadScreen { return &loadScreen{g: g, saves: listSaves(g.saveDir())} }

// maxSaveRows is how many saves the load screen shows.
// ponytail: no scrolling; add it when players keep more saves than this.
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
	for i, r := range rows {
		sv := s.saves[i]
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
		head = fmt.Sprintf("Load game: newest %d of %d saves", maxSaveRows, len(s.saves))
	}
	p.Label(dst, head, title.X, title.Y+(title.H-h)/2, ui.ColorAccent)
	for i, r := range rows {
		sv := s.saves[i]
		text, load, del := s.buttons(r)
		line := fmt.Sprintf("%s   %s   %s   saved %s", sv.Name, sv.Empire, sv.Date, sv.Modified.Format("2006-01-02 15:04"))
		clr := colorText
		if sv.Err != nil {
			line, clr = sv.Name+"   cannot be read: "+sv.Err.Error(), ui.ColorUrgent
		}
		p.Label(dst, line, text.X, text.Y+(text.H-h)/2, clr)
		if sv.Err == nil {
			p.Button(dst, load, "Load", load.Contains(in.X, in.Y), false)
		}
		p.Button(dst, del, "Delete", del.Contains(in.X, in.Y), false)
	}
	p.Button(dst, back, "Back", back.Contains(in.X, in.Y), false)
}

// settingsScreen edits the application settings. Changes apply and save at once.
type settingsScreen struct{ g *Game }

// settingRow is one setting: its label and value, and what the - and +
// (or toggle) buttons do.
type settingRow struct {
	label string
	value string
	dec   func() // nil for a toggle
	inc   func() // the toggle for a bool
}

func (s *settingsScreen) items() []settingRow {
	st := &s.g.settings
	onOff := func(b bool) string {
		if b {
			return "on"
		}
		return "off"
	}
	return []settingRow{
		{"Fullscreen", onOff(st.Display.Fullscreen), nil, func() { st.Display.Fullscreen = !st.Display.Fullscreen }},
		{"Vertical sync", onOff(st.Display.VSync), nil, func() { st.Display.VSync = !st.Display.VSync }},
		{"UI scale", fmt.Sprintf("%.2f", st.Display.UIScale),
			func() { st.Display.UIScale = max(0.75, st.Display.UIScale-0.25) },
			func() { st.Display.UIScale = min(2, st.Display.UIScale+0.25) }},
		{"Autosave every (months, 0 is off)", strconv.Itoa(st.Saves.AutosaveMonths),
			func() { st.Saves.AutosaveMonths = max(0, st.Saves.AutosaveMonths-1) },
			func() { st.Saves.AutosaveMonths = min(120, st.Saves.AutosaveMonths+1) }},
		{"Autosaves kept", strconv.Itoa(st.Saves.AutosaveKeep),
			func() { st.Saves.AutosaveKeep = max(1, st.Saves.AutosaveKeep-1) },
			func() { st.Saves.AutosaveKeep = min(50, st.Saves.AutosaveKeep+1) }},
		{"Invert mouse wheel zoom", onOff(st.Controls.InvertZoom), nil, func() { st.Controls.InvertZoom = !st.Controls.InvertZoom }},
	}
}

func (s *settingsScreen) rows() []ui.Rect { return s.g.column(480*s.g.scale, len(s.items())+2) }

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
		g.menuBack()
	}
	return nil
}

func (s *settingsScreen) Draw(dst *ebiten.Image) {
	p, in := &s.g.p, s.g.in
	rs := s.rows()
	last := rs[len(rs)-1]
	p.Panel(dst, ui.Rect{X: rs[0].X, Y: rs[0].Y, W: rs[0].W, H: last.Y + last.H - rs[0].Y}.Inset(-2*p.Pad()))
	_, h := p.Measure("Ag")
	p.Label(dst, "Settings", rs[0].X, rs[0].Y+(rs[0].H-h)/2, ui.ColorAccent)
	for i, it := range s.items() {
		label, dec, inc := s.controls(rs[i+1], it.dec == nil)
		p.Label(dst, it.label+": "+it.value, label.X, label.Y+(label.H-h)/2, colorText)
		if it.dec == nil {
			p.Button(dst, inc, "Toggle", inc.Contains(in.X, in.Y), false)
			continue
		}
		p.Button(dst, dec, "-", dec.Contains(in.X, in.Y), false)
		p.Button(dst, inc, "+", inc.Contains(in.X, in.Y), false)
	}
	p.Button(dst, last, "Back", last.Contains(in.X, in.Y), false)
}
