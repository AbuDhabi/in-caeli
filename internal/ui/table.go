package ui

import (
	"cmp"
	"image/color"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
)

// Table is a table of text cells. Every row has one cell per column.
type Table struct {
	Columns []string
	Widths  []float64 // relative column widths; nil for equal widths
	Rows    [][]string
}

// columns splits r into the table's columns.
func (t *Table) columns(r Rect) []Rect {
	if t.Widths == nil {
		return HSplit(r, len(t.Columns))
	}
	sum := 0.0
	for _, w := range t.Widths {
		sum += w
	}
	cols := make([]Rect, len(t.Widths))
	x := r.X
	for i, w := range t.Widths {
		cols[i] = Rect{x, r.Y, r.W * w / sum, r.H}
		x += cols[i].W
	}
	return cols
}

// number parses a cell as a number, ignoring a trailing % and thousands
// separators and reading the suffixes k, M and G. ok is false for text cells.
func number(s string) (v float64, ok bool) {
	s = strings.TrimSuffix(strings.ReplaceAll(s, ",", ""), "%")
	mult := 1.0
	switch {
	case strings.HasSuffix(s, "k"):
		s, mult = strings.TrimSuffix(s, "k"), 1e3
	case strings.HasSuffix(s, "M"):
		s, mult = strings.TrimSuffix(s, "M"), 1e6
	case strings.HasSuffix(s, "G"):
		s, mult = strings.TrimSuffix(s, "G"), 1e9
	}
	v, err := strconv.ParseFloat(s, 64)
	return v * mult, err == nil
}

// Compact formats v with at most three significant digits and a k, M or G
// suffix, such as "1.14M". number reads it back.
func Compact(v float64) string {
	a := math.Abs(v)
	switch {
	case a >= 1e9:
		return strconv.FormatFloat(v/1e9, 'f', digits(a/1e9), 64) + "G"
	case a >= 1e6:
		return strconv.FormatFloat(v/1e6, 'f', digits(a/1e6), 64) + "M"
	case a >= 1e3:
		return strconv.FormatFloat(v/1e3, 'f', digits(a/1e3), 64) + "k"
	}
	return strconv.FormatFloat(v, 'f', 0, 64)
}

// digits returns the decimals that give three significant digits for 1 <= a < 1000.
func digits(a float64) int {
	switch {
	case a >= 100:
		return 0
	case a >= 10:
		return 1
	}
	return 2
}

// SortRows sorts rows by column col, numerically when both cells are
// numbers and by text otherwise. The sort is stable.
func SortRows(rows [][]string, col int, desc bool) {
	slices.SortStableFunc(rows, func(a, b []string) int {
		var c int
		x, xok := number(a[col])
		y, yok := number(b[col])
		if xok && yok {
			c = cmp.Compare(x, y)
		} else {
			c = cmp.Compare(strings.ToLower(a[col]), strings.ToLower(b[col]))
		}
		if desc {
			return -c
		}
		return c
	})
}

// FilterRows returns the rows where any cell contains q, ignoring case.
// An empty q keeps every row.
func FilterRows(rows [][]string, q string) [][]string {
	q = strings.ToLower(strings.TrimSpace(q))
	if q == "" {
		return rows
	}
	var out [][]string
	for _, r := range rows {
		for _, c := range r {
			if strings.Contains(strings.ToLower(c), q) {
				out = append(out, r)
				break
			}
		}
	}
	return out
}

// TableView is the client state of one table: sorting and filtering.
type TableView struct {
	SortCol int
	Desc    bool
	Filter  string
	Focused bool    // the filter box has keyboard focus
	Scroll  float64 // rows scrolled past at the top
}

// Layout returns the filter box, header and body rectangles of a table in r.
func (p *Painter) tableLayout(r Rect) (filter, header, body Rect) {
	filter, rest := r.SplitTop(p.RowHeight() + p.Pad())
	filter.H -= p.Pad()
	header, body = rest.SplitTop(p.RowHeight())
	return
}

// Update handles clicks on the table in r: header clicks sort, a click on
// the filter box focuses it, any other click unfocuses it. Typed text
// edits the filter while focused.
func (v *TableView) Update(p *Painter, r Rect, t *Table, in Input, typed []rune, backspaces int) {
	filter, header, body := p.tableLayout(r)
	if in.Wheel != 0 && body.Contains(in.X, in.Y) {
		n := len(FilterRows(t.Rows, v.Filter))
		v.Scroll = float64(ScrollStart(v.Scroll-in.Wheel, n, len(VList(body, n, p.RowHeight()))))
	}
	if in.Pressed {
		v.Focused = filter.Contains(in.X, in.Y)
	}
	if v.Focused {
		v.Filter = EditText(v.Filter, typed, backspaces)
	}
	for i, c := range t.columns(header) {
		if in.Clicked(c) {
			if v.SortCol == i {
				v.Desc = !v.Desc
			} else {
				v.SortCol, v.Desc = i, false
			}
		}
	}
}

// ScrollStart returns the first of n rows to show when fit rows fit,
// scrolled down by scroll rows and clamped so the last row stays at the
// bottom.
func ScrollStart(scroll float64, n, fit int) int {
	return min(max(int(scroll), 0), max(n-fit, 0))
}

// Table draws t in r, filtered and sorted as v says.
func (p *Painter) Table(dst *ebiten.Image, r Rect, t Table, v *TableView) {
	filter, header, body := p.tableLayout(r)
	p.TextBox(dst, filter, v.Filter, "filter", v.Focused)
	for i, c := range t.columns(header) {
		name := t.Columns[i]
		if v.SortCol == i {
			if v.Desc {
				name += " v"
			} else {
				name += " ^"
			}
		}
		p.Label(dst, name, c.X+p.Pad(), c.Y+2*p.Scale, ColorAccent)
	}
	rows := FilterRows(slices.Clone(t.Rows), v.Filter)
	if v.SortCol < len(t.Columns) {
		SortRows(rows, v.SortCol, v.Desc)
	}
	shown := VList(body, len(rows), p.RowHeight())
	rows = rows[ScrollStart(v.Scroll, len(rows), len(shown)):]
	for i, row := range shown {
		for j, c := range t.columns(row) {
			clr := color.Color(ColorText)
			if j > 0 {
				clr = ColorDim
			}
			p.Label(dst, rows[i][j], c.X+p.Pad(), c.Y+2*p.Scale, clr)
		}
	}
}
