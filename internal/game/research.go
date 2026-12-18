package game

import (
	"fmt"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

// researchScreen (F5) shows research focus, progress and known technologies.
// In Manual mode the sliders set the focus; otherwise they set the policy.
type researchScreen struct {
	g    *Game
	drag int // field whose slider is being dragged, or -1
}

// fieldRows returns, per field, the rectangles of its label, slider, and
// progress bar, and the mode and accept buttons.
func (s *researchScreen) layout() (mode, accept ui.Rect, label, slider, bar, hint [sim.NumFields]ui.Rect, known ui.Rect) {
	p := &s.g.p
	area := s.g.frame.main.Inset(p.Pad())
	left, right := area.SplitLeft(area.W * 0.6)
	known = right.Inset(p.Pad())
	row := p.RowHeight() + 2*s.g.scale
	top, rest := left.SplitTop(row)
	mode, accept = top.SplitLeft(top.W / 2)
	mode.W -= p.Pad()
	for f := range sim.NumFields {
		var block ui.Rect
		block, rest = rest.SplitTop(3*row + p.Pad())
		r1, r2 := block.SplitTop(row)
		r2, r3 := r2.SplitTop(row)
		label[f], slider[f] = r1.SplitLeft(r1.W * 0.45)
		slider[f] = slider[f].Inset(2 * s.g.scale)
		bar[f] = ui.Rect{X: r2.X, Y: r2.Y + 4*s.g.scale, W: r2.W, H: r2.H - 8*s.g.scale}
		hint[f] = r3
	}
	return
}

func (s *researchScreen) Update() error {
	g := s.g
	r := &g.world.Research
	mode, accept, _, slider, _, _, _ := s.layout()
	if g.in.Clicked(mode) {
		_ = g.world.Apply(sim.SetResearchMode{Mode: (r.Auto.Mode + 1) % 3})
	}
	if r.Auto.Mode == sim.Advised && g.in.Clicked(accept) {
		_ = g.world.Apply(sim.AcceptResearchProposal{})
	}
	for i, row := range s.knownRows() {
		if row.Contains(g.in.X, g.in.Y) {
			g.itemTip = techTip(s.known()[i])
		}
	}
	if !g.in.Held {
		s.drag = -1
	}
	for f := range sim.NumFields {
		if g.in.Clicked(slider[f]) {
			s.drag = int(f)
		}
	}
	if s.drag >= 0 {
		f := sim.Field(s.drag)
		v := ui.SliderValue(slider[f], g.in.X, 0, sim.MaxFocus, 1)
		if r.Auto.Mode == sim.Manual {
			_ = g.world.Apply(sim.SetFocus{Field: f, Weight: v})
		} else {
			_ = g.world.Apply(sim.SetResearchPolicy{Field: f, Weight: v})
		}
	}
	return nil
}

func (s *researchScreen) Draw(dst *ebiten.Image) {
	g, p := s.g, &s.g.p
	r := &g.world.Research
	mode, accept, label, slider, bar, hint, known := s.layout()
	in := g.in

	p.Button(dst, mode, "Research focus: "+r.Auto.Mode.String(), mode.Contains(in.X, in.Y), false)
	if r.Auto.Mode == sim.Advised {
		p.Button(dst, accept, "Accept proposed focus", accept.Contains(in.X, in.Y), false)
	} else {
		p.Label(dst, fmt.Sprintf("%s points per day", ui.Compact(r.Daily)), accept.X+p.Pad(), accept.Y+2*g.scale, ui.ColorDim)
	}
	for f := range sim.NumFields {
		v, what := r.Focus[f], "focus"
		if r.Auto.Mode != sim.Manual {
			v, what = r.Auto.Policy[f], "policy"
		}
		text := fmt.Sprintf("%s  %s %g", strings.ToUpper(f.String()[:1])+f.String()[1:], what, v)
		if r.Auto.Mode != sim.Manual {
			text += fmt.Sprintf(" (focus %g)", r.Focus[f])
		}
		if r.Auto.Mode == sim.Advised {
			text += fmt.Sprintf(" (proposed %g)", r.Auto.Proposal[f])
		}
		p.Label(dst, text, label[f].X, label[f].Y+2*g.scale, colorText)
		p.Slider(dst, slider[f], v, 0, sim.MaxFocus, slider[f].Contains(in.X, in.Y) || s.drag == int(f))
		th := r.Threshold(f)
		p.Bar(dst, bar[f], r.Points[f]/th)
		p.Label(dst, fmt.Sprintf("%s / %s", ui.Compact(r.Points[f]), ui.Compact(th)), bar[f].X+p.Pad(), bar[f].Y, colorText)
		var parts []string
		for i, n := range g.world.KnownInSubArea(f) {
			parts = append(parts, fmt.Sprintf("%s %d", sim.SubAreas[f][i], n))
		}
		p.Label(dst, strings.Join(parts, ", "), hint[f].X, hint[f].Y+2*g.scale, ui.ColorDim)
	}

	p.Label(dst, "Known technologies", known.X, known.Y, ui.ColorAccent)
	ids := s.known()
	for i, row := range s.knownRows() {
		t := &sim.Techs[ids[i]]
		p.Label(dst, fmt.Sprintf("%s (%v)", t.Name, t.Field), row.X, row.Y, ui.ColorDim)
	}
}

// known returns the known technologies in technology order.
func (s *researchScreen) known() []sim.TechID {
	var ids []sim.TechID
	for _, t := range sim.Techs {
		if s.g.world.Research.Known[t.ID] {
			ids = append(ids, t.ID)
		}
	}
	return ids
}

// knownRows returns the rectangles of the known technology rows.
func (s *researchScreen) knownRows() []ui.Rect {
	p := &s.g.p
	_, _, _, _, _, _, list := s.layout()
	list.Y += p.RowHeight()
	list.H -= p.RowHeight()
	return ui.VList(list, len(s.known()), p.RowHeight())
}

// techTip is the tooltip of a known technology: field, sub-area, core or
// starting, prerequisites, and its effect text.
func techTip(id sim.TechID) string {
	t := &sim.Techs[id]
	head := title(fmt.Sprintf("%v, %s", t.Field, t.SubArea))
	if t.Core {
		head += ", core"
	}
	if slices.Contains(sim.StartingTechs, id) {
		head += ", known from the start"
	}
	if len(t.Requires) > 0 {
		names := make([]string, len(t.Requires))
		for i, r := range t.Requires {
			names[i] = sim.Techs[r].Name
		}
		head += ". Requires " + strings.Join(names, ", ")
	}
	return head + ".\n" + t.Text
}
