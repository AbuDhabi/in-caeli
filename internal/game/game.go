// Package game implements ebiten.Game: screens, input, camera and rendering.
package game

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	"log"
	"math/rand/v2"
	"path/filepath"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/audio"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/AbuDhabi/in-caeli/assets"
	"github.com/AbuDhabi/in-caeli/internal/settings"
	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

var (
	colorBackground = color.RGBA{0x05, 0x07, 0x10, 0xff}
	colorText       = ui.ColorText
)

// Screen is a main view. Only the current screen gets Update and Draw
// calls. Screens draw inside g.frame.main.
type Screen interface {
	Update() error
	Draw(dst *ebiten.Image)
}

// Game is the ebiten.Game implementation.
type Game struct {
	world   *sim.World // nil outside a game
	overlay Screen     // menu or dialog over the whole window, or nil
	quit    bool

	settings settings.Settings
	dir      string // the game's config folder; "" if unknown

	notice      string // short message shown at the top of the window
	noticeUntil uint64 // Update count when the notice disappears

	p       ui.Painter
	menuBG  *ebiten.Image // main menu background, decoded once
	music   *audio.Player // background music, plays from start to exit
	halo    *ebiten.Image // white glow behind main menu panels, remade on resize
	haloKey [2]int        // the panel size halo was made for, px
	itemTip string        // tooltip of the screen item under the cursor, set in Update
	drag    any           // key of the slider being dragged, or nil
	dragTo  float64       // where to, 0 to 1
	screens [len(navItems)]Screen
	current int // index into screens and navItems

	selected  sim.BodyID   // selected body, or sim.NoBody
	ship      sim.ShipID   // selected ship, or 0; the anchor of a multi-selection
	ships     []sim.ShipID // all selected ships when more than one, else nil
	colony    sim.ColonyID // colony F7 builds ships at
	colonyOf  sim.BodyID   // the selection syncColony last saw
	system    sim.SystemID // system shown on the system map
	star      sim.SystemID // system selected on the galaxy map, or -1
	picking   bool         // the next click on a map is where the selected ships go (pick.go)
	renaming  any          // ID of the body or colony whose new name is being typed, or nil
	newName   string       // the name being typed
	nameShown bool         // the rows for renaming were shown this Update

	detailsKey    any // what the details panel showed last Update
	detailsScroll int // details lines scrolled past at the top

	speed       int    // 0 is paused
	resumeSpeed int    // speed that Space resumes to
	updates     uint64 // Update calls since start
	debug       bool   // debug overlay shown

	// Input for this Update. typing is set by a screen whose text box has
	// focus; global keys are ignored then.
	in         ui.Input
	keys       ui.TextInput // typed text and editing keys
	typing     bool
	escape     bool   // Escape went down this Update
	stillSince uint64 // Update count when the cursor last moved
	lastIn     ui.Input

	dpr   float64 // device scale factor
	scale float64 // UI scale: device scale factor times display.ui_scale
	w, h  int     // screen size, px
	frame frame

	// The text box being edited outside tables: its key (any comparable
	// value naming it), caret and the Update it was last edited in.
	editKey any
	edit    ui.TextEdit
	editAt  uint64
}

// editKeys maps keyboard keys to text editing keys.
var editKeys = []struct {
	key  ebiten.Key
	edit ui.EditKey
}{
	{ebiten.KeyArrowLeft, ui.KeyLeft}, {ebiten.KeyArrowRight, ui.KeyRight},
	{ebiten.KeyHome, ui.KeyHome}, {ebiten.KeyEnd, ui.KeyEnd},
	{ebiten.KeyBackspace, ui.KeyBackspace}, {ebiten.KeyDelete, ui.KeyDelete},
}

// readKeys reads the typed text and editing keys of this Update.
func (g *Game) readKeys() {
	k := &g.keys
	k.Chars = ebiten.AppendInputChars(k.Chars[:0])
	k.Keys = k.Keys[:0]
	k.Ctrl, k.Shift = ebiten.IsKeyPressed(ebiten.KeyControl), ebiten.IsKeyPressed(ebiten.KeyShift)
	for _, e := range editKeys {
		if ui.KeyRepeats(inpututil.KeyPressDuration(e.key)) {
			k.Keys = append(k.Keys, e.edit)
		}
	}
	if k.Ctrl && inpututil.IsKeyJustPressed(ebiten.KeyA) {
		k.Keys = append(k.Keys, ui.KeySelectAll)
	}
}

// editText edits *s, shown in the focused text box r and named by key, with
// this Update's keys and mouse. A box that was not edited in the previous
// Update starts with the caret at the end.
func (g *Game) editText(key any, r ui.Rect, s *string, maxRunes int, accept func(rune) bool) {
	if key != g.editKey || g.editAt+1 != g.updates {
		g.editKey = key
		g.edit.Reset(*s)
	}
	g.editAt = g.updates
	g.typing = true
	*s = g.p.EditText(&g.edit, r, *s, g.in, g.keys, maxRunes, accept)
}

