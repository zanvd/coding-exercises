package exercises

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"exercise-tui/internal/catalog"
	"exercise-tui/internal/config"
	"exercise-tui/internal/runner"
	"exercise-tui/internal/testutil"

	"github.com/google/go-cmp/cmp"
)

var pythonLang = config.Language{
	Name:       "Python",
	StubFile:   "{id}.py",
	TestFile:   "test_{id}.py",
	SuiteFile:  "test_{id}_suite.py",
	TestCmd:    []string{"pytest", "test_{id}.py"},
	SuiteCmd:   []string{"pytest", "-o", "addopts=", "."},
	Dockerfile: "docker/python.Dockerfile",
}

// addLangFiles adds the four files that make the exercise in dir support a language. files are the stub, test, solution
// and suite file names, relative to dir.
func addLangFiles(fsys fstest.MapFS, dir string, files ...string) {
	for _, f := range files {
		fsys[dir+"/"+f] = &fstest.MapFile{}
	}
}

// exerciseFixture returns the exercise algorithms/a01-clean-palindrome, scanned from a tree where it supports python.
func exerciseFixture(t *testing.T) catalog.Exercise {
	t.Helper()
	fsys := fstest.MapFS{}
	addLangFiles(
		fsys, "algorithms/a01-clean-palindrome", "a01.py", "test_a01.py", "solutions/a01.py", "suite/test_a01_suite.py",
	)
	c, err := catalog.Build(fsys, map[string]config.Language{"python": pythonLang})
	if err != nil {
		t.Fatal(err)
	}
	return c.CategoriesFor("python")[0].Exercises()[0]
}

func TestApp_Command(t *testing.T) {
	lang := config.Language{
		TestCmd:    []string{"pytest", "test_{id}.py", "--rootdir={root}"},
		SuiteCmd:   []string{"pytest", "{dir}", "{reldir}", "{Id}-{slug}"},
		Path:       []string{"{root}/.venv/bin", "{dir}/bin"},
		Env:        map[string]string{"Z": "{id}", "A": "{reldir}/{reldir}"},
		Dockerfile: "docker/python.Dockerfile",
	}
	cfg := &config.Config{Timeout: 5 * time.Second, Languages: map[string]config.Language{"python": lang}}
	ex := exerciseFixture(t)

	tests := []struct {
		name   string
		docker bool
		kind   runner.Kind
		dir    string
		want   runner.Command
	}{
		{
			name: "tests run",
			kind: runner.KindTests,
			dir:  "/repo/algorithms/a01-clean-palindrome",
			want: runner.Command{
				Kind:    runner.KindTests,
				Argv:    []string{"pytest", "test_a01.py", "--rootdir=/repo"},
				Dir:     "/repo/algorithms/a01-clean-palindrome",
				Env:     []string{"A=algorithms/a01-clean-palindrome/algorithms/a01-clean-palindrome", "Z=a01"},
				Path:    []string{"/repo/.venv/bin", "/repo/algorithms/a01-clean-palindrome/bin"},
				Timeout: 5 * time.Second,
			},
		},
		{
			name: "suite run",
			kind: runner.KindSuite,
			dir:  "/repo/.tmp/a01-python-123",
			want: runner.Command{
				Kind:    runner.KindSuite,
				Argv:    []string{"pytest", "/repo/.tmp/a01-python-123", ".tmp/a01-python-123", "A01-clean-palindrome"},
				Dir:     "/repo/.tmp/a01-python-123",
				Env:     []string{"A=.tmp/a01-python-123/.tmp/a01-python-123", "Z=a01"},
				Path:    []string{"/repo/.venv/bin", "/repo/.tmp/a01-python-123/bin"},
				Timeout: 5 * time.Second,
			},
		},
		{
			name:   "docker tests run",
			docker: true,
			kind:   runner.KindTests,
			dir:    "/repo/algorithms/a01-clean-palindrome",
			want: runner.Command{
				Kind:    runner.KindTests,
				Argv:    []string{"pytest", "test_a01.py", "--rootdir=/work"},
				Dir:     "/repo/algorithms/a01-clean-palindrome",
				Env:     []string{"A=algorithms/a01-clean-palindrome/algorithms/a01-clean-palindrome", "Z=a01"},
				Timeout: 5 * time.Second,
				Docker: &runner.Docker{
					Language:   "python",
					Dockerfile: "/repo/tui/docker/python.Dockerfile",
					Root:       "/repo",
					Workdir:    "/work/algorithms/a01-clean-palindrome",
				},
			},
		},
		{
			name:   "docker suite run",
			docker: true,
			kind:   runner.KindSuite,
			dir:    "/repo/.tmp/a01-python-123",
			want: runner.Command{
				Kind:    runner.KindSuite,
				Argv:    []string{"pytest", "/work/.tmp/a01-python-123", ".tmp/a01-python-123", "A01-clean-palindrome"},
				Dir:     "/repo/.tmp/a01-python-123",
				Env:     []string{"A=.tmp/a01-python-123/.tmp/a01-python-123", "Z=a01"},
				Timeout: 5 * time.Second,
				Docker: &runner.Docker{
					Language:   "python",
					Dockerfile: "/repo/tui/docker/python.Dockerfile",
					Root:       "/repo",
					Workdir:    "/work/.tmp/a01-python-123",
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app := &App{root: "/repo", config: cfg}
			got, err := app.command(ex, "python", tt.kind, tt.dir, tt.docker)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("mismatch (-want, +got):\n%s", diff)
			}
		})
	}
}

