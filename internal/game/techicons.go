package game

import (
	"image/color"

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
	case sim.TechMetricEngineering: // a spacetime grid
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
	default: // unknown technology: a plain grey circle
		circle(0xa0a0a0, 0.5, 0.5, 0.3)
	}
}
