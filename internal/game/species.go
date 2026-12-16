package game

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

// speciesScreen (F8) lists the bodies with known or suspected life and
// offers the biosphere policies. Alien species and contacts come in M9.
type speciesScreen struct{ g *Game }

func (s *speciesScreen) items() []item {
	g, p, w := s.g, &s.g.p, s.g.world
	area := g.frame.main.Inset(p.Pad())
	rowH := p.RowHeight() + 2*g.scale
	y := area.Y
	row := func() ui.Rect { r := ui.Rect{X: area.X, Y: y, W: area.W, H: p.RowHeight()}; y += rowH; return r }
	its := []item{{r: row(), text: "Known and suspected life"}}
	n := 0
	for i := range w.Bodies {
		id := sim.BodyID(i)
		sv := w.SurveyOf(id)
		if sv.Life == sim.LifeUnknown || id == w.Home || y > area.Y+area.H-2*rowH {
			continue
		}
		n++
		text := fmt.Sprintf("%s: %s", w.Bodies[i].Name, w.LifeText(id))
		if sv.Policy != sim.BioNone {
			text += fmt.Sprintf("  [%v]", sv.Policy)
		}
		its = append(its, item{r: row(), text: text, dim: true, do: func() { g.selected, g.ship = id, 0 }})
		if sv.Life < sim.LifeConfirmed || w.Bodies[i].Biosphere < sim.Microbial || sv.Policy == sim.BioSterilize {
			continue
		}
		r := row()
		bw := r.W / 5
		for k, pol := range []sim.BioPolicy{sim.BioNone, sim.BioStudy, sim.BioProtect, sim.BioExploit, sim.BioSterilize} {
			label := "Leave alone"
			if pol != sim.BioNone {
				label = title(pol.String())
			}
			its = append(its, item{r: ui.Rect{X: r.X + float64(k)*bw, Y: r.Y, W: bw - p.Pad()/2, H: r.H},
				text: label, on: sv.Policy == pol, cmd: sim.SetBioPolicy{Body: id, Policy: pol}})
		}
	}
	if n == 0 {
		its = append(its, item{r: row(), text: "No signs of life beyond the home world yet.", dim: true})
	}
	return its
}

func (s *speciesScreen) Update() error {
	s.g.updateItems(s.items())
	return nil
}

func (s *speciesScreen) Draw(dst *ebiten.Image) { s.g.drawItems(dst, s.items()) }