func TestApp_Command_Errors(t *testing.T) {
	app := &App{root: "/repo", config: &config.Config{Languages: map[string]config.Language{"python": pythonLang}}}
	ex := exerciseFixture(t)

	tests := []struct {
		name string
		lang string
		kind runner.Kind
		dir  string
	}{
		{name: "unknown language", lang: "cobol", kind: runner.KindTests, dir: "/repo/algorithms/a01"},
		{name: "unknown kind", lang: "python", kind: "other", dir: "/repo/algorithms/a01"},
		{name: "dir outside the root", lang: "python", kind: runner.KindTests, dir: "/elsewhere"},
		{name: "relative dir", lang: "python", kind: runner.KindTests, dir: "algorithms/a01"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := app.command(ex, tt.lang, tt.kind, tt.dir, false); err == nil {
				t.Error("want an error")
			}
		})
	}
}

func TestApp_Languages(t *testing.T) {
	langs := map[string]config.Language{
		"go":     {Name: "Go", StubFile: "{id}.go", TestFile: "{id}_test.go", SuiteFile: "{id}_suite_test.go"},
		"php":    {Name: "PHP", StubFile: "{Id}.php", TestFile: "{Id}Test.php", SuiteFile: "{Id}SuiteTest.php"},
		"python": pythonLang, // no exercise supports it
	}
	fsys := fstest.MapFS{}
	addLangFiles(fsys, "algorithms/a01-one", "A01.php", "A01Test.php", "solutions/A01.php", "suite/A01SuiteTest.php")
	addLangFiles(fsys, "challenges/c01-one", "c01.go", "c01_test.go", "solutions/c01.go", "suite/c01_suite_test.go")
	c, err := catalog.Build(fsys, langs)
	if err != nil {
		t.Fatal(err)
	}
	app := &App{config: &config.Config{Languages: langs}, catalog: c}

	want := []Language{{Key: "go", Name: "Go"}, {Key: "php", Name: "PHP"}}
	if diff := cmp.Diff(want, app.Languages()); diff != "" {
		t.Errorf("mismatch (-want, +got):\n%s", diff)
	}
}

func TestApp_SaveSettings(t *testing.T) {
	root := writeSettings(t, "check_updates: false\n")
	app := &App{root: root, settings: &config.Settings{CheckUpdates: true}, settingsErr: errors.New("stale")}

	if err := app.SaveSettings(toggleDocker); err != nil {
		t.Fatal(err)
	}
	// The hand edit made since startup is adopted.
	if diff := cmp.Diff(config.Settings{Docker: true, CheckUpdates: false}, app.Settings()); diff != "" {
		t.Errorf("settings mismatch (-want, +got):\n%s", diff)
	}
	if err := app.SettingsErr(); err != nil {
		t.Errorf("SettingsErr is %v after a successful save, want nil", err)
	}
}

func TestApp_SaveSettings_Failure(t *testing.T) {
	root := writeSettings(t, "docker: [\n")
	loadErr := errors.New("failed to load")
	app := &App{root: root, settings: &config.Settings{CheckUpdates: true}, settingsErr: loadErr}

	if err := app.SaveSettings(toggleDocker); err == nil {
		t.Fatal("want an error")
	}
	if diff := cmp.Diff(config.Settings{CheckUpdates: true}, app.Settings()); diff != "" {
		t.Errorf("settings changed (-want, +got):\n%s", diff)
	}
	if err := app.SettingsErr(); err != loadErr {
		t.Errorf("SettingsErr is %v, want it kept", err)
	}
}

func TestApp_Settings_Copy(t *testing.T) {
	app := &App{settings: &config.Settings{}}
	s := app.Settings()
	s.Docker = true
	if app.Settings().Docker {
		t.Error("changing the returned settings changed the app's")
	}
}

