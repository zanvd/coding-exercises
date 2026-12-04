// Package ui is the Bubble Tea front end: one model per screen, kept on a stack by the root Model.
//
// A screen draws only its own body. The Model draws the frame around it, with the breadcrumb in the top border and the
// version or update notice in the bottom one, the read-only banner above the body and the help bar below it, handles
// the global keys (quit, help) and passes every other message to the screen on top. Screens navigate synchronously
// through the session: push opens a screen, back closes the top one.
//
// Only the top screen gets messages. A screen that starts async work cancels it in close, and the messages carrying
// its results name the screen (a from field), so a result that arrives after the screen was closed is ignored.
package ui

import (
	"context"
	"slices"
	"strings"
	"time"

	"exercise-tui/internal/exercises"
	"exercise-tui/internal/runner"
	"exercise-tui/internal/update"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

const (
	// autoCheckTimeout bounds the update check made at startup.
	autoCheckTimeout = 3 * time.Second
	// checkTimeout bounds the check made by the Update screen.
	checkTimeout = 5 * time.Second

	// maxWidth and maxHeight bound the frame. A smaller terminal gets a frame of its size.
	maxWidth, maxHeight = 100, 30
	// crumbSep joins the breadcrumb's segments.
	crumbSep = " > "
)

// Updater checks for and installs releases. *update.Client implements it; tests use a fake.
type Updater interface {
	Latest(ctx context.Context, repo update.Repo) (update.Release, error)
	Install(ctx context.Context, rel update.Release, goos, goarch, dest string) error
}

// screen is one screen of the TUI. Its help.KeyMap lists the screen's own keys: the Model adds the global ones.
// Screens embed screenDefaults for the methods they don't need.
type screen interface {
	help.KeyMap
	// init returns the command to run when the screen is opened.
	init() tea.Cmd
	// update handles a message. Key presses for the global keys never reach it.
	update(msg tea.Msg) tea.Cmd
	// view renders the screen's body.
	view() string
	// crumb returns the screen's segment of the breadcrumb.
	crumb() string
	// resize gives the screen the size available to its body. It is called after every update, so it must be cheap:
	// screens skip expensive work, such as re-rendering, when the size didn't change.
	resize(width, height int)
	// resume returns the command to run when the screen is on top again after the one above it was closed.
	resume() tea.Cmd
	// close cancels the screen's async work. It is called when the screen is closed and when the TUI quits, and it
	// doesn't wait for the work to stop: blocking can deadlock, since a command batched in the same update may not have
	// been started yet, and the event loop that would start it is the one blocked.
	close()
	// busy reports whether the screen has work that must stop before the TUI exits, such as a running test. Quitting
	// cancels it in close and waits until no screen is busy.
	busy() bool
	// capturesKeys reports whether q and ? go to the screen instead of quitting and toggling the help bar, for example
	// while a filter is typed or while work that mustn't be interrupted is in progress. ctrl+c always quits.
	capturesKeys() bool
}

// screenDefaults implements the optional screen methods as no-ops.
type screenDefaults struct{}

func (screenDefaults) init() tea.Cmd      { return nil }
func (screenDefaults) resize(int, int)    {}
func (screenDefaults) resume() tea.Cmd    { return nil }
func (screenDefaults) close()             {}
func (screenDefaults) capturesKeys() bool { return false }
func (screenDefaults) busy() bool         { return false }

// session is the state shared by the screens of one run of the TUI.
type session struct {
	app     *exercises.App
	version string
	updater Updater
	// lang is the key of the selected language, the session-wide filter. It is set from the root menu.
	lang string
	// latest is the tag of a newer release found by the startup check, or "".
	latest string
	// installed is the tag of the release installed by the Update screen, or "". It is used within the session: to ignore
	// a late startup check, and to show "Restart to use …" when the Update screen is opened again.
	installed string
	// dark reports whether the terminal has a dark background, for rendering Markdown and code.
	dark bool
	// stack holds the open screens. The root menu is at the bottom and is never closed.
	stack []screen
	// quitting is set once the TUI quits. It exits as soon as no screen is busy.
	quitting bool
	// noteTTL is how long a note stays visible.
	noteTTL time.Duration
	// lookDocker checks that the docker client is available.
	lookDocker func() (string, error)
}

// push opens sc on top of the current screen and returns its init command.
func (s *session) push(sc screen) tea.Cmd {
	s.stack = append(s.stack, sc)
	return sc.init()
}

// back closes the top screen and returns the resume command of the one below. The root menu is never closed.
func (s *session) back() tea.Cmd {
	if len(s.stack) == 1 {
		return nil
	}
	s.top().close()
	s.stack = s.stack[:len(s.stack)-1]
	return s.top().resume()
}

// quit closes every screen and quits the TUI, once no screen is busy.
func (s *session) quit() tea.Cmd {
	if !s.quitting {
		s.quitting = true
		for _, sc := range s.stack {
			sc.close()
		}
	}
	return s.exitIfDone()
}

// exitIfDone returns tea.Quit if the TUI is quitting and no screen is busy anymore.
func (s *session) exitIfDone() tea.Cmd {
	if s.quitting && !slices.ContainsFunc(s.stack, screen.busy) {
		return tea.Quit
	}
	return nil
}

func (s *session) top() screen {
	return s.stack[len(s.stack)-1]
}

// updateAvailableMsg reports a newer release found by the startup check.
type updateAvailableMsg struct {
	tag string
}

// Model is the root Bubble Tea model.
type Model struct {
	s             *session
	help          help.Model
	width, height int
}

// New returns the model of a TUI on app, running as version, which uses upd for update checks.
func New(app *exercises.App, version string, upd Updater) *Model {
	s := &session{
		app: app, version: version, updater: upd, dark: true,
		noteTTL: 3 * time.Second, lookDocker: runner.LookDocker,
	}
	s.stack = []screen{newRootMenu(s)}
	h := help.New()
	h.Styles = styles.helpKeys
	return &Model{s: s, help: h}
}

// Init starts the top screen, the startup update check and the query for the terminal's background color.
func (m *Model) Init() tea.Cmd {
	return tea.Batch(m.s.top().init(), m.autoCheck(), tea.RequestBackgroundColor)
}

// autoCheck returns the startup update check, or nil if it is turned off, updates aren't configured or this is a
// development build. Failures are silent.
func (m *Model) autoCheck() tea.Cmd {
	repo, version, upd := m.s.app.UpdateRepo(), m.s.version, m.s.updater
	if !m.s.app.Settings().CheckUpdates || repo.IsZero() || version == update.DevVersion {
		return nil
	}
	return func() tea.Msg {
		ctx, cancel := context.WithTimeout(context.Background(), autoCheckTimeout)
		defer cancel()
		rel, err := upd.Latest(ctx, repo)
		if err != nil {
			return nil
		}
		if newer, err := update.Outdated(version, rel.Tag); err != nil || !newer {
			return nil
		}
		return updateAvailableMsg{tag: rel.Tag}
	}
}

// Update handles the global keys (quit, help), keeps the top screen sized and passes everything else to it. Once
// the TUI is quitting it exits as soon as no screen is busy.
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
		width, _ := inner(m.box())
		m.help.SetWidth(width)
	case updateAvailableMsg:
		if m.s.installed == "" { // a late result, after the Update screen installed a release
			m.s.latest = msg.tag
		}
	case tea.BackgroundColorMsg:
		m.s.dark = msg.IsDark()
		styles = newStyles(m.s.dark)
		m.help.Styles = styles.helpKeys
		for _, sc := range m.s.stack {
			if r, ok := sc.(interface{ restyle() }); ok {
				r.restyle()
			}
		}
	case tea.KeyPressMsg:
		captured := m.s.top().capturesKeys()
		switch {
		case key.Matches(msg, keys.ForceQuit), !captured && key.Matches(msg, keys.Quit):
			return m, m.s.quit()
		case !captured && key.Matches(msg, keys.Help):
			m.help.ShowAll = !m.help.ShowAll
		default:
			cmd = m.s.top().update(msg)
		}
	default:
		cmd = m.s.top().update(msg)
	}
	_, _, width, body := m.layout()
	m.s.top().resize(width, body)
	if m.s.quitting {
		// Only the messages that let a busy screen finish matter now.
		return m, tea.Batch(cmd, m.s.exitIfDone())
	}
	return m, cmd
}

