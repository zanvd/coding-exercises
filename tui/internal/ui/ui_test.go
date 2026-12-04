package ui

import (
	"context"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"exercise-tui/internal/exercises"
	"exercise-tui/internal/runner"
	"exercise-tui/internal/testutil"
	"exercise-tui/internal/update"

	"charm.land/bubbles/v2/cursor"
	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
	"github.com/google/go-cmp/cmp"
)

// updateConfig is the update section of testConfig.
const updateConfig = "update:\n  repo: https://github.com/owner/name\n"

var testConfig = updateConfig + testutil.Config(testutil.Python, testutil.Go, testutil.PHP)

// exerciseFiles is an exercise supporting Python and Go but not PHP.
var exerciseFiles = []string{
	"algorithms/a01-one/a01.py",
	"algorithms/a01-one/test_a01.py",
	"algorithms/a01-one/solutions/a01.py",
	"algorithms/a01-one/suite/test_a01_suite.py",
	"algorithms/a01-one/a01.go",
	"algorithms/a01-one/a01_test.go",
	"algorithms/a01-one/solutions/a01.go",
	"algorithms/a01-one/suite/a01_suite_test.go",
}

// newRepo writes a repository with testConfig, the exercise and files (path -> content) and returns its root.
func newRepo(t *testing.T, files map[string]string) string {
	t.Helper()
	all := map[string]string{}
	for _, f := range exerciseFiles {
		all[f] = ""
	}
	maps.Copy(all, files)
	return testutil.NewRepo(t, testConfig, all)
}

func openApp(t *testing.T, root string) *exercises.App {
	t.Helper()
	app, err := exercises.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	return app
}

type fakeUpdater struct {
	rel        update.Release
	err        error
	installErr error

	latestCalls int
	installed   []update.Release
	ctxErr      error // of the last call's context, when it was made
}

func (f *fakeUpdater) Latest(ctx context.Context, _ update.Repo) (update.Release, error) {
	f.latestCalls++
	f.ctxErr = ctx.Err()
	return f.rel, f.err
}

func (f *fakeUpdater) Install(ctx context.Context, rel update.Release, _, _, _ string) error {
	f.installed = append(f.installed, rel)
	f.ctxErr = ctx.Err()
	return f.installErr
}

var release = update.Release{Tag: "v1.1.0", URL: "https://github.com/owner/name/releases/tag/v1.1.0"}

// newModel returns a model on app, sized to fit the views in tests.
func newModel(t *testing.T, app *exercises.App, version string, upd Updater) *Model {
	t.Helper()
	m := New(app, version, upd)
	send(m, tea.WindowSizeMsg{Width: 80, Height: 24})
	return m
}

// press returns the key press for a key name as key.Binding uses it.
func press(k string) tea.KeyPressMsg {
	switch k {
	case "enter":
		return tea.KeyPressMsg{Code: tea.KeyEnter}
	case "esc":
		return tea.KeyPressMsg{Code: tea.KeyEscape}
	case "space":
		return tea.KeyPressMsg{Code: tea.KeySpace, Text: " "}
	case "down":
		return tea.KeyPressMsg{Code: tea.KeyDown}
	case "up":
		return tea.KeyPressMsg{Code: tea.KeyUp}
	case "pgdown":
		return tea.KeyPressMsg{Code: tea.KeyPgDown}
	case "ctrl+c":
		return tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}
	}
	return tea.KeyPressMsg{Code: []rune(k)[0], Text: k}
}

// send passes msgs to m and then the messages of the commands they return, until none are left. Spinner ticks and
// cursor blinks are dropped, since each one schedules the next.
func send(m *Model, msgs ...tea.Msg) {
	for len(msgs) > 0 {
		msg := msgs[0]
		msgs = msgs[1:]
		switch msg.(type) {
		case spinner.TickMsg, cursor.BlinkMsg:
			continue
		}
		_, cmd := m.Update(msg)
		msgs = append(msgs, run(cmd)...)
	}
}

// sendKeys sends key presses to m.
func sendKeys(m *Model, names ...string) {
	for _, k := range names {
		send(m, press(k))
	}
}

