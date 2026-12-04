package config

import (
	"regexp"
	"slices"
	"strings"
)

// placeholderRe matches {name}.
var placeholderRe = regexp.MustCompile(`\{[A-Za-z]\w*\}`)

// exercisePlaceholders are the placeholders that depend only on the exercise. File name patterns allow just these.
var exercisePlaceholders = []string{"id", "Id", "slug"}

// runPlaceholders are all the placeholders, allowed in commands, paths and environment values, without braces.
var runPlaceholders = []string{"id", "Id", "slug", "root", "dir", "reldir"}

// Placeholders maps a placeholder name, without braces, to its value.
type Placeholders map[string]string

// NewPlaceholders returns the placeholders that can be derived from the exercise: {id}, {Id} and {slug}.
// {root}, {dir} and {reldir} depend on the run and should be added by the caller before calling Expand.
func NewPlaceholders(id, slug string) Placeholders {
	idUpper := id
	if id != "" {
		idUpper = strings.ToUpper(id[:1]) + id[1:]
	}
	return Placeholders{"id": id, "Id": idUpper, "slug": slug}
}

// Expand replaces every occurrence of every placeholder in s that p has a value for. Other placeholders are left as
// they are.
func (p Placeholders) Expand(s string) string {
	return placeholderRe.ReplaceAllStringFunc(s, func(m string) string {
		if v, ok := p[m[1:len(m)-1]]; ok {
			return v
		}
		return m
	})
}

// disallowedPlaceholder returns the first placeholder in s that is not in allowed.
func disallowedPlaceholder(s string, allowed []string) (string, bool) {
	for _, m := range placeholderRe.FindAllString(s, -1) {
		if !slices.Contains(allowed, m[1:len(m)-1]) {
			return m, true
		}
	}
	return "", false
}
