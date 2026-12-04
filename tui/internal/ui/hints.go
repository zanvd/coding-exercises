package ui

import (
	"fmt"
	"strings"

	"exercise-tui/internal/catalog"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

var nextHintKey = key.NewBinding(key.WithKeys("enter", "n"), key.WithHelp("enter/n", "next hint"))

// hintsScreen reveals an exercise's hints one level at a time. Revealed hints are forgotten when the screen is left.
type hintsScreen struct {
	screenDefaults
	s        *session
	ex       catalog.Exercise
	hints    []string
	err      error
	revealed int
	pager    pager
}

func newHintsScreen(s *session, ex catalog.Exercise) *hintsScreen {
	h := &hintsScreen{s: s, ex: ex}
	h.hints, h.err = s.app.Hints(ex)
	h.pager = newPager(h.render)
	return h
}

func (h *hintsScreen) update(msg tea.Msg) tea.Cmd {
	if k, ok := msg.(tea.KeyPressMsg); ok {
		switch {
		case key.Matches(k, keys.Back):
			return h.s.back()
		case key.Matches(k, nextHintKey):
			if h.revealed < len(h.hints) {
				h.revealed++
				h.pager.refresh()
				// The hint starts after the ones above it, whose height depends on the width.
				h.pager.vp.SetYOffset(strings.Count(h.hintsText(h.revealed-1, h.pager.width), "\n"))
			}
			return nil
		}
	}
	return h.pager.update(msg)
}

func (h *hintsScreen) render(width int) string {
	switch {
	case h.err != nil:
		return errorText(h.err)
	case len(h.hints) == 0:
		return styles.dim.Render("No hints for this exercise.")
	}
	b := strings.Builder{}
	b.WriteString(h.hintsText(h.revealed, width))
	switch h.revealed {
	case 0:
		b.WriteString(styles.dim.Render("Press enter or n to reveal the first hint."))
	case len(h.hints):
		b.WriteString(styles.dim.Render("No more hints."))
	}
	return b.String()
}

// hintsText renders the first n hints, each followed by a blank line.
func (h *hintsScreen) hintsText(n, width int) string {
	var b strings.Builder
	for i, text := range h.hints[:n] {
		b.WriteString(styles.selected.Render(fmt.Sprintf("Hint %d of %d", i+1, len(h.hints))) + "\n")
		b.WriteString(markdown(text, width, h.s.dark) + "\n\n")
	}
	return b.String()
}

func (h *hintsScreen) resize(width, height int) {
	h.pager.resize(width, height)
}

func (h *hintsScreen) crumb() string { return "Hints" }

func (h *hintsScreen) view() string {
	return h.pager.vp.View()
}

func (h *hintsScreen) ShortHelp() []key.Binding {
	return append([]key.Binding{nextHintKey}, append(scrollKeys, keys.Back)...)
}

func (h *hintsScreen) FullHelp() [][]key.Binding { return [][]key.Binding{h.ShortHelp()} }
