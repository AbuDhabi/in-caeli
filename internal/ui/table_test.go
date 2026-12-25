package ui

import (
	"slices"
	"testing"
)

// fontPainter returns a painter that can measure text.
func fontPainter(t *testing.T) *Painter {
	t.Helper()
	fonts, err := LoadFonts()
	if err != nil {
		t.Fatal(err)
	}
	return &Painter{Fonts: fonts, Scale: 1}
}

// A column can sort by values other than its text, and cells have tooltips of
// their own.
func TestTableCells(t *testing.T) {
	p := fontPainter(t)
	table := Table{Columns: []string{"a", "b"}, Rows: [][]string{{"x", "calm"}, {"y", "anarchy"}, {"z", "strikes"}},
		SortBy:  map[int][]float64{1: {90, 5, 40}},
		CellTip: func(row, col int) string { return []string{"", "cell"}[col] }}
	r := Rect{W: 200, H: 400}
	for desc, want := range map[bool][]int{false: {1, 2, 0}, true: {0, 2, 1}} {
		v := &TableView{SortCol: 1, Desc: desc}
		idx, rows := p.Shown(r, &table, v)
		if !slices.Equal(idx, want) {
			t.Errorf("descending %v: rows %v, want %v", desc, idx, want)
		}
		if desc {
			y := rows[1].Y + 1
			if a, b := p.Tip(r, &table, v, 10, y), p.Tip(r, &table, v, 150, y); a != "" || b != "cell" {
				t.Errorf("tooltips %q and %q", a, b)
			}
		}
	}

	// The tooltip of a cut cell starts with its text.
	long := "a text that is much too long for its cell"
	table.Rows[1][1], table.Rows[1][0] = long, long
	v := &TableView{SortCol: 1}
	_, rows := p.Shown(r, &table, v)
	y := rows[0].Y + 1
	if a, b := p.Tip(r, &table, v, 10, y), p.Tip(r, &table, v, 150, y); a != long || b != long+"\ncell" {
		t.Errorf("tooltips of cut cells: %q and %q", a, b)
	}
}
