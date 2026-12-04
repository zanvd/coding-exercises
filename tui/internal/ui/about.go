package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

const aboutDescription = "A collection of programming exercises in Python, Go, PHP and TypeScript: algorithms and " +
	"coding challenges, each with a task, hints, tests, a solution and an explanation. This TUI is how you work " +
	"through them: it browses the exercises, runs their tests, reveals hints one level at a time and tracks your " +
	"progress."

const aboutUsage = `How to use it:

  1. Pick a language in the menu, then a category and an exercise.
  2. Read the Task and write your solution in your own editor. The TUI doesn't edit files.
  3. Run tests to check it. Run full suite also runs the tests that are hidden until then.
  4. Stuck? Open Hints: each press of enter or n reveals the next level.
  5. Once you are done, or you give up, open the Solution and the Explanation.

Keys: ↑/↓ or j/k move, enter selects, esc goes back, / filters lists, ? shows all keys, q quits.`

const aboutContribute = "Want more? Additional exercises and languages are welcome: add your own and share them " +
	"with the project."

// newAboutScreen returns the About screen: what the project is, how to use the TUI and where to report issues. The
// last part is left out when no repository is configured.
func newAboutScreen(s *session) *docScreen {
	text := aboutDescription + "\n\n" + aboutUsage + "\n\n" + aboutContribute
	if repo := s.app.UpdateRepo(); !repo.IsZero() {
		text += "\n\nThe project lives on GitHub:\n\n  " + repo.URL() +
			"\n\nTo contribute, open a pull request on GitHub." +
			"\n\nFound a bug or have a suggestion? Please report it on GitHub: " + repo.URL() + "/issues"
	}
	return newDocScreen(s, "About", "", func(width int) string {
		// Wrap each line on its own, so that the indentation and the blank lines of the text are kept.
		lines := strings.Split(text, "\n")
		for i, l := range lines {
			lines[i] = lipgloss.NewStyle().Width(width).Render(l)
		}
		return strings.Join(lines, "\n")
	})
}