// editing returns the caret and selection of the text box named key if it
// was edited in this Update, else nil.
func (g *Game) editing(key any) *ui.TextEdit {
	if key == g.editKey && g.editAt == g.updates {
		return &g.edit
	}
	return nil
}

// New loads the settings, configures the window and opens the main menu.
func New() (*Game, error) {
	fonts, err := ui.LoadFonts()
	if err != nil {
		return nil, err
	}
	g := &Game{p: ui.Painter{Fonts: fonts, Scale: 1, Icons: loadIcons()}, selected: sim.NoBody, resumeSpeed: 1, dpr: 1, scale: 1}
	bg, _, err := image.Decode(bytes.NewReader(assets.MenuBackground))
	if err != nil {
		return nil, fmt.Errorf("decode menu background: %w", err)
	}
	g.menuBG = ebiten.NewImageFromImage(bg)
	g.settings = settings.Defaults()
	if dir, err := settings.Dir(); err != nil {
		log.Print(err)
	} else {
		g.dir = dir
		var msgs []string
		g.settings, msgs = settings.Load(g.settingsPath())
		for _, m := range msgs {
			log.Print(m)
			g.notify(m)
		}
	}
	ebiten.SetWindowSize(g.settings.Display.WindowWidth, g.settings.Display.WindowHeight)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowClosingHandled(true)
	g.music, err = audio.NewContext(musicRate).NewPlayerF32(newMusicSynth(rand.Uint64()))
	if err != nil {
		return nil, fmt.Errorf("start music: %w", err)
	}
	g.applySettings()
	g.music.Play()
	g.overlay = g.mainMenu()
	return g, nil
}

func (g *Game) settingsPath() string { return filepath.Join(g.dir, "settings.json") }
func (g *Game) saveDir() string      { return filepath.Join(g.dir, "saves") }

// applySettings applies the display and audio settings and saves the
// settings file.
func (g *Game) applySettings() {
	ebiten.SetFullscreen(g.settings.Display.Fullscreen)
	ebiten.SetVsyncEnabled(g.settings.Display.VSync)
	g.music.SetVolume(g.settings.Audio.Master * g.settings.Audio.Music)
	g.applyAutopause()
	g.writeSettings()
}

// applyAutopause copies the ui.autopause setting into the world.
func (g *Game) applyAutopause() {
	if g.world != nil {
		g.world.AutoPause = autopauseKinds(g.settings.UI.Autopause)
	}
}

// autopauseKinds converts the ui.autopause setting to event kinds; unknown
// keys are ignored.
func autopauseKinds(m map[string]bool) map[sim.EventKind]bool {
	out := map[sim.EventKind]bool{}
	for k := range sim.NumEventKinds {
		if v, ok := m[k.Key()]; ok {
			out[k] = v
		}
	}
	return out
}

// tooltipShown reports whether the cursor has rested long enough for a
// tooltip (ui.tooltip_delay_ms; Update runs 60 times a second).
func (g *Game) tooltipShown() bool {
	return float64(g.updates-g.stillSince)*1000/60 >= float64(g.settings.UI.TooltipDelayMS)
}

// zoomAt zooms camera c by factor toward the cursor, or toward the screen
// center when ui.zoom_to_cursor is off.
func (g *Game) zoomAt(c *Camera, factor float64) {
	if g.settings.UI.ZoomToCursor {
		c.ZoomAt(g.in.X, g.in.Y, factor)
	} else {
		c.ZoomAt(c.CX, c.CY, factor)
	}
}

// edgeMargin is how close to the window edge the cursor pans the map, px
// before device scale.
const edgeMargin = 8

// edgePan returns the pan for this Update from the cursor at the window
// edge (ui.edge_scroll), px.
func (g *Game) edgePan() (dx, dy float64) {
	if !g.settings.UI.EdgeScroll || !ebiten.IsFocused() {
		return 0, 0
	}
	m, step := edgeMargin*g.dpr, panKeySpeed*g.scale*g.settings.Controls.PanSpeed
	switch {
	case g.in.X < m:
		dx = step
	case g.in.X > float64(g.w)-m:
		dx = -step
	}
	switch {
	case g.in.Y < m:
		dy = step
	case g.in.Y > float64(g.h)-m:
		dy = -step
	}
	return dx, dy
}

func (g *Game) writeSettings() {
	if g.dir == "" {
		return
	}
	if err := g.settings.Save(g.settingsPath()); err != nil {
		g.notify(err.Error())
	}
}

