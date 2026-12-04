package catalog

import (
	"slices"
	"strings"
)

// FilterExplanation returns the part of the EXPLANATION.md text md that applies to the selected language.
// languages holds the names of all configured languages and selected the name of the chosen one. Names are compared
// case-insensitively.
//
// Sections under a heading named after another language are dropped, and so are non-language headings left with
// nothing under them. A text without language headings comes back unchanged.
func FilterExplanation(md, selected string, languages []string) string {
	root, hasLang := parseSections(md, languages)
	if !hasLang {
		return md
	}
	var b strings.Builder
	root.render(&b, selected)
	return b.String()
}

// section is a heading with everything up to the next heading of the same or a higher level. The root section stands
// for the text before the first heading and has no heading line.
type section struct {
	level    int      // 1-6, 0 for the root
	name     string   // heading text
	heading  string   // the heading line, with its line ending
	isLang   bool     // the heading is named after a configured language
	body     []string // lines before the first child heading, with their line endings
	children []*section
}

// parseSections splits md into a tree of sections and reports whether it holds any language heading.
func parseSections(md string, languages []string) (root *section, hasLang bool) {
	root = &section{}
	stack := []*section{root}
	var fence fenceState

	for line := range strings.SplitAfterSeq(md, "\n") {
		text := strings.TrimRight(line, "\r\n")
		if fence.update(text) {
			top := stack[len(stack)-1]
			top.body = append(top.body, line)
			continue
		}

		level, name, ok := parseATXHeading(text)
		if !ok {
			top := stack[len(stack)-1]
			top.body = append(top.body, line)
			continue
		}

		s := &section{level: level, name: name, heading: line}
		// Level 1 is never a language heading, so a title named "Python" stays.
		s.isLang = level >= 2 && containsFold(languages, name)
		hasLang = hasLang || s.isLang

		for stack[len(stack)-1].level >= level {
			stack = stack[:len(stack)-1]
		}
		parent := stack[len(stack)-1]
		parent.children = append(parent.children, s)
		stack = append(stack, s)
	}
	return root, hasLang
}

// render writes the section for the selected language. Other languages' sections produce nothing, and neither do
// non-language sections that are left empty without them.
func (s *section) render(b *strings.Builder, selected string) {
	if s.isLang && !strings.EqualFold(s.name, selected) {
		return
	}
	var content strings.Builder
	for _, l := range s.body {
		content.WriteString(l)
	}
	for _, c := range s.children {
		c.render(&content, selected)
	}
	if s.level > 0 && !s.isLang && strings.TrimSpace(content.String()) == "" {
		return
	}
	b.WriteString(s.heading)
	b.WriteString(content.String())
}

// fenceState tracks fenced code blocks (``` and ~~~) line by line.
type fenceState struct {
	char byte // fence character, 0 outside a block
	size int  // length of the opening fence
}

// update advances the state by one line and reports whether the line belongs to a fenced block, fences included.
func (f *fenceState) update(line string) bool {
	char, size, rest := parseFence(line)
	if f.char == 0 {
		// A backtick fence's info string can't contain backticks, otherwise it's inline code.
		if size == 0 || (char == '`' && strings.Contains(rest, "`")) {
			return false
		}
		f.char, f.size = char, size
		return true
	}
	// A closing fence uses the same character, is at least as long as the opening one and has no info string.
	if char == f.char && size >= f.size && strings.TrimSpace(rest) == "" {
		f.char, f.size = 0, 0
	}
	return true
}

// parseFence returns the fence character, its length and the rest of the line if line starts with a fence of at least
// three backticks or tildes, indented by at most three spaces. The length is 0 otherwise.
func parseFence(line string) (char byte, size int, rest string) {
	trimmed := strings.TrimLeft(line, " ")
	if len(line)-len(trimmed) > 3 || trimmed == "" || (trimmed[0] != '`' && trimmed[0] != '~') {
		return 0, 0, ""
	}
	char = trimmed[0]
	rest = strings.TrimLeft(trimmed, string(char))
	size = len(trimmed) - len(rest)
	if size < 3 {
		return 0, 0, ""
	}
	return char, size, rest
}

// parseATXHeading parses a line like "## Title ##" and returns its level and text. Up to three leading spaces are
// allowed, the marker needs a space or tab after it, and the optional closing marker is dropped.
func parseATXHeading(line string) (level int, text string, ok bool) {
	trimmed := strings.TrimLeft(line, " ")
	if len(line)-len(trimmed) > 3 {
		return 0, "", false
	}
	rest := strings.TrimLeft(trimmed, "#")
	level = len(trimmed) - len(rest)
	if level < 1 || level > 6 {
		return 0, "", false
	}
	if rest != "" && rest[0] != ' ' && rest[0] != '\t' {
		return 0, "", false
	}
	text = strings.TrimSpace(rest)
	if open := strings.TrimRight(text, "#"); open != text {
		if open == "" {
			text = ""
		} else if last := open[len(open)-1]; last == ' ' || last == '\t' {
			text = strings.TrimSpace(open)
		}
	}
	return level, text, true
}

func containsFold(list []string, s string) bool {
	return slices.ContainsFunc(list, func(v string) bool { return strings.EqualFold(v, s) })
}
