package game

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/AbuDhabi/in-caeli/internal/sim"
)

const (
	saveExt        = ".sav"
	quickSaveName  = "quicksave"
	autosavePrefix = "autosave-"
)

// saveInfo describes one save file for the load screen.
type saveInfo struct {
	Name     string // file name without extension
	Path     string
	Modified time.Time
	Empire   string
	Date     sim.Time
	Err      error // set if the file cannot be read
}

// line is the save's text on the load screen.
func (s *saveInfo) line() string {
	var v sim.VersionError
	switch {
	case errors.As(s.Err, &v):
		return s.Name + "   from another version of the game, cannot be loaded"
	case s.Err != nil:
		return s.Name + "   cannot be read: " + s.Err.Error()
	}
	return fmt.Sprintf("%s   %s   %s   saved %s", s.Name, s.Empire, s.Date, s.Modified.Format("2006-01-02 15:04"))
}

// writeSave saves w as dir/name.sav. It writes a temporary file first so a
// failed save never destroys the previous one.
func writeSave(dir, name string, w *sim.World) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return fmt.Errorf("save: %w", err)
	}
	var b bytes.Buffer
	if err := w.Save(&b); err != nil {
		return err
	}
	path := filepath.Join(dir, name+saveExt)
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, b.Bytes(), 0o644); err != nil {
		return fmt.Errorf("save: %w", err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("save: %w", err)
	}
	return nil
}

// readSave loads the world saved at path.
func readSave(path string) (*sim.World, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return sim.Load(f)
}

// readSaveSummary returns a save's empire and date.
func readSaveSummary(path string) (string, sim.Time, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", 0, err
	}
	defer f.Close()
	h, err := sim.ReadSaveHeader(f)
	return h.Empire, h.Time, err
}

// listSaves returns the saves in dir, newest first. A missing folder has
// no saves.
func listSaves(dir string) []saveInfo {
	entries, _ := os.ReadDir(dir)
	var list []saveInfo
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), saveExt) {
			continue
		}
		s := saveInfo{Name: strings.TrimSuffix(e.Name(), saveExt), Path: filepath.Join(dir, e.Name())}
		if fi, err := e.Info(); err == nil {
			s.Modified = fi.ModTime()
		}
		s.Empire, s.Date, s.Err = readSaveSummary(s.Path)
		list = append(list, s)
	}
	slices.SortStableFunc(list, func(a, b saveInfo) int {
		if c := b.Modified.Compare(a.Modified); c != 0 {
			return c
		}
		return strings.Compare(b.Name, a.Name)
	})
	return list
}

// autosaveName names an autosave by its game date, so names sort in game order.
func autosaveName(t sim.Time) string {
	d := t.Date()
	return fmt.Sprintf("%sY%04d-M%02d", autosavePrefix, d.Year, d.Month)
}

// autosave saves w and deletes the oldest autosaves beyond keep.
func autosave(dir string, w *sim.World, keep int) error {
	if err := writeSave(dir, autosaveName(w.Time), w); err != nil {
		return err
	}
	// Oldest by file time, not by name: a new game's early dates sort
	// before an older game's late ones. No save is read.
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("list autosaves: %w", err)
	}
	type auto struct {
		name string
		mod  time.Time
	}
	var autos []auto
	for _, e := range entries {
		if n := e.Name(); !e.IsDir() && strings.HasPrefix(n, autosavePrefix) && strings.HasSuffix(n, saveExt) {
			fi, err := e.Info()
			if err != nil {
				continue
			}
			autos = append(autos, auto{n, fi.ModTime()})
		}
	}
	slices.SortFunc(autos, func(a, b auto) int {
		if c := b.mod.Compare(a.mod); c != 0 {
			return c
		}
		return strings.Compare(b.name, a.name)
	})
	for _, a := range autos[min(keep, len(autos)):] {
		if err := os.Remove(filepath.Join(dir, a.name)); err != nil {
			return fmt.Errorf("remove old autosave: %w", err)
		}
	}
	return nil
}

// autosaveDue reports whether the tick that reached time t should autosave.
func autosaveDue(t sim.Time, months int) bool {
	return months > 0 && t > 0 && t.IsMonthStart() && int64(t/sim.Month)%int64(months) == 0
}

// removeSave deletes a save file.
func removeSave(path string) error {
	if err := os.Remove(path); err != nil {
		return fmt.Errorf("delete save: %w", err)
	}
	return nil
}