// run runs cmd and returns its messages, with batches flattened.
func run(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	switch msg := cmd().(type) {
	case nil:
		return nil
	case tea.BatchMsg:
		var msgs []tea.Msg
		for _, c := range msg {
			msgs = append(msgs, run(c)...)
		}
		return msgs
	default:
		return []tea.Msg{msg}
	}
}

// view returns m's frame as plain text: the top border with the breadcrumb, the content area without the side borders
// and padding, and the bottom border. Trailing spaces are removed.
func view(m *Model) string {
	var lines []string
	for l := range strings.SplitSeq(ansi.Strip(m.View().Content), "\n") {
		l = strings.TrimSpace(l) // the space around the frame
		if l == "" {
			continue
		}
		if inner, ok := strings.CutPrefix(l, "│ "); ok {
			l = strings.TrimRight(strings.TrimSuffix(inner, "│"), " ")
		}
		lines = append(lines, l)
	}
	return strings.Join(lines, "\n")
}

// docView returns the views of m's top screen, a document, from where it is scrolled to its end, a page at a time.
func docView(t *testing.T, m *Model) string {
	t.Helper()
	d, ok := m.s.top().(*docScreen)
	if !ok {
		t.Fatalf("top screen is %T, want a document", m.s.top())
	}
	v := view(m)
	for !d.pager.vp.AtBottom() {
		offset := d.pager.vp.YOffset()
		sendKeys(m, "pgdown")
		if d.pager.vp.YOffset() == offset {
			t.Fatalf("pgdown doesn't scroll %q", d.crumb())
		}
		v += "\n" + view(m)
	}
	return v
}

