// Package settings reads and writes the application settings file.
// See docs/settings.md.
package settings

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Settings are the application settings that the game uses so far.
type Settings struct {
	Display  Display  `json:"display"`
	UI       UI       `json:"ui"`
	Saves    Saves    `json:"saves"`
	Audio    Audio    `json:"audio"`
	Controls Controls `json:"controls"`
}

type Display struct {
	Fullscreen   bool    `json:"fullscreen"`
	WindowWidth  int     `json:"window_width"`  // px
	WindowHeight int     `json:"window_height"` // px
	VSync        bool    `json:"vsync"`
	UIScale      float64 `json:"ui_scale"`
}

type UI struct {
	TooltipDelayMS int  `json:"tooltip_delay_ms"` // ms
	EdgeScroll     bool `json:"edge_scroll"`
	ZoomToCursor   bool `json:"zoom_to_cursor"`
	// Autopause maps event kind keys (sim.EventKind.Key) to whether that
	// kind pauses; kinds not listed keep the default (urgent ones pause).
	Autopause map[string]bool `json:"autopause,omitempty"`
}

type Saves struct {
	AutosaveMonths int `json:"autosave_months"` // 0 is off
	AutosaveKeep   int `json:"autosave_keep"`
}

// Audio volumes are linear gains from 0 (silent) to 1.
type Audio struct {
	Master float64 `json:"master"`
	Music  float64 `json:"music"`
}

type Controls struct {
	InvertZoom bool    `json:"invert_zoom"`
	PanSpeed   float64 `json:"pan_speed"` // multiplier
}

// Defaults returns the default settings.
func Defaults() Settings {
	return Settings{
		Display:  Display{WindowWidth: 1280, WindowHeight: 720, VSync: true, UIScale: 1},
		UI:       UI{TooltipDelayMS: 2000, ZoomToCursor: true},
		Saves:    Saves{AutosaveMonths: 12, AutosaveKeep: 5},
		Audio:    Audio{Master: 0.8, Music: 0.6},
		Controls: Controls{PanSpeed: 1},
	}
}

// Dir returns the game's folder in the user's config directory.
func Dir() (string, error) {
	d, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("config dir: %w", err)
	}
	return filepath.Join(d, "in-caeli"), nil
}

// Load reads the settings file at path. It never fails: a missing file gives
// the defaults, missing keys take their defaults, unknown keys are ignored,
// and out-of-range values are clamped. A file that is not valid JSON is
// renamed to path+".bad" and the defaults are used. The returned messages
// describe every problem, for the log and the player.
func Load(path string) (Settings, []string) {
	s := Defaults()
	data, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return s, nil
	}
	if err != nil {
		return s, []string{fmt.Sprintf("cannot read settings, using defaults: %v", err)}
	}
	if err := json.Unmarshal(data, &s); err != nil {
		msg := fmt.Sprintf("settings file is damaged (%v); using defaults, old file kept as %s.bad", err, filepath.Base(path))
		if err := os.Rename(path, path+".bad"); err != nil {
			msg += fmt.Sprintf(" (rename failed: %v)", err)
		}
		return Defaults(), []string{msg}
	}
	return s, s.clamp()
}

// clamp moves out-of-range values into range and reports each one.
func (s *Settings) clamp() []string {
	var msgs []string
	clampInt := func(key string, v *int, lo, hi int) {
		if c := min(max(*v, lo), hi); c != *v {
			msgs = append(msgs, fmt.Sprintf("setting %s = %d out of range %d to %d, using %d", key, *v, lo, hi, c))
			*v = c
		}
	}
	clampInt("display.window_width", &s.Display.WindowWidth, 800, 7680)
	clampInt("display.window_height", &s.Display.WindowHeight, 600, 4320)
	clampInt("saves.autosave_months", &s.Saves.AutosaveMonths, 0, 120)
	clampInt("saves.autosave_keep", &s.Saves.AutosaveKeep, 1, 50)
	clampInt("ui.tooltip_delay_ms", &s.UI.TooltipDelayMS, 0, 2000)
	clampFloat := func(key string, v *float64, lo, hi float64) {
		if c := min(max(*v, lo), hi); c != *v {
			msgs = append(msgs, fmt.Sprintf("setting %s = %g out of range %g to %g, using %g", key, *v, lo, hi, c))
			*v = c
		}
	}
	clampFloat("display.ui_scale", &s.Display.UIScale, 0.75, 2)
	clampFloat("controls.pan_speed", &s.Controls.PanSpeed, 0.25, 4)
	clampFloat("audio.master", &s.Audio.Master, 0, 1)
	clampFloat("audio.music", &s.Audio.Music, 0, 1)
	return msgs
}

// Save writes the settings to path, creating its folder.
func (s Settings) Save(path string) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return fmt.Errorf("save settings: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("save settings: %w", err)
	}
	if err := os.WriteFile(path, append(data, '\n'), 0o644); err != nil {
		return fmt.Errorf("save settings: %w", err)
	}
	return nil
}
