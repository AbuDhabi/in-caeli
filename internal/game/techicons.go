package game

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

// techIcons draws one icon per technology, once at startup.
func techIcons() []ui.Icon {
	icons := make([]ui.Icon, sim.NumTechs)
	for i := range sim.NumTechs {
		img := ebiten.NewImage(iconPx, iconPx)
		drawTechIcon(img, sim.TechID(i))
		icons[i] = ui.Icon{Img: img, Name: sim.Techs[i].Name}
	}
	return icons
}

// techIcon returns the text that shows technology id as its icon. Tech
// icons follow the resource icons in Painter.Icons.
func techIcon(id sim.TechID) string {
	return string(ui.IconRune(int(sim.NumResources) + int(id)))
}

// drawTechIcon draws a glyph for id on img. Shapes use coordinates from
// 0 to 1 across the image.
func drawTechIcon(img *ebiten.Image, id sim.TechID) {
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
	fieldColors := [sim.NumFields]uint32{
		sim.Physics:     0x6aa8ff,
		sim.Engineering: 0xe0a040,
		sim.Computing:   0x30c8c8,
		sim.Biology:     0x5cc45c,
		sim.Society:     0xd070d0,
		sim.Military:    0xe05050,
	}
	base := fieldColors[sim.Techs[id].Field]
	const light = 0xf0f0f0
	const dark = 0xa0a0a0
	line := func(c uint32, x0, y0, x1, y1, w float32) {
		vector.StrokeLine(img, x0*s, y0*s, x1*s, y1*s, w*s, rgb(c), true)
	}
	ring := func(c uint32, x, y, rad, w float32) {
		vector.StrokeCircle(img, x*s, y*s, rad*s, w*s, rgb(c), true)
	}

	switch id {
	case sim.TechEntanglementRelay: // two entangled particles, linked
		vector.StrokeLine(img, 0.25*s, 0.5*s, 0.75*s, 0.5*s, 0.06*s, rgb(dark), true)
		circle(base, 0.25, 0.5, 0.17)
		circle(light, 0.75, 0.5, 0.17)
	case sim.TechFusionReactor: // confined plasma in a ring
		vector.StrokeCircle(img, 0.5*s, 0.5*s, 0.33*s, 0.13*s, rgb(base), true)
		circle(light, 0.5, 0.5, 0.1)
		circle(dark, 0.5, 0.5, 0.04)
	case sim.TechFusionDrive: // nozzle with a plasma plume
		poly(dark, 0.08, 0.3, 0.34, 0.42, 0.34, 0.58, 0.08, 0.7)
		poly(base, 0.38, 0.34, 0.92, 0.5, 0.38, 0.66)
		poly(light, 0.38, 0.44, 0.72, 0.5, 0.38, 0.56)
	case sim.TechGravimetricSensors: // a spacetime grid
		for _, v := range []float32{0.3, 0.7} {
			vector.StrokeLine(img, v*s, 0.1*s, v*s, 0.9*s, 0.06*s, rgb(base), true)
			vector.StrokeLine(img, 0.1*s, v*s, 0.9*s, v*s, 0.06*s, rgb(base), true)
		}
	case sim.TechWarpDrive: // a ship with speed lines behind it
		poly(base, 0.35, 0.3, 0.82, 0.5, 0.35, 0.7)
		for _, y := range []float32{0.35, 0.5, 0.65} {
			vector.StrokeLine(img, 0.05*s, y*s, 0.28*s, y*s, 0.06*s, rgb(light), true)
		}
	case sim.TechGasGiantHarvesting: // a banded planet with a skimmer
		circle(base, 0.5, 0.55, 0.28)
		vector.StrokeLine(img, 0.3*s, 0.47*s, 0.7*s, 0.47*s, 0.05*s, rgb(dark), true)
		vector.StrokeLine(img, 0.27*s, 0.62*s, 0.73*s, 0.62*s, 0.05*s, rgb(dark), true)
		poly(light, 0.42, 0.1, 0.58, 0.1, 0.5, 0.28)
	case sim.TechRelayBandwidth: // one pair, many channels
		for _, y := range []float32{0.4, 0.5, 0.6} {
			vector.StrokeLine(img, 0.3*s, y*s, 0.7*s, y*s, 0.05*s, rgb(light), true)
		}
		circle(base, 0.25, 0.5, 0.14)
		circle(base, 0.75, 0.5, 0.14)
	case sim.TechCompactRelays: // a small relay: dot and ring
		circle(base, 0.5, 0.5, 0.14)
		vector.StrokeCircle(img, 0.5*s, 0.5*s, 0.32*s, 0.07*s, rgb(light), true)
	case sim.TechSurveyTelescopes: // two linked telescopes
		vector.StrokeLine(img, 0.27*s, 0.58*s, 0.73*s, 0.42*s, 0.05*s, rgb(dark), true)
		circle(base, 0.25, 0.6, 0.13)
		circle(light, 0.75, 0.4, 0.13)
		circle(light, 0.85, 0.15, 0.05)
	case sim.TechSuperconductors: // lossless wire with a current bolt
		vector.StrokeLine(img, 0.05*s, 0.5*s, 0.95*s, 0.5*s, 0.07*s, rgb(dark), true)
		poly(light, 0.6, 0.05, 0.25, 0.55, 0.45, 0.55, 0.4, 0.95, 0.75, 0.45, 0.55, 0.45)
	case sim.TechAntimatterCatalysis: // matter and antimatter meeting
		circle(light, 0.32, 0.5, 0.17)
		circle(dark, 0.68, 0.5, 0.17)
		circle(base, 0.5, 0.5, 0.06)
	case sim.TechOrbitalAssembly: // modules joined into a hull in orbit
		poly(base, 0.25, 0.45, 0.75, 0.45, 0.75, 0.6, 0.25, 0.6)
		circle(light, 0.32, 0.32, 0.09)
		circle(light, 0.68, 0.32, 0.09)
		vector.StrokeLine(img, 0.32*s, 0.32*s, 0.32*s, 0.45*s, 0.05*s, rgb(dark), true)
		vector.StrokeLine(img, 0.68*s, 0.32*s, 0.68*s, 0.45*s, 0.05*s, rgb(dark), true)
	case sim.TechLifeSupport: // a closed loop of air, water and food
		vector.StrokeLine(img, 0.5*s, 0.15*s, 0.85*s, 0.75*s, 0.09*s, rgb(base), true)
		vector.StrokeLine(img, 0.85*s, 0.75*s, 0.15*s, 0.75*s, 0.09*s, rgb(base), true)
		vector.StrokeLine(img, 0.15*s, 0.75*s, 0.5*s, 0.15*s, 0.09*s, rgb(base), true)
		circle(light, 0.5, 0.55, 0.1)
	case sim.TechAutomatedMining: // a drill working around the clock
		poly(dark, 0.42, 0.12, 0.58, 0.12, 0.58, 0.5, 0.42, 0.5)
		poly(base, 0.35, 0.5, 0.65, 0.5, 0.5, 0.82)
		vector.StrokeLine(img, 0.1*s, 0.9*s, 0.9*s, 0.9*s, 0.07*s, rgb(light), true)
	case sim.TechModularConstruction: // prefabricated modules stacked up
		poly(base, 0.15, 0.5, 0.4, 0.5, 0.4, 0.75, 0.15, 0.75)
		poly(light, 0.45, 0.5, 0.7, 0.5, 0.7, 0.75, 0.45, 0.75)
		poly(base, 0.3, 0.2, 0.55, 0.2, 0.55, 0.45, 0.3, 0.45)
	case sim.TechCarbonNanotubes: // a nanotube hexagon lattice
		var p vector.Path
		hex := func(cx, cy, r float32) {
			pts := [6][2]float32{{0.864, 0.71}, {0.5, 0.92}, {0.136, 0.71}, {0.136, 0.29}, {0.5, 0.08}, {0.864, 0.29}}
			for i, pt := range pts {
				x, y := (cx+(pt[0]-0.5)*r/0.42)*s, (cy+(pt[1]-0.5)*r/0.42)*s
				if i == 0 {
					p.MoveTo(x, y)
				} else {
					p.LineTo(x, y)
				}
			}
			p.Close()
		}
		hex(0.5, 0.5, 0.42)
		hex(0.5, 0.5, 0.28)
		fill(&p, rgb(base), vector.FillRuleEvenOdd)
	case sim.TechSpaceElevator: // a tether from the planet to orbit
		circle(dark, 0.5, 1.05, 0.5)
		vector.StrokeLine(img, 0.5*s, 0.55*s, 0.5*s, 0.1*s, 0.06*s, rgb(base), true)
		poly(light, 0.42, 0.06, 0.58, 0.06, 0.58, 0.18, 0.42, 0.18)
	case sim.TechAsteroidCapture: // an asteroid pushed into orbit
		poly(base, 0.55, 0.28, 0.78, 0.42, 0.7, 0.66, 0.46, 0.6, 0.42, 0.38)
		vector.StrokeLine(img, 0.08*s, 0.35*s, 0.22*s, 0.32*s, 0.05*s, rgb(light), true)
		vector.StrokeLine(img, 0.06*s, 0.5*s, 0.2*s, 0.5*s, 0.05*s, rgb(light), true)
		vector.StrokeLine(img, 0.08*s, 0.65*s, 0.22*s, 0.62*s, 0.05*s, rgb(light), true)
	case sim.TechMetallicHydrogen: // an H in a metal lattice
		vector.StrokeLine(img, 0.32*s, 0.15*s, 0.32*s, 0.85*s, 0.1*s, rgb(base), true)
		vector.StrokeLine(img, 0.68*s, 0.15*s, 0.68*s, 0.85*s, 0.1*s, rgb(base), true)
		vector.StrokeLine(img, 0.32*s, 0.5*s, 0.68*s, 0.5*s, 0.1*s, rgb(light), true)
	case sim.TechSpinHabitats: // a rotating ring with spokes
		vector.StrokeCircle(img, 0.5*s, 0.5*s, 0.36*s, 0.11*s, rgb(base), true)
		vector.StrokeLine(img, 0.14*s, 0.5*s, 0.86*s, 0.5*s, 0.06*s, rgb(light), true)
		vector.StrokeLine(img, 0.5*s, 0.14*s, 0.5*s, 0.86*s, 0.06*s, rgb(light), true)
	case sim.TechDeepDrilling: // a borehole far below the surface
		vector.StrokeLine(img, 0.1*s, 0.25*s, 0.9*s, 0.25*s, 0.08*s, rgb(dark), true)
		vector.StrokeLine(img, 0.5*s, 0.25*s, 0.5*s, 0.75*s, 0.09*s, rgb(base), true)
		poly(light, 0.42, 0.75, 0.58, 0.75, 0.5, 0.9)
	case sim.TechIndustrialRobotics: // a robot arm over a line
		vector.StrokeLine(img, 0.2*s, 0.85*s, 0.45*s, 0.45*s, 0.1*s, rgb(base), true)
		vector.StrokeLine(img, 0.45*s, 0.45*s, 0.72*s, 0.38*s, 0.1*s, rgb(base), true)
		poly(light, 0.66, 0.22, 0.88, 0.22, 0.88, 0.42, 0.66, 0.42)
		vector.StrokeLine(img, 0.1*s, 0.9*s, 0.9*s, 0.9*s, 0.06*s, rgb(dark), true)
	case sim.TechPlanetaryNetworks: // nodes linked around a world
		circle(base, 0.5, 0.62, 0.24)
		circle(light, 0.18, 0.22, 0.08)
		circle(light, 0.5, 0.12, 0.08)
		circle(light, 0.82, 0.22, 0.08)
		vector.StrokeLine(img, 0.18*s, 0.22*s, 0.42*s, 0.48*s, 0.05*s, rgb(dark), true)
		vector.StrokeLine(img, 0.82*s, 0.22*s, 0.58*s, 0.48*s, 0.05*s, rgb(dark), true)
	case sim.TechMachineLearning: // a small neural net
		vector.StrokeLine(img, 0.28*s, 0.72*s, 0.5*s, 0.24*s, 0.05*s, rgb(dark), true)
		vector.StrokeLine(img, 0.72*s, 0.72*s, 0.5*s, 0.24*s, 0.05*s, rgb(dark), true)
		vector.StrokeLine(img, 0.28*s, 0.72*s, 0.72*s, 0.72*s, 0.05*s, rgb(dark), true)
		circle(base, 0.25, 0.75, 0.1)
		circle(base, 0.75, 0.75, 0.1)
		circle(light, 0.5, 0.2, 0.1)
	case sim.TechAutonomousProbes: // a probe with solar panels
		circle(base, 0.5, 0.5, 0.15)
		poly(light, 0.1, 0.42, 0.34, 0.42, 0.34, 0.58, 0.1, 0.58)
		poly(light, 0.66, 0.42, 0.9, 0.42, 0.9, 0.58, 0.66, 0.58)
		vector.StrokeLine(img, 0.5*s, 0.35*s, 0.5*s, 0.15*s, 0.05*s, rgb(dark), true)
	case sim.TechQuantumCryptography: // a locked key channel
		vector.StrokeCircle(img, 0.5*s, 0.4*s, 0.18*s, 0.08*s, rgb(light), true)
		poly(base, 0.28, 0.45, 0.72, 0.45, 0.72, 0.85, 0.28, 0.85)
		circle(dark, 0.5, 0.62, 0.06)
	case sim.TechLogisticsOptimization: // supply moving along a route
		poly(base, 0.15, 0.4, 0.45, 0.4, 0.45, 0.7, 0.15, 0.7)
		poly(light, 0.55, 0.15, 0.85, 0.15, 0.85, 0.45, 0.55, 0.45)
		vector.StrokeLine(img, 0.45*s, 0.55*s, 0.55*s, 0.3*s, 0.05*s, rgb(dark), true)
	case sim.TechStrongAI: // a mind with circuits inside
		circle(base, 0.5, 0.5, 0.3)
		vector.StrokeLine(img, 0.35*s, 0.4*s, 0.5*s, 0.4*s, 0.05*s, rgb(light), true)
		vector.StrokeLine(img, 0.5*s, 0.4*s, 0.5*s, 0.62*s, 0.05*s, rgb(light), true)
		circle(light, 0.35, 0.4, 0.05)
		circle(light, 0.5, 0.62, 0.05)
	case sim.TechSelfReplicators: // machines building machines
		poly(base, 0.12, 0.3, 0.52, 0.3, 0.52, 0.7, 0.12, 0.7)
		poly(light, 0.42, 0.46, 0.72, 0.46, 0.72, 0.76, 0.42, 0.76)
		poly(dark, 0.62, 0.62, 0.84, 0.62, 0.84, 0.84, 0.62, 0.84)
	case sim.TechExocortex: // an implant linking a mind to memory
		circle(base, 0.5, 0.6, 0.27)
		poly(light, 0.38, 0.16, 0.62, 0.16, 0.62, 0.38, 0.38, 0.38)
		vector.StrokeLine(img, 0.44*s, 0.38*s, 0.44*s, 0.5*s, 0.04*s, rgb(dark), true)
		vector.StrokeLine(img, 0.56*s, 0.38*s, 0.56*s, 0.5*s, 0.04*s, rgb(dark), true)
	case sim.TechPredictiveMaintenance: // wear reported before failure
		vector.StrokeCircle(img, 0.5*s, 0.5*s, 0.35*s, 0.08*s, rgb(base), true)
		vector.StrokeLine(img, 0.5*s, 0.5*s, 0.5*s, 0.26*s, 0.07*s, rgb(light), true)
		vector.StrokeLine(img, 0.5*s, 0.5*s, 0.66*s, 0.5*s, 0.07*s, rgb(light), true)
	case sim.TechVerticalFarming: // stacked farm floors
		poly(dark, 0.35, 0.12, 0.65, 0.12, 0.65, 0.88, 0.35, 0.88)
		for _, y := range []float32{0.32, 0.52, 0.72} {
			vector.StrokeLine(img, 0.35*s, y*s, 0.65*s, y*s, 0.06*s, rgb(light), true)
		}
	case sim.TechGeneTherapy: // a double helix
		var p1, p2 vector.Path
		p1.MoveTo(0.3*s, 0.08*s)
		p1.QuadTo(0.72*s, 0.3*s, 0.3*s, 0.5*s)
		p1.QuadTo(-0.12*s, 0.7*s, 0.3*s, 0.92*s)
		p1.LineTo(0.42*s, 0.92*s)
		p1.QuadTo(0.05*s, 0.7*s, 0.42*s, 0.5*s)
		p1.QuadTo(0.6*s, 0.3*s, 0.42*s, 0.08*s)
		p1.Close()
		p2.MoveTo(0.7*s, 0.08*s)
		p2.QuadTo(0.28*s, 0.3*s, 0.7*s, 0.5*s)
		p2.QuadTo(1.12*s, 0.7*s, 0.7*s, 0.92*s)
		p2.LineTo(0.58*s, 0.92*s)
		p2.QuadTo(0.95*s, 0.7*s, 0.58*s, 0.5*s)
		p2.QuadTo(0.4*s, 0.3*s, 0.58*s, 0.08*s)
		p2.Close()
		fill(&p1, rgb(base), vector.FillRuleNonZero)
		fill(&p2, rgb(light), vector.FillRuleNonZero)
		vector.StrokeLine(img, 0.42*s, 0.2*s, 0.58*s, 0.2*s, 0.05*s, rgb(dark), true)
		vector.StrokeLine(img, 0.42*s, 0.8*s, 0.58*s, 0.8*s, 0.05*s, rgb(dark), true)
	case sim.TechSyntheticPhotosynthesis: // a leaf fed by light
		var p vector.Path
		p.MoveTo(0.2*s, 0.82*s)
		p.QuadTo(0.16*s, 0.28*s, 0.82*s, 0.22*s)
		p.QuadTo(0.78*s, 0.78*s, 0.2*s, 0.82*s)
		p.Close()
		fill(&p, rgb(base), vector.FillRuleNonZero)
		vector.StrokeLine(img, 0.2*s, 0.82*s, 0.62*s, 0.42*s, 0.05*s, rgb(dark), true)
		circle(light, 0.2, 0.18, 0.1)
	case sim.TechXenobiology: // life that does not share our chemistry
		poly(base, 0.5, 0.18, 0.75, 0.5, 0.5, 0.82, 0.25, 0.5)
		circle(dark, 0.42, 0.45, 0.06)
		circle(dark, 0.58, 0.45, 0.06)
		vector.StrokeLine(img, 0.5*s, 0.18*s, 0.5*s, 0.06*s, 0.05*s, rgb(light), true)
	case sim.TechCryoSuspension: // sleep through the voyage
		vector.StrokeLine(img, 0.5*s, 0.12*s, 0.5*s, 0.88*s, 0.08*s, rgb(light), true)
		vector.StrokeLine(img, 0.17*s, 0.69*s, 0.83*s, 0.31*s, 0.08*s, rgb(base), true)
		vector.StrokeLine(img, 0.17*s, 0.31*s, 0.83*s, 0.69*s, 0.08*s, rgb(base), true)
	case sim.TechArtificialWombs: // a child grown outside the body
		vector.StrokeCircle(img, 0.5*s, 0.45*s, 0.28*s, 0.08*s, rgb(base), true)
		circle(light, 0.5, 0.45, 0.13)
		vector.StrokeLine(img, 0.35*s, 0.85*s, 0.65*s, 0.85*s, 0.08*s, rgb(dark), true)
	case sim.TechTailoredCrops: // a stalk with designed grain
		vector.StrokeLine(img, 0.5*s, 0.15*s, 0.5*s, 0.9*s, 0.07*s, rgb(dark), true)
		vector.StrokeLine(img, 0.5*s, 0.35*s, 0.3*s, 0.24*s, 0.06*s, rgb(light), true)
		vector.StrokeLine(img, 0.5*s, 0.35*s, 0.7*s, 0.24*s, 0.06*s, rgb(light), true)
		vector.StrokeLine(img, 0.5*s, 0.58*s, 0.3*s, 0.47*s, 0.06*s, rgb(light), true)
		vector.StrokeLine(img, 0.5*s, 0.58*s, 0.7*s, 0.47*s, 0.06*s, rgb(light), true)
	case sim.TechAtmosphericProcessors: // a cloud being processed
		circle(light, 0.35, 0.4, 0.17)
		circle(light, 0.6, 0.36, 0.13)
		poly(base, 0.18, 0.48, 0.82, 0.48, 0.82, 0.64, 0.18, 0.64)
		vector.StrokeLine(img, 0.5*s, 0.72*s, 0.5*s, 0.88*s, 0.06*s, rgb(light), true)
	case sim.TechLongevity: // aging slowed: the glass runs slower
		poly(light, 0.25, 0.12, 0.75, 0.12, 0.5, 0.5)
		poly(base, 0.5, 0.5, 0.75, 0.88, 0.25, 0.88)
		vector.StrokeLine(img, 0.2*s, 0.12*s, 0.8*s, 0.12*s, 0.06*s, rgb(dark), true)
		vector.StrokeLine(img, 0.2*s, 0.88*s, 0.8*s, 0.88*s, 0.06*s, rgb(dark), true)
	case sim.TechBiomining: // microbes leaching metal from ore
		poly(dark, 0.15, 0.72, 0.26, 0.4, 0.5, 0.26, 0.74, 0.38, 0.86, 0.68, 0.55, 0.84)
		circle(base, 0.62, 0.28, 0.12)
		vector.StrokeLine(img, 0.62*s, 0.16*s, 0.72*s, 0.08*s, 0.05*s, rgb(light), true)
	case sim.TechGravityAdaptation: // bodies kept sound by training
		circle(base, 0.22, 0.5, 0.15)
		circle(base, 0.78, 0.5, 0.15)
		vector.StrokeLine(img, 0.37*s, 0.5*s, 0.63*s, 0.5*s, 0.08*s, rgb(light), true)
	case sim.TechPlanetaryAdministration: // rules for settlements
		poly(base, 0.15, 0.35, 0.85, 0.35, 0.5, 0.14)
		for _, x := range []float32{0.28, 0.5, 0.72} {
			vector.StrokeLine(img, x*s, 0.42*s, x*s, 0.74*s, 0.08*s, rgb(light), true)
		}
		vector.StrokeLine(img, 0.15*s, 0.82*s, 0.85*s, 0.82*s, 0.08*s, rgb(light), true)
	case sim.TechMediaAnalytics: // public opinion, measured and shaped
		poly(base, 0.15, 0.45, 0.15, 0.55, 0.55, 0.75, 0.55, 0.25)
		vector.StrokeLine(img, 0.66*s, 0.36*s, 0.8*s, 0.26*s, 0.06*s, rgb(light), true)
		vector.StrokeLine(img, 0.68*s, 0.5*s, 0.86*s, 0.5*s, 0.06*s, rgb(light), true)
	case sim.TechPredictivePolicing: // unrest forecast before it starts
		var p vector.Path
		p.MoveTo(0.1*s, 0.5*s)
		p.QuadTo(0.5*s, 0.12*s, 0.9*s, 0.5*s)
		p.QuadTo(0.5*s, 0.88*s, 0.1*s, 0.5*s)
		p.Close()
		fill(&p, rgb(light), vector.FillRuleNonZero)
		circle(base, 0.5, 0.5, 0.14)
	case sim.TechPlannedEconomy: // a plan that adds up
		poly(base, 0.2, 0.55, 0.35, 0.55, 0.35, 0.85, 0.2, 0.85)
		poly(light, 0.42, 0.4, 0.57, 0.4, 0.57, 0.85, 0.42, 0.85)
		poly(base, 0.64, 0.25, 0.79, 0.25, 0.79, 0.85, 0.64, 0.85)
	case sim.TechUniversalEducation: // a university for everyone
		var p1, p2 vector.Path
		p1.MoveTo(0.5*s, 0.72*s)
		p1.LineTo(0.5*s, 0.28*s)
		p1.QuadTo(0.3*s, 0.16*s, 0.12*s, 0.24*s)
		p1.LineTo(0.12*s, 0.66*s)
		p1.QuadTo(0.3*s, 0.58*s, 0.5*s, 0.72*s)
		p1.Close()
		p2.MoveTo(0.5*s, 0.72*s)
		p2.LineTo(0.5*s, 0.28*s)
		p2.QuadTo(0.7*s, 0.16*s, 0.88*s, 0.24*s)
		p2.LineTo(0.88*s, 0.66*s)
		p2.QuadTo(0.7*s, 0.58*s, 0.5*s, 0.72*s)
		p2.Close()
		fill(&p1, rgb(base), vector.FillRuleNonZero)
		fill(&p2, rgb(light), vector.FillRuleNonZero)
	case sim.TechBehavioralEconomics: // policies that work with habits
		vector.StrokeLine(img, 0.15*s, 0.8*s, 0.5*s, 0.5*s, 0.08*s, rgb(base), true)
		vector.StrokeLine(img, 0.5*s, 0.5*s, 0.82*s, 0.28*s, 0.08*s, rgb(light), true)
		vector.StrokeLine(img, 0.5*s, 0.5*s, 0.82*s, 0.72*s, 0.08*s, rgb(light), true)
		poly(base, 0.76, 0.16, 0.92, 0.28, 0.74, 0.36)
		poly(light, 0.74, 0.64, 0.92, 0.72, 0.76, 0.84)
	case sim.TechMemeticEngineering: // ideas designed to spread
		circle(light, 0.5, 0.38, 0.22)
		poly(dark, 0.42, 0.58, 0.58, 0.58, 0.58, 0.74, 0.42, 0.74)
		vector.StrokeLine(img, 0.2*s, 0.2*s, 0.3*s, 0.3*s, 0.05*s, rgb(base), true)
		vector.StrokeLine(img, 0.8*s, 0.2*s, 0.7*s, 0.3*s, 0.05*s, rgb(base), true)
	case sim.TechFederalCharter: // colonies sharing power
		poly(light, 0.25, 0.12, 0.75, 0.12, 0.75, 0.88, 0.25, 0.88)
		vector.StrokeLine(img, 0.35*s, 0.35*s, 0.65*s, 0.35*s, 0.06*s, rgb(base), true)
		vector.StrokeLine(img, 0.35*s, 0.52*s, 0.65*s, 0.52*s, 0.06*s, rgb(base), true)
	case sim.TechSurveillanceState: // every camera in one database
		poly(base, 0.15, 0.32, 0.6, 0.32, 0.6, 0.64, 0.15, 0.64)
		circle(light, 0.72, 0.48, 0.15)
		vector.StrokeLine(img, 0.37*s, 0.64*s, 0.37*s, 0.85*s, 0.07*s, rgb(dark), true)
	case sim.TechCulturalPreservation: // keeping the home world alive
		poly(base, 0.12, 0.32, 0.88, 0.32, 0.5, 0.12)
		for _, x := range []float32{0.26, 0.5, 0.74} {
			vector.StrokeLine(img, x*s, 0.4*s, x*s, 0.74*s, 0.08*s, rgb(light), true)
		}
		vector.StrokeLine(img, 0.12*s, 0.82*s, 0.88*s, 0.82*s, 0.08*s, rgb(light), true)
	case sim.TechKineticInterceptors: // a missile by impact
		poly(base, 0.3, 0.45, 0.72, 0.45, 0.72, 0.55, 0.3, 0.55)
		poly(light, 0.72, 0.42, 0.9, 0.5, 0.72, 0.58)
		poly(dark, 0.18, 0.38, 0.34, 0.5, 0.18, 0.62)
	case sim.TechMilitaryDoctrine: // how to fight in orbits
		vector.StrokeLine(img, 0.2*s, 0.2*s, 0.8*s, 0.8*s, 0.08*s, rgb(base), true)
		vector.StrokeLine(img, 0.8*s, 0.2*s, 0.2*s, 0.8*s, 0.08*s, rgb(light), true)
		vector.StrokeLine(img, 0.28*s, 0.72*s, 0.42*s, 0.86*s, 0.06*s, rgb(dark), true)
		vector.StrokeLine(img, 0.72*s, 0.72*s, 0.58*s, 0.86*s, 0.06*s, rgb(dark), true)
	case sim.TechCompositeArmor: // layered plates that stop fragments
		poly(base, 0.5, 0.1, 0.85, 0.24, 0.85, 0.55, 0.5, 0.9, 0.15, 0.55, 0.15, 0.24)
		poly(light, 0.5, 0.26, 0.7, 0.34, 0.7, 0.52, 0.5, 0.72, 0.3, 0.52, 0.3, 0.34)
	case sim.TechCoilguns: // magnetic coils throwing slugs
		poly(base, 0.2, 0.44, 0.88, 0.44, 0.88, 0.56, 0.2, 0.56)
		for _, x := range []float32{0.3, 0.45, 0.6} {
			poly(light, x, 0.32, x+0.07, 0.32, x+0.07, 0.68, x, 0.68)
		}
	case sim.TechLasers: // a beam burning at light speed
		circle(base, 0.2, 0.5, 0.13)
		vector.StrokeLine(img, 0.32*s, 0.5*s, 0.85*s, 0.5*s, 0.08*s, rgb(light), true)
		vector.StrokeLine(img, 0.85*s, 0.38*s, 0.92*s, 0.3*s, 0.05*s, rgb(light), true)
		vector.StrokeLine(img, 0.85*s, 0.62*s, 0.92*s, 0.7*s, 0.05*s, rgb(light), true)
	case sim.TechWhippleShielding: // spaced layers vaporizing debris
		poly(base, 0.35, 0.1, 0.42, 0.1, 0.42, 0.9, 0.35, 0.9)
		poly(light, 0.58, 0.1, 0.65, 0.1, 0.65, 0.9, 0.58, 0.9)
		circle(dark, 0.2, 0.5, 0.07)
	case sim.TechShapedCharges: // a blast focused into a jet
		circle(base, 0.3, 0.5, 0.16)
		poly(light, 0.46, 0.42, 0.9, 0.5, 0.46, 0.58)
		vector.StrokeLine(img, 0.3*s, 0.3*s, 0.42*s, 0.2*s, 0.05*s, rgb(dark), true)
	case sim.TechElectronicWarfare: // jamming and spoofing sensors
		vector.StrokeLine(img, 0.1*s, 0.65*s, 0.3*s, 0.35*s, 0.07*s, rgb(light), true)
		vector.StrokeLine(img, 0.3*s, 0.35*s, 0.5*s, 0.65*s, 0.07*s, rgb(light), true)
		vector.StrokeLine(img, 0.5*s, 0.65*s, 0.7*s, 0.35*s, 0.07*s, rgb(light), true)
		vector.StrokeLine(img, 0.7*s, 0.35*s, 0.9*s, 0.55*s, 0.07*s, rgb(light), true)
		circle(base, 0.5, 0.15, 0.07)
		circle(base, 0.15, 0.2, 0.05)
	case sim.TechMarineCorps: // troops seizing stations and ships
		poly(base,
			0.5, 0.15, 0.6, 0.412, 0.88, 0.426, 0.662, 0.602, 0.735, 0.874,
			0.5, 0.72, 0.265, 0.874, 0.338, 0.602, 0.12, 0.426, 0.4, 0.412)
		circle(dark, 0.5, 0.52, 0.09)
	case sim.TechPerovskiteSolar: // a layered solar cell under the sun
		circle(light, 0.78, 0.2, 0.12)
		poly(base, 0.1, 0.55, 0.7, 0.55, 0.6, 0.85, 0.0, 0.85)
		line(dark, 0.08, 0.7, 0.66, 0.7, 0.04)
	case sim.TechLaserSails: // a sail pushed by a beam
		poly(base, 0.55, 0.15, 0.85, 0.5, 0.55, 0.85)
		line(light, 0.05, 0.5, 0.55, 0.5, 0.06)
		circle(dark, 0.5, 0.5, 0.05)
	case sim.TechNeutrinoDetectors: // a tank lined with sensors
		ring(base, 0.5, 0.5, 0.33, 0.08)
		for _, p := range [][2]float32{{0.5, 0.25}, {0.75, 0.5}, {0.5, 0.75}, {0.25, 0.5}} {
			circle(light, p[0], p[1], 0.05)
		}
		line(dark, 0.1, 0.1, 0.9, 0.9, 0.03)
	case sim.TechTunedWarpCoils: // a ship between two coils
		poly(light, 0.35, 0.38, 0.72, 0.5, 0.35, 0.62)
		ring(base, 0.25, 0.5, 0.2, 0.06)
		ring(base, 0.75, 0.5, 0.2, 0.06)
	case sim.TechGravitationalWaves: // ripples from two merging stars
		circle(light, 0.42, 0.5, 0.08)
		circle(light, 0.58, 0.5, 0.08)
		ring(base, 0.5, 0.5, 0.26, 0.05)
		ring(dark, 0.5, 0.5, 0.4, 0.04)
	case sim.TechPulsedFusion: // pellets fired into a nozzle
		poly(dark, 0.5, 0.3, 0.92, 0.15, 0.92, 0.85, 0.5, 0.7)
		for _, x := range []float32{0.12, 0.27, 0.42} {
			circle(base, x, 0.5, 0.06)
		}
		circle(light, 0.62, 0.5, 0.08)
	case sim.TechLongCoherence: // a pair linked by a long line
		line(base, 0.15, 0.5, 0.85, 0.5, 0.05)
		circle(light, 0.12, 0.5, 0.1)
		circle(light, 0.88, 0.5, 0.1)
		line(dark, 0.35, 0.35, 0.65, 0.35, 0.04)
		line(dark, 0.35, 0.65, 0.65, 0.65, 0.04)
	case sim.TechAneutronicFusion: // a clean ring of plasma with a spark
		ring(light, 0.5, 0.5, 0.33, 0.1)
		poly(base, 0.55, 0.22, 0.38, 0.52, 0.5, 0.52, 0.45, 0.78, 0.62, 0.46, 0.5, 0.46)
	case sim.TechShapedFieldWarp: // a ship inside a shaped bubble
		var p vector.Path
		p.MoveTo(0.1*s, 0.5*s)
		p.QuadTo(0.5*s, 0.05*s, 0.9*s, 0.5*s)
		p.QuadTo(0.5*s, 0.95*s, 0.1*s, 0.5*s)
		p.Close()
		fill(&p, rgb(base), vector.FillRuleNonZero)
		poly(light, 0.35, 0.4, 0.68, 0.5, 0.35, 0.6)
	case sim.TechSolarGravitationalLens: // light bent around the sun
		circle(light, 0.2, 0.5, 0.13)
		line(base, 0.2, 0.25, 0.85, 0.5, 0.05)
		line(base, 0.2, 0.75, 0.85, 0.5, 0.05)
		circle(dark, 0.88, 0.5, 0.06)
	case sim.TechMagneticNozzles: // field lines shaping a plume
		var p vector.Path
		p.MoveTo(0.1*s, 0.3*s)
		p.QuadTo(0.6*s, 0.5*s, 0.9*s, 0.1*s)
		p.MoveTo(0.1*s, 0.7*s)
		p.QuadTo(0.6*s, 0.5*s, 0.9*s, 0.9*s)
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(rgb(base))
		vector.StrokePath(img, &p, &vector.StrokeOptions{Width: 0.07 * s}, op)
		poly(light, 0.3, 0.45, 0.9, 0.5, 0.3, 0.55)
	case sim.TechLatticeWarp: // many small warp cells as one
		for _, y := range []float32{0.3, 0.5, 0.7} {
			for _, x := range []float32{0.3, 0.5, 0.7} {
				circle(base, x, y, 0.08)
			}
		}
		ring(light, 0.5, 0.5, 0.4, 0.04)
	case sim.TechAntimatterDrive: // annihilation behind a nozzle
		poly(dark, 0.08, 0.3, 0.3, 0.42, 0.3, 0.58, 0.08, 0.7)
		circle(light, 0.5, 0.5, 0.11)
		circle(base, 0.72, 0.5, 0.11)
		line(light, 0.6, 0.2, 0.62, 0.38, 0.04)
		line(light, 0.6, 0.8, 0.62, 0.62, 0.04)
	case sim.TechCasimirStorage: // two close plates holding energy
		poly(base, 0.25, 0.15, 0.4, 0.15, 0.4, 0.85, 0.25, 0.85)
		poly(base, 0.6, 0.15, 0.75, 0.15, 0.75, 0.85, 0.6, 0.85)
		line(light, 0.5, 0.25, 0.5, 0.75, 0.05)
	case sim.TechRegolithSintering: // dust fused into bricks
		for _, x := range []float32{0.15, 0.4, 0.65} {
			circle(dark, x+0.1, 0.25, 0.04)
		}
		poly(base, 0.1, 0.5, 0.48, 0.5, 0.48, 0.68, 0.1, 0.68)
		poly(base, 0.52, 0.5, 0.9, 0.5, 0.9, 0.68, 0.52, 0.68)
		poly(light, 0.3, 0.72, 0.7, 0.72, 0.7, 0.9, 0.3, 0.9)
	case sim.TechOrbitalPrinting: // a print head over a growing hull
		poly(dark, 0.4, 0.1, 0.6, 0.1, 0.55, 0.35, 0.45, 0.35)
		line(light, 0.5, 0.35, 0.5, 0.55, 0.04)
		poly(base, 0.15, 0.6, 0.85, 0.6, 0.85, 0.8, 0.15, 0.8)
	case sim.TechInflatableHabitats: // a round module, puffed up
		circle(base, 0.5, 0.52, 0.32)
		line(light, 0.22, 0.42, 0.78, 0.42, 0.04)
		line(light, 0.2, 0.6, 0.8, 0.6, 0.04)
		poly(dark, 0.42, 0.1, 0.58, 0.1, 0.58, 0.22, 0.42, 0.22)
	case sim.TechMassDrivers: // a rail throwing a bucket up
		line(dark, 0.1, 0.9, 0.7, 0.3, 0.08)
		poly(base, 0.72, 0.18, 0.88, 0.18, 0.88, 0.32, 0.72, 0.32)
		line(light, 0.62, 0.48, 0.5, 0.6, 0.04)
	case sim.TechGrapheneLaminates: // stacked thin sheets
		for i, y := range []float32{0.3, 0.45, 0.6, 0.75} {
			c := base
			if i%2 == 1 {
				c = light
			}
			poly(c, 0.15, y, 0.85, y-0.1, 0.85, y-0.05, 0.15, y+0.05)
		}
	case sim.TechKilometerTrusses: // a long lattice truss
		line(base, 0.05, 0.35, 0.95, 0.35, 0.05)
		line(base, 0.05, 0.65, 0.95, 0.65, 0.05)
		for _, x := range []float32{0.05, 0.35, 0.65} {
			line(light, x, 0.65, x+0.15, 0.35, 0.04)
			line(light, x+0.15, 0.35, x+0.3, 0.65, 0.04)
		}
	case sim.TechAsteroidHollowing: // a rock with a spun hollow inside
		poly(dark, 0.2, 0.3, 0.45, 0.12, 0.8, 0.22, 0.88, 0.6, 0.6, 0.88, 0.22, 0.78)
		circle(base, 0.52, 0.5, 0.2)
		circle(light, 0.52, 0.5, 0.06)
	case sim.TechPlasmaOreSeparation: // a torch splitting ore into streams
		poly(dark, 0.1, 0.35, 0.3, 0.3, 0.32, 0.6, 0.12, 0.65)
		line(base, 0.35, 0.48, 0.9, 0.2, 0.06)
		line(light, 0.35, 0.48, 0.9, 0.48, 0.06)
		line(base, 0.35, 0.48, 0.9, 0.76, 0.06)
	case sim.TechSelfHealingAlloys: // a crack sealed in a plate
		poly(base, 0.15, 0.2, 0.85, 0.2, 0.85, 0.8, 0.15, 0.8)
		line(dark, 0.35, 0.2, 0.5, 0.5, 0.05)
		line(dark, 0.5, 0.5, 0.42, 0.8, 0.05)
		circle(light, 0.5, 0.5, 0.08)
	case sim.TechArcologies: // one tall sealed city
		poly(base, 0.2, 0.9, 0.5, 0.1, 0.8, 0.9)
		for _, y := range []float32{0.45, 0.6, 0.75} {
			line(light, 0.5-(0.9-y)*0.25, y, 0.5+(0.9-y)*0.25, y, 0.04)
		}
	case sim.TechSkyhooks: // a spinning tether over a world
		circle(dark, 0.5, 1.05, 0.4)
		line(base, 0.25, 0.25, 0.75, 0.55, 0.06)
		circle(light, 0.25, 0.25, 0.07)
		circle(light, 0.75, 0.55, 0.07)
	case sim.TechOrbitalRings: // a world inside a ring
		circle(dark, 0.5, 0.5, 0.22)
		var p vector.Path
		p.MoveTo(0.05*s, 0.5*s)
		p.QuadTo(0.5*s, 0.85*s, 0.95*s, 0.5*s)
		p.QuadTo(0.5*s, 0.15*s, 0.05*s, 0.5*s)
		p.Close()
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(rgb(base))
		vector.StrokePath(img, &p, &vector.StrokeOptions{Width: 0.07 * s}, op)
		line(light, 0.5, 0.67, 0.5, 0.72, 0.05)
	case sim.TechSolarFurnaces: // a mirror focusing light on ore
		var p vector.Path
		p.MoveTo(0.1*s, 0.85*s)
		p.QuadTo(0.5*s, 0.55*s, 0.9*s, 0.85*s)
		op := &vector.DrawPathOptions{AntiAlias: true}
		op.ColorScale.ScaleWithColor(rgb(base))
		vector.StrokePath(img, &p, &vector.StrokeOptions{Width: 0.08 * s}, op)
		line(light, 0.2, 0.78, 0.5, 0.3, 0.04)
		line(light, 0.8, 0.78, 0.5, 0.3, 0.04)
		circle(dark, 0.5, 0.25, 0.09)
	case sim.TechONeillCylinders: // a long cylinder with land strips
		poly(base, 0.2, 0.3, 0.8, 0.3, 0.8, 0.7, 0.2, 0.7)
		circle(base, 0.2, 0.5, 0.2)
		ring(light, 0.8, 0.5, 0.18, 0.05)
		line(light, 0.25, 0.45, 0.72, 0.45, 0.04)
		line(dark, 0.25, 0.57, 0.72, 0.57, 0.04)
	case sim.TechDiamondoid: // a cut diamond
		poly(base, 0.2, 0.35, 0.35, 0.18, 0.65, 0.18, 0.8, 0.35, 0.5, 0.88)
		line(light, 0.2, 0.35, 0.8, 0.35, 0.04)
		line(light, 0.4, 0.35, 0.5, 0.86, 0.03)
		line(light, 0.6, 0.35, 0.5, 0.86, 0.03)
	case sim.TechDigitalTwins: // a building and its wireframe copy
		poly(base, 0.1, 0.35, 0.42, 0.35, 0.42, 0.85, 0.1, 0.85)
		line(light, 0.58, 0.35, 0.9, 0.35, 0.04)
		line(light, 0.58, 0.85, 0.9, 0.85, 0.04)
		line(light, 0.58, 0.35, 0.58, 0.85, 0.04)
		line(light, 0.9, 0.35, 0.9, 0.85, 0.04)
	case sim.TechDelayTolerantNetworking: // data held at a node, then passed on
		circle(base, 0.2, 0.5, 0.1)
		circle(light, 0.5, 0.5, 0.12)
		circle(base, 0.8, 0.5, 0.1)
		line(dark, 0.3, 0.5, 0.38, 0.5, 0.05)
		line(dark, 0.62, 0.5, 0.7, 0.5, 0.05)
		line(dark, 0.5, 0.2, 0.5, 0.36, 0.04)
	case sim.TechNeuromorphic: // a chip with neuron pins
		poly(base, 0.28, 0.28, 0.72, 0.28, 0.72, 0.72, 0.28, 0.72)
		for _, v := range []float32{0.38, 0.5, 0.62} {
			line(dark, v, 0.1, v, 0.28, 0.04)
			line(dark, v, 0.72, v, 0.9, 0.04)
		}
		circle(light, 0.5, 0.5, 0.1)
	case sim.TechSwarmRobotics: // many small robots
		for _, p := range [][2]float32{{0.25, 0.3}, {0.5, 0.22}, {0.75, 0.32}, {0.32, 0.6}, {0.6, 0.55}, {0.45, 0.8}, {0.75, 0.75}} {
			poly(base, p[0]-0.07, p[1]-0.06, p[0]+0.07, p[1]-0.06, p[0]+0.07, p[1]+0.06, p[0]-0.07, p[1]+0.06)
		}
	case sim.TechHomomorphicEncryption: // a lock with gears turning inside
		poly(base, 0.22, 0.42, 0.78, 0.42, 0.78, 0.88, 0.22, 0.88)
		ring(light, 0.5, 0.36, 0.18, 0.07)
		ring(dark, 0.5, 0.65, 0.1, 0.06)
	case sim.TechQuantumComputing: // a qubit sphere
		ring(base, 0.5, 0.5, 0.35, 0.06)
		line(dark, 0.15, 0.5, 0.85, 0.5, 0.03)
		line(light, 0.5, 0.5, 0.7, 0.25, 0.06)
		circle(light, 0.7, 0.25, 0.07)
	case sim.TechRobotScientists: // a flask held by a robot arm
		poly(base, 0.45, 0.3, 0.75, 0.85, 0.15, 0.85)
		poly(light, 0.42, 0.1, 0.5, 0.1, 0.5, 0.32, 0.42, 0.32)
		line(dark, 0.6, 0.12, 0.85, 0.12, 0.06)
		line(dark, 0.85, 0.12, 0.85, 0.5, 0.06)
	case sim.TechZeroKnowledge: // a sealed ledger with a check mark
		poly(base, 0.2, 0.12, 0.8, 0.12, 0.8, 0.88, 0.2, 0.88)
		line(light, 0.32, 0.52, 0.45, 0.68, 0.07)
		line(light, 0.45, 0.68, 0.7, 0.32, 0.07)
	case sim.TechMolecularAssemblers: // atoms placed by a tip
		line(dark, 0.5, 0.05, 0.5, 0.4, 0.06)
		poly(dark, 0.42, 0.38, 0.58, 0.38, 0.5, 0.5)
		for _, x := range []float32{0.2, 0.4, 0.6, 0.8} {
			circle(base, x, 0.75, 0.09)
		}
		circle(light, 0.5, 0.58, 0.07)
	case sim.TechQuantumInternet: // entangled links between nodes
		line(light, 0.2, 0.25, 0.8, 0.25, 0.04)
		line(light, 0.2, 0.25, 0.5, 0.8, 0.04)
		line(light, 0.8, 0.25, 0.5, 0.8, 0.04)
		circle(base, 0.2, 0.25, 0.11)
		circle(base, 0.8, 0.25, 0.11)
		circle(base, 0.5, 0.8, 0.11)
	case sim.TechSwarmIntelligence: // dots flowing in one direction
		for i, p := range [][2]float32{{0.15, 0.7}, {0.3, 0.55}, {0.45, 0.45}, {0.6, 0.38}, {0.75, 0.32}, {0.3, 0.8}, {0.5, 0.65}, {0.7, 0.55}} {
			c := base
			if i%3 == 0 {
				c = light
			}
			circle(c, p[0], p[1], 0.05)
		}
		poly(light, 0.78, 0.15, 0.92, 0.28, 0.75, 0.32)
	case sim.TechBrainEmulation: // a head made of a grid
		circle(base, 0.5, 0.45, 0.3)
		for _, v := range []float32{0.35, 0.5, 0.65} {
			line(dark, v, 0.2, v, 0.7, 0.03)
			line(dark, 0.22, v, 0.78, v, 0.03)
		}
		poly(base, 0.4, 0.7, 0.6, 0.7, 0.6, 0.9, 0.4, 0.9)
	case sim.TechAlgorithmicAdministration: // a seal stamped by a chip
		poly(base, 0.15, 0.35, 0.85, 0.35, 0.5, 0.12)
		poly(light, 0.3, 0.45, 0.7, 0.45, 0.7, 0.85, 0.3, 0.85)
		poly(dark, 0.42, 0.57, 0.58, 0.57, 0.58, 0.73, 0.42, 0.73)
	case sim.TechCryptanalysis: // a broken lock
		poly(base, 0.22, 0.45, 0.78, 0.45, 0.78, 0.88, 0.22, 0.88)
		line(light, 0.32, 0.45, 0.32, 0.25, 0.07)
		line(light, 0.32, 0.25, 0.58, 0.18, 0.07)
		line(dark, 0.5, 0.45, 0.42, 0.88, 0.05)
	case sim.TechReversibleComputing: // a loop of arrows
		ring(base, 0.5, 0.5, 0.3, 0.08)
		poly(light, 0.7, 0.3, 0.92, 0.3, 0.8, 0.5)
		poly(light, 0.3, 0.7, 0.08, 0.7, 0.2, 0.5)
	case sim.TechPrecisionFermentation: // a vat with bubbles
		poly(base, 0.22, 0.25, 0.78, 0.25, 0.72, 0.88, 0.28, 0.88)
		circle(light, 0.42, 0.6, 0.06)
		circle(light, 0.58, 0.48, 0.05)
		circle(light, 0.5, 0.75, 0.04)
		line(dark, 0.15, 0.25, 0.85, 0.25, 0.05)
	case sim.TechGeneDrives: // one gene spreading down the generations
		circle(light, 0.5, 0.2, 0.1)
		for _, x := range []float32{0.3, 0.7} {
			line(dark, 0.5, 0.2, x, 0.5, 0.04)
			circle(base, x, 0.5, 0.09)
		}
		for _, x := range []float32{0.15, 0.4, 0.6, 0.85} {
			circle(base, x, 0.82, 0.08)
		}
	case sim.TechCulturedMeat: // cells in a dish
		poly(dark, 0.1, 0.62, 0.9, 0.62, 0.82, 0.78, 0.18, 0.78)
		circle(base, 0.35, 0.48, 0.12)
		circle(base, 0.62, 0.45, 0.14)
		circle(light, 0.62, 0.45, 0.04)
	case sim.TechRadioprotectiveGenes: // a shielded cell
		poly(base, 0.5, 0.1, 0.85, 0.24, 0.85, 0.55, 0.5, 0.9, 0.15, 0.55, 0.15, 0.24)
		circle(light, 0.5, 0.45, 0.15)
		circle(dark, 0.5, 0.45, 0.05)
	case sim.TechPrintedOrgans: // a heart under a print head
		poly(dark, 0.4, 0.05, 0.6, 0.05, 0.55, 0.25, 0.45, 0.25)
		circle(base, 0.4, 0.5, 0.14)
		circle(base, 0.6, 0.5, 0.14)
		poly(base, 0.27, 0.56, 0.73, 0.56, 0.5, 0.85)
	case sim.TechXenoproteins: // an odd molecule chain
		pts := [][2]float32{{0.15, 0.7}, {0.35, 0.4}, {0.55, 0.65}, {0.75, 0.3}, {0.85, 0.6}}
		for i := 1; i < len(pts); i++ {
			line(dark, pts[i-1][0], pts[i-1][1], pts[i][0], pts[i][1], 0.05)
		}
		for i, p := range pts {
			c := base
			if i%2 == 1 {
				c = light
			}
			circle(c, p[0], p[1], 0.09)
		}
	case sim.TechPioneerMicrobes: // microbes on bare rock
		poly(dark, 0.05, 0.85, 0.3, 0.6, 0.55, 0.7, 0.8, 0.55, 0.95, 0.85)
		for _, p := range [][2]float32{{0.3, 0.35}, {0.55, 0.28}, {0.72, 0.4}} {
			circle(base, p[0], p[1], 0.08)
		}
	case sim.TechNeuralRegeneration: // a nerve regrowing
		circle(base, 0.25, 0.5, 0.14)
		line(light, 0.38, 0.5, 0.75, 0.5, 0.06)
		line(light, 0.6, 0.5, 0.85, 0.28, 0.05)
		line(light, 0.6, 0.5, 0.85, 0.72, 0.05)
	case sim.TechXenopharmacology: // a capsule of alien colors
		poly(base, 0.15, 0.35, 0.5, 0.35, 0.5, 0.65, 0.15, 0.65)
		poly(light, 0.5, 0.35, 0.85, 0.35, 0.85, 0.65, 0.5, 0.65)
		circle(base, 0.15, 0.5, 0.15)
		circle(light, 0.85, 0.5, 0.15)
	case sim.TechSoilEcosystems: // layers of soil with roots
		poly(dark, 0.05, 0.5, 0.95, 0.5, 0.95, 0.95, 0.05, 0.95)
		line(base, 0.5, 0.15, 0.5, 0.75, 0.06)
		line(base, 0.5, 0.6, 0.3, 0.8, 0.04)
		line(base, 0.5, 0.6, 0.7, 0.8, 0.04)
		circle(light, 0.5, 0.15, 0.1)
	case sim.TechPantropy: // a figure adapted to a world
		circle(dark, 0.5, 1.0, 0.35)
		circle(base, 0.5, 0.22, 0.1)
		line(base, 0.5, 0.32, 0.5, 0.58, 0.1)
		line(light, 0.5, 0.4, 0.25, 0.5, 0.05)
		line(light, 0.5, 0.4, 0.75, 0.5, 0.05)
	case sim.TechBiosphereDesign: // a world with a planned leaf
		circle(base, 0.5, 0.5, 0.35)
		var p vector.Path
		p.MoveTo(0.35*s, 0.65*s)
		p.QuadTo(0.32*s, 0.35*s, 0.68*s, 0.32*s)
		p.QuadTo(0.66*s, 0.62*s, 0.35*s, 0.65*s)
		p.Close()
		fill(&p, rgb(light), vector.FillRuleNonZero)
	case sim.TechAlienSymbiosis: // two forms joined
		circle(base, 0.38, 0.5, 0.22)
		poly(light, 0.62, 0.25, 0.85, 0.5, 0.62, 0.75, 0.48, 0.5)
		circle(dark, 0.55, 0.5, 0.06)
	case sim.TechNegligibleSenescence: // an hourglass that has stopped
		poly(light, 0.25, 0.12, 0.75, 0.12, 0.5, 0.5)
		poly(light, 0.5, 0.5, 0.75, 0.88, 0.25, 0.88)
		line(base, 0.15, 0.15, 0.85, 0.85, 0.08)
	case sim.TechDigitalGovernment: // a screen with a building
		poly(dark, 0.1, 0.15, 0.9, 0.15, 0.9, 0.75, 0.1, 0.75)
		poly(base, 0.3, 0.4, 0.7, 0.4, 0.5, 0.25)
		for _, x := range []float32{0.36, 0.5, 0.64} {
			line(light, x, 0.44, x, 0.65, 0.04)
		}
		line(dark, 0.5, 0.75, 0.5, 0.88, 0.05)
	case sim.TechCitizensAssemblies: // people in a circle
		for i := range 6 {
			a := float64(i) * math.Pi / 3
			circle(base, 0.5+0.32*float32(math.Cos(a)), 0.5+0.32*float32(math.Sin(a)), 0.09)
		}
		circle(light, 0.5, 0.5, 0.1)
	case sim.TechBasicIncome: // a coin for each person
		ring(base, 0.5, 0.45, 0.25, 0.08)
		line(light, 0.5, 0.3, 0.5, 0.6, 0.06)
		line(dark, 0.2, 0.88, 0.8, 0.88, 0.06)
	case sim.TechRestorativeJustice: // two hands joined
		line(base, 0.1, 0.6, 0.45, 0.45, 0.12)
		line(light, 0.9, 0.6, 0.55, 0.45, 0.12)
		circle(dark, 0.5, 0.45, 0.08)
	case sim.TechPredictionMarkets: // a rising chart with a ticket
		line(dark, 0.1, 0.9, 0.9, 0.9, 0.04)
		line(base, 0.1, 0.75, 0.35, 0.55, 0.06)
		line(base, 0.35, 0.55, 0.55, 0.65, 0.06)
		line(base, 0.55, 0.65, 0.85, 0.25, 0.06)
		circle(light, 0.85, 0.25, 0.07)
	case sim.TechInterstellarLaw: // a scroll with a star
		poly(light, 0.2, 0.15, 0.8, 0.15, 0.8, 0.85, 0.2, 0.85)
		poly(base, 0.5, 0.3, 0.56, 0.45, 0.7, 0.45, 0.58, 0.55, 0.63, 0.7, 0.5, 0.6, 0.37, 0.7, 0.42, 0.55, 0.3, 0.45, 0.44, 0.45)
	case sim.TechFrontierMythology: // a flag on a far hill
		circle(dark, 0.5, 1.05, 0.45)
		line(light, 0.5, 0.6, 0.5, 0.15, 0.05)
		poly(base, 0.5, 0.15, 0.82, 0.25, 0.5, 0.35)
	case sim.TechSocialCredit: // a person with a score bar
		circle(base, 0.3, 0.35, 0.12)
		poly(base, 0.15, 0.85, 0.45, 0.85, 0.42, 0.52, 0.18, 0.52)
		for i, y := range []float32{0.75, 0.55, 0.35} {
			c := uint32(light)
			if i == 2 {
				c = dark
			}
			poly(c, 0.6, y, 0.85, y, 0.85, y+0.12, 0.6, y+0.12)
		}
	case sim.TechNarrativeWarfare: // a speech bubble with a dagger
		poly(base, 0.1, 0.15, 0.9, 0.15, 0.9, 0.65, 0.4, 0.65, 0.2, 0.85, 0.25, 0.65, 0.1, 0.65)
		line(light, 0.3, 0.5, 0.7, 0.3, 0.06)
	case sim.TechCharteredCompanies: // a charter with a ship
		poly(light, 0.2, 0.12, 0.8, 0.12, 0.8, 0.88, 0.2, 0.88)
		poly(base, 0.3, 0.55, 0.7, 0.55, 0.6, 0.7, 0.4, 0.7)
		line(dark, 0.5, 0.25, 0.5, 0.55, 0.04)
		poly(base, 0.5, 0.25, 0.65, 0.45, 0.5, 0.45)
	case sim.TechLiquidDemocracy: // votes flowing to a trusted voter
		circle(base, 0.75, 0.5, 0.14)
		for _, y := range []float32{0.2, 0.5, 0.8} {
			circle(light, 0.18, y, 0.08)
			line(dark, 0.26, y, 0.6, 0.5, 0.04)
		}
	case sim.TechXenosociology: // a human and an alien face to face
		circle(base, 0.28, 0.4, 0.14)
		poly(base, 0.12, 0.85, 0.44, 0.85, 0.4, 0.58, 0.16, 0.58)
		poly(light, 0.72, 0.2, 0.86, 0.45, 0.72, 0.85, 0.58, 0.45)
		circle(dark, 0.72, 0.4, 0.05)
	case sim.TechNeuralPrivacy: // a head with a lock
		circle(base, 0.45, 0.45, 0.3)
		poly(light, 0.55, 0.5, 0.85, 0.5, 0.85, 0.85, 0.55, 0.85)
		ring(light, 0.7, 0.45, 0.1, 0.05)
	case sim.TechPostScarcity: // a horn of plenty
		poly(base, 0.1, 0.25, 0.75, 0.35, 0.75, 0.75, 0.1, 0.4)
		circle(light, 0.78, 0.45, 0.08)
		circle(light, 0.82, 0.65, 0.07)
		circle(dark, 0.68, 0.58, 0.06)
	case sim.TechCenturyPlanning: // a tree from a seed
		line(dark, 0.5, 0.9, 0.5, 0.45, 0.08)
		circle(base, 0.5, 0.35, 0.25)
		circle(light, 0.2, 0.85, 0.05)
	case sim.TechPointDefense: // a turret firing up at a missile
		poly(base, 0.25, 0.7, 0.75, 0.7, 0.65, 0.9, 0.35, 0.9)
		line(light, 0.5, 0.7, 0.75, 0.2, 0.05)
		poly(dark, 0.72, 0.12, 0.88, 0.12, 0.8, 0.28)
	case sim.TechMinefields: // spiked mines in a grid
		for _, p := range [][2]float32{{0.25, 0.3}, {0.7, 0.25}, {0.45, 0.65}, {0.8, 0.75}} {
			circle(base, p[0], p[1], 0.09)
			line(light, p[0]-0.13, p[1], p[0]+0.13, p[1], 0.03)
			line(light, p[0], p[1]-0.13, p[0], p[1]+0.13, 0.03)
		}
	case sim.TechRailguns: // two rails and a slug
		line(base, 0.1, 0.38, 0.75, 0.38, 0.07)
		line(base, 0.1, 0.62, 0.75, 0.62, 0.07)
		poly(light, 0.78, 0.44, 0.92, 0.5, 0.78, 0.56)
		line(dark, 0.2, 0.38, 0.2, 0.62, 0.05)
	case sim.TechReactiveArmor: // tiles blasting outward
		for _, x := range []float32{0.15, 0.4, 0.65} {
			poly(base, x, 0.5, x+0.2, 0.5, x+0.2, 0.85, x, 0.85)
		}
		poly(light, 0.42, 0.45, 0.5, 0.15, 0.58, 0.45)
	case sim.TechDropletRadiators: // a sheet of droplets
		poly(dark, 0.1, 0.1, 0.9, 0.1, 0.9, 0.22, 0.1, 0.22)
		for _, x := range []float32{0.2, 0.4, 0.6, 0.8} {
			for _, y := range []float32{0.4, 0.6, 0.8} {
				circle(base, x, y, 0.04)
			}
		}
	case sim.TechDistributedCommand: // nodes acting without a center
		for _, p := range [][2]float32{{0.2, 0.3}, {0.8, 0.3}, {0.3, 0.8}, {0.7, 0.8}} {
			circle(base, p[0], p[1], 0.1)
		}
		line(light, 0.2, 0.3, 0.8, 0.3, 0.04)
		line(light, 0.3, 0.8, 0.7, 0.8, 0.04)
		line(light, 0.2, 0.3, 0.3, 0.8, 0.04)
		line(light, 0.8, 0.3, 0.7, 0.8, 0.04)
	case sim.TechKineticBombardment: // rods falling on a world
		circle(dark, 0.5, 1.1, 0.45)
		for _, x := range []float32{0.3, 0.5, 0.7} {
			line(base, x, 0.1, x, 0.5, 0.06)
			poly(light, x-0.05, 0.5, x+0.05, 0.5, x, 0.6)
		}
	case sim.TechGroundLasers: // a laser beam from the ground
		circle(dark, 0.5, 1.05, 0.4)
		poly(base, 0.35, 0.7, 0.65, 0.7, 0.55, 0.55, 0.45, 0.55)
		line(light, 0.5, 0.55, 0.8, 0.08, 0.06)
	case sim.TechParticleBeams: // a dotted beam
		circle(base, 0.15, 0.5, 0.12)
		for _, x := range []float32{0.35, 0.5, 0.65, 0.8} {
			circle(light, x, 0.5, 0.05)
		}
		line(dark, 0.3, 0.5, 0.9, 0.5, 0.02)
	case sim.TechBoronNitrideArmor: // a shield with a hexagon
		poly(base, 0.5, 0.1, 0.85, 0.24, 0.85, 0.55, 0.5, 0.9, 0.15, 0.55, 0.15, 0.24)
		poly(light, 0.5, 0.3, 0.65, 0.38, 0.65, 0.55, 0.5, 0.63, 0.35, 0.55, 0.35, 0.38)
	case sim.TechDeterrence: // a sheathed sword
		line(dark, 0.2, 0.8, 0.75, 0.25, 0.1)
		line(base, 0.15, 0.62, 0.38, 0.85, 0.07)
		circle(light, 0.12, 0.88, 0.06)
	case sim.TechXRayLasers: // rays from a central blast
		circle(base, 0.5, 0.5, 0.15)
		for i := range 8 {
			a := float64(i) * math.Pi / 4
			c, sn := float32(math.Cos(a)), float32(math.Sin(a))
			line(light, 0.5+0.2*c, 0.5+0.2*sn, 0.5+0.45*c, 0.5+0.45*sn, 0.04)
		}
	case sim.TechOrbitalFortresses: // a station with battlements
		circle(dark, 0.5, 1.1, 0.35)
		poly(base, 0.2, 0.3, 0.8, 0.3, 0.8, 0.6, 0.2, 0.6)
		for _, x := range []float32{0.2, 0.43, 0.66} {
			poly(base, x, 0.2, x+0.14, 0.2, x+0.14, 0.3, x, 0.3)
		}
	case sim.TechPlasmaMagnetospheres: // a ship inside a magnetic bubble
		ring(base, 0.5, 0.5, 0.38, 0.06)
		ring(dark, 0.5, 0.5, 0.28, 0.03)
		poly(light, 0.38, 0.4, 0.66, 0.5, 0.38, 0.6)
	case sim.TechRelativisticWeapons: // a projectile with a long trail
		line(dark, 0.05, 0.75, 0.6, 0.4, 0.03)
		line(base, 0.25, 0.65, 0.7, 0.35, 0.06)
		poly(light, 0.68, 0.28, 0.92, 0.2, 0.76, 0.42)
	case sim.TechTotalMobilization: // a factory and a star
		poly(base, 0.1, 0.9, 0.1, 0.5, 0.35, 0.65, 0.35, 0.5, 0.6, 0.65, 0.6, 0.35, 0.75, 0.35, 0.75, 0.9)
		poly(light, 0.82, 0.08, 0.86, 0.18, 0.95, 0.18, 0.88, 0.24, 0.9, 0.33, 0.82, 0.27, 0.74, 0.33, 0.76, 0.24, 0.69, 0.18, 0.78, 0.18)
	default: // unknown technology: a plain grey circle
		circle(0xa0a0a0, 0.5, 0.5, 0.3)
	}
}