func TestRootMenu_Items(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		config string
		files  []string
		want   []string
	}{
		{
			name: "languages by name, then About, Update and Settings",
			want: []string{"Go", "Python", "About", "Update", "Settings"},
		},
		{
			name:   "no Update without an update repository",
			config: strings.TrimPrefix(testConfig, updateConfig),
			want:   []string{"Go", "Python", "About", "Settings"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := map[string]string{}
			if tt.config != "" {
				files["tui/config.yaml"] = tt.config
			}
			m := newModel(t, openApp(t, newRepo(t, files)), "v1.0.0", &fakeUpdater{})
			r := m.s.top().(*rootMenu)
			var got []string
			for _, it := range r.items {
				got = append(got, it.label)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("items mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestNavigation_LanguageFilter(t *testing.T) {
	t.Parallel()
	m := newModel(t, openApp(t, newRepo(t, nil)), "v1.0.0", &fakeUpdater{})

	sendKeys(m, "enter")
	if c, ok := m.s.top().(*categoryList); !ok || c.lang.Key != "go" || m.s.lang != "go" {
		t.Fatalf("after choosing Go: top %T, filter %q", m.s.top(), m.s.lang)
	}

	sendKeys(m, "esc")
	if _, ok := m.s.top().(*rootMenu); !ok {
		t.Fatalf("esc didn't go back to the root menu, top is %T", m.s.top())
	}

	sendKeys(m, "down", "enter")
	if m.s.lang != "python" {
		t.Errorf("after choosing Python the filter is %q, want python", m.s.lang)
	}

	// The root menu is never closed.
	sendKeys(m, "esc", "esc")
	if len(m.s.stack) != 1 {
		t.Errorf("stack has %d screens, want 1", len(m.s.stack))
	}
}

func TestNavigation_SettingsKeepsFilter(t *testing.T) {
	t.Parallel()
	m := newModel(t, openApp(t, newRepo(t, nil)), "v1.0.0", &fakeUpdater{})
	sendKeys(m, "enter", "esc", "s")
	if _, ok := m.s.top().(*settingsScreen); !ok {
		t.Fatalf("s opened %T, want the settings screen", m.s.top())
	}
	sendKeys(m, "esc")
	if _, ok := m.s.top().(*rootMenu); !ok || m.s.lang != "go" {
		t.Errorf("after leaving settings: top %T, filter %q", m.s.top(), m.s.lang)
	}
}

func TestAbout(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		config string
		want   []string
		absent string
	}{
		{
			name: "with the repository link",
			want: []string{
				"How to use it", "https://github.com/owner/name", "open a pull request", "report it on GitHub:",
				"https://github.com/owner/name/issues",
			},
		},
		{
			name:   "without a repository",
			config: strings.TrimPrefix(testConfig, updateConfig),
			want:   []string{"How to use it", "Additional exercises and languages"},
			absent: "github.com",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := map[string]string{}
			if tt.config != "" {
				files["tui/config.yaml"] = tt.config
			}
			for _, open := range []string{"a", "enter"} { // the key, then the menu item
				m := newModel(t, openApp(t, newRepo(t, files)), "v1.0.0", &fakeUpdater{})
				if open == "a" {
					sendKeys(m, "a")
				} else {
					sendKeys(m, "down", "down", "enter")
				}
				if m.s.top().crumb() != "About" {
					t.Fatalf("opened %q via %q, want About", m.s.top().crumb(), open)
				}
				v := docView(t, m)
				for _, w := range tt.want {
					if !strings.Contains(v, w) {
						t.Errorf("About lacks %q:\n%s", w, v)
					}
				}
				if tt.absent != "" && strings.Contains(v, tt.absent) {
					t.Errorf("About contains %q:\n%s", tt.absent, v)
				}
				sendKeys(m, "esc")
				if _, ok := m.s.top().(*rootMenu); !ok || m.s.lang != "" {
					t.Errorf("after esc: top %T, filter %q", m.s.top(), m.s.lang)
				}
			}
		})
	}
}

func TestGlobalKeys(t *testing.T) {
	t.Parallel()
	m := newModel(t, openApp(t, newRepo(t, nil)), "v1.0.0", &fakeUpdater{})

	if v := view(m); !strings.Contains(v, "? more") || strings.Contains(v, "↑/k up") {
		t.Errorf("short help expected:\n%s", v)
	}
	sendKeys(m, "?")
	if v := view(m); !strings.Contains(v, "? less") || !strings.Contains(v, "↑/k up") {
		t.Errorf("full help expected after ?:\n%s", v)
	}

	for _, k := range []string{"q", "ctrl+c"} {
		if !quits(m, k) {
			t.Errorf("%s doesn't quit", k)
		}
	}
}

// quits reports whether pressing k makes m quit.
func quits(m *Model, k string) bool {
	_, cmd := m.Update(press(k))
	msgs := run(cmd)
	return len(msgs) == 1 && msgs[0] == tea.QuitMsg{}
}

func TestSettings_Toggle(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name        string
		keys        []string
		dockerFound bool
		wantFile    string
		wantView    []string
		wantNotView []string
	}{
		{
			name:        "Docker on",
			keys:        []string{"enter"},
			dockerFound: true,
			wantFile:    "docker: true\ncheck_updates: true\n",
			wantView:    []string{"Docker: on", "Check for updates on startup: on"},
			wantNotView: []string{"Warning"},
		},
		{
			name:     "Docker on without docker",
			keys:     []string{"enter"},
			wantFile: "docker: true\ncheck_updates: true\n",
			wantView: []string{"Docker: on", "Warning: docker isn't on PATH"},
		},
		{
			name:        "Docker on and off again clears the warning",
			keys:        []string{"enter", "space"},
			wantFile:    "docker: false\ncheck_updates: true\n",
			wantView:    []string{"Docker: off"},
			wantNotView: []string{"Warning"},
		},
		{
			name:     "update check off",
			keys:     []string{"down", "space"},
			wantFile: "docker: false\ncheck_updates: false\n",
			wantView: []string{"Docker: off", "Check for updates on startup: off"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := newRepo(t, nil)
			m := newModel(t, openApp(t, root), "v1.0.0", &fakeUpdater{})
			m.s.lookDocker = func() (string, error) {
				if tt.dockerFound {
					return "/usr/bin/docker", nil
				}
				return "", runner.ErrNoDocker
			}
			sendKeys(m, "s")
			sendKeys(m, tt.keys...)

			data, err := os.ReadFile(filepath.Join(root, "tui", "settings.yaml"))
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.wantFile, string(data)); diff != "" {
				t.Errorf("settings.yaml mismatch (-want +got):\n%s", diff)
			}
			v := view(m)
			for _, s := range tt.wantView {
				if !strings.Contains(v, s) {
					t.Errorf("view lacks %q:\n%s", s, v)
				}
			}
			for _, s := range tt.wantNotView {
				if strings.Contains(v, s) {
					t.Errorf("view has %q:\n%s", s, v)
				}
			}
		})
	}
}

