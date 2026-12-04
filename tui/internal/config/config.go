// Package config loads config.yaml, which describes the languages and how to run them, and settings.yaml, which holds
// the user's choices. It also expands the placeholders in the commands.
package config

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"exercise-tui/internal/store"
	"exercise-tui/internal/update"
)

const defaultTimeout = 30 * time.Second

// Config is the content of config.yaml.
type Config struct {
	Timeout   time.Duration       `yaml:"timeout"`
	Update    Update              `yaml:"update"`
	Languages map[string]Language `yaml:"languages"`
}

// Load reads and validates the config file at path.
func Load(path string) (*Config, error) {
	c, err := store.Load(path, &Config{Timeout: defaultTimeout}, true)
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}
	if err = c.validate(); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}
	return c, nil
}

func (c Config) validate() error {
	if c.Timeout <= 0 {
		return newValidationError("timeout", "must be positive, got: %v", c.Timeout)
	}
	if len(c.Languages) == 0 {
		return newValidationError("languages", "required")
	}
	for _, key := range slices.Sorted(maps.Keys(c.Languages)) {
		if err := c.Languages[key].validate(); err != nil {
			return fmt.Errorf("language %q: %w", key, err)
		}
	}
	return nil
}

// SortedLangKeys returns the language keys ordered by name, case-insensitively.
func (c Config) SortedLangKeys() []string {
	keys := slices.Collect(maps.Keys(c.Languages))
	slices.SortFunc(keys, func(a, b string) int {
		return cmp.Or(
			cmp.Compare(strings.ToLower(c.Languages[a].Name), strings.ToLower(c.Languages[b].Name)),
			cmp.Compare(a, b),
		)
	})
	return keys
}

// Update is the update section of config.yaml.
type Update struct {
	Repo update.Repo `yaml:"repo"`
}

// Language is a language in config.yaml.
type Language struct {
	Name       string            `yaml:"name"`
	StubFile   string            `yaml:"stub_file"`
	TestFile   string            `yaml:"test_file"`
	SuiteFile  string            `yaml:"suite_file"`
	TestCmd    []string          `yaml:"test_cmd"`
	SuiteCmd   []string          `yaml:"suite_cmd"`
	Path       []string          `yaml:"path,omitempty"`
	Env        map[string]string `yaml:"env,omitempty"`
	Dockerfile string            `yaml:"dockerfile"`
}

func (l Language) validate() error {
	required := []struct {
		field   string
		missing bool
	}{
		{"name", l.Name == ""},
		{"stub_file", l.StubFile == ""},
		{"test_file", l.TestFile == ""},
		{"suite_file", l.SuiteFile == ""},
		{"test_cmd", len(l.TestCmd) == 0},
		{"suite_cmd", len(l.SuiteCmd) == 0},
		{"dockerfile", l.Dockerfile == ""},
	}
	for _, r := range required {
		if r.missing {
			return newValidationError(r.field, "required")
		}
	}

	templated := []struct {
		field   string
		values  []string
		allowed []string
	}{
		{"stub_file", []string{l.StubFile}, exercisePlaceholders},
		{"test_file", []string{l.TestFile}, exercisePlaceholders},
		{"suite_file", []string{l.SuiteFile}, exercisePlaceholders},
		{"test_cmd", l.TestCmd, runPlaceholders},
		{"suite_cmd", l.SuiteCmd, runPlaceholders},
		{"path", l.Path, runPlaceholders},
		{"env", slices.Sorted(maps.Values(l.Env)), runPlaceholders},
	}
	for _, t := range templated {
		for _, v := range t.values {
			if p, ok := disallowedPlaceholder(v, t.allowed); ok {
				return newValidationError(t.field, "unknown or not allowed placeholder %s in %q", p, v)
			}
		}
	}
	return nil
}

// validationError is a config.yaml field with an invalid value.
type validationError struct {
	field string
	msg   string
}

// Error implements error.
func (e *validationError) Error() string {
	return fmt.Sprintf("validation error for field %q: %s", e.field, e.msg)
}

func newValidationError(field, format string, args ...any) error {
	return &validationError{field: field, msg: fmt.Sprintf(format, args...)}
}