// notify shows a short message for a few seconds.
func (g *Game) notify(msg string) {
	g.notice = msg
	g.noticeUntil = g.updates + 5*60
}

// startGame starts playing w, paused on the system map.
func (g *Game) startGame(w *sim.World) {
	g.world, g.overlay = w, nil
	g.selected, g.ship, g.ships, g.colony, g.current = sim.NoBody, 0, nil, 0, navSystem
	g.colonyOf = sim.NoBody
	g.renaming, g.picking = nil, false
	g.system, g.star = w.HomeSystem(), -1
	g.speed, g.resumeSpeed = 0, 1
	g.screens[navSystem] = newSystemMap(g)
	g.screens[navGalaxy] = &galaxyMap{g: g, cam: Camera{Min: minGalaxyZoom, Max: maxGalaxyZoom}}
	g.screens[navColonies] = &coloniesScreen{g: g}
	g.screens[navEconomy] = &economyScreen{g: g}
	g.screens[navResearch] = &researchScreen{g: g}
	g.screens[navFleets] = &fleetsScreen{g: g}
	g.screens[navPolitics] = &politicsScreen{g: g}
	g.screens[navSpecies] = &speciesScreen{g: g}
	g.screens[navAutomation] = &automationScreen{g: g}
	g.screens[navEvents] = &eventsScreen{g: g, table: ui.TableView{Desc: true}}
	g.applyAutopause()
}

// save saves the current world under name.
func (g *Game) save(name string) {
	if err := writeSave(g.saveDir(), name, g.world); err != nil {
		g.notify(err.Error())
		return
	}
	g.notify("Saved " + name)
}

// load replaces the current game with the save at path.
func (g *Game) load(path string) {
	w, err := readSave(path)
	if err != nil {
		g.notify(err.Error())
		return
	}
	g.startGame(w)
	g.notify("Loaded " + filepath.Base(path))
}

// exit saves the window size and settings before the game ends.
func (g *Game) exit() error {
	if !ebiten.IsFullscreen() {
		g.settings.Display.WindowWidth, g.settings.Display.WindowHeight = ebiten.WindowSize()
	}
	g.writeSettings()
	return ebiten.Termination
}

// Update reads global input, runs sim ticks, then updates the current screen.
func (g *Game) Update() error {
	cx, cy := ebiten.CursorPosition()
	g.in = ui.Input{X: float64(cx) * g.dpr, Y: float64(cy) * g.dpr,
		Pressed: inpututil.IsMouseButtonJustPressed(ebiten.MouseButtonLeft),
		Held:    ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft)}
	_, g.in.Wheel = ebiten.Wheel()
	g.itemTip = ""
	if g.in.X != g.lastIn.X || g.in.Y != g.lastIn.Y {
		g.stillSince = g.updates
	}
	g.lastIn = g.in
	g.readKeys()
	g.escape = inpututil.IsKeyJustPressed(ebiten.KeyEscape)
	if ebiten.IsWindowBeingClosed() || g.quit {
		return g.exit()
	}
	if g.overlay != nil {
		g.updates++
		g.typing = false
		return g.overlay.Update()
	}

	ctrl := ebiten.IsKeyPressed(ebiten.KeyControl)
	if ctrl && inpututil.IsKeyJustPressed(ebiten.KeyS) {
		g.save(quickSaveName)
	}
	if ctrl && inpututil.IsKeyJustPressed(ebiten.KeyL) {
		g.confirm("Load the quick save? Unsaved progress is lost.", func() {
			g.load(filepath.Join(g.saveDir(), quickSaveName+saveExt))
		})
		return nil
	}

	for i, n := range navItems {
		if inpututil.IsKeyJustPressed(n.key) || g.in.Clicked(g.navButton(i)) {
			g.current = i
		}
	}
	g.checkPicking()
	g.relayout()
	if inpututil.IsKeyJustPressed(ebiten.KeyF12) {
		g.debug = !g.debug
	}
	if !g.typing {
		g.handleSpeedKeys()
		if g.escape {
			if g.picking {
				g.stopPicking()
			} else if g.selected != sim.NoBody || g.ship != 0 {
				g.selected, g.ship, g.ships = sim.NoBody, 0, nil
			} else {
				g.overlay = g.gameMenu()
			}
		}
	}
	if !g.typing {
		// Keys pressed as hotkeys are not text.
		g.keys.Chars, g.keys.Keys = g.keys.Chars[:0], g.keys.Keys[:0]
	}

	for range ticksForUpdate(g.speed, g.updates) {
		g.world.Tick()
		if s := g.settings.Saves; autosaveDue(g.world.Time, s.AutosaveMonths) {
			if err := autosave(g.saveDir(), g.world, s.AutosaveKeep); err != nil {
				g.notify(err.Error())
			}
		}
		if g.world.Lost != nil {
			g.speed, g.overlay = 0, &lossScreen{g: g}
			break
		}
		if g.world.PauseRequested {
			g.world.PauseRequested = false
			g.speed = 0
			break
		}
	}
	g.updates++
	g.typing, g.nameShown = false, false
	g.updateDetails()
	g.updateRename()
	err := g.screens[g.current].Update()
	g.syncColony()
	g.relayout()
	if !g.in.Held {
		g.drag = nil // the slider is no longer shown
	}
	if !g.nameShown {
		g.renaming = nil // what was being renamed is no longer shown
	}
	return err
}

