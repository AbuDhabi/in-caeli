package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

// iconPx is the side of an icon image; drawing scales it to the text size.
const iconPx = 40

func rgb(c uint32) color.RGBA { return color.RGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), 0xff} }

// The icons of Painter.Icons: technologies, then facilities, then jobs.
const (
	firstFacilityIcon = int(sim.NumTechs)
	firstJobIcon      = firstFacilityIcon + int(sim.NumFacilityTypes)
	numIcons          = firstJobIcon + int(sim.NumJobs)
)

// The text that shows a technology, facility or job as its icon.
func techIcon(id sim.TechID) string { return string(ui.IconRune(int(id))) }
func facilityIcon(f sim.FacilityType) string {
	return string(ui.IconRune(firstFacilityIcon + int(f)))
}
func jobIcon(j sim.Job) string { return string(ui.IconRune(firstJobIcon + int(j))) }

// loadIcons draws all icons, once at startup.
func loadIcons() []ui.Icon {
	icons := make([]ui.Icon, 0, numIcons)
	add := func(name string, draw func(glyph)) {
		img := ebiten.NewImage(iconPx, iconPx)
		draw(glyph{img})
		icons = append(icons, ui.Icon{Img: img, Name: name})
	}
	for i := range sim.NumTechs {
		add(sim.Techs[i].Name, func(g glyph) { drawTechIcon(g, sim.TechID(i)) })
	}
	for f := range sim.NumFacilityTypes {
		add(f.String(), func(g glyph) { drawFacilityIcon(g, f) })
	}
	for j := range sim.NumJobs {
		add(j.String(), func(g glyph) { drawJobIcon(g, j) })
	}
	return icons
}

// glyph draws the shapes of an icon on img, in coordinates from 0 to 1
// across it.
type glyph struct{ img *ebiten.Image }

func (g glyph) poly(c uint32, pts ...float32) {
	var p vector.Path
	p.MoveTo(pts[0]*iconPx, pts[1]*iconPx)
	for i := 2; i < len(pts); i += 2 {
		p.LineTo(pts[i]*iconPx, pts[i+1]*iconPx)
	}
	p.Close()
	g.fill(&p, rgb(c), vector.FillRuleNonZero)
}

func (g glyph) fill(p *vector.Path, c color.RGBA, rule vector.FillRule) {
	op := &vector.DrawPathOptions{AntiAlias: true}
	op.ColorScale.ScaleWithColor(c)
	vector.FillPath(g.img, p, &vector.FillOptions{FillRule: rule}, op)
}

func (g glyph) circle(c uint32, x, y, rad float32) {
	vector.FillCircle(g.img, x*iconPx, y*iconPx, rad*iconPx, rgb(c), true)
}

func (g glyph) line(c uint32, x0, y0, x1, y1, w float32) {
	vector.StrokeLine(g.img, x0*iconPx, y0*iconPx, x1*iconPx, y1*iconPx, w*iconPx, rgb(c), true)
}

func (g glyph) ring(c uint32, x, y, rad, w float32) {
	vector.StrokeCircle(g.img, x*iconPx, y*iconPx, rad*iconPx, w*iconPx, rgb(c), true)
}

// Colors shared by the facility and job icons.
const (
	iconLight  = 0xf0f0f0
	iconGrey   = 0xa0a8b0
	iconGreen  = 0x5cc45c
	iconPink   = 0xe878b0
	iconOrange = 0xe0a040
	iconBlue   = 0x6aa8ff
	iconRed    = 0xe05050
	iconTeal   = 0x30c8c8
)

func drawJobIcon(g glyph, j sim.Job) {
	switch j {
	case sim.JobLifeSupport: // a sprout
		g.line(iconGreen, 0.5, 0.92, 0.5, 0.45, 0.08)
		g.poly(iconGreen, 0.5, 0.55, 0.1, 0.45, 0.12, 0.15, 0.4, 0.25)
		g.poly(iconGreen, 0.5, 0.45, 0.9, 0.35, 0.88, 0.08, 0.6, 0.15)
	case sim.JobIndulgences: // a wine glass
		g.poly(iconPink, 0.22, 0.1, 0.78, 0.1, 0.62, 0.52, 0.38, 0.52)
		g.line(iconPink, 0.5, 0.5, 0.5, 0.88, 0.08)
		g.line(iconPink, 0.28, 0.88, 0.72, 0.88, 0.08)
	case sim.JobIndustry: // a gear
		for i := range 4 {
			a := float64(i) * math.Pi / 4
			c, s := float32(0.42*math.Cos(a)), float32(0.42*math.Sin(a))
			g.line(iconOrange, 0.5-c, 0.5-s, 0.5+c, 0.5+s, 0.16)
		}
		g.circle(iconOrange, 0.5, 0.5, 0.31)
		g.circle(0x202020, 0.5, 0.5, 0.13)
	case sim.JobResearch: // a flask
		g.poly(iconBlue, 0.4, 0.1, 0.6, 0.1, 0.6, 0.4, 0.88, 0.9, 0.12, 0.9, 0.4, 0.4)
		g.poly(iconLight, 0.32, 0.62, 0.68, 0.62, 0.8, 0.84, 0.2, 0.84)
	case sim.JobPatronage: // a stack of coins
		for i := range 3 {
			y := 0.78 - 0.22*float32(i)
			g.line(iconOrange, 0.3, y, 0.7, y, 0.18)
			g.line(iconLight, 0.24, y-0.09, 0.76, y-0.09, 0.05)
		}
	}
}

