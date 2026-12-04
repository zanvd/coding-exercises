package ui

import (
	"errors"
	"slices"
	"strings"
	"time"

	"exercise-tui/internal/catalog"
	"exercise-tui/internal/exercises"
	"exercise-tui/internal/progress"
	"exercise-tui/internal/runner"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var (
	yesKey = key.NewBinding(key.WithKeys("y"), key.WithHelp("y", "yes"))
	noKey  = key.NewBinding(key.WithKeys("n", "esc"), key.WithHelp("n", "no"))
)

type confirmation int

const (
	confirmNone confirmation = iota
	confirmReveal
	confirmReset
)

type exerciseMenu struct {
	screenDefaults
	s       *session
	lang    exercises.Language
	ex      catalog.Exercise
	items   []menuItem
	menu    menu
	width   int
	confirm confirmation
	// revealed is set once viewing the solution and explanation was confirmed. It lasts until the menu is left.
	revealed bool
	// note is the outcome of the last reset, and err its failure.
	note      string
	noteStyle lipgloss.Style
	noteID    int
	err       error
}

// noteExpiredMsg hides the note with the given id.
type noteExpiredMsg struct {
	from *exerciseMenu
	id   int
}

func newExerciseMenu(s *session, lang exercises.Language, ex catalog.Exercise) *exerciseMenu {
	e := &exerciseMenu{s: s, lang: lang, ex: ex}
	e.items = []menuItem{
		{"Task", func() tea.Cmd { return s.push(e.taskScreen()) }},
		{"Hints", func() tea.Cmd { return s.push(newHintsScreen(s, ex)) }},
		{"Run tests", func() tea.Cmd { return s.push(newRunScreen(s, lang, ex, runner.KindTests)) }},
		{"Run full suite", func() tea.Cmd { return s.push(newRunScreen(s, lang, ex, runner.KindSuite)) }},
		{"Solution", func() tea.Cmd { return e.reveal(e.solutionScreen) }},
		{"Explanation", func() tea.Cmd { return e.reveal(e.explanationScreen) }},
		{"Reset progress", func() tea.Cmd {
			e.confirm = confirmReset
			return nil
		}},
	}
	return e
}

func (e *exerciseMenu) update(msg tea.Msg) tea.Cmd {
	if m, ok := msg.(noteExpiredMsg); ok {
		if m.from == e && m.id == e.noteID {
			e.note = ""
		}
		return nil
	}
	k, ok := msg.(tea.KeyPressMsg)
	if !ok {
		return nil
	}
	if e.confirm != confirmNone {
		return e.answer(k)
	}
	if e.menu.move(k, len(e.items)) {
		return nil
	}
	switch {
	case key.Matches(k, keys.Back):
		return e.s.back()
	case key.Matches(k, keys.Select):
		e.note, e.err = "", nil
		return e.items[e.menu.cursor].action()
	}
	return nil
}

// answer handles a key press while a confirmation is shown.
func (e *exerciseMenu) answer(k tea.KeyPressMsg) tea.Cmd {
	switch {
	case key.Matches(k, yesKey):
		c := e.confirm
		e.confirm = confirmNone
		if c == confirmReset {
			return e.reset()
		}
		e.revealed = true
		return e.items[e.menu.cursor].action()
	case key.Matches(k, noKey):
		e.confirm = confirmNone
	}
	return nil
}

// reveal opens the screen made by build, after the user confirms viewing it if they haven't yet.
func (e *exerciseMenu) reveal(build func() screen) tea.Cmd {
	if !e.revealed {
		e.confirm = confirmReveal
		return nil
	}
	return e.s.push(build())
}

func (e *exerciseMenu) reset() tea.Cmd {
	e.err = e.s.app.ResetProgress(e.ex, e.lang.Key)
	switch {
	case errors.Is(e.err, progress.ErrReadOnly): // the banner says why
		e.err = nil
		e.note, e.noteStyle = "Progress is read-only, so it wasn't reset.", styles.warning
	case e.err != nil:
		return nil
	default:
		e.note, e.noteStyle = "Progress reset.", styles.success
	}
	e.noteID++
	id := e.noteID
	return tea.Tick(e.s.noteTTL, func(time.Time) tea.Msg { return noteExpiredMsg{from: e, id: id} })
}

func (e *exerciseMenu) taskScreen() screen {
	body, err := e.s.app.Task(e.ex)
	return newDocScreen(e.s, "Task", "", func(width int) string {
		switch {
		case err != nil:
			return errorText(err)
		case strings.TrimSpace(body) == "":
			return styles.dim.Render("No task description for this exercise.")
		}
		return markdown(body, width, e.s.dark)
	})
}

func (e *exerciseMenu) solutionScreen() screen {
	name, code, err := e.s.app.Solution(e.ex, e.lang.Key)
	return newDocScreen(e.s, "Solution", name, func(int) string {
		if err != nil {
			return errorText(err)
		}
		return highlight(name, code, e.s.dark)
	})
}

func (e *exerciseMenu) explanationScreen() screen {
	md, err := e.s.app.Explanation(e.ex, e.lang.Key)
	return newDocScreen(e.s, "Explanation", "", func(width int) string {
		switch {
		case err != nil:
			return errorText(err)
		case strings.TrimSpace(md) == "":
			return styles.dim.Render("No explanation for this exercise.")
		}
		return markdown(md, width, e.s.dark)
	})
}

func (e *exerciseMenu) crumb() string { return e.ex.Title() }

// columnGap is the space between the menu and the details.
const columnGap = 4

// labelGap is the space between a detail's label and its value.
const labelGap = 2

func (e *exerciseMenu) resize(width, _ int) { e.width = width }

type detail struct{ label, value string }

// details are the rows shown right of the menu. Rows without a value are left out.
func (e *exerciseMenu) details() []detail {
	status := statusLabel(e.s.app.Status(e.ex, e.lang.Key))
	skills := strings.Join(e.ex.Skills(), ", ")
	var rows []detail
	switch e.ex.Details() {
	case catalog.AlgorithmDetails:
		rows = []detail{{"Status", status}, {"Tier", e.ex.Tier()}, {"Time complexity", e.ex.Time()},
			{"Space complexity", e.ex.Space()}, {"Skills", skills}}
	case catalog.ChallengeDetails:
		rows = []detail{{"Status", status}, {"Est. time", e.ex.EstTime()}, {"Skills", skills}}
	}
	return slices.DeleteFunc(rows, func(d detail) bool { return d.value == "" })
}

// detailsView renders the rows as dim labels padded to the widest one, and the values wrapped to fit width.
func detailsView(rows []detail, width int) string {
	labelWidth := 0
	for _, r := range rows {
		labelWidth = max(labelWidth, lipgloss.Width(r.label))
	}
	valueWidth := max(width-labelWidth-labelGap, 1)
	lines := make([]string, len(rows))
	for i, r := range rows {
		label := styles.dim.Render(r.label + strings.Repeat(" ", labelWidth-lipgloss.Width(r.label)+labelGap))
		lines[i] = lipgloss.JoinHorizontal(lipgloss.Top, label, lipgloss.NewStyle().Width(valueWidth).Render(r.value))
	}
	return strings.Join(lines, "\n")
}

func (e *exerciseMenu) view() string {
	var b strings.Builder
	left := e.menu.view(e.items)
	leftWidth := lipgloss.Width(left)
	right := detailsView(e.details(), max(e.width-leftWidth-columnGap, 0))
	b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, left, strings.Repeat(" ", columnGap), right))
	wrap := lipgloss.NewStyle().Width(max(e.width, 1))
	switch e.confirm {
	case confirmReveal:
		b.WriteString("\n\n" + wrap.Render(styles.warning.Render(
			"View the solution and explanation? This is not recorded in your progress. (y/n)")))
	case confirmReset:
		prompt := "Reset your " + e.lang.Name + " progress on this exercise to todo? (y/n)"
		b.WriteString("\n\n" + wrap.Render(styles.warning.Render(prompt)))
	}
	if e.note != "" {
		b.WriteString("\n\n" + wrap.Render(e.noteStyle.Render(e.note)))
	}
	if e.err != nil {
		b.WriteString("\n\n" + wrap.Render(errorText(e.err)))
	}
	return b.String()
}

func (e *exerciseMenu) ShortHelp() []key.Binding {
	if e.confirm != confirmNone {
		return []key.Binding{yesKey, noKey}
	}
	return []key.Binding{keys.Select, keys.Back}
}

func (e *exerciseMenu) FullHelp() [][]key.Binding {
	if e.confirm != confirmNone {
		return [][]key.Binding{e.ShortHelp()}
	}
	return [][]key.Binding{moveKeys, e.ShortHelp()}
}
