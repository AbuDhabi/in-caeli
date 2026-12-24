package game

import (
	"bytes"
	"compress/gzip"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

func names(list []saveInfo) []string {
	var n []string
	for _, s := range list {
		n = append(n, s.Name)
	}
	return n
}

func TestSaveList(t *testing.T) {
	dir := t.TempDir()
	w := &sim.World{Empire: "Union"}
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	for i, n := range []string{"b", "a", "c"} {
		if err := writeSave(dir, n, w); err != nil {
			t.Fatal(err)
		}
		os.Chtimes(dir+"/"+n+saveExt, base, base.Add(time.Duration(i)*time.Hour))
	}
	os.WriteFile(dir+"/broken"+saveExt, []byte("x"), 0o644)
	os.Chtimes(dir+"/broken"+saveExt, base, base.Add(-time.Hour))
	list := listSaves(dir)
	if got, want := names(list), []string{"c", "a", "b", "broken"}; !slices.Equal(got, want) {
		t.Errorf("order %v, want %v", got, want)
	}
	if list[0].Empire != "Union" || list[3].Err == nil {
		t.Errorf("metadata %+v", list)
	}
	if len(listSaves(dir+"/missing")) != 0 {
		t.Error("missing folder has saves")
	}
}

// A save of the version before is listed, says why it cannot be loaded, and
// is refused.
func TestOldVersionRefused(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "old"+saveExt)
	var b bytes.Buffer
	zw := gzip.NewWriter(&b)
	fmt.Fprintf(zw, `{"version": %d, "rng": "", "world": {"Empire": "Union", "Time": 0}}`, sim.SaveVersion-1)
	zw.Close()
	if err := os.WriteFile(path, b.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	list := listSaves(dir)
	if len(list) != 1 || !strings.Contains(list[0].line(), "another version") {
		t.Errorf("listed %+v", list)
	}
	var v sim.VersionError
	if _, err := readSave(path); !errors.As(err, &v) || int(v) != sim.SaveVersion-1 {
		t.Errorf("err = %v", err)
	}
}

func TestAutosaveRotation(t *testing.T) {
	dir := t.TempDir()
	w := &sim.World{}
	writeSave(dir, "mine", w)
	for m := 1; m <= 7; m++ {
		w.Time = sim.Time(m) * sim.Month
		if err := autosave(dir, w, 3); err != nil {
			t.Fatal(err)
		}
	}
	got := names(listSaves(dir))
	slices.Sort(got)
	want := []string{autosaveName(5 * sim.Month), autosaveName(6 * sim.Month), autosaveName(7 * sim.Month), "mine"}
	if !slices.Equal(got, want) {
		t.Errorf("saves %v, want %v", got, want)
	}
}

// TestAutosaveNewGame checks that a new game's autosaves survive an older
// game's autosaves with later dates.
func TestAutosaveNewGame(t *testing.T) {
	dir := t.TempDir()
	old := &sim.World{}
	past := time.Now().Add(-time.Hour)
	for y := 100; y < 103; y++ {
		old.Time = sim.Time(y*12) * sim.Month
		if err := autosave(dir, old, 3); err != nil {
			t.Fatal(err)
		}
		os.Chtimes(filepath.Join(dir, autosaveName(old.Time)+saveExt), past, past)
	}
	w := &sim.World{}
	for m := 1; m <= 2; m++ {
		w.Time = sim.Time(m) * sim.Month
		if err := autosave(dir, w, 3); err != nil {
			t.Fatal(err)
		}
	}
	got := names(listSaves(dir))
	for _, want := range []string{autosaveName(sim.Month), autosaveName(2 * sim.Month)} {
		if !slices.Contains(got, want) {
			t.Errorf("new game's %s deleted; saves %v", want, got)
		}
	}
	if len(got) != 3 {
		t.Errorf("kept %d autosaves, want 3: %v", len(got), got)
	}
}

func TestAutosaveDue(t *testing.T) {
	tests := []struct {
		t      sim.Time
		months int
		want   bool
	}{
		{12 * sim.Month, 12, true},
		{6 * sim.Month, 12, false},
		{12*sim.Month + sim.Hour, 12, false},
		{3 * sim.Month, 1, true},
		{12 * sim.Month, 0, false},
		{0, 12, false},
	}
	for _, tt := range tests {
		if got := autosaveDue(tt.t, tt.months); got != tt.want {
			t.Errorf("autosaveDue(%v, %d) = %v", tt.t, tt.months, got)
		}
	}
}

func TestSetupDeterministic(t *testing.T) {
	s := setup{Seed: 42, Empire: "Union", Luck: sim.LuckKind}
	a, b := s.newWorld(), s.newWorld()
	var ba, bb bytes.Buffer
	a.Save(&ba)
	b.Save(&bb)
	if !bytes.Equal(ba.Bytes(), bb.Bytes()) {
		t.Error("same setup gave different worlds")
	}
	if a.Empire != "Union" || a.Research.Luck != sim.LuckKind || a.Seed != 42 {
		t.Errorf("setup not applied: %q %v %d", a.Empire, a.Research.Luck, a.Seed)
	}
	if c := (setup{Seed: 43}).newWorld(); reflect.DeepEqual(c.Bodies, a.Bodies) {
		t.Error("different seeds gave the same system")
	}
}
