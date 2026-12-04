package catalog

import (
	"errors"
	"fmt"
	"strings"

	"go.yaml.in/yaml/v3"
)

const frontMatterDelim = "---"

var (
	errNoFrontMatter           = errors.New("no front matter")
	errUnterminatedFrontMatter = errors.New("unterminated front matter")
)

// taskMeta is the TASK.md front matter. It's decoded leniently, so other keys are ignored.
type taskMeta struct {
	ID      string   `yaml:"id"`
	Title   string   `yaml:"title"`
	Tier    string   `yaml:"tier"`
	Time    string   `yaml:"time"`
	Space   string   `yaml:"space"`
	EstTime string   `yaml:"est_time"`
	Skills  []string `yaml:"skills"`
}

// parseTask splits a TASK.md file into its front matter and the body to render.
//
// The error says why the front matter can't be used: errNoFrontMatter, errUnterminatedFrontMatter or a decoding error.
// The metadata is then zero, but the body is still valid. An unterminated block counts as no front matter, so the body
// is the whole file.
func parseTask(src string) (taskMeta, string, error) {
	front, body, err := splitFrontMatter(src)
	if err != nil {
		return taskMeta{}, body, err
	}
	var meta taskMeta
	// The newline stands in for the opening delimiter, so that line numbers in errors match the file.
	if err = yaml.Unmarshal([]byte("\n"+front), &meta); err != nil {
		return taskMeta{}, body, fmt.Errorf("invalid front matter: %w", err)
	}
	return meta, body, nil
}

// TaskBody returns the body of a TASK.md file to render, without its front matter.
func TaskBody(src string) string {
	_, body, _ := splitFrontMatter(src)
	return body
}

// splitFrontMatter splits src into the front matter between the opening and the closing "---" line, and the body after
// it. Without a complete block, the body is src.
func splitFrontMatter(src string) (front, body string, err error) {
	first, rest, _ := strings.Cut(src, "\n")
	if !isFrontMatterDelim(first) {
		return "", src, errNoFrontMatter
	}
	for remaining := rest; remaining != ""; {
		line, after, _ := strings.Cut(remaining, "\n")
		if isFrontMatterDelim(line) {
			return rest[:len(rest)-len(remaining)], after, nil
		}
		remaining = after
	}
	return "", src, errUnterminatedFrontMatter
}

func isFrontMatterDelim(line string) bool {
	return strings.TrimSuffix(line, "\r") == frontMatterDelim
}
