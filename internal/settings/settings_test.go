package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, content string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestLoad(t *testing.T) {
	t.Run("missing file", func(t *testing.T) {
		s, msgs := Load(filepath.Join(t.TempDir(), "none.json"))
		if s != Defaults() || msgs != nil {
			t.Errorf("got %+v %v", s, msgs)
		}
	})
	t.Run("missing and unknown keys", func(t *testing.T) {
		s, msgs := Load(write(t, `{"display": {"fullscreen": true}, "audio": {"master": 0.2}}`))
		want := Defaults()
		want.Display.Fullscreen = true
		if s != want || msgs != nil {
			t.Errorf("got %+v %v", s, msgs)
		}
	})
	t.Run("out of range", func(t *testing.T) {
		s, msgs := Load(write(t, `{"display": {"window_width": 100, "ui_scale": 5}, "saves": {"autosave_keep": 0}}`))
		if s.Display.WindowWidth != 800 || s.Display.UIScale != 2 || s.Saves.AutosaveKeep != 1 || len(msgs) != 3 {
			t.Errorf("got %+v %v", s, msgs)
		}
	})
	t.Run("bad JSON", func(t *testing.T) {
		p := write(t, `{"display": `)
		s, msgs := Load(p)
		if s != Defaults() || len(msgs) != 1 {
			t.Errorf("got %+v %v", s, msgs)
		}
		if _, err := os.Stat(p + ".bad"); err != nil {
			t.Errorf("bad file not kept: %v", err)
		}
		if _, err := os.Stat(p); err == nil {
			t.Error("bad file not moved away")
		}
	})
}

func TestSaveRoundTrip(t *testing.T) {
	p := filepath.Join(t.TempDir(), "sub", "settings.json")
	s := Defaults()
	s.Controls.InvertZoom = true
	s.Saves.AutosaveMonths = 3
	if err := s.Save(p); err != nil {
		t.Fatal(err)
	}
	got, msgs := Load(p)
	if got != s || msgs != nil {
		t.Errorf("got %+v %v", got, msgs)
	}
}
