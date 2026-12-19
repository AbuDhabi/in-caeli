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
	g      *Game
	drag   int // field whose slider is being dragged, or -1
	scroll int // known technologies scrolled past at the top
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
	list, ids := s.knownList(), s.known()
	if g.in.Wheel != 0 && list.Contains(g.in.X, g.in.Y) {
		s.scroll = ui.ScrollStart(float64(s.scroll)-g.in.Wheel, len(ids), len(ui.VList(list, len(ids), g.p.RowHeight())))
	}
	first, rows := s.knownRows()
	for i, row := range rows {
		if row.Contains(g.in.X, g.in.Y) {
			g.itemTip = techTip(ids[first+i])
		}
	}
	_, _, label, _, bar, hint, _ := s.layout()
	switch {
	case mode.Contains(g.in.X, g.in.Y):
		g.itemTip = researchModeTip
	case accept.Contains(g.in.X, g.in.Y):
		g.itemTip = "From research labs and schools, split among fields by focus."
		if r.Auto.Mode == sim.Advised {
			g.itemTip = "Set the focus to the proposed one."
		}
	}
	for f := range sim.NumFields {
		switch {
		case hint[f].Contains(g.in.X, g.in.Y):
			g.itemTip = knownTip(g.world, f)
		case label[f].Contains(g.in.X, g.in.Y) || slider[f].Contains(g.in.X, g.in.Y):
			g.itemTip = fmt.Sprintf("Weight 0 to %d of this field's share of research points. All 0: even split.", sim.MaxFocus)
			if r.Auto.Mode != sim.Manual {
				g.itemTip += "\nThis sets the policy; automation sets the focus from it."
			}
		case bar[f].Contains(g.in.X, g.in.Y):
			g.itemTip = fmt.Sprintf("Points to the next breakthrough, which learns a technology of this field. Each one raises the next by %.0f%%.", 100*(sim.ThresholdGrowth-1))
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
	first, rows := s.knownRows()
	if first > 0 || first+len(rows) < len(ids) {
		p.Label(dst, fmt.Sprintf("%d to %d of %d", first+1, first+len(rows), len(ids)), known.X+known.W/2, known.Y, ui.ColorDim)
	}
	for i, row := range rows {
		t := &sim.Techs[ids[first+i]]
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

// knownList returns the area of the known technology rows.
func (s *researchScreen) knownList() ui.Rect {
	p := &s.g.p
	_, _, _, _, _, _, list := s.layout()
	list.Y += p.RowHeight()
	list.H -= p.RowHeight()
	return list
}

// knownRows returns the index of the first shown known technology, after
// scrolling, and the rectangles of the shown rows.
func (s *researchScreen) knownRows() (int, []ui.Rect) {
	n := len(s.known())
	list := s.knownList()
	fit := len(ui.VList(list, n, s.g.p.RowHeight()))
	first := ui.ScrollStart(float64(s.scroll), n, fit)
	return first, ui.VList(list, n-first, s.g.p.RowHeight())
}

// researchModeTip explains the research automation modes.
const researchModeTip = "Manual: the sliders set the focus.\nAdvised: the sliders set the policy; the game proposes a focus to accept.\nAutomatic: the focus follows the policy, raised for fields that would fix a shortage."

// knownTip is the tooltip of a field's known-technology counts: the known
// technologies of each sub-area.
func knownTip(w *sim.World, f sim.Field) string {
	lines := make([]string, len(sim.SubAreas[f]))
	for i, a := range sim.SubAreas[f] {
		var names []string
		for _, t := range sim.Techs {
			if t.Field == f && t.SubArea == a && w.Research.Known[t.ID] {
				names = append(names, t.Name)
			}
		}
		if len(names) == 0 {
			names = []string{"none"}
		}
		lines[i] = title(a) + ": " + strings.Join(names, ", ")
	}
	return strings.Join(lines, "\n")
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
