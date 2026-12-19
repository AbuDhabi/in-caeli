package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

// iconPx is the side of a resource icon image; drawing scales it to the text size.
const iconPx = 40

// icon returns the text that shows resource r as its icon.
func icon(r sim.Resource) string { return string(ui.IconRune(int(r))) }

// itemName is sim.ItemName with the product as an icon.
func itemName(t sim.FacilityType, p sim.Resource) string {
	if len(sim.Facilities[t].Products) > 1 {
		return t.String() + " " + icon(p)
	}
	return t.String()
}

// resourceIcons draws one icon per resource, once at startup.
func resourceIcons() []ui.Icon {
	icons := make([]ui.Icon, sim.NumResources)
	for r := range sim.NumResources {
		img := ebiten.NewImage(iconPx, iconPx)
		drawResourceIcon(img, r)
		icons[r] = ui.Icon{Img: img, Name: r.String()}
	}
	return icons
}

func rgb(c uint32) color.RGBA { return color.RGBA{uint8(c >> 16), uint8(c >> 8), uint8(c), 0xff} }

// drawResourceIcon draws a glyph for r on img. Shapes use coordinates from
// 0 to 1 across the image.
func drawResourceIcon(img *ebiten.Image, r sim.Resource) {
	const s = iconPx
	fill := func(path *vector.Path, c color.RGBA, rule vector.FillRule) {
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(c)
		vector.FillPath(img, path, &vector.FillOptions{FillRule: rule}, op)
	}
	poly := func(c uint32, pts ...float32) {
		var p vector.Path
		p.MoveTo(pts[0]*s, pts[1]*s)
		for i := 2; i < len(pts); i += 2 {
			p.LineTo(pts[i]*s, pts[i+1]*s)
		}
		p.Close()
		fill(&p, rgb(c), vector.FillRuleNonZero)
	}
	circle := func(c uint32, x, y, rad float32) {
		vector.FillCircle(img, x*s, y*s, rad*s, rgb(c), true)
	}
	switch r {
	case sim.Metals: // ingot
		poly(0x8c98a6, 0.1, 0.72, 0.9, 0.72, 0.8, 0.86, 0.2, 0.86)
		poly(0xc4ced8, 0.28, 0.3, 0.72, 0.3, 0.9, 0.72, 0.1, 0.72)
	case sim.Silicates: // rock
		poly(0xc8a070, 0.12, 0.72, 0.24, 0.36, 0.5, 0.18, 0.8, 0.32, 0.9, 0.7, 0.55, 0.88)
	case sim.Volatiles: // droplet
		poly(0x5ab4ff, 0.5, 0.08, 0.24, 0.56, 0.76, 0.56)
		circle(0x5ab4ff, 0.5, 0.62, 0.27)
	case sim.RareElements: // gem
		poly(0xc080ff, 0.14, 0.38, 0.32, 0.16, 0.68, 0.16, 0.86, 0.38, 0.5, 0.9)
		poly(0xe0c0ff, 0.32, 0.16, 0.68, 0.16, 0.6, 0.38, 0.4, 0.38)
	case sim.Fissiles: // trefoil
		for k := range 3 {
			a := float64(k)*2*math.Pi/3 - math.Pi/2
			var p vector.Path
			p.Arc(0.5*s, 0.52*s, 0.44*s, float32(a-math.Pi/6), float32(a+math.Pi/6), vector.Clockwise)
			p.Arc(0.5*s, 0.52*s, 0.16*s, float32(a+math.Pi/6), float32(a-math.Pi/6), vector.CounterClockwise)
			p.Close()
			fill(&p, rgb(0xd8e830), vector.FillRuleNonZero)
		}
		circle(0xd8e830, 0.5, 0.52, 0.1)
	case sim.Helium3: // atom: nucleus and an orbit
		vector.StrokeCircle(img, 0.5*s, 0.5*s, 0.36*s, 0.08*s, rgb(0x90e8e0), true)
		circle(0x90e8e0, 0.5, 0.5, 0.15)
		circle(0x90e8e0, 0.82, 0.32, 0.08)
	case sim.Biomass: // leaf
		var p vector.Path
		p.MoveTo(0.14*s, 0.86*s)
		p.QuadTo(0.1*s, 0.18*s, 0.88*s, 0.12*s)
		p.QuadTo(0.84*s, 0.84*s, 0.14*s, 0.86*s)
		p.Close()
		fill(&p, rgb(0x5cc45c), vector.FillRuleNonZero)
		vector.StrokeLine(img, 0.14*s, 0.86*s, 0.6*s, 0.4*s, 0.06*s, rgb(0x2e7a2e), true)
	case sim.Food: // apple
		circle(0xf06040, 0.36, 0.6, 0.26)
		circle(0xf06040, 0.64, 0.6, 0.26)
		vector.StrokeLine(img, 0.5*s, 0.36*s, 0.56*s, 0.1*s, 0.07*s, rgb(0x8a5a30), true)
		poly(0x5cc45c, 0.56, 0.24, 0.82, 0.12, 0.74, 0.3)
	case sim.Alloys: // girder
		poly(0x90a8d0, 0.12, 0.16, 0.88, 0.16, 0.88, 0.3, 0.12, 0.3)
		poly(0x90a8d0, 0.41, 0.3, 0.59, 0.3, 0.59, 0.7, 0.41, 0.7)
		poly(0x90a8d0, 0.12, 0.7, 0.88, 0.7, 0.88, 0.84, 0.12, 0.84)
	case sim.Components: // gear with a hole
		var p vector.Path
		const teeth = 8
		for i := range 4 * teeth {
			a := float64(i)*2*math.Pi/(4*teeth) - math.Pi/(4*teeth)
			rad := 0.32
			if i%4 == 1 || i%4 == 2 {
				rad = 0.46
			}
			x, y := float32(0.5+rad*math.Cos(a))*s, float32(0.5+rad*math.Sin(a))*s
			if i == 0 {
				p.MoveTo(x, y)
			} else {
				p.LineTo(x, y)
			}
		}
		p.Close()
		p.MoveTo(0.66*s, 0.5*s)
		p.Arc(0.5*s, 0.5*s, 0.16*s, 0, 2*math.Pi, vector.Clockwise)
		p.Close()
		fill(&p, rgb(0xe0b450), vector.FillRuleEvenOdd)
	case sim.Electronics: // chip with pins
		for i := range 3 {
			y := 0.28 + 0.2*float32(i)
			poly(0xa0b0b0, 0.08, y, 0.92, y, 0.92, y+0.07, 0.08, y+0.07)
		}
		poly(0x30c8a8, 0.24, 0.2, 0.76, 0.2, 0.76, 0.8, 0.24, 0.8)
	case sim.Propellant: // flame
		flame := func(c uint32, top, w, bottom float32) {
			var p vector.Path
			p.MoveTo(0.5*s, top*s)
			p.QuadTo((0.5+w)*s, 0.5*s, (0.5+w*0.8)*s, 0.7*s)
			p.QuadTo((0.5+w*0.6)*s, bottom*s, 0.5*s, bottom*s)
			p.QuadTo((0.5-w*0.6)*s, bottom*s, (0.5-w*0.8)*s, 0.7*s)
			p.QuadTo((0.5-w)*s, 0.5*s, 0.5*s, top*s)
			p.Close()
			fill(&p, rgb(c), vector.FillRuleNonZero)
		}
		flame(0xff7a28, 0.06, 0.36, 0.94)
		flame(0xffd040, 0.42, 0.18, 0.9)
	case sim.ConsumerGoods: // shopping bag
		var p vector.Path
		p.Arc(0.5*s, 0.34*s, 0.15*s, math.Pi, 2*math.Pi, vector.Clockwise)
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(rgb(0xe878b0))
		vector.StrokePath(img, &p, &vector.StrokeOptions{Width: 0.07 * s}, op)
		poly(0xe878b0, 0.18, 0.34, 0.82, 0.34, 0.86, 0.9, 0.14, 0.9)
	}
}
