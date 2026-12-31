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
	Tips    []string // tooltip of each column header, or nil; "" for none

	CellTip func(row, col int) string // tooltip of a cell, or nil; "" for none
	SortBy  map[int][]float64         // what to sort a column by in place of its text, by row
}

// Tip returns the tooltip under (x, y) of t drawn in r as v shows it: a
// column header's, else a cell's, else "". That of a cut text
// starts with the whole of it.
func (p *Painter) Tip(r Rect, t *Table, v *TableView, x, y float64) string {
	_, header, _ := p.tableLayout(r)
	if header.Contains(x, y) {
		for i, c := range t.columns(header) {
			if i < len(t.Tips) && c.Contains(x, y) {
				return t.Tips[i]
			}
		}
		return ""
	}
	idx, shown := p.Shown(r, t, v)
	for i, row := range shown {
		if !row.Contains(x, y) {
			continue
		}
		for j, c := range t.columns(row) {
			if name := p.IconAt(t.Rows[idx[i]][j], c.X+p.Pad(), c.Y+2*p.Scale, x, y); name != "" {
				return name
			}
			if !c.Contains(x, y) {
				continue
			}
			tip := ""
			if t.CellTip != nil {
				tip = t.CellTip(idx[i], j)
			}
			if text := t.Rows[idx[i]][j]; p.fitCell(text, c) != text && !strings.HasPrefix(tip, text) {
				tip = strings.TrimSuffix(text+"\n"+tip, "\n")
			}
			return tip
		}
	}
	return ""
}

// fitCell returns text cut to the width of cell c.
func (p *Painter) fitCell(text string, c Rect) string { return p.Fit(text, c.W-p.Pad()) }

// plainRows returns rows with icons replaced by their names, for filtering.
func (p *Painter) plainRows(rows [][]string) [][]string {
	out := make([][]string, len(rows))
	for i, r := range rows {
		out[i] = make([]string, len(r))
		for j, c := range r {
			out[i][j] = p.Plain(c)
		}
	}
	return out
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
	slices.SortStableFunc(rows, func(a, b []string) int { return compareKeys(keyOf(a[col]), keyOf(b[col]), desc) })
}

// sortKey is what a cell is sorted by. Making it is much slower than comparing.
type sortKey struct {
	num   float64
	isNum bool
	text  string
}

func keyOf(cell string) sortKey {
	v, ok := number(cell)
	return sortKey{v, ok, strings.ToLower(cell)}
}

func compareKeys(a, b sortKey, desc bool) int {
	var c int
	if a.isNum && b.isNum {
		c = cmp.Compare(a.num, b.num)
	} else {
		c = cmp.Compare(a.text, b.text)
	}
	if desc {
		return -c
	}
	return c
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
	edit    TextEdit
	orderOf orderOf // what order is the answer for, see Painter.order
	order   []int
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
func (v *TableView) Update(p *Painter, r Rect, t *Table, in Input, keys TextInput) {
	filter, header, body := p.tableLayout(r)
	if in.Wheel != 0 && body.Contains(in.X, in.Y) {
		n := len(FilterRows(p.plainRows(t.Rows), v.Filter))
		v.Scroll = float64(ScrollStart(v.Scroll-in.Wheel, n, len(VList(body, n, p.RowHeight()))))
	}
	if in.Pressed {
		v.Focused = filter.Contains(in.X, in.Y)
	}
	if v.Focused {
		v.Filter = p.EditText(&v.edit, filter, v.Filter, in, keys, 100, nil)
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

// Shown returns the rows of t that v shows in r, filtered, sorted and
// scrolled: their indices into t.Rows and their rectangles.
func (p *Painter) Shown(r Rect, t *Table, v *TableView) ([]int, []Rect) {
	_, _, body := p.tableLayout(r)
	idx := p.order(t, v)
	shown := VList(body, len(idx), p.RowHeight())
	idx = idx[ScrollStart(v.Scroll, len(idx), len(shown)):]
	return idx[:len(shown)], shown
}

// order returns the indices of the rows of t that v lets through, sorted. For
// the same rows as the last time it returns the same answer again: a table that
// keeps its rows from frame to frame can be long.
func (p *Painter) order(t *Table, v *TableView) []int {
	if len(t.Rows) == 0 {
		return nil
	}
	of := orderOf{&t.Rows[0], len(t.Rows), v.Filter, v.SortCol, v.Desc}
	if v.orderOf == of {
		return v.order
	}
	idx := make([]int, len(t.Rows))
	for i := range idx {
		idx[i] = i
	}
	if q := strings.ToLower(strings.TrimSpace(v.Filter)); q != "" {
		plain := p.plainRows(t.Rows)
		idx = slices.DeleteFunc(idx, func(i int) bool { return len(FilterRows(plain[i:i+1], q)) == 0 })
	}
	if v.SortCol < len(t.Columns) {
		by := t.SortBy[v.SortCol]
		var keys []sortKey
		if by == nil {
			keys = make([]sortKey, len(t.Rows))
			for _, i := range idx {
				keys[i] = keyOf(t.Rows[i][v.SortCol])
			}
		}
		slices.SortStableFunc(idx, func(a, b int) int {
			switch {
			case by != nil && v.Desc:
				return cmp.Compare(by[b], by[a])
			case by != nil:
				return cmp.Compare(by[a], by[b])
			}
			return compareKeys(keys[a], keys[b], v.Desc)
		})
	}
	v.orderOf, v.order = of, idx
	return idx
}

// orderOf is what the order of a table's rows depends on.
type orderOf struct {
	rows   *[]string // the first row
	n      int
	filter string
	col    int
	desc   bool
}

// Cells splits a row rectangle of t into its cells.
func (t *Table) Cells(row Rect) []Rect { return t.columns(row) }

// Table draws t in r, filtered and sorted as v says.
func (p *Painter) Table(dst *ebiten.Image, r Rect, t Table, v *TableView) {
	filter, header, _ := p.tableLayout(r)
	var e *TextEdit
	if v.Focused {
		e = &v.edit
	}
	p.TextBox(dst, filter, v.Filter, "filter", e)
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
	idx, shown := p.Shown(r, &t, v)
	for i, row := range shown {
		for j, c := range t.columns(row) {
			clr := color.Color(ColorText)
			if j > 0 {
				clr = ColorDim
			}
			p.Label(dst, p.fitCell(t.Rows[idx[i]][j], c), c.X+p.Pad(), c.Y+2*p.Scale, clr)
		}
	}
}
