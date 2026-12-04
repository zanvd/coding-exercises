package runner

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"

	"exercise-tui/internal/flock"
)

// writeFiles writes the files, named relative to dir with their content, creating the directories.
func writeFiles(t *testing.T, dir string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func exerciseFixture(t *testing.T) (root, exercise string) {
	t.Helper()
	root = t.TempDir()
	exercise = filepath.Join(root, "algorithms", "a01-x")
	writeFiles(t, exercise, map[string]string{
		"a01.py":                    "stub",
		"test_a01.py":               "visible",
		"hints.yaml":                "hints",
		"data/input.txt":            "input",
		"solutions/a01.py":          "solution",
		"suite/test_a01_suite.py":   "hidden",
		"suite/helpers/conftest.py": "helper",
	})
	return root, exercise
}

// scratchEntries lists the entries of the scratch root other than its own lock file.
func scratchEntries(t *testing.T, root string) []string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join(root, ScratchRoot))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	} else if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, e := range entries {
		if e.Name() != lockName {
			names = append(names, e.Name())
		}
	}
	return names
}

// locked reports whether another process holding the lock file in dir would block a lock on it.
func locked(t *testing.T, dir string) bool {
	t.Helper()
	l, err := flock.Try(filepath.Join(dir, lockName))
	if errors.Is(err, flock.ErrLocked) {
		return true
	}
	if err != nil {
		t.Error(err) // not Fatal: this is called from the goroutine of a run's onLine
		return false
	}
	l.Unlock()
	return false
}

func TestRunSuite_FillsScratchDirectory(t *testing.T) {
	t.Parallel()
	root, exercise := exerciseFixture(t)

	var dir string
	var lockedDuring bool
	build := func(d string) (Command, error) {
		dir = d
		c := shell(t, "find . -type f ! -name .lock")
		c.Dir = d
		return c, nil
	}
	var lines []string
	res := RunSuite(t.Context(), root, exercise, "a01-python", build, func(l string) {
		lines = append(lines, l)
		lockedDuring = locked(t, dir)
	})

	if res.Status != StatusPass {
		t.Fatalf("got %+v, want PASS", res)
	}
	want := []string{
		"./a01.py", "./data/input.txt", "./helpers/conftest.py", "./hints.yaml", "./test_a01.py", "./test_a01_suite.py",
	}
	slices.Sort(lines)
	if diff := cmp.Diff(want, lines); diff != "" {
		t.Errorf("files in the scratch directory (-want, +got):\n%s", diff)
	}
	parent, base := filepath.Split(dir)
	if filepath.Clean(parent) != filepath.Join(root, ScratchRoot) || !strings.HasPrefix(base, "a01-python-") {
		t.Errorf("scratch directory = %s, want %s/a01-python-*", dir, filepath.Join(root, ScratchRoot))
	}
	if !lockedDuring {
		t.Error("the scratch directory wasn't locked during the run")
	}
	if got := scratchEntries(t, root); len(got) != 0 {
		t.Errorf("left behind: %v", got)
	}
	if _, err := os.Stat(filepath.Join(exercise, "solutions", "a01.py")); err != nil {
		t.Errorf("the exercise was changed: %v", err)
	}
}

func TestRunSuite_KeepsFileModes(t *testing.T) {
	t.Parallel()
	root, exercise := exerciseFixture(t)
	if err := os.Chmod(filepath.Join(exercise, "a01.py"), 0o755); err != nil {
		t.Fatal(err)
	}

	var mode os.FileMode
	build := func(dir string) (Command, error) {
		fi, err := os.Stat(filepath.Join(dir, "a01.py"))
		if err == nil {
			mode = fi.Mode().Perm()
		}
		return shell(t, "exit 0"), err
	}
	if res := RunSuite(t.Context(), root, exercise, "a01-python", build, func(string) {}); res.Status != StatusPass {
		t.Fatalf("got %+v, want PASS", res)
	}
	if mode != 0o755 {
		t.Errorf("mode = %v, want 0755", mode)
	}
}