func drawFacilityIcon(g glyph, f sim.FacilityType) {
	switch f {
	case sim.Relay: // two entangled particles, linked
		g.line(iconGrey, 0.25, 0.5, 0.75, 0.5, 0.08)
		g.circle(iconBlue, 0.24, 0.5, 0.18)
		g.circle(iconLight, 0.76, 0.5, 0.18)
	case sim.Shipyard: // a hull in a dock
		g.poly(iconGrey, 0.08, 0.15, 0.2, 0.15, 0.2, 0.78, 0.8, 0.78, 0.8, 0.15, 0.92, 0.15, 0.92, 0.9, 0.08, 0.9)
		g.poly(iconBlue, 0.5, 0.08, 0.66, 0.35, 0.66, 0.68, 0.34, 0.68, 0.34, 0.35)
	case sim.Refinery: // two tanks and a pipe
		g.poly(iconOrange, 0.1, 0.3, 0.42, 0.3, 0.42, 0.9, 0.1, 0.9)
		g.poly(iconOrange, 0.58, 0.3, 0.9, 0.3, 0.9, 0.9, 0.58, 0.9)
		g.line(iconGrey, 0.26, 0.18, 0.74, 0.18, 0.08)
		g.line(iconGrey, 0.26, 0.15, 0.26, 0.32, 0.08)
		g.line(iconGrey, 0.74, 0.15, 0.74, 0.32, 0.08)
	case sim.Fortifications: // a wall with battlements
		g.poly(iconGrey, 0.1, 0.42, 0.9, 0.42, 0.9, 0.88, 0.1, 0.88)
		for _, x := range []float32{0.1, 0.4, 0.7} {
			g.poly(iconGrey, x, 0.2, x+0.2, 0.2, x+0.2, 0.44, x, 0.44)
		}
		g.poly(0x404040, 0.4, 0.6, 0.6, 0.6, 0.6, 0.88, 0.4, 0.88)
	case sim.Processor: // a tower blowing clouds
		g.poly(iconTeal, 0.38, 0.45, 0.62, 0.45, 0.76, 0.92, 0.24, 0.92)
		g.circle(iconLight, 0.32, 0.26, 0.15)
		g.circle(iconLight, 0.52, 0.2, 0.17)
		g.circle(iconLight, 0.72, 0.28, 0.13)
	case sim.FieldGenerator: // a world in a magnetic field
		g.ring(iconBlue, 0.5, 0.5, 0.4, 0.06)
		g.ring(iconBlue, 0.5, 0.5, 0.28, 0.04)
		g.circle(iconGreen, 0.5, 0.5, 0.17)
	case sim.PropulsionLaser: // a beam on a sail
		g.poly(iconGrey, 0.06, 0.66, 0.34, 0.66, 0.34, 0.9, 0.06, 0.9)
		g.line(iconRed, 0.26, 0.7, 0.74, 0.32, 0.07)
		g.line(iconLight, 0.62, 0.1, 0.92, 0.48, 0.09)
	case sim.AutomatedMine: // a pit with a drill
		g.poly(iconOrange, 0.36, 0.08, 0.64, 0.08, 0.64, 0.44, 0.5, 0.7, 0.36, 0.44)
		g.poly(iconGrey, 0.04, 0.55, 0.3, 0.55, 0.5, 0.88, 0.7, 0.55, 0.96, 0.55, 0.96, 0.94, 0.04, 0.94)
	case sim.AutomatedLab: // a flask with an eye
		g.poly(iconBlue, 0.4, 0.08, 0.6, 0.08, 0.6, 0.36, 0.9, 0.92, 0.1, 0.92, 0.4, 0.36)
		g.circle(iconLight, 0.5, 0.67, 0.15)
		g.circle(iconRed, 0.5, 0.67, 0.07)
	case sim.AutomatedFactory: // a factory with an eye
		g.poly(iconOrange, 0.06, 0.92, 0.06, 0.34, 0.34, 0.52, 0.34, 0.34, 0.62, 0.52, 0.62, 0.1, 0.78, 0.1, 0.78, 0.52, 0.94, 0.52, 0.94, 0.92)
		g.circle(iconLight, 0.5, 0.72, 0.13)
		g.circle(iconRed, 0.5, 0.72, 0.06)
	case sim.DefenseLaser: // a turret firing up
		g.circle(iconGrey, 0.4, 0.74, 0.2)
		g.poly(iconGrey, 0.1, 0.78, 0.7, 0.78, 0.7, 0.92, 0.1, 0.92)
		g.line(iconRed, 0.45, 0.66, 0.88, 0.1, 0.08)
	case sim.Munitions: // three missiles in a row
		for _, x := range []float32{0.12, 0.4, 0.68} {
			g.poly(iconRed, x+0.1, 0.1, x+0.2, 0.34, x, 0.34)
			g.poly(iconGrey, x, 0.38, x+0.2, 0.38, x+0.2, 0.9, x, 0.9)
		}
	}
}
