package ui

import "charm.land/bubbles/v2/key"

// keys holds the bindings shared by the screens. Keys used by a single screen are defined next to it.
var keys = struct {
	Up, Down, Select, Back, Quit, ForceQuit, Help, HelpLess key.Binding
}{
	Up:        key.NewBinding(key.WithKeys("up", "k"), key.WithHelp("↑/k", "up")),
	Down:      key.NewBinding(key.WithKeys("down", "j"), key.WithHelp("↓/j", "down")),
	Select:    key.NewBinding(key.WithKeys("enter"), key.WithHelp("enter", "select")),
	Back:      key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "back")),
	Quit:      key.NewBinding(key.WithKeys("q"), key.WithHelp("q", "quit")),
	ForceQuit: key.NewBinding(key.WithKeys("ctrl+c"), key.WithHelp("ctrl+c", "quit")),
	Help:      key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "more")),
	HelpLess:  key.NewBinding(key.WithKeys("?"), key.WithHelp("?", "less")),
}
