package sim

import "testing"

func TestTimeString(t *testing.T) {
	tests := []struct {
		name string
		t    Time
		want string
	}{
		{"epoch", 0, "Y1 M01 D01 00:00"},
		{"one hour", Hour, "Y1 M01 D01 01:00"},
		{"minutes", 90 * Minute, "Y1 M01 D01 01:30"},
		{"end of month", Month - Hour, "Y1 M01 D30 23:00"},
		{"start of month 2", Month, "Y1 M02 D01 00:00"},
		{"end of year", Year - Hour, "Y1 M12 D30 23:00"},
		{"start of year 2", Year, "Y2 M01 D01 00:00"},
		{"year 500", 499*Year + 5*Month + 9*Day + 13*Hour, "Y500 M06 D10 13:00"},
	}
	for _, tt := range tests {
		if got := tt.t.String(); got != tt.want {
			t.Errorf("%s: String() = %q, want %q", tt.name, got, tt.want)
		}
	}
}

func TestBoundaries(t *testing.T) {
	tests := []struct {
		t                Time
		dayStart, mStart bool
	}{
		{0, true, true},
		{Hour, false, false},
		{Day, true, false},
		{Month - Hour, false, false},
		{Month, true, true},
		{499 * Year, true, true},
	}
	for _, tt := range tests {
		if got := tt.t.IsDayStart(); got != tt.dayStart {
			t.Errorf("%v IsDayStart = %v, want %v", tt.t, got, tt.dayStart)
		}
		if got := tt.t.IsMonthStart(); got != tt.mStart {
			t.Errorf("%v IsMonthStart = %v, want %v", tt.t, got, tt.mStart)
		}
	}
}