func TestSettings_FailedWrite(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		// setup breaks writing to the settings file of the repository at root.
		setup     func(t *testing.T, root string)
		wantStart string // the startup error shown on the screen, if any
		wantErr   string
	}{
		{
			name: "unparseable file",
			setup: func(t *testing.T, root string) {
				testutil.WriteFile(t, filepath.Join(root, "tui", "settings.yaml"), "docker: [\n", 0o644)
			},
			wantStart: "load settings",
			wantErr:   "save settings",
		},
		{
			name: "read-only directory",
			setup: func(t *testing.T, root string) {
				if os.Geteuid() == 0 {
					t.Skip("root can write anywhere")
				}
				dir := filepath.Join(root, "tui")
				if err := os.Chmod(dir, 0o555); err != nil {
					t.Fatal(err)
				}
				t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })
			},
			wantErr: "save settings",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := newRepo(t, nil)
			tt.setup(t, root)
			path := filepath.Join(root, "tui", "settings.yaml")
			before, _ := os.ReadFile(path)

			m := newModel(t, openApp(t, root), "v1.0.0", &fakeUpdater{})
			sendKeys(m, "s")
			if v := view(m); !strings.Contains(v, tt.wantStart) {
				t.Errorf("view lacks the startup error %q:\n%s", tt.wantStart, v)
			}
			sendKeys(m, "enter")

			if m.s.app.Settings().Docker {
				t.Error("the toggle wasn't reverted")
			}
			after, _ := os.ReadFile(path)
			if string(after) != string(before) {
				t.Errorf("settings.yaml changed from %q to %q", before, after)
			}
			v := view(m)
			for _, s := range []string{"Docker: off", tt.wantErr} {
				if !strings.Contains(v, s) {
					t.Errorf("view lacks %q:\n%s", s, v)
				}
			}
			if tt.wantStart != "" && strings.Contains(v, tt.wantStart) {
				t.Errorf("the startup error is still shown next to the toggle error:\n%s", v)
			}
		})
	}
}

func TestReadOnlyBanner(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		progress string
		want     bool
	}{
		{name: "valid progress", progress: "algorithms:\n  a01-one:\n    python:\n      status: completed\n"},
		{name: "invalid progress", progress: "algorithms:\n  a01-one:\n    python:\n      status: done\n", want: true},
		{name: "unparseable progress", progress: "algorithms: [\n", want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := newRepo(t, map[string]string{"tui/progress.yaml": tt.progress})
			m := newModel(t, openApp(t, root), "v1.0.0", &fakeUpdater{})
			// The banner is on every screen, inside the frame.
			for _, k := range []string{"", "s", "esc", "enter"} {
				if k != "" {
					sendKeys(m, k)
				}
				v := view(m)
				// The banner wraps, possibly within the path.
				lines := strings.Split(v, "\n")
				for i, l := range lines {
					lines[i] = strings.TrimSpace(l)
				}
				joined := strings.Join(lines, "")
				// It is the first line inside the frame, under the top border.
				got := strings.HasPrefix(lines[1], "Progress is read-only for this session") &&
					strings.Contains(joined, filepath.Join(root, "tui", "progress.yaml"))
				if got != tt.want {
					t.Errorf("on %T: banner shown %v, want %v:\n%s", m.s.top(), got, tt.want, v)
				}
			}
		})
	}
}

