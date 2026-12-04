package ui

import (
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

// menuItem is a menu entry: its label and what selecting it does.
type menuItem struct {
	label  string
	action func() tea.Cmd
}

// menu is the cursor of a vertical list of choices.
type menu struct {
	cursor int
}

// move moves the cursor for the movement keys in a list of n choices, and reports whether msg was one of them.
func (m *menu) move(msg tea.KeyPressMsg, n int) bool {
	switch {
	case key.Matches(msg, keys.Up):
		m.cursor = max(m.cursor-1, 0)
	case key.Matches(msg, keys.Down):
		m.cursor = min(m.cursor+1, n-1)
	default:
		return false
	}
	return true
}

// view renders the items, one per line, with the selected one marked.
func (m *menu) view(items []menuItem) string {
	lines := make([]string, len(items))
	for i, it := range items {
		if i == m.cursor {
			lines[i] = styles.selected.Render("> " + it.label)
		} else {
			lines[i] = "  " + it.label
		}
	}
	return strings.Join(lines, "\n")
}

// moveKeys is the help for the movement keys of a menu.
var moveKeys = []key.Binding{keys.Up, keys.Down}
