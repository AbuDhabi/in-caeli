package sim

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"math"
	"strings"
	"testing"
)

func encode(t *testing.T, w *World) []byte {
	t.Helper()
	var b bytes.Buffer
	if err := w.Save(&b); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestSaveRoundTrip(t *testing.T) {
	const ticks = 400 * 24 // past a few breakthroughs and a year boundary
	run := func(w *World, n int) {
		for range n {
			w.Tick()
		}
	}
	a := testWorld()
	a.Seed = 7
	a.Research.Focus[Engineering] = 5 // non-core draws use the RNG
	run(a, ticks)

	b := testWorld()
	b.Seed = 7
	b.Research.Focus[Engineering] = 5
	run(b, ticks/2)
	loaded, err := Load(bytes.NewReader(encode(t, b)))
	if err != nil {
		t.Fatal(err)
	}
	run(loaded, ticks-ticks/2)

	if !bytes.Equal(encode(t, a), encode(t, loaded)) {
		t.Error("save, load, run differs from run")
	}
}

func TestLoadVersion(t *testing.T) {
	var b bytes.Buffer
	zw := gzip.NewWriter(&b)
	zw.Write([]byte(`{"version": 999, "world": {}}`))
	zw.Close()
	_, err := Load(&b)
	if err == nil || !strings.Contains(err.Error(), "version 999") {
		t.Errorf("err = %v", err)
	}
	if _, err := Load(strings.NewReader("not gzip")); err == nil {
		t.Error("loaded garbage")
	}
}

func TestMigrateTerraform(t *testing.T) {
	w := solarWorld()
	var c Colony
	if err := json.Unmarshal([]byte(`{"Terraform": 4}`), &c); err != nil {
		t.Fatal(err)
	}
	w.Colonies = append(w.Colonies, c)
	w.migrate()
	got := &w.Colonies[len(w.Colonies)-1]
	if got.Terraform[TerraformAtmosphere] != 1 || got.AtmTarget != 3 || got.OldTerraform != 0 {
		t.Errorf("old thickening became weights %v, target %g", got.Terraform, got.AtmTarget)
	}
	w.Bodies[1].Kind, w.Bodies[1].Mass = KindRocky, EarthMass
	w.Bodies[2].Mass = 0.107 * EarthMass
	w.migrate()
	if !w.Bodies[1].MagneticField || w.Bodies[2].MagneticField {
		t.Errorf("fields: Terra %v, Mars %v", w.Bodies[1].MagneticField, w.Bodies[2].MagneticField)
	}
}

func TestReadSaveHeader(t *testing.T) {
	w := testWorld()
	w.Empire = "Ærø Ünion"
	w.Time = 1234 * Hour
	h, err := ReadSaveHeader(bytes.NewReader(encode(t, w)))
	if err != nil || h.Empire != w.Empire || h.Time != w.Time {
		t.Errorf("save: %+v, %v; want %q at %d", h, err, w.Empire, w.Time)
	}

	gz := func(s string) *bytes.Reader {
		var b bytes.Buffer
		zw := gzip.NewWriter(&b)
		zw.Write([]byte(s))
		zw.Close()
		return bytes.NewReader(b.Bytes())
	}
	for _, tt := range []struct{ name, data, err string }{
		{"wrong version", `{"version": 999, "world": {"Empire": "X", "Time": 5}}`, "version 999"},
		{"no version", `{"world": {"Empire": "X"}}`, "version 0"},
		{"no world", `{"version": 1, "rng": "AA=="}`, "no world"},
		{"not an object", `[1, 2]`, "not a save"},
	} {
		if _, err := ReadSaveHeader(gz(tt.data)); err == nil || !strings.Contains(err.Error(), tt.err) {
			t.Errorf("%s: err = %v, want %q", tt.name, err, tt.err)
		}
	}
	if _, err := ReadSaveHeader(strings.NewReader("not gzip")); err == nil {
		t.Error("read garbage")
	}
}

func TestConvertBuildProgress(t *testing.T) {
	w := &World{Classes: StartingClasses(), Colonies: []Colony{{
		Queue:     []BuildItem{{Type: Farm, Product: Food, Paid: true, Progress: 1000}}, // half of the old 2000 points
		ShipQueue: []ShipOrder{{Class: 0, Paid: true, Progress: 20}},                    // one old tonne's work
	}}}
	w.convertBuildProgress()
	c := &w.Colonies[0]
	if got, want := c.Queue[0].Progress, Facilities[Farm].Work/2; math.Abs(got-want) > 1e-9*want {
		t.Errorf("farm progress %g, want %g yard-days", got, want)
	}
	if got := c.ShipQueue[0].Progress; math.Abs(got-ShipDaysPerTonne) > 1e-9 {
		t.Errorf("ship progress %g, want %g shipyard-days", got, ShipDaysPerTonne)
	}
	if !w.YardDays {
		t.Error("world not marked as converted")
	}
}