func TestAutoCheck(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		settings  string
		version   string
		upd       *fakeUpdater
		wantCalls int
		wantSlot  string
	}{
		{
			name:      "newer release",
			version:   "v1.0.0",
			upd:       &fakeUpdater{rel: release},
			wantCalls: 1,
			wantSlot:  "Update v1.1.0 available",
		},
		{
			name:      "up to date",
			version:   "v1.1.0",
			upd:       &fakeUpdater{rel: release},
			wantCalls: 1,
			wantSlot:  "v1.1.0",
		},
		{
			name:      "failure is silent",
			version:   "v1.0.0",
			upd:       &fakeUpdater{err: update.ErrOffline},
			wantCalls: 1,
			wantSlot:  "v1.0.0",
		},
		{
			name:     "turned off",
			settings: "check_updates: false\n",
			version:  "v1.0.0",
			upd:      &fakeUpdater{rel: release},
			wantSlot: "v1.0.0",
		},
		{
			name:     "development build",
			version:  update.DevVersion,
			upd:      &fakeUpdater{rel: release},
			wantSlot: "dev",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			files := map[string]string{}
			if tt.settings != "" {
				files["tui/settings.yaml"] = tt.settings
			}
			m := newModel(t, openApp(t, newRepo(t, files)), tt.version, tt.upd)
			send(m, run(m.Init())...)

			if tt.upd.latestCalls != tt.wantCalls {
				t.Errorf("got %d checks, want %d", tt.upd.latestCalls, tt.wantCalls)
			}
			if got := slot(m); got != tt.wantSlot {
				t.Errorf("got %q in the bottom right, want %q", got, tt.wantSlot)
			}
			// The root menu's item stays plain, whatever the check found.
			if v := view(m); !slices.Contains(strings.Split(v, "\n"), "  Update") {
				t.Errorf("the root menu has no plain Update item:\n%s", v)
			}
			if len(tt.upd.installed) != 0 {
				t.Error("the automatic check installed a release")
			}
		})
	}
}

func TestUpgradeScreen(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name          string
		version       string
		upd           *fakeUpdater
		keys          []string
		wantChecks    int
		wantInstalled bool
		wantView      string
		wantBack      bool
	}{
		{
			name:     "development build makes no request",
			version:  update.DevVersion,
			upd:      &fakeUpdater{rel: release},
			wantView: "This is a development build",
		},
		{
			name:       "up to date",
			version:    "v1.1.0",
			upd:        &fakeUpdater{rel: release},
			wantChecks: 1,
			wantView:   "You are up to date (v1.1.0).",
		},
		{
			name:       "available",
			version:    "v1.0.0",
			upd:        &fakeUpdater{rel: release},
			wantChecks: 1,
			wantView:   "v1.1.0 is available.\n" + release.URL + "\n\nDownload and install? (y/n)",
		},
		{
			name:          "install",
			version:       "v1.0.0",
			upd:           &fakeUpdater{rel: release},
			keys:          []string{"y"},
			wantChecks:    1,
			wantInstalled: true,
			wantView:      "Restart to use v1.1.0.",
		},
		{
			name:       "decline",
			version:    "v1.0.0",
			upd:        &fakeUpdater{rel: release},
			keys:       []string{"n"},
			wantChecks: 1,
			wantBack:   true,
		},
		{
			name:       "y does nothing when up to date",
			version:    "v1.1.0",
			upd:        &fakeUpdater{rel: release},
			keys:       []string{"y"},
			wantChecks: 1,
			wantView:   "You are up to date",
		},
		{
			name:       "check fails",
			version:    "v1.0.0",
			upd:        &fakeUpdater{err: update.ErrRateLimited},
			wantChecks: 1,
			wantView:   "Couldn't check for updates: " + update.ErrRateLimited.Error(),
		},
		{
			name:          "install fails",
			version:       "v1.0.0",
			upd:           &fakeUpdater{rel: release, installErr: update.ErrChecksum},
			keys:          []string{"y"},
			wantChecks:    1,
			wantInstalled: true,
			wantView:      "Update failed: " + update.ErrChecksum.Error(),
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newModel(t, openApp(t, newRepo(t, nil)), tt.version, tt.upd)
			sendKeys(m, "down", "down", "down", "enter")
			if _, ok := m.s.top().(*upgradeScreen); !ok {
				t.Fatalf("opened %T, want the update screen", m.s.top())
			}
			sendKeys(m, tt.keys...)

			if tt.upd.latestCalls != tt.wantChecks {
				t.Errorf("got %d checks, want %d", tt.upd.latestCalls, tt.wantChecks)
			}
			if got := len(tt.upd.installed) > 0; got != tt.wantInstalled {
				t.Errorf("installed %v, want %v", got, tt.wantInstalled)
			}
			if _, ok := m.s.top().(*rootMenu); ok != tt.wantBack {
				t.Errorf("top is %T, want back %v", m.s.top(), tt.wantBack)
			}
			if v := view(m); !strings.Contains(v, tt.wantView) {
				t.Errorf("view lacks %q:\n%s", tt.wantView, v)
			}
		})
	}
}

