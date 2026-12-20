package game

import (
	"fmt"
	"image/color"
	"slices"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

// researchScreen (F5) shows research focus, progress and known technologies.
// In Manual mode the sliders set the focus; otherwise they set the policy.
type researchScreen struct {
	g      *Game
	drag   int                // field whose slider is being dragged, or -1
	scroll [sim.NumFields]int // rows scrolled past the top in each field's column
}

// slotBG is the background of a filled technology slot.
var slotBG = color.RGBA{0x24, 0x30, 0x40, 0xff}

// layout returns, per field, the rectangles of its label, slider, and
// progress bar, the mode and accept buttons, and the rectangle of the field's
// technology column below the field blocks. Below the mode row, the six field
// blocks form a grid of two columns and three rows: fields 0, 1, 2 in the
// left half, 3, 4, 5 in the right, each field one row split left to right
// into label, slider and progress bar.
func (s *researchScreen) layout() (mode, accept ui.Rect, label, slider, bar [sim.NumFields]ui.Rect, cols [sim.NumFields]ui.Rect) {
	p := &s.g.p
	area := s.g.frame.main.Inset(p.Pad())
	row := p.RowHeight() + 2*s.g.scale
	top, rest := area.SplitTop(row)
	mode, accept = top.SplitLeft(top.W / 2)
	mode.W -= p.Pad()
	var strips [3]ui.Rect
	for i := range strips {
		strips[i], rest = rest.SplitTop(row)
	}
	_, rest = rest.SplitTop(p.Pad())
	for f := range sim.NumFields {
		col, i := f/3, f%3
		strip := strips[i]
		halfW := (strip.W - p.Pad()) / 2
		r := ui.Rect{X: strip.X + float64(col)*(halfW+p.Pad()), Y: strip.Y, W: halfW, H: strip.H}
		var sl ui.Rect
		label[f], sl = r.SplitLeft(r.W * 0.4)
		slider[f], sl = sl.SplitLeft(r.W * 0.25)
		slider[f] = slider[f].Inset(2 * s.g.scale)
		bar[f] = ui.Rect{X: sl.X + p.Pad(), Y: sl.Y + 4*s.g.scale, W: sl.W - p.Pad(), H: sl.H - 8*s.g.scale}
	}
	for i, c := range ui.HSplit(rest, int(sim.NumFields)) {
		cols[i] = c.Inset(p.Pad() / 2)
	}
	return
}

func (s *researchScreen) Update() error {
	g := s.g
	r := &g.world.Research
	mode, accept, _, slider, _, cols := s.layout()
	if g.in.Clicked(mode) {
		_ = g.world.Apply(sim.SetResearchMode{Mode: (r.Auto.Mode + 1) % 3})
	}
	if r.Auto.Mode == sim.Advised && g.in.Clicked(accept) {
		_ = g.world.Apply(sim.AcceptResearchProposal{})
	}
	known := func(id sim.TechID) bool { return r.Known[id] }
	for f := range sim.NumFields {
		if g.in.Wheel != 0 && cols[f].Contains(g.in.X, g.in.Y) {
			list := s.colList(f)
			n := len(techColumn(f, known))
			s.scroll[f] = ui.ScrollStart(float64(s.scroll[f])-g.in.Wheel, n, len(ui.VList(list, n, g.p.RowHeight())))
		}
		rows, shown := s.techRows(f)
		for i, rect := range shown {
			if rect.Contains(g.in.X, g.in.Y) && rows[i].head == "" && !rows[i].empty {
				g.itemTip = techTip(rows[i].id)
			}
		}
	}
	_, _, label, _, bar, _ := s.layout()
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
	mode, accept, label, slider, bar, cols := s.layout()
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
		text := fmt.Sprintf("%s  %s %g", title(f.String()), what, v)
		if r.Auto.Mode != sim.Manual {
			text += fmt.Sprintf(" (focus %g)", r.Focus[f])
		}
		if r.Auto.Mode == sim.Advised {
			text += fmt.Sprintf(" (proposed %g)", r.Auto.Proposal[f])
		}
		p.Label(dst, p.Fit(text, label[f].W), label[f].X, label[f].Y+2*g.scale, colorText)
		p.Slider(dst, slider[f], v, 0, sim.MaxFocus, slider[f].Contains(in.X, in.Y) || s.drag == int(f))
		th := r.Threshold(f)
		p.Bar(dst, bar[f], r.Points[f]/th)
		p.Label(dst, p.Fit(fmt.Sprintf("%s / %s", ui.Compact(r.Points[f]), ui.Compact(th)), bar[f].W-p.Pad()), bar[f].X+p.Pad(), bar[f].Y, colorText)
	}
	for f := range sim.NumFields {
		head, _ := cols[f].SplitTop(p.RowHeight())
		var known, total int
		for _, t := range sim.Techs {
			if t.Field == f {
				total++
				if r.Known[t.ID] {
					known++
				}
			}
		}
		headText := fmt.Sprintf("%s  %d of %d", title(f.String()), known, total)
		p.Label(dst, p.Fit(headText, head.W), head.X, head.Y+2*g.scale, ui.ColorAccent)
		rows, shown := s.techRows(f)
		for i, rect := range shown {
			row := rows[i]
			switch {
			case row.head != "":
				p.Label(dst, p.Fit(title(row.head), rect.W), rect.X, rect.Y+2*g.scale, ui.ColorDim)
			case row.empty:
				out := rect.Inset(g.scale)
				vector.StrokeRect(dst, float32(out.X), float32(out.Y), float32(out.W), float32(out.H), float32(g.scale), ui.ColorDim, false)
			default:
				slot := rect.Inset(g.scale)
				vector.FillRect(dst, float32(slot.X), float32(slot.Y), float32(slot.W), float32(slot.H), slotBG, false)
				p.Label(dst, p.Fit(techIcon(row.id)+" "+sim.Techs[row.id].Name, slot.W-2*p.Pad()), slot.X+p.Pad(), slot.Y+2*g.scale, colorText)
			}
		}
	}
}

