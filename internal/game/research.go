package game

import (
	"fmt"
	"image/color"
	"slices"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"

	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

// researchScreen (F5) shows research focus, progress and known technologies.
type researchScreen struct {
	g      *Game
	scroll [sim.NumFields]int // rows scrolled past the top in each field's column
}

// slotBG is the background of a filled technology slot.
var slotBG = color.RGBA{0x24, 0x30, 0x40, 0xff}

// layout returns the rectangles of the top row (the points a day, the
// automation mode and the button that accepts a proposal) and, for each field,
// of its focus switch, its progress bar and its technology column.
func (s *researchScreen) layout() (points, mode, accept ui.Rect, focus, bar, cols [sim.NumFields]ui.Rect) {
	p := &s.g.p
	area := s.g.frame.main.Inset(p.Pad())
	row := p.RowHeight() + 2*s.g.scale
	top, rest := area.SplitTop(row)
	thirds := ui.HSplit(top, 3)
	points, mode, accept = thirds[0], thirds[1], thirds[2]
	mode.W -= p.Pad()
	for i, c := range ui.HSplit(rest, int(sim.NumFields)) {
		c = c.Inset(p.Pad() / 2)
		focus[i], c = c.SplitTop(row)
		bar[i], c = c.SplitTop(row)
		bar[i] = bar[i].Inset(2 * s.g.scale)
		_, cols[i] = c.SplitTop(p.Pad())
	}
	return
}

func (s *researchScreen) Update() error {
	g := s.g
	r := &g.world.Research
	points, mode, accept, focus, bar, cols := s.layout()
	proposed, proposal := g.world.ProposedFocus()
	if g.in.Clicked(mode) {
		_ = g.world.Apply(sim.SetResearchMode{Mode: (r.Auto + 1) % 3})
	}
	if proposal && g.in.Clicked(accept) {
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
			if rect.Contains(g.in.X, g.in.Y) && !rows[i].empty {
				g.itemTip = techTip(rows[i].id)
			}
		}
	}
	switch {
	case points.Contains(g.in.X, g.in.Y):
		g.itemTip = "From the workers in research, split evenly among the fields unless one is in focus."
	case mode.Contains(g.in.X, g.in.Y):
		g.itemTip = researchModeTip
	case proposal && accept.Contains(g.in.X, g.in.Y):
		g.itemTip = proposalTip(proposed)
	}
	for f := range sim.NumFields {
		switch {
		case focus[f].Contains(g.in.X, g.in.Y):
			g.itemTip = "Click to put this field in focus, or to take it out. Focus doubles the points of this field, halves those of the others and loses a quarter of all points."
			if r.Auto == sim.Automatic {
				g.itemTip += "\nThis sets the automation to Manual."
			}
		case bar[f].Contains(g.in.X, g.in.Y):
			g.itemTip = fmt.Sprintf("Points to the next breakthrough, which learns or misses a technology of this field. Each one raises the next by %.3g%%.", 100*(sim.ThresholdGrowth-1))
		}
		if g.in.Clicked(focus[f]) {
			_ = g.world.Apply(sim.SetFocus{Field: f, On: !r.InFocus(f)})
		}
	}
	return nil
}

func (s *researchScreen) Draw(dst *ebiten.Image) {
	g, p := s.g, &s.g.p
	r := &g.world.Research
	points, mode, accept, focus, bar, cols := s.layout()
	in := g.in

	p.Label(dst, fmt.Sprintf("%s points a day", ui.Compact(r.Daily)), points.X, points.Y+2*g.scale, colorText)
	p.Button(dst, mode, "Focus automation: "+r.Auto.String(), mode.Contains(in.X, in.Y), false)
	if f, ok := g.world.ProposedFocus(); ok {
		p.Button(dst, accept, "Accept: "+focusName(f), accept.Contains(in.X, in.Y), false)
	}
	for f := range sim.NumFields {
		text := title(f.String())
		if r.InFocus(f) {
			text += " (in focus)"
		}
		p.Button(dst, focus[f], p.Fit(text, focus[f].W-2*p.Pad()), focus[f].Contains(in.X, in.Y), r.InFocus(f))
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
		headText := fmt.Sprintf("%d of %d known", known, total)
		p.Label(dst, p.Fit(headText, head.W), head.X, head.Y+2*g.scale, ui.ColorAccent)
		rows, shown := s.techRows(f)
		for i, rect := range shown {
			row := rows[i]
			switch {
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

// techRow is one row of a field's technology column: a filled slot holding a
// known technology, or an empty slot standing for a technology not known.
type techRow struct {
	id    sim.TechID // the technology of a filled slot
	empty bool       // an empty slot: a technology not known
}

// techColumn returns the rows of field f's technology column in the
// field's line order: a filled row for each known technology and an empty
// row for each one not known, missed or not reached yet, in its place.
func techColumn(f sim.Field, known func(sim.TechID) bool) []techRow {
	rows := make([]techRow, len(sim.Lines[f]))
	for i, id := range sim.Lines[f] {
		rows[i] = techRow{id: id, empty: !known(id)}
	}
	return rows
}

// researchModeTip explains the research automation modes.
const researchModeTip = "Automatic: no focus, but biology while a colony of a million people or more lacks life support.\nAdvised: proposes the same for you to accept.\nManual: you set the focus."

// focusName describes focus f, nil for none, on a button.
func focusName(f *sim.Field) string {
	if f == nil {
		return "no focus"
	}
	return "focus on " + f.String()
}

// proposalTip says why automation proposes focus f.
func proposalTip(f *sim.Field) string {
	if f == nil {
		return "No large colony lacks life support, and focus loses a quarter of all points."
	}
	return "A colony of a million people or more lacks life support."
}

// techTip is the tooltip of a known technology: field, sub-area, core or
// starting, and its effect text.
func techTip(id sim.TechID) string {
	t := &sim.Techs[id]
	head := title(fmt.Sprintf("%v, %s", t.Field, t.SubArea))
	if t.Core {
		head += ", core"
	}
	if slices.Contains(sim.StartingTechs, id) {
		head += ", known from the start"
	}
	return head + ".\n" + t.Text
}
