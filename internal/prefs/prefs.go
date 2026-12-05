// Package prefs remembers the window size between runs, in a small local JSON file.
package prefs

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// The smallest window the layout supports, the first-run size, and a sanity limit.
const (
	MinWidth      = 1100
	MinHeight     = 720
	DefaultWidth  = 1280
	DefaultHeight = 800
	maxSide       = 10000
)

// Window is the saved window size.
type Window struct {
	Width  int `json:"width"`
	Height int `json:"height"`
}

// Path is where the file lives inside the user's config folder.
func Path(appName string) (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("find config folder: %w", err)
	}
	return filepath.Join(dir, appName, "window.json"), nil
}

// Load returns the saved size, or the default when there is none or it makes no sense.
func Load(path string) Window {
	fallback := Window{Width: DefaultWidth, Height: DefaultHeight}
	raw, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return fallback
	}
	var saved Window
	if json.Unmarshal(raw, &saved) != nil || !saved.valid() {
		return fallback
	}
	return saved
}

// valid reports whether the size is usable.
func (w Window) valid() bool {
	return w.Width >= MinWidth && w.Width <= maxSide && w.Height >= MinHeight && w.Height <= maxSide
}

// Save writes the size; an unusable size is ignored so the last good one survives.
func Save(path string, window Window) error {
	if !window.valid() {
		return nil
	}
	raw, err := json.Marshal(window)
	if err != nil {
		return fmt.Errorf("encode window size: %w", err)
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return fmt.Errorf("create config folder: %w", err)
	}
	if err := os.WriteFile(path, raw, 0o600); err != nil {
		return fmt.Errorf("save window size: %w", err)
	}
	return nil
}
