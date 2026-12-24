package game

import (
	"strconv"
	"strings"
	"testing"

	"github.com/AbuDhabi/in-caeli/internal/sim"
	"github.com/AbuDhabi/in-caeli/internal/ui"
)

func TestFormatNumber(t *testing.T) {
	for _, tt := range []struct {
		v    float64
		want string
	}{{0, "0"}, {999, "999"}, {1000, "1,000"}, {1234567.6, "1,234,568"}, {-45000, "-45,000"}} {
		if got := formatNumber(tt.v); got != tt.want {
			t.Errorf("formatNumber(%g) = %q, want %q", tt.v, got, tt.want)
		}
	}
}

func TestFormatPercent(t *testing.T) {
	for _, tt := range []struct {
		v    float64
		want string
	}{{0, "0%"}, {1, "100%"}, {0.5, "50%"}, {0.0011, "0.11%"}, {0.0000396, "0.004%"}} {
		if got := formatPercent(tt.v); got != tt.want {
			t.Errorf("%g: %q, want %q", tt.v, got, tt.want)
		}
	}
}

func TestScrollRows(t *testing.T) {
	rows := make([]item, 10)
	for i := range rows {
		rows[i] = item{r: ui.Rect{Y: float64(i) * 10, H: 8}, text: strconv.Itoa(i)}
	}
	// Room for 4 rows (y 0 to 38): 3 rows and the hidden count.
	got, top := scrollRows(rows, 5, 38, 10)
	if top != 5 || len(got) != 4 || got[0].text != "5" || got[0].r.Y != 0 || got[3].text != "5 above, 2 below (scroll)" {
		t.Errorf("scrolled 5: top %g, %v", top, got)
	}
	if _, top := scrollRows(rows, 99, 38, 10); top != 7 {
		t.Errorf("scroll past the end: top %g, want 7", top)
	}
	if got, top := scrollRows(rows, 3, 1000, 10); len(got) != 10 || top != 0 {
		t.Error("all fit: should not scroll")
	}
}

func TestFacilityTip(t *testing.T) {
	for _, tt := range []struct {
		t    sim.FacilityType
		p    sim.Resource
		want []string
	}{
		{sim.Factory, sim.Electronics, []string{"Makes 100,000 t/day electronics from 200,000 silicates, 20,000 rare elements.", "Staff 1.00 million, power 80 MW.", "Build: 5,000,000 silicates, 1,000,000 alloys, 1,000,000 components, 50,000 electronics; 2.0 years with one yard."}},
		{sim.Farm, sim.Food, []string{"Makes 4,000 t/day food.", "Feeds"}},
		{sim.HabitatModule, 0, []string{"Houses"}},
		{sim.AutomatedFactory, sim.Components, []string{"Makes 400,000 t/day components", "Staff 0, power 400 MW."}},
		{sim.AutomatedNuclearPlant, 0, []string{"Supplies 500 MW", "Staff 0"}},
	} {
		got := facilityTip(tt.t, tt.p)
		for _, w := range tt.want {
			if !strings.Contains(got, w) {
				t.Errorf("%v: %q lacks %q", tt.t, got, w)
			}
		}
	}
}

func TestTipsComplete(t *testing.T) {
	for f := range sim.NumFacilityTypes {
		if facilityRoles[f] == "" && len(sim.Facilities[f].Recipes) == 0 {
			t.Errorf("%v has no tooltip text", f)
		}
	}
}