func TestRunSuite_RemovesScratchDirectory(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		script     string
		breakIt    func(t *testing.T, exercise string)
		timeout    time.Duration
		wantStatus Status
	}{
		{name: "pass", script: "exit 0", wantStatus: StatusPass},
		{name: "fail", script: "exit 1", wantStatus: StatusFail},
		{name: "timeout", script: "sleep 60", timeout: 50 * time.Millisecond, wantStatus: StatusTimeout},
		{
			name:       "missing suite",
			script:     "exit 0",
			breakIt:    func(_ *testing.T, exercise string) { _ = os.RemoveAll(filepath.Join(exercise, "suite")) },
			wantStatus: StatusError,
		},
		{
			name:   "suite is a file",
			script: "exit 0",
			breakIt: func(t *testing.T, exercise string) {
				_ = os.RemoveAll(filepath.Join(exercise, "suite"))
				writeFiles(t, exercise, map[string]string{"suite": ""})
			},
			wantStatus: StatusError,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root, exercise := exerciseFixture(t)
			if tt.breakIt != nil {
				tt.breakIt(t, exercise)
			}
			build := func(dir string) (Command, error) {
				c := shell(t, tt.script)
				c.Dir = dir
				if tt.timeout != 0 {
					c.Timeout = tt.timeout
				}
				return c, nil
			}

			res := RunSuite(t.Context(), root, exercise, "a01-python", build, func(string) {})
			if res.Status != tt.wantStatus {
				t.Errorf("status = %v (%v), want %v", res.Status, res.Err, tt.wantStatus)
			}
			if tt.wantStatus == StatusError && res.Err == nil {
				t.Error("an error result has no reason")
			}
			if got := scratchEntries(t, root); len(got) != 0 {
				t.Errorf("left behind: %v", got)
			}
		})
	}
}

func TestRunSuite_CancelRemovesScratchDirectory(t *testing.T) {
	t.Parallel()
	root, exercise := exerciseFixture(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	build := func(dir string) (Command, error) {
		c := shell(t, "echo started; sleep 60")
		c.Dir = dir
		return c, nil
	}

	res := RunSuite(ctx, root, exercise, "a01-python", build, func(l string) {
		if l == "started" {
			cancel()
		}
	})
	if res.Status != StatusCancelled {
		t.Errorf("status = %v, want CANCELLED", res.Status)
	}
	if got := scratchEntries(t, root); len(got) != 0 {
		t.Errorf("left behind: %v", got)
	}
}

func TestRunSuite_ReadOnlyDirectories(t *testing.T) {
	t.Parallel()
	root, exercise := exerciseFixture(t)
	if err := os.Chmod(filepath.Join(exercise, "data"), 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(filepath.Join(exercise, "data"), 0o755) })

	build := func(dir string) (Command, error) {
		return shell(t, "exit 0"), nil
	}
	if res := RunSuite(t.Context(), root, exercise, "a01-python", build, func(string) {}); res.Status != StatusPass {
		t.Fatalf("got %+v (%v), want PASS", res, res.Err)
	}
	if got := scratchEntries(t, root); len(got) != 0 {
		t.Errorf("left behind: %v", got)
	}
}

func TestRunSuite_BuildError(t *testing.T) {
	t.Parallel()
	root, exercise := exerciseFixture(t)
	want := errors.New("no such language")
	build := func(string) (Command, error) { return Command{}, want }

	res := RunSuite(t.Context(), root, exercise, "a01-python", build, func(string) {})
	if res.Status != StatusError || !errors.Is(res.Err, want) {
		t.Errorf("got %+v, want ERROR with %v", res, want)
	}
	if got := scratchEntries(t, root); len(got) != 0 {
		t.Errorf("left behind: %v", got)
	}
}

func TestRunSuite_RemovedOnPanic(t *testing.T) {
	t.Parallel()
	root, exercise := exerciseFixture(t)
	build := func(dir string) (Command, error) { panic("boom") }

	func() {
		defer func() { _ = recover() }()
		RunSuite(t.Context(), root, exercise, "a01-python", build, func(string) {})
	}()
	if got := scratchEntries(t, root); len(got) != 0 {
		t.Errorf("left behind: %v", got)
	}
}

func TestCleanStale(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	scratchRoot := filepath.Join(root, ScratchRoot)
	writeFiles(t, scratchRoot, map[string]string{
		"crashed/.lock":    "",
		"crashed/a01.py":   "",
		"no-lock/a01.py":   "",
		"in-use/.lock":     "",
		"in-use/a01.py":    "",
		"stray-file":       "",
		"nested/sub/x.txt": "",
	})
	held, err := flock.Try(filepath.Join(scratchRoot, "in-use", lockName))
	if err != nil {
		t.Fatal(err)
	}
	defer held.Unlock()

	if err := CleanStale(root); err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]string{"in-use"}, scratchEntries(t, root)); diff != "" {
		t.Errorf("remaining entries (-want, +got):\n%s", diff)
	}
	if _, err := os.Stat(filepath.Join(scratchRoot, "in-use", "a01.py")); err != nil {
		t.Errorf("the locked directory was changed: %v", err)
	}

	held.Unlock()
	if err := CleanStale(root); err != nil {
		t.Fatal(err)
	}
	if got := scratchEntries(t, root); len(got) != 0 {
		t.Errorf("left behind after the lock was released: %v", got)
	}
}