// View draws the frame, the banner, the top screen and the help bar.
func (m *Model) View() tea.View {
	banner, helpBar, _, body := m.layout()
	var parts []string
	if banner != "" {
		parts = append(parts, banner)
	}
	if body > 0 { // MaxHeight(0) doesn't clip
		parts = append(parts, lipgloss.NewStyle().Height(body).MaxHeight(body).Render(m.s.top().view()))
	}
	parts = append(parts, helpBar)
	frame := m.frame(lipgloss.JoinVertical(lipgloss.Left, parts...))
	v := tea.NewView(lipgloss.Place(m.width, m.height, lipgloss.Center, lipgloss.Center, frame))
	v.AltScreen = true
	return v
}

// box returns the size of the frame.
func (m *Model) box() (width, height int) {
	return min(maxWidth, m.width), min(maxHeight, m.height)
}

// The frame's horizontal overhead is a border and a column of padding on each side, its vertical one the top and bottom
// border. A label set into an edge has a space on each side, and the edge keeps a ─ beside it.
const (
	borderWidth  = 1
	paddingWidth = 1
	cornerWidth  = 1
	labelSpaces  = 2 // the spaces around a label
	edgeDash     = 1 // the ─ kept on either side of a label
	// frameWidthOverhead and frameHeightOverhead are what the frame takes from the content area.
	frameWidthOverhead  = 2 * (borderWidth + paddingWidth)
	frameHeightOverhead = 2 * borderWidth
	// edgeOverhead is what an edge keeps besides its label: the corners, the dashes and the spaces.
	edgeOverhead = 2*cornerWidth + 2*edgeDash + labelSpaces
)