func TestFacilityTableDeposits(t *testing.T) {
	w := &sim.World{Bodies: []sim.Body{{Parent: sim.NoBody, Kind: sim.KindGasGiant, Habitability: 1, Deposits: []sim.Deposit{
		{Resource: sim.Metals, Amount: 2.5e6}, {Resource: sim.Silicates, Amount: 4e3}, {Resource: sim.Helium3, Amount: 5e3}, {Resource: sim.Volatiles}}}}}
	c := &sim.Colony{Facilities: []sim.Facility{{Type: sim.Mine, Product: sim.Metals, Count: 3, Weight: 0.5}, {Type: sim.Farm, Product: sim.Food, Count: 1, Weight: 100}}}
	table, _ := facilityTable(w, c)
	got := map[string]int{}
	for _, r := range table.Rows {
		got[strings.Join(r, "|")]++
	}
	for _, want := range [][]string{
		{"mine", icon(sim.Metals) + " (2.50 Mt)", "3", "0%", "0.5", "0"},
		{"farm", icon(sim.Food), "1", "0%", "100", "0"},
		{"mine", icon(sim.Silicates) + " (4.0 kt)", "0", "", "", "0"}, // a target can be set
		{"mine", icon(sim.Helium3) + " (5.0 kt)", "0", "", "", ""},    // needs its technology
		{"school", "", "0", "", "", "0"},
	} {
		if n := got[strings.Join(want, "|")]; n != 1 {
			t.Errorf("%d rows %v, want 1", n, want)
		}
	}
}

func TestFormatTonnes(t *testing.T) {
	for _, tt := range []struct {
		v    float64
		want string
	}{{12, "12 t"}, {4e3, "4.0 kt"}, {2.5e6, "2.50 Mt"}, {7.1e10, "71.00 Gt"}, {2.17e15, "2.17 Pt"}} {
		if got := formatTonnes(tt.v); got != tt.want {
			t.Errorf("formatTonnes(%g) = %q, want %q", tt.v, got, tt.want)
		}
	}
}

func TestScrollRowsGroupsButtons(t *testing.T) {
	// Five rows of a label and a button side by side, room for three lines.
	var rows []item
	for i := range 5 {
		y := float64(i) * 10
		rows = append(rows, item{r: ui.Rect{Y: y, W: 50, H: 8}, text: strconv.Itoa(i)}, item{r: ui.Rect{X: 50, Y: y, W: 10, H: 8}, text: "x"})
	}
	got, top := scrollRows(rows, 1, 28, 10)
	// Two rows fit above the hidden count: rows 1 and 2, each with its button.
	if top != 1 || len(got) != 5 || got[0].text != "1" || got[1].text != "x" || got[1].r.Y != 0 || got[2].text != "2" || got[2].r.Y != 10 {
		t.Fatalf("top %g, %v", top, got)
	}
	if last := got[4]; last.text != "1 above, 2 below (scroll)" || last.r.W != 60 {
		t.Errorf("count row %+v", last)
	}
}

func TestTechTip(t *testing.T) {
	tests := []struct {
		id   sim.TechID
		want []string
	}{
		{sim.TechOrbitalAssembly, []string{"Engineering, spacecraft, core, known from the start.\n", "Shipyards can be built, and ships"}},
		{sim.TechAntimatterCatalysis, []string{"Physics, energy.\n", "Nuclear power output +30%"}},
	}
	for _, tt := range tests {
		got := techTip(tt.id)
		for _, w := range tt.want {
			if !strings.Contains(got, w) {
				t.Errorf("%v: tip %q lacks %q", tt.id, got, w)
			}
		}
	}
}

func TestComponentTip(t *testing.T) {
	tests := []struct {
		c    sim.ComponentType
		want []string
	}{
		{sim.CompThermalRocket, []string{"Mass ", "Thrust ", "exhaust 9 km/s"}},
		{sim.CompTank, []string{"Propellant "}},
	}
	for _, tt := range tests {
		got := componentTip(&sim.ShipComponents[tt.c])
		for _, w := range tt.want {
			if !strings.Contains(got, w) {
				t.Errorf("%v: tip %q lacks %q", tt.c, got, w)
			}
		}
	}
}

func TestNeedColor(t *testing.T) {
	for _, tc := range []struct {
		v    float64
		want any
	}{
		{0, colorHardship},
		{0.79, colorHardship},
		{0.8, colorText},
		{0.94, colorText},
		{0.95, colorProsperous},
		{1, colorProsperous},
	} {
		if got := needColor(tc.v); got != tc.want {
			t.Errorf("needColor(%g) = %v, want %v", tc.v, got, tc.want)
		}
	}
}
