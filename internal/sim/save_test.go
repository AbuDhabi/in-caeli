package sim

import (
	"bytes"
	"compress/gzip"
	"io"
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
	a.Research.Focus = new(Engineering) // non-core draws use the RNG
	run(a, ticks)

	b := testWorld()
	b.Seed = 7
	b.Research.Focus = new(Engineering)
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

// A save from before the central government had a faction of its own gives it
// the one of the capital.
func TestOldCentralGovernment(t *testing.T) {
	w := testWorld()
	w.SetStartFaction(Moralists)
	w.Central = Government{Faction: Militarists}
	for _, old := range []bool{false, true} {
		zr, err := gzip.NewReader(bytes.NewReader(encode(t, w)))
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(zr)
		if err != nil {
			t.Fatal(err)
		}
		want := Militarists
		if old {
			want = Moralists
			data = bytes.Replace(data, []byte(`"Central":`), []byte(`"Unknown":`), 1)
		}
		var b bytes.Buffer
		zw := gzip.NewWriter(&b)
		zw.Write(data)
		zw.Close()
		if got, err := Load(&b); err != nil || got.Ruling() != want {
			t.Errorf("old %v: %v, %v", old, got.Ruling(), err)
		}
	}
}

// TestOldFactions checks what a save from before there were more than three
// factions gets: the starting technologies and the factions it has seen reason
// for.
func TestOldFactions(t *testing.T) {
	for _, old := range []bool{false, true} {
		w := testWorld()
		r := &w.Research
		r.Known[TechSpaceIndustry], r.Known[TechMassPolitics] = false, false
		r.Known[TechDigitalGovernment] = true
		w.Polities = []Polity{{ID: 1, Level: 5, Contact: Found}, {ID: 2, Level: MachineLevel}}
		w.TradeAuto.Mode, w.Classes = Manual, nil
		zr, err := gzip.NewReader(bytes.NewReader(encode(t, w)))
		if err != nil {
			t.Fatal(err)
		}
		data, err := io.ReadAll(zr)
		if err != nil {
			t.Fatal(err)
		}
		if old {
			data = bytes.Replace(data, []byte(`"Risen":`), []byte(`"Unknown":`), 1)
			data = bytes.Replace(data, []byte(`"TradeAuto":`), []byte(`"Unknown2":`), 1)
		}
		var b bytes.Buffer
		zw := gzip.NewWriter(&b)
		zw.Write(data)
		zw.Close()
		got, err := Load(&b)
		if err != nil {
			t.Fatal(err)
		}
		for f := BaseFactions; f < NumFactions; f++ {
			if want := old && (f == Uprights || f == Xenophobes || f == Luddites); got.FactionRisen(f) != want {
				t.Errorf("old %v: %v exist: %v", old, f, !want)
			}
		}
		if auto := got.TradeAuto.Mode == Automatic; auto != old || (got.ClassIndex(freighter) >= 0) != old {
			t.Errorf("old %v: trade automatic %v, freighter at %d", old, auto, got.ClassIndex(freighter))
		}
		if got.Research.Known[TechSpaceIndustry] != old || got.ComponentAvailable(CompHull) != old {
			t.Errorf("old %v: space industry known %v", old, !old)
		}
	}
}

func TestLoadVersion(t *testing.T) {
	var b bytes.Buffer
	zw := gzip.NewWriter(&b)
	zw.Write([]byte(`{"version": 999, "world": {}}`))
	zw.Close()
	_, err := Load(&b)
	if err == nil || !strings.Contains(err.Error(), "format 999") {
		t.Errorf("err = %v", err)
	}
	if _, err := Load(strings.NewReader("not gzip")); err == nil {
		t.Error("loaded garbage")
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
		{"wrong version", `{"version": 999, "world": {"Empire": "X", "Time": 5}}`, "format 999"},
		{"no version", `{"world": {"Empire": "X"}}`, "format 0"},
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
