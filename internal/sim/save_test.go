package sim

import (
	"bytes"
	"compress/gzip"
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
