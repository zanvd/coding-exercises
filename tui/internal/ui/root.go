package ui

import (
	"strings"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

var (
	aboutKey    = key.NewBinding(key.WithKeys("a"), key.WithHelp("a", "about"))
	settingsKey = key.NewBinding(key.WithKeys("s"), key.WithHelp("s", "settings"))
)

// rootMenu lists the supported languages, then About, Update (if configured) and Settings.
type rootMenu struct {
	screenDefaults
	s           *session
	items       []menuItem
	noLanguages bool
	menu        menu
}

func newRootMenu(s *session) *rootMenu {
	r := &rootMenu{s: s}
	for _, l := range s.app.Languages() {
		r.items = append(r.items, menuItem{l.Name, func() tea.Cmd {
			s.lang = l.Key
			return s.push(newCategoryList(s, l))
		}})
	}
	r.noLanguages = len(r.items) == 0
	r.items = append(r.items, menuItem{"About", r.openAbout})
	if !s.app.UpdateRepo().IsZero() {
		r.items = append(r.items, menuItem{"Update", func() tea.Cmd { return s.push(newUpgradeScreen(s)) }})
	}
	r.items = append(r.items, menuItem{"Settings", r.openSettings})
	return r
}

func (r *rootMenu) openAbout() tea.Cmd { return r.s.push(newAboutScreen(r.s)) }

func (r *rootMenu) openSettings() tea.Cmd { return r.s.push(newSettingsScreen(r.s)) }

func (r *rootMenu) update(msg tea.Msg) tea.Cmd {
	k, ok := msg.(tea.KeyPressMsg)
	if !ok || r.menu.move(k, len(r.items)) {
		return nil
	}
	switch {
	case key.Matches(k, keys.Select):
		return r.items[r.menu.cursor].action()
	case key.Matches(k, aboutKey):
		return r.openAbout()
	case key.Matches(k, settingsKey):
		return r.openSettings()
	}
	return nil
}

func (r *rootMenu) crumb() string { return "Menu" }

func (r *rootMenu) view() string {
	var b strings.Builder
	if r.noLanguages {
		b.WriteString(styles.dim.Render("No exercises found for any configured language.") + "\n\n")
	}
	b.WriteString(r.menu.view(r.items))
	return b.String()
}

func (r *rootMenu) ShortHelp() []key.Binding {
	return []key.Binding{keys.Select, aboutKey, settingsKey}
}

func (r *rootMenu) FullHelp() [][]key.Binding {
	return [][]key.Binding{moveKeys, r.ShortHelp()}
}