func TestUpgradeScreen_AfterInstall(t *testing.T) {
	t.Parallel()
	upd := &fakeUpdater{rel: release}
	m := newModel(t, openApp(t, newRepo(t, nil)), "v1.0.0", upd)
	send(m, run(m.Init())...)
	if got := slot(m); got != "Update v1.1.0 available" {
		t.Fatalf("before the install the bottom right shows %q", got)
	}
	sendKeys(m, "down", "down", "down", "enter", "y", "esc")

	// The running version is still the old one until a restart.
	if got := slot(m); got != "v1.0.0" {
		t.Errorf("after the install the bottom right shows %q, want v1.0.0", got)
	}
	// A late result of the startup check doesn't bring the notice back.
	send(m, updateAvailableMsg{tag: release.Tag})
	if got := slot(m); got != "v1.0.0" {
		t.Errorf("after a late startup check the bottom right shows %q, want v1.0.0", got)
	}

	// Reopening the screen doesn't offer the installed release again.
	sendKeys(m, "enter")
	if v := view(m); !strings.Contains(v, "Restart to use v1.1.0.") || upd.latestCalls != 2 {
		t.Errorf("after %d checks the reopened screen shows:\n%s", upd.latestCalls, v)
	}
}

func TestUpgradeScreen_InstallIsNotInterrupted(t *testing.T) {
	t.Parallel()
	upd := &fakeUpdater{rel: release}
	m := newModel(t, openApp(t, newRepo(t, nil)), "v1.0.0", upd)
	sendKeys(m, "down", "down", "down", "enter")
	_, install := m.Update(press("y")) // the installation is still running

	v := view(m)
	if !strings.Contains(v, "ctrl+c quit") || strings.Contains(v, "q quit") || strings.Contains(v, "? more") {
		t.Errorf("the help bar should offer only ctrl+c during the install:\n%s", v)
	}
	if quits(m, "q") {
		t.Error("q quit during the install")
	}
	sendKeys(m, "esc")
	if _, ok := m.s.top().(*upgradeScreen); !ok {
		t.Fatalf("esc closed the screen during the install, top is %T", m.s.top())
	}
	if !quits(m, "ctrl+c") {
		t.Fatal("ctrl+c didn't quit during the install")
	}
	run(install)
	if upd.ctxErr == nil {
		t.Error("quitting didn't cancel the install")
	}
}

// TestUpgradeScreen_ClosedCheck covers leaving the screen while the check is running and opening it again before the
// first check's result arrives.
func TestUpgradeScreen_ClosedCheck(t *testing.T) {
	t.Parallel()
	upd := &fakeUpdater{rel: release}
	m := newModel(t, openApp(t, newRepo(t, nil)), "v1.0.0", upd)
	sendKeys(m, "down", "down", "down")
	_, first := m.Update(press("enter"))
	sendKeys(m, "esc")
	_, second := m.Update(press("enter"))

	stale := run(first)
	if upd.ctxErr == nil {
		t.Error("closing the screen didn't cancel its check")
	}
	send(m, stale...)
	if u := m.s.top().(*upgradeScreen); u.state != upgradeChecking {
		t.Errorf("the closed screen's result changed the new one's state to %v", u.state)
	}

	send(m, run(second)...)
	if v := view(m); !strings.Contains(v, "v1.1.0 is available.") {
		t.Errorf("the new screen's result wasn't shown:\n%s", v)
	}
}

func TestRootMenu_NoLanguages(t *testing.T) {
	t.Parallel()
	m := newModel(t, openApp(t, testutil.NewRepo(t, testConfig, nil)), "v1.0.0", &fakeUpdater{})
	v := view(m)
	for _, want := range []string{"No exercises found for any configured language.", "Update", "Settings"} {
		if !strings.Contains(v, want) {
			t.Errorf("root menu without exercises lacks %q:\n%s", want, v)
		}
	}
}
