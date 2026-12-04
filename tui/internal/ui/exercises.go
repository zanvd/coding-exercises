package ui

import (
	"strings"

	"exercise-tui/internal/catalog"
	"exercise-tui/internal/exercises"
	"exercise-tui/internal/progress"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/list"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func statusLabel(st progress.Status) string {
	switch st {
	case progress.StatusInProgress:
		return "◐ " + string(st)
	case progress.StatusCompleted:
		return "● " + string(st)
	default:
		return "○ " + string(st)
	}
}

type exerciseItem struct {
	ex    catalog.Exercise
	label string // the title, padded, and the status
}

func (i exerciseItem) FilterValue() string { return i.ex.Title() }
func (i exerciseItem) Title() string       { return i.label }
func (i exerciseItem) Description() string { return "" }

// exerciseList lists a category's exercises in the selected language, with their status. It can be filtered with /.
type exerciseList struct {
	screenDefaults
	s    *session
	lang exercises.Language
	cat  catalog.Category
	list list.Model
}

func newExerciseList(s *session, lang exercises.Language, cat catalog.Category) *exerciseList {
	l := list.New(nil, listDelegate(), 0, 0)
	applyStyles(&l)
	l.SetShowTitle(false)
	l.SetShowHelp(false)
	l.SetStatusBarItemName("exercise", "exercises")
	l.DisableQuitKeybindings()
	// The Model handles ? for every screen.
	l.KeyMap.ShowFullHelp.SetEnabled(false)
	l.KeyMap.CloseFullHelp.SetEnabled(false)
	e := &exerciseList{s: s, lang: lang, cat: cat, list: l}
	e.refresh()
	return e
}

// listDelegate returns the delegate of the exercise list: one line per item, in the current colors.
func listDelegate() list.DefaultDelegate {
	d := list.NewDefaultDelegate()
	d.Styles = styles.item
	d.ShowDescription = false
	d.SetSpacing(0)
	return d
}

// applyStyles colors l in the current palette. The list only reads the filter input's and the pagination dots' styles
// when it is created, so they are set on those parts directly.
func applyStyles(l *list.Model) {
	l.Styles = styles.list
	l.FilterInput.SetStyles(styles.list.Filter)
	l.Paginator.ActiveDot = styles.list.ActivePaginationDot.String()
	l.Paginator.InactiveDot = styles.list.InactivePaginationDot.String()
	l.SetDelegate(listDelegate())
}

// restyle applies the current colors, after the terminal's background color changed.
func (e *exerciseList) restyle() { applyStyles(&e.list) }

// refresh sets the items from the current statuses, which change while an exercise is open.
func (e *exerciseList) refresh() tea.Cmd {
	width := 0
	for _, ex := range e.cat.Exercises() {
		width = max(width, lipgloss.Width(ex.Title()))
	}
	items := make([]list.Item, len(e.cat.Exercises()))
	for i, ex := range e.cat.Exercises() {
		pad := strings.Repeat(" ", width-lipgloss.Width(ex.Title()))
		items[i] = exerciseItem{ex: ex, label: ex.Title() + pad + "   " + statusLabel(e.s.app.Status(ex, e.lang.Key))}
	}
	return e.list.SetItems(items)
}

func (e *exerciseList) resume() tea.Cmd { return e.refresh() }

// capturesKeys is true while a filter is typed, so that q and ? are part of it.
func (e *exerciseList) capturesKeys() bool { return e.list.SettingFilter() }

func (e *exerciseList) update(msg tea.Msg) tea.Cmd {
	if k, ok := msg.(tea.KeyPressMsg); ok && !e.list.SettingFilter() {
		switch {
		// With a filter applied, esc clears it instead.
		case key.Matches(k, keys.Back) && e.list.FilterState() == list.Unfiltered:
			return e.s.back()
		case key.Matches(k, keys.Select):
			if it, ok := e.list.SelectedItem().(exerciseItem); ok {
				return e.s.push(newExerciseMenu(e.s, e.lang, it.ex))
			}
			return nil
		}
	}
	var cmd tea.Cmd
	e.list, cmd = e.list.Update(msg)
	return cmd
}

func (e *exerciseList) resize(width, height int) {
	if width != e.list.Width() || height != e.list.Height() {
		e.list.SetSize(width, height)
	}
}

func (e *exerciseList) crumb() string { return e.cat.Name() }

func (e *exerciseList) view() string { return e.list.View() }

// ShortHelp lists the list's keys itself, since the list's own help has the global keys too.
func (e *exerciseList) ShortHelp() []key.Binding {
	km := e.list.KeyMap
	switch {
	case e.list.SettingFilter():
		return []key.Binding{km.AcceptWhileFiltering, km.CancelWhileFiltering}
	case e.list.FilterState() == list.FilterApplied:
		return []key.Binding{keys.Select, km.Filter, km.ClearFilter} // the list's esc clears the filter
	}
	return []key.Binding{keys.Select, km.Filter, keys.Back}
}

func (e *exerciseList) FullHelp() [][]key.Binding {
	km := e.list.KeyMap
	return [][]key.Binding{
		{km.CursorUp, km.CursorDown, km.PrevPage, km.NextPage, km.GoToStart, km.GoToEnd},
		e.ShortHelp(),
	}
}