func toggleDocker(s *config.Settings) { s.Docker = !s.Docker }

// writeSettings writes tui/settings.yaml under a new temporary root and returns the root.
func writeSettings(t *testing.T, data string) string {
	t.Helper()
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "tui"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "tui", "settings.yaml"), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

// runFixture returns an app whose python language runs script through /bin/sh, and the exercise fixture with its
// files on disk under the app's root. The absolute shell path keeps the commands working when a test changes PATH.
func runFixture(t *testing.T, script string) (*App, catalog.Exercise) {
	t.Helper()
	lang := pythonLang
	lang.TestCmd = []string{"/bin/sh", "-c", script}
	lang.SuiteCmd = lang.TestCmd
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	dir := filepath.Join(root, "algorithms", "a01-clean-palindrome")
	for _, f := range []string{"a01.py", "test_a01.py", "solutions/a01.py", "suite/test_a01_suite.py"} {
		testutil.WriteFile(t, filepath.Join(dir, f), "", 0o644)
	}
	app := &App{
		root:     root,
		config:   &config.Config{Timeout: 10 * time.Second, Languages: map[string]config.Language{"python": lang}},
		settings: &config.Settings{},
	}
	return app, exerciseFixture(t)
}

// runLines runs fn and returns its result and the lines it passed to onLine.
func runLines(fn func(context.Context, func(string)) runner.Result) (runner.Result, []string) {
	var lines []string
	res := fn(context.Background(), func(l string) { lines = append(lines, l) })
	return res, lines
}

func TestApp_Run_Tests(t *testing.T) {
	app, ex := runFixture(t, "pwd; echo done")

	res, lines := runLines(app.Run(ex, "python", runner.KindTests))
	if res.Status != runner.StatusPass {
		t.Fatalf("status = %v (%v), want pass", res.Status, res.Err)
	}
	want := []string{filepath.Join(app.root, "algorithms", "a01-clean-palindrome"), "done"}
	if diff := cmp.Diff(want, lines); diff != "" {
		t.Errorf("output mismatch (-want, +got):\n%s", diff)
	}
}

func TestApp_Run_Tests_Fail(t *testing.T) {
	app, ex := runFixture(t, "exit 3")

	res, _ := runLines(app.Run(ex, "python", runner.KindTests))
	if res.Status != runner.StatusFail || res.ExitCode != 3 {
		t.Errorf("got %v with exit code %d, want fail with 3", res.Status, res.ExitCode)
	}
}

func TestApp_Run_Suite(t *testing.T) {
	app, ex := runFixture(t, "pwd; ls")

	res, lines := runLines(app.Run(ex, "python", runner.KindSuite))
	if res.Status != runner.StatusPass {
		t.Fatalf("status = %v (%v), want pass", res.Status, res.Err)
	}
	scratchRoot := filepath.Join(app.root, runner.ScratchRoot)
	if len(lines) == 0 || filepath.Dir(lines[0]) != scratchRoot {
		t.Fatalf("ran in %q, want a directory under %s", lines, scratchRoot)
	}
	// The copy holds the exercise's files and the suite's, but not the solutions.
	files := slices.Sorted(slices.Values(lines[1:]))
	if diff := cmp.Diff([]string{"a01.py", "test_a01.py", "test_a01_suite.py"}, files); diff != "" {
		t.Errorf("scratch files mismatch (-want, +got):\n%s", diff)
	}
	// The copy is gone.
	if _, err := os.Stat(lines[0]); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("scratch directory still exists: %v", err)
	}
}

func TestApp_Run_DockerSettingIsSnapshot(t *testing.T) {
	t.Run("turned on after Run", func(t *testing.T) {
		app, ex := runFixture(t, "exit 0")
		fn := app.Run(ex, "python", runner.KindTests)
		app.settings.Docker = true

		if res, _ := runLines(fn); res.Status != runner.StatusPass {
			t.Errorf("status = %v (%v), want a native pass", res.Status, res.Err)
		}
	})
	t.Run("turned off after Run", func(t *testing.T) {
		app, ex := runFixture(t, "exit 0")
		app.settings.Docker = true
		fn := app.Run(ex, "python", runner.KindTests)
		app.settings.Docker = false
		t.Setenv("PATH", t.TempDir()) // no docker on it, so the test doesn't need Docker

		res, _ := runLines(fn)
		if res.Status != runner.StatusError || res.Err == nil || !strings.Contains(res.Err.Error(), "docker isn't on PATH") {
			t.Errorf("got %v (%v), want the docker-not-on-PATH error", res.Status, res.Err)
		}
	})
}
