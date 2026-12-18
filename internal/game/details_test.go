package game

import (
	"slices"
	"testing"
)

// TestWrapDetails checks how details lines wrap to the panel width.
func TestWrapDetails(t *testing.T) {
	tests := []struct {
		name string
		s    string
		cols int
		want []string
	}{
		{
			name: "short line kept as is",
			s:    "Deposit     gold, 3.4 Gt",
			cols: 30,
			want: []string{"Deposit     gold, 3.4 Gt"},
		},
		{
			name: "label value line wraps under value after a comma",
			s:    "Deposit     rare elements, 1.2 Gt, access 2",
			cols: 30,
			want: []string{
				"Deposit     rare elements,",
				"            1.2 Gt, access 2",
			},
		},
		{
			name: "no comma break that leaves the line under half full",
			s:    "  thick air, 1.5 atm and some more problems",
			cols: 30,
			want: []string{
				"  thick air, 1.5 atm and some",
				"    more problems",
			},
		},
		{
			name: "indented line wraps with four spaces",
			s:    "  long problem text here that wraps",
			cols: 20,
			want: []string{
				"  long problem text",
				"    here that wraps",
			},
		},
		{
			name: "multibyte runes counted not bytes",
			s:    "Mass        1.5 M⊕ and more words",
			cols: 27,
			want: []string{
				"Mass        1.5 M⊕ and more",
				"            words",
			},
		},
		{
			name: "word longer than cols left whole",
			s:    "Supercalifragilisticexpialidocious",
			cols: 10,
			want: []string{"Supercalifragilisticexpialidocious"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := wrapDetails(tt.s, tt.cols)
			if !slices.Equal(got, tt.want) {
				t.Errorf("wrapDetails(%q, %d) = %q, want %q", tt.s, tt.cols, got, tt.want)
			}
		})
	}
}
