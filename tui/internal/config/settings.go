package config

import (
	"errors"
	"fmt"
	"io/fs"

	"exercise-tui/internal/store"
)

// Settings is the content of settings.yaml.
type Settings struct {
	Docker       bool `yaml:"docker"`
	CheckUpdates bool `yaml:"check_updates"`
}

func defaultSettings() *Settings {
	return &Settings{CheckUpdates: true}
}

// LoadSettings reads the settings file at path and always returns usable settings. A missing file gives the defaults
// and a nil error. A file that cannot be read or parsed gives the defaults and the error, so the caller can tell the
// user. Unknown keys are ignored.
func LoadSettings(path string) (*Settings, error) {
	s, err := store.Load(path, defaultSettings(), false)
	switch {
	case err == nil:
		return s, nil
	case errors.Is(err, fs.ErrNotExist):
		return defaultSettings(), nil
	default:
		return defaultSettings(), fmt.Errorf("load settings: %w", err)
	}
}

// SaveSettings applies change to the settings file at path as a locked read-modify-write and returns the settings as
// written. The file is re-read under the lock, so hand edits made since startup are kept. A missing file is created.
//
// On any failure (lock timeout, unparseable file, write error) it returns an error and the file is untouched, so the
// caller keeps its current value.
func SaveSettings(path string, change func(*Settings)) (*Settings, error) {
	s, err := store.Update(path, defaultSettings(), false, func(s *Settings) error {
		change(s)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("save settings: %w", err)
	}
	return s, nil
}
