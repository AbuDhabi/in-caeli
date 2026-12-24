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

func TestFormatPoints(t *testing.T) {
	for _, tt := range []struct {
		v    float64
		want string
	}{{0, "0.0"}, {4.26, "4.3"}, {1234, "1,234"}} {
		if got := formatPoints(tt.v); got != tt.want {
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

func TestTipsComplete(t *testing.T) {
	for f := range sim.NumFacilityTypes {
		if facilityRoles[f] == "" {
			t.Errorf("%v has no tooltip text", f)
		}
	}
}

// What a facility's row says and whether it is a build button.
func TestFacilityState(t *testing.T) {
	w := setup{Seed: 7, Empire: "Test"}.newWorld()
	c := &w.Colonies[0]
	c.Facilities = [sim.NumFacilityTypes]bool{sim.Shipyard: true, sim.DefenseLaser: true}
	c.LaserDamage = 1000
	c.Queue = []sim.BuildItem{{Type: sim.Refinery, Progress: 5000}}
	for _, tt := range []struct {
		f     sim.FacilityType
		want  string
		build bool
	}{
		{sim.Shipyard, "built", false},
		{sim.DefenseLaser, "80% intact", false},
		{sim.Refinery, "queued, 25%", false},
		{sim.FieldGenerator, "has its own field", false},
		{sim.Fortifications, "30.0k, " + formatBuildTime(w.BuildDays(c, sim.Fortifications)), true},
	} {
		if text, _, build := facilityState(w, c, tt.f); text != tt.want || build != tt.build {
			t.Errorf("%v: %q, %v; want %q, %v", tt.f, text, build, tt.want, tt.build)
		}
	}
}

func TestStrainText(t *testing.T) {
	w := setup{Seed: 7, Empire: "Test"}.newWorld()
	c := &w.Colonies[0]
	c.Type = sim.StandardHabitat
	if text, tip, _ := strainText(w, c); text != "Health strain: ×1.65, gravity" || !strings.HasPrefix(tip, "1 + gravity +0.65.\n") {
		t.Errorf("%q, %q", text, tip)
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
		{sim.TechOrbitalAssembly, []string{"Engineering, spacecraft, core.\n", "Ships can carry a construction module"}},
		{sim.TechAntimatterCatalysis, []string{"Physics, energy.\n", "Industry +30%"}},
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