func (g *Game) handleSpeedKeys() {
	if ebiten.IsKeyPressed(ebiten.KeyControl) {
		return
	}
	set := func(s int) {
		g.speed = max(0, min(s, maxSpeed))
		if g.speed > 0 {
			g.resumeSpeed = g.speed
		}
	}
	digits := []ebiten.Key{ebiten.KeyDigit1, ebiten.KeyDigit2, ebiten.KeyDigit3, ebiten.KeyDigit4}
	for i, k := range digits {
		if inpututil.IsKeyJustPressed(k) {
			set(i + 1)
		}
	}
	switch {
	case inpututil.IsKeyJustPressed(ebiten.KeySpace):
		if g.speed == 0 {
			g.speed = g.resumeSpeed
		} else {
			g.speed = 0
		}
	case inpututil.IsKeyJustPressed(ebiten.KeyEqual), inpututil.IsKeyJustPressed(ebiten.KeyKPAdd):
		set(g.speed + 1)
	case inpututil.IsKeyJustPressed(ebiten.KeyMinus), inpututil.IsKeyJustPressed(ebiten.KeyKPSubtract):
		set(g.speed - 1)
	}
}

// Draw draws the current screen inside the frame, then the frame, then any
// overlay and notice.
func (g *Game) Draw(dst *ebiten.Image) {
	dst.Fill(colorBackground)
	if g.world == nil {
		g.drawMenuBackground(dst)
	} else {
		m := g.frame.main
		sub := dst.SubImage(image.Rect(int(m.X), int(m.Y), int(m.X+m.W), int(m.Y+m.H))).(*ebiten.Image)
		g.screens[g.current].Draw(sub)
		g.drawFrame(dst)
	}
	if g.overlay != nil {
		if g.world != nil {
			vector.FillRect(dst, 0, 0, float32(g.w), float32(g.h), color.RGBA{0, 0, 0, 0xa0}, false)
		}
		g.overlay.Draw(dst)
		if g.itemTip != "" && g.tooltipShown() {
			g.p.Tooltip(dst, g.itemTip, g.in.X, g.in.Y, ui.Rect{W: float64(g.w), H: float64(g.h)})
		}
	}
	msg := ""
	if g.updates < g.noticeUntil {
		msg = g.notice
	} else if g.picking && g.overlay == nil {
		msg = g.pickHint()
	}
	if msg != "" {
		w, h := g.p.Measure(msg)
		r := ui.Rect{X: (float64(g.w) - w) / 2, Y: 40 * g.scale, W: w, H: h}.Inset(-g.p.Pad())
		g.p.Panel(dst, r)
		g.p.Label(dst, msg, r.X+g.p.Pad(), r.Y+g.p.Pad(), colorText)
	}
}

// drawMenuBackground fills dst with the menu picture, scaled to cover it
// and centred, dimmed so the menu reads over it.
func (g *Game) drawMenuBackground(dst *ebiten.Image) {
	iw, ih := float64(g.menuBG.Bounds().Dx()), float64(g.menuBG.Bounds().Dy())
	s := max(float64(g.w)/iw, float64(g.h)/ih)
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(s, s)
	op.GeoM.Translate((float64(g.w)-iw*s)/2, (float64(g.h)-ih*s)/2)
	op.ColorScale.Scale(0.7, 0.7, 0.7, 1)
	dst.DrawImage(g.menuBG, op)
}

// Layout returns the screen size in physical pixels so text stays sharp on
// HiDPI screens, and lays out the frame.
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	g.dpr = ebiten.Monitor().DeviceScaleFactor()
	g.scale = g.dpr * g.settings.Display.UIScale
	g.p.Scale = g.scale
	g.w = int(float64(outsideWidth) * g.dpr)
	g.h = int(float64(outsideHeight) * g.dpr)
	g.relayout()
	return g.w, g.h
}

// pauses reports whether events of kind k pause the game under the
// settings: the ui.autopause entry, or by default urgent events.
func (g *Game) pauses(k sim.EventKind) bool {
	if v, ok := g.settings.UI.Autopause[k.Key()]; ok {
		return v
	}
	return k.Severity() == sim.Urgent
}