func TestCleanStale_MissingScratchRoot(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	if err := CleanStale(root); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(root, ScratchRoot)); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the scratch root was created: %v", err)
	}
}

func TestCleanStale_WaitsForNewDirectory(t *testing.T) {
	t.Parallel()
	root := t.TempDir()
	scratchRoot := filepath.Join(root, ScratchRoot)
	if err := os.MkdirAll(scratchRoot, 0o755); err != nil {
		t.Fatal(err)
	}
	guard, err := flock.Wait(filepath.Join(scratchRoot, lockName))
	if err != nil {
		t.Fatal(err)
	}
	defer guard.Unlock() // a no-op after the release below; on a failure it lets CleanStale finish
	dir := filepath.Join(scratchRoot, "a01-python-new")
	if err := os.Mkdir(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	done := make(chan error, 1)
	go func() { done <- CleanStale(root) }()
	select {
	case err := <-done:
		t.Fatalf("CleanStale returned %v while the scratch root was being modified", err)
	case <-time.After(100 * time.Millisecond):
	}

	held, err := flock.Try(filepath.Join(dir, lockName))
	if err != nil {
		t.Fatal(err)
	}
	defer held.Unlock()
	guard.Unlock()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff([]string{"a01-python-new"}, scratchEntries(t, root)); diff != "" {
		t.Errorf("remaining entries (-want, +got):\n%s", diff)
	}
}

func TestCleanStale_SkipsRunInProgress(t *testing.T) {
	t.Parallel()
	root, exercise := exerciseFixture(t)

	var cleanErr error
	build := func(dir string) (Command, error) {
		cleanErr = CleanStale(root)
		c := shell(t, "exit 0")
		c.Dir = dir
		return c, nil
	}
	res := RunSuite(t.Context(), root, exercise, "a01-python", build, func(string) {})
	if res.Status != StatusPass {
		t.Fatalf("got %+v, want PASS: the run's scratch directory was removed from under it", res)
	}
	if cleanErr != nil {
		t.Errorf("CleanStale = %v", cleanErr)
	}
}

// TestRunSuite_Pytest checks that pytest collects the visible and the suite tests in the dot-prefixed scratch
// directory, and that the suite command's `-o addopts=` clears the root pyproject's defaults.
func TestRunSuite_Pytest(t *testing.T) {
	t.Parallel()
	pytest := findPytest(t)

	root := t.TempDir()
	writeFiles(t, root, map[string]string{
		"pyproject.toml": `[tool.pytest.ini_options]
addopts = "-q --ignore-glob='*/suite/*'"
`,
	})
	exercise := filepath.Join(root, "algorithms", "a01-x")
	writeFiles(t, exercise, map[string]string{
		"a01.py":      "def f():\n    return 1\n",
		"test_a01.py": "from a01 import f\n\ndef test_visible():\n    assert f() == 1\n",
		"suite/test_a01_suite.py": `from a01 import f

def test_hidden():
    assert f() == 1
`,
		"solutions/a01.py": "raise SystemExit('the solution must not be copied')\n",
	})

	build := func(dir string) (Command, error) {
		return Command{
			Kind:    KindSuite,
			Argv:    []string{pytest, "-o", "addopts=", "-v", "."},
			Dir:     dir,
			Timeout: 30 * time.Second,
		}, nil
	}
	var lines []string
	res := RunSuite(t.Context(), root, exercise, "a01-python", build, func(l string) { lines = append(lines, l) })

	out := strings.Join(lines, "\n")
	if res.Status != StatusPass {
		t.Fatalf("got %+v, want PASS\n%s", res, out)
	}
	for _, name := range []string{
		"test_a01.py::test_visible", "test_a01_suite.py::test_hidden",
	} {
		if !slices.ContainsFunc(lines, func(l string) bool { return strings.HasPrefix(l, name+" PASSED") }) {
			t.Errorf("%s didn't run\n%s", name, out)
		}
	}
}

// findPytest returns the pytest of the repository's virtual environment, and skips the test without one.
func findPytest(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for ; dir != filepath.Dir(dir); dir = filepath.Dir(dir) {
		p := filepath.Join(dir, ".venv", "bin", "pytest")
		if _, err := os.Stat(p); err == nil {
			return p
		}
	}
	t.Skip("no .venv/bin/pytest in a parent directory")
	return ""
}