// inner returns the size of the content area of a frame w×h: inside the border and a column of padding on each side.
func inner(w, h int) (width, height int) {
	return max(w-frameWidthOverhead, 0), max(h-frameHeightOverhead, 0)
}

// layout renders the banner and the help bar for the content area inside the frame, and returns the content area's
// width and the height left for the body between them.
func (m *Model) layout() (banner, helpBar string, width, body int) {
	width, height := inner(m.box())
	if err := m.s.app.ProgressReadOnly(); err != nil {
		banner = styles.banner.Width(width).Render("Progress is read-only for this session: " + err.Error() +
			". Fix or delete the file and restart.")
		height -= lipgloss.Height(banner)
	}
	helpBar = styles.help.Render(m.help.View(helpKeys{m.s.top(), m.s.top().capturesKeys()}))
	return banner, helpBar, width, max(height-lipgloss.Height(helpBar), 0)
}

// frame draws the border around content, which it pads or cuts to the content area. Every line is the frame's width.
func (m *Model) frame(content string) string {
	w, h := m.box()
	if w <= 0 || h <= 0 {
		return ""
	}
	crumbs := make([]string, len(m.s.stack))
	for i, sc := range m.s.stack {
		crumbs[i] = sc.crumb()
	}
	slot := styles.dim.Render(m.s.version)
	if m.s.latest != "" {
		slot = styles.warning.Render("Update " + m.s.latest + " available")
	}

	width, height := inner(w, h)
	lines := strings.Split(content, "\n")
	side := styles.border.Render("│")
	pad := strings.Repeat(" ", paddingWidth)
	out := []string{edge(w, "╭", "╮", breadcrumb(crumbs, w-edgeOverhead), false)}
	for i := range height {
		line := ""
		if i < len(lines) {
			line = ansi.Truncate(lines[i], width, "")
		}
		out = append(out, side+pad+line+strings.Repeat(" ", width-ansi.StringWidth(line))+pad+side)
	}
	if h > 1 {
		out = append(out, edge(w, "╰", "╯", slot, true))
	}
	for i, l := range out {
		out[i] = ansi.Truncate(l, w, "") // a frame narrower than its corners and padding
	}
	return strings.Join(out, "\n")
}

// edge draws a horizontal border w wide between the corners left and right. A label is set into it after the first ─,
// or before the last one if atEnd is set. A label that doesn't fit is left out.
func edge(w int, left, right, label string, atEnd bool) string {
	n := lipgloss.Width(label)
	if n == 0 || n > w-edgeOverhead {
		return styles.border.Render(left + strings.Repeat("─", max(w-2*cornerWidth, 0)) + right)
	}
	fill := strings.Repeat("─", w-edgeOverhead+1-n) // one ─ is written outside fill
	if atEnd {
		return styles.border.Render(left+fill+" ") + label + styles.border.Render(" ─"+right)
	}
	return styles.border.Render(left+"─ ") + label + styles.border.Render(" "+fill+right)
}

// breadcrumb renders the segments joined with crumbSep, at most width wide. If they don't fit, leading segments are
// replaced by …, and as a last resort the last segment is truncated.
func breadcrumb(segs []string, width int) string {
	if width < 1 || len(segs) == 0 {
		return ""
	}
	for i := range segs {
		parts := segs[i:]
		if i > 0 {
			parts = append([]string{"…"}, parts...)
		}
		if lipgloss.Width(strings.Join(parts, crumbSep)) <= width {
			return renderCrumbs(parts)
		}
	}
	last := segs[len(segs)-1]
	var parts []string
	if prefix := lipgloss.Width("…" + crumbSep); len(segs) > 1 && width-prefix >= 2 { // a character and …
		parts = []string{"…"}
		width -= prefix
	}
	return renderCrumbs(append(parts, ansi.Truncate(last, width, "…")))
}

// renderCrumbs styles the segments: the ancestors and separators dim, the last one highlighted.
func renderCrumbs(parts []string) string {
	last := styles.crumb.Render(parts[len(parts)-1])
	if len(parts) == 1 {
		return last
	}
	return styles.dim.Render(strings.Join(parts[:len(parts)-1], crumbSep)+crumbSep) + last
}

// helpKeys adds the global keys to the screen's. While the screen captures keys, only ctrl+c quits and ? does nothing.
type helpKeys struct {
	screen   help.KeyMap
	captured bool
}

func (h helpKeys) ShortHelp() []key.Binding {
	if h.captured {
		return append(h.screen.ShortHelp(), keys.ForceQuit)
	}
	return append(h.screen.ShortHelp(), keys.Quit, keys.Help)
}

func (h helpKeys) FullHelp() [][]key.Binding {
	if h.captured {
		return append(h.screen.FullHelp(), []key.Binding{keys.ForceQuit})
	}
	return append(h.screen.FullHelp(), []key.Binding{keys.Quit, keys.HelpLess})
}