// colList returns the rectangle below the header of field f's column, where
// its technology rows are drawn.
func (s *researchScreen) colList(f sim.Field) ui.Rect {
	_, _, _, _, _, cols := s.layout()
	_, list := cols[f].SplitTop(s.g.p.RowHeight())
	return list
}

// techRows returns field f's column rows after scrolling, and the rectangles
// of the shown rows.
func (s *researchScreen) techRows(f sim.Field) ([]techRow, []ui.Rect) {
	known := s.g.world.Research.Known
	rows := techColumn(f, func(id sim.TechID) bool { return known[id] })
	list := s.colList(f)
	rowH := s.g.p.RowHeight()
	first := ui.ScrollStart(float64(s.scroll[f]), len(rows), len(ui.VList(list, len(rows), rowH)))
	return rows[first:], ui.VList(list, len(rows)-first, rowH)
}

// techRow is one row of a field's technology column: a sub-area heading, a
// filled slot holding a known technology, or an empty slot standing for a
// technology not known.
type techRow struct {
	head  string     // sub-area heading; "" for a slot
	id    sim.TechID // the technology of a filled slot
	empty bool       // an empty slot: a technology not known
}

// techColumn returns the rows of field f's technology column: for each
// sub-area of f in sim.SubAreas[f] order that has at least one known
// technology, a heading row followed by a filled row for each known tech of
// that sub-area in sim.Techs order; then one empty row for each unknown
// technology of field f.
func techColumn(f sim.Field, known func(sim.TechID) bool) []techRow {
	var rows []techRow
	for _, a := range sim.SubAreas[f] {
		var ids []sim.TechID
		for _, t := range sim.Techs {
			if t.Field == f && t.SubArea == a && known(t.ID) {
				ids = append(ids, t.ID)
			}
		}
		if len(ids) == 0 {
			continue
		}
		rows = append(rows, techRow{head: a})
		for _, id := range ids {
			rows = append(rows, techRow{id: id})
		}
	}
	for _, t := range sim.Techs {
		if t.Field == f && !known(t.ID) {
			rows = append(rows, techRow{empty: true})
		}
	}
	return rows
}

// researchModeTip explains the research automation modes.
const researchModeTip = "Manual: the sliders set the focus.\nAdvised: the sliders set the policy; the game proposes a focus to accept.\nAutomatic: the focus follows the policy, raised for fields that would fix a shortage."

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
