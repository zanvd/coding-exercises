package ui

import (
	"context"
	"runtime"
	"strings"

	"exercise-tui/internal/update"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
)

var (
	installKey = key.NewBinding(key.WithKeys("y"), key.WithHelp("y", "install"))
	declineKey = key.NewBinding(key.WithKeys("n"), key.WithHelp("n", "don't install"))
)

type upgradeState int

const (
	upgradeChecking upgradeState = iota
	upgradeDev
	upgradeCurrent
	upgradeAvailable
	upgradeInstalling
	upgradeInstalled
	upgradeCheckFailed
	upgradeInstallFailed
)

// upgradeCheckedMsg and upgradeInstalledMsg carry the result of a check or install back to the screen that started it.
type (
	upgradeCheckedMsg struct {
		from *upgradeScreen
		rel  update.Release
		err  error
	}
	upgradeInstalledMsg struct {
		from *upgradeScreen
		err  error
	}
)

// upgradeScreen checks for a newer release when opened and offers to install it.
type upgradeScreen struct {
	screenDefaults
	s       *session
	state   upgradeState
	rel     update.Release
	err     error // why the check or install failed
	spinner spinner.Model
	cancel  context.CancelFunc // cancels the check or install in progress
}

func newUpgradeScreen(s *session) *upgradeScreen {
	return &upgradeScreen{s: s, spinner: spinner.New(spinner.WithSpinner(spinner.Dot)), cancel: func() {}}
}

// init starts the check. A development build is never updated, so it makes no request, and neither does a session
// that has already installed a release.
func (u *upgradeScreen) init() tea.Cmd {
	switch {
	case u.s.version == update.DevVersion:
		u.state = upgradeDev
		return nil
	case u.s.installed != "":
		u.state, u.rel.Tag = upgradeInstalled, u.s.installed
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), checkTimeout)
	u.cancel = cancel
	upd, repo := u.s.updater, u.s.app.UpdateRepo()
	return tea.Batch(u.spinner.Tick, func() tea.Msg {
		defer cancel()
		rel, err := upd.Latest(ctx, repo)
		return upgradeCheckedMsg{from: u, rel: rel, err: err}
	})
}

func (u *upgradeScreen) install() tea.Cmd {
	u.state = upgradeInstalling
	ctx, cancel := context.WithCancel(context.Background())
	u.cancel = cancel
	upd, rel := u.s.updater, u.rel
	return tea.Batch(u.spinner.Tick, func() tea.Msg {
		defer cancel()
		exe, err := update.Executable()
		if err == nil {
			err = upd.Install(ctx, rel, runtime.GOOS, runtime.GOARCH, exe)
		}
		return upgradeInstalledMsg{from: u, err: err}
	})
}

func (u *upgradeScreen) close() { u.cancel() }

// capturesKeys keeps q from quitting in the middle of an install. Only ctrl+c interrupts it.
func (u *upgradeScreen) capturesKeys() bool { return u.state == upgradeInstalling }

func (u *upgradeScreen) update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case upgradeCheckedMsg:
		if msg.from == u {
			u.checked(msg.rel, msg.err)
		}
	case upgradeInstalledMsg:
		if msg.from == u {
			u.err = msg.err
			if msg.err != nil {
				u.state = upgradeInstallFailed
			} else {
				u.state = upgradeInstalled
				u.s.latest, u.s.installed = "", u.rel.Tag // the frame no longer shows the notice
			}
		}
	case spinner.TickMsg:
		if u.state == upgradeChecking || u.state == upgradeInstalling {
			var cmd tea.Cmd
			u.spinner, cmd = u.spinner.Update(msg)
			return cmd
		}
	case tea.KeyPressMsg:
		switch {
		case u.state == upgradeInstalling:
			// esc would hide whether the binary was replaced.
		case key.Matches(msg, keys.Back), u.state == upgradeAvailable && key.Matches(msg, declineKey):
			return u.s.back()
		case u.state == upgradeAvailable && key.Matches(msg, installKey):
			return u.install()
		}
	}
	return nil
}

func (u *upgradeScreen) checked(rel update.Release, err error) {
	newer := false
	if err == nil {
		newer, err = update.Outdated(u.s.version, rel.Tag)
	}
	u.rel, u.err = rel, err
	switch {
	case err != nil:
		u.state = upgradeCheckFailed
	case newer:
		u.state = upgradeAvailable
	default:
		u.state = upgradeCurrent
	}
}

func (u *upgradeScreen) crumb() string { return "Update" }

func (u *upgradeScreen) view() string {
	var b strings.Builder
	switch u.state {
	case upgradeChecking:
		b.WriteString(u.spinner.View() + " Checking for updates…")
	case upgradeDev:
		b.WriteString("This is a development build, so it isn't updated.")
	case upgradeCurrent:
		b.WriteString("You are up to date (" + u.s.version + ").")
	case upgradeAvailable:
		b.WriteString(u.rel.Tag + " is available.\n" + styles.dim.Render(u.rel.URL) + "\n\nDownload and install? (y/n)")
	case upgradeInstalling:
		b.WriteString(u.spinner.View() + " Installing " + u.rel.Tag + "…")
	case upgradeInstalled:
		b.WriteString("Restart to use " + u.rel.Tag + ".")
	case upgradeCheckFailed:
		b.WriteString(styles.err.Render("Couldn't check for updates: " + u.err.Error()))
	case upgradeInstallFailed:
		b.WriteString(styles.err.Render("Update failed: " + u.err.Error()))
	}
	return b.String()
}

func (u *upgradeScreen) ShortHelp() []key.Binding {
	switch u.state {
	case upgradeAvailable:
		return []key.Binding{installKey, declineKey, keys.Back}
	case upgradeInstalling:
		return nil
	}
	return []key.Binding{keys.Back}
}

func (u *upgradeScreen) FullHelp() [][]key.Binding {
	return [][]key.Binding{u.ShortHelp()}
}
