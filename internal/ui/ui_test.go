package ui

import (
	"slices"
	"strings"
	"testing"
)

func TestVList(t *testing.T) {
	rows := VList(Rect{10, 20, 100, 65}, 5, 20)
	if len(rows) != 3 {
		t.Fatalf("%d rows fit, want 3", len(rows))
	}
	if rows[2] != (Rect{10, 60, 100, 20}) {
		t.Errorf("third row %+v", rows[2])
	}
	if n := len(VList(Rect{0, 0, 10, 100}, 2, 20)); n != 2 {
		t.Errorf("%d rows, want 2 (fewer than space)", n)
	}
}

func TestSplitsAndContains(t *testing.T) {
	r := Rect{0, 0, 100, 50}
	top, rest := r.SplitTop(10)
	if top != (Rect{0, 0, 100, 10}) || rest != (Rect{0, 10, 100, 40}) {
		t.Errorf("SplitTop: %+v %+v", top, rest)
	}
	left, right := r.SplitLeft(30)
	if left != (Rect{0, 0, 30, 50}) || right != (Rect{30, 0, 70, 50}) {
		t.Errorf("SplitLeft: %+v %+v", left, right)
	}
	if !r.Contains(0, 0) || r.Contains(100, 10) || r.Contains(-1, 10) {
		t.Error("Contains: edges wrong")
	}
	cols := HSplit(r, 4)
	if cols[3] != (Rect{75, 0, 25, 50}) {
		t.Errorf("HSplit: %+v", cols[3])
	}
}

func TestTooltipRect(t *testing.T) {
	screen := Rect{0, 0, 800, 600}
	tests := []struct {
		name   string
		mx, my float64
		want   Rect
	}{
		{"below right", 100, 100, Rect{110, 110, 200, 50}},
		{"flips left", 700, 100, Rect{490, 110, 200, 50}},
		{"flips up", 100, 580, Rect{110, 520, 200, 50}},
		{"clamped", 5, 5, Rect{15, 15, 200, 50}},
	}
	for _, tt := range tests {
		if got := TooltipRect(200, 50, tt.mx, tt.my, 10, screen); got != tt.want {
			t.Errorf("%s: %+v, want %+v", tt.name, got, tt.want)
		}
	}
}

func TestSortRows(t *testing.T) {
	rows := [][]string{{"b", "10"}, {"a", "9"}, {"C", "1,000"}, {"d", "50%"}}
	SortRows(rows, 1, false)
	if got := []string{rows[0][0], rows[1][0], rows[2][0], rows[3][0]}; !slices.Equal(got, []string{"a", "b", "d", "C"}) {
		t.Errorf("numeric sort: %v", got)
	}
	SortRows(rows, 0, true)
	if got := []string{rows[0][0], rows[1][0], rows[2][0], rows[3][0]}; !slices.Equal(got, []string{"d", "C", "b", "a"}) {
		t.Errorf("text sort descending, ignoring case: %v", got)
	}
}

func TestCompact(t *testing.T) {
	for _, tt := range []struct {
		v    float64
		want string
	}{{0, "0"}, {999, "999"}, {1000, "1.00k"}, {33600, "33.6k"}, {1.14e6, "1.14M"}, {4.025e6, "4.03M"}, {250e9, "250G"}} {
		got := Compact(tt.v)
		if got != tt.want {
			t.Errorf("Compact(%g) = %q, want %q", tt.v, got, tt.want)
		}
		if back, ok := number(got); !ok || back < tt.v*0.99 || back > tt.v*1.01 {
			t.Errorf("number(%q) = %g, %v", got, back, ok)
		}
	}
}

func TestFilterRows(t *testing.T) {
	rows := [][]string{{"farm", "food"}, {"mine", "metals"}, {"factory", "Components"}}
	if got := FilterRows(rows, " COMP "); len(got) != 1 || got[0][0] != "factory" {
		t.Errorf("filter comp: %v", got)
	}
	if got := FilterRows(rows, ""); len(got) != 3 {
		t.Errorf("empty filter: %v", got)
	}
	if got := FilterRows(rows, "zzz"); len(got) != 0 {
		t.Errorf("no match: %v", got)
	}
}

