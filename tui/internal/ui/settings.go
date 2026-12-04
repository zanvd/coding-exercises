package ui

import (
	"strings"

	"exercise-tui/internal/config"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

var toggleKey = key.NewBinding(key.WithKeys("enter", "space"), key.WithHelp("enter/space", "toggle"))

// settingRow is one setting on the Settings screen. Adding a setting means a row here and a field in config.Settings.
type settingRow struct {
	label string
	field func(*config.Settings) *bool
	// check, if set, runs when the setting is turned on and returns a warning to show, or "".
	check func(*session) string
}

var settingRows = []settingRow{
	{label: "Docker", field: func(s *config.Settings) *bool { return &s.Docker }, check: checkDocker},
	{label: "Check for updates on startup", field: func(s *config.Settings) *bool { return &s.CheckUpdates }},
}

func checkDocker(s *session) string {
	if _, err := s.lookDocker(); err != nil {
		return err.Error() + ", so runs will fail until it is installed."
	}
	return ""
}

// settingsScreen toggles the settings, saving each change to settings.yaml at once.
type settingsScreen struct {
	screenDefaults
	s       *session
	menu    menu
	warning string // from the last toggle's check
	err     error  // from the last toggle's write
}

func newSettingsScreen(s *session) *settingsScreen {
	return &settingsScreen{s: s}
}

func (st *settingsScreen) update(msg tea.Msg) tea.Cmd {
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}
	items := st.items()
	if st.menu.move(k, len(items)) {
		return nil
	}
	switch {
	case key.Matches(k, keys.Back):
		return st.s.back()
	case key.Matches(k, toggleKey):
		return items[st.menu.cursor].action()
	}
	return nil
}

// toggle flips the setting in the file. If the write fails, the setting keeps its value and the error is shown.
//
// The write happens in the update loop, so the screen never shows a value that differs from the file. It blocks for at
// most the store's lock timeout.
func (st *settingsScreen) toggle(row settingRow) tea.Cmd {
	cur := st.s.app.Settings()
	on := !*row.field(&cur)
	st.warning = ""
	st.err = st.s.app.SaveSettings(func(s *config.Settings) { *row.field(s) = on })
	if st.err == nil && on && row.check != nil {
		st.warning = row.check(st.s)
	}
	return nil
}

// items are the settings with their current values, each toggling its setting when selected.
func (st *settingsScreen) items() []menuItem {
	cur := st.s.app.Settings()
	items := make([]menuItem, len(settingRows))
	for i, row := range settingRows {
		value := "off"
		if *row.field(&cur) {
			value = "on"
		}
		items[i] = menuItem{row.label + ": " + value, func() tea.Cmd { return st.toggle(row) }}
	}
	return items
}

func (st *settingsScreen) crumb() string { return "Settings" }

func (st *settingsScreen) view() string {
	var b strings.Builder
	// A failed toggle's error replaces the startup error, which it usually repeats.
	if err := st.s.app.SettingsErr(); err != nil && st.err == nil {
		b.WriteString(styles.err.Render(err.Error()) + "\n\n")
	}
	b.WriteString(st.menu.view(st.items()))
	if st.warning != "" {
		b.WriteString("\n\n" + styles.warning.Render("Warning: "+st.warning))
	}
	if st.err != nil {
		b.WriteString("\n\n" + styles.err.Render(st.err.Error()))
	}
	return b.String()
}

func (st *settingsScreen) ShortHelp() []key.Binding {
	return []key.Binding{toggleKey, keys.Back}
}

func (st *settingsScreen) FullHelp() [][]key.Binding {
	return [][]key.Binding{moveKeys, st.ShortHelp()}
}
