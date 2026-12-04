package catalog

import (
	"cmp"
	"slices"

	"go.yaml.in/yaml/v3"
)

// Hint is one level of hints.yaml.
type Hint struct {
	Level int    `yaml:"level"`
	Text  string `yaml:"text"`
}

// ParseHints decodes a hints.yaml file leniently, so keys other than level and text are ignored. The hints are sorted
// by level.
func ParseHints(data []byte) ([]Hint, error) {
	var file struct {
		Hints []Hint `yaml:"hints"`
	}
	if err := yaml.Unmarshal(data, &file); err != nil {
		return nil, err
	}
	slices.SortStableFunc(file.Hints, func(a, b Hint) int { return cmp.Compare(a.Level, b.Level) })
	return file.Hints, nil
}