func TestSlider(t *testing.T) {
	r := Rect{X: 100, Y: 0, W: 200, H: 20}
	tests := []struct {
		x, want float64
	}{{100, 0}, {300, 10}, {200, 5}, {209, 5}, {211, 6}, {50, 0}, {400, 10}}
	for _, tt := range tests {
		if got := SliderValue(r, tt.x, 0, 10, 1); got != tt.want {
			t.Errorf("SliderValue at x=%g: %g, want %g", tt.x, got, tt.want)
		}
	}
	for v := 0.0; v <= 10; v++ {
		if got := SliderValue(r, SliderX(r, v, 0, 10), 0, 10, 1); got != v {
			t.Errorf("round trip %g gives %g", v, got)
		}
	}
}

func TestScrollStart(t *testing.T) {
	for _, tt := range []struct {
		scroll float64
		n, fit int
		want   int
	}{{0, 10, 4, 0}, {3, 10, 4, 3}, {9, 10, 4, 6}, {-2, 10, 4, 0}, {5, 3, 4, 0}} {
		if got := ScrollStart(tt.scroll, tt.n, tt.fit); got != tt.want {
			t.Errorf("ScrollStart(%g, %d, %d) = %d, want %d", tt.scroll, tt.n, tt.fit, got, tt.want)
		}
	}
}

func TestFit(t *testing.T) {
	fonts, err := LoadFonts()
	if err != nil {
		t.Fatal(err)
	}
	p := &Painter{Fonts: fonts, Scale: 1}
	long := "room-temperature superconductors and other wonders"
	tests := []struct {
		name string
		s    string
		w    float64
		want string
	}{
		{"short fits wide", "Physics", 500, "Physics"},
		{"nothing fits", long, 0, ""},
	}
	for _, tt := range tests {
		if got := p.Fit(tt.s, tt.w); got != tt.want {
			t.Errorf("%s: Fit(%q, %g) = %q, want %q", tt.name, tt.s, tt.w, got, tt.want)
		}
	}
	const narrow = 80
	got := p.Fit(long, narrow)
	if !strings.HasSuffix(got, "…") {
		t.Errorf("Fit(%q, %d) = %q, want it to end in …", long, narrow, got)
	}
	if w, _ := p.Measure(got); w > narrow {
		t.Errorf("Fit(%q, %d) = %q, which measures %g, want <= %d", long, narrow, got, w, narrow)
	}
}

func TestTableTip(t *testing.T) {
	p := fontPainter(t)
	r := Rect{W: 300, H: 300}
	tb := &Table{Columns: []string{"A", "B"}, Rows: [][]string{{"x", "2"}, {"y", "1"}},
		Tips: []string{"", "column B"}, CellTip: func(row, _ int) string { return []string{"row x", "row y"}[row] }}
	_, header, body := p.tableLayout(r)
	rowY := func(i int) float64 { return body.Y + (float64(i)+0.5)*p.RowHeight() }
	tests := []struct {
		name string
		v    TableView
		x, y float64
		want string
	}{
		{"header without tip", TableView{}, 10, header.Y + 1, ""},
		{"header with tip", TableView{}, 200, header.Y + 1, "column B"},
		{"first row", TableView{}, 10, rowY(0), "row x"},
		{"sorted by B: y first", TableView{SortCol: 1}, 10, rowY(0), "row y"},
		{"filtered to y", TableView{Filter: "y"}, 10, rowY(0), "row y"},
		{"below the rows", TableView{}, 10, rowY(5), ""},
	}
	for _, tt := range tests {
		if got := p.Tip(r, tb, &tt.v, tt.x, tt.y); got != tt.want {
			t.Errorf("%s: Tip = %q, want %q", tt.name, got, tt.want)
		}
	}
}
