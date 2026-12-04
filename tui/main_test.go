package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"exercise-tui/internal/testutil"

	"github.com/google/go-cmp/cmp"
)

// newRepo creates a repository root with a Python config.yaml and the given files, which are relative to the root.
func newRepo(t *testing.T, files ...string) string {
	t.Helper()
	m := map[string]string{}
	for _, f := range files {
		if filepath.Base(f) == "TASK.md" {
			m[f] = "---\ntitle: T\n---\nBody\n"
		} else {
			m[f] = ""
		}
	}
	return testutil.NewRepo(t, testutil.Config(testutil.Python), m)
}

func runIn(t *testing.T, cwd string, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code = run(args, cwd, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestVersion(t *testing.T) {
	// No repository needed.
	code, out, _ := runIn(t, t.TempDir(), "--version")
	if code != 0 || out != "dev\n" {
		t.Errorf("got code %d, output %q, want 0, %q", code, out, "dev\n")
	}
}

func TestCheck(t *testing.T) {
	complete := []string{
		"algorithms/a01-one/TASK.md",
		"algorithms/a01-one/a01.py",
		"algorithms/a01-one/test_a01.py",
		"algorithms/a01-one/solutions/a01.py",
		"algorithms/a01-one/suite/test_a01_suite.py",
	}

	tests := []struct {
		name       string
		files      []string
		wantCode   int
		wantStdout []string
		wantStderr []string
	}{
		{
			name:     "clean",
			files:    complete,
			wantCode: 0,
		},
		{
			name:       "warnings",
			files:      append([]string{"algorithms/.DS_Store"}, complete...),
			wantCode:   0,
			wantStdout: []string{"warning: algorithms/.DS_Store: ignored, not an exercise directory"},
		},
		{
			name: "errors",
			files: []string{
				"algorithms/a07-partial/TASK.md",
				"algorithms/a07-partial/a07.py",
				"algorithms/a07-partial/test_a07.py",
			},
			wantCode: 1,
			wantStdout: []string{
				"error: algorithms/a07-partial: python has stub and test, missing solutions/a07.py, suite/test_a07_suite.py",
			},
		},
		{
			name: "errors and warnings",
			files: []string{
				"algorithms/.DS_Store",
				"algorithms/a07-partial/TASK.md",
				"algorithms/a07-partial/a07.py",
			},
			wantCode: 1,
			wantStdout: []string{
				"error: algorithms/a07-partial: python has stub, missing test_a07.py, solutions/a07.py, suite/test_a07_suite.py",
				"warning: algorithms/.DS_Store: ignored, not an exercise directory",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			root := newRepo(t, tt.files...)
			// Run from a subdirectory to cover the root lookup as well.
			code, stdout, stderr := runIn(t, filepath.Join(root, "tui"), "--check")
			if code != tt.wantCode {
				t.Errorf("got code %d, want %d", code, tt.wantCode)
			}
			if diff := cmp.Diff(tt.wantStdout, lines(stdout)); diff != "" {
				t.Errorf("stdout mismatch (-want +got):\n%s", diff)
			}
			if stderr != "" {
				t.Errorf("unexpected stderr %q", stderr)
			}
		})
	}
}

func TestCheckUnreadableCategory(t *testing.T) {
	// A plain file where the category directory should be can't be listed.
	root := newRepo(t, "algorithms")
	code, stdout, stderr := runIn(t, root, "--check")
	if code != 1 || stdout != "" || !strings.Contains(stderr, "algorithms") {
		t.Errorf("got code %d, stdout %q, stderr %q", code, stdout, stderr)
	}
}

func TestNoRoot(t *testing.T) {
	root := t.TempDir()
	testutil.WriteFile(t, filepath.Join(root, ".git", "HEAD"), "", 0o644)
	code, _, stderr := runIn(t, root, "--check")
	if code != 1 || !strings.Contains(stderr, "not inside an exercises repository") {
		t.Errorf("got code %d, stderr %q", code, stderr)
	}
}

func TestInvalidConfig(t *testing.T) {
	root := t.TempDir()
	testutil.WriteFile(t, filepath.Join(root, "tui", "config.yaml"), "languages: {}\n", 0o644)
	code, _, stderr := runIn(t, root, "--check")
	if code != 1 || !strings.Contains(stderr, "languages") {
		t.Errorf("got code %d, stderr %q", code, stderr)
	}
}

func TestBadFlag(t *testing.T) {
	if code, _, _ := runIn(t, t.TempDir(), "--nope"); code != 2 {
		t.Errorf("got code %d, want 2", code)
	}
}

func lines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(strings.TrimSuffix(s, "\n"), "\n")
}
