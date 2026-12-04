package progress

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"exercise-tui/internal/store"

	"github.com/google/go-cmp/cmp"
)

func TestTransition(t *testing.T) {
	tests := []struct {
		cur    Status
		kind   Kind
		result Result
		want   Status
	}{
		{StatusTodo, KindTests, ResultPass, StatusInProgress},
		{StatusInProgress, KindTests, ResultPass, StatusInProgress},
		{StatusCompleted, KindTests, ResultPass, StatusCompleted},
		{StatusTodo, KindTests, ResultFail, StatusInProgress},
		{StatusInProgress, KindTests, ResultFail, StatusInProgress},
		{StatusCompleted, KindTests, ResultFail, StatusInProgress},
		{StatusTodo, KindSuite, ResultPass, StatusCompleted},
		{StatusInProgress, KindSuite, ResultPass, StatusCompleted},
		{StatusCompleted, KindSuite, ResultPass, StatusCompleted},
		{StatusTodo, KindSuite, ResultFail, StatusInProgress},
		{StatusInProgress, KindSuite, ResultFail, StatusInProgress},
		{StatusCompleted, KindSuite, ResultFail, StatusInProgress},
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s/%s/%s", tt.cur, tt.kind, tt.result), func(t *testing.T) {
			if got := transition(tt.cur, tt.kind, tt.result); got != tt.want {
				t.Errorf("got %q; want %q", got, tt.want)
			}
		})
	}
}

func TestOpen(t *testing.T) {
	f := Open(writeTemp(t, `algorithms:
  a01-clean-palindrome:
    python:
      status: completed
      last_run_kind: suite
      last_run_result: pass
      updated: 2026-11-18T14:02:11Z
`))
	if err := f.ReadOnly(); err != nil {
		t.Fatalf("got read-only: %v", err)
	}

	want := content{"algorithms": {"a01-clean-palindrome": {"python": {
		Status:        StatusCompleted,
		LastRunKind:   KindSuite,
		LastRunResult: ResultPass,
		Updated:       time.Date(2026, 11, 18, 14, 2, 11, 0, time.UTC),
	}}}}
	if diff := cmp.Diff(want, f.data); diff != "" {
		t.Errorf("mismatch (-want, +got):\n%s", diff)
	}
	if got := f.Status("algorithms", "a01-clean-palindrome", "go"); got != StatusTodo {
		t.Errorf("missing entry: got %q; want %q", got, StatusTodo)
	}
}

func TestOpen_MissingOrEmptyFile(t *testing.T) {
	for name, path := range map[string]string{
		"missing": filepath.Join(t.TempDir(), "progress.yaml"),
		"empty":   writeTemp(t, ""),
	} {
		t.Run(name, func(t *testing.T) {
			f := Open(path)
			if err := f.ReadOnly(); err != nil {
				t.Fatalf("got read-only: %v", err)
			}
			if len(f.data) != 0 {
				t.Errorf("want empty progress, got %v", f.data)
			}
		})
	}
}

func TestOpen_BadFile(t *testing.T) {
	const prefix = "algorithms:\n  a01-x:\n    python:\n"
	tests := []struct {
		name string
		data string
		want func(err error) bool
	}{
		{name: "not a map", data: "- a\n- b\n", want: isParseError},
		{name: "unknown key", data: prefix + "      status: todo\n      bogus: 1\n", want: isParseError},
		{name: "invalid status", data: prefix + "      status: done\n", want: isParseError},
		{name: "invalid run kind", data: prefix + "      status: todo\n      last_run_kind: visible\n", want: isParseError},
		{name: "invalid run result", data: prefix + "      status: todo\n      last_run_result: ok\n", want: isParseError},
		{name: "invalid time", data: prefix + "      status: todo\n      updated: yesterday\n", want: isParseError},
		{name: "missing status", data: prefix + "      last_run_kind: suite\n", want: isInvalidError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeTemp(t, tt.data)
			f := Open(path)

			err := f.ReadOnly()
			if err == nil || !tt.want(err) {
				t.Fatalf("unexpected read-only error: %v", err)
			}
			if !strings.Contains(err.Error(), path) {
				t.Errorf("error doesn't name the file: %v", err)
			}

			// Writes are skipped with ErrReadOnly and the file is never overwritten.
			err = f.RecordRun("algorithms", "a01-x", "python", KindSuite, ResultPass, time.Now())
			if !errors.Is(err, ErrReadOnly) {
				t.Errorf("RecordRun: got %v; want ErrReadOnly", err)
			}
			if err := f.Reset("algorithms", "a01-x", "python"); !errors.Is(err, ErrReadOnly) {
				t.Errorf("Reset: got %v; want ErrReadOnly", err)
			}
			assertFileContent(t, path, tt.data)
		})
	}
}

func TestOpen_ReadOnlyReadsTodo(t *testing.T) {
	f := Open(writeTemp(t, `algorithms:
  a01-x:
    python:
      status: completed
  a02-y:
    python:
      last_run_kind: suite
`))
	if f.ReadOnly() == nil {
		t.Fatal("want read-only")
	}
	if got := f.Status("algorithms", "a01-x", "python"); got != StatusTodo {
		t.Errorf("got %q; want %q", got, StatusTodo)
	}
}

func TestRecordRun(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.yaml")
	f := Open(path)

	now := time.Date(2026, 11, 18, 15, 2, 11, 500_000_000, time.FixedZone("CET", 3600))
	if err := f.RecordRun("algorithms", "a01-x", "python", KindTests, ResultFail, now); err != nil {
		t.Fatalf("RecordRun: %v", err)
	}
	if got := f.Status("algorithms", "a01-x", "python"); got != StatusInProgress {
		t.Errorf("status: got %q; want %q", got, StatusInProgress)
	}

	// updated is UTC and whole seconds.
	assertFileContent(t, path, `algorithms:
  a01-x:
    python:
      status: in progress
      last_run_kind: tests
      last_run_result: fail
      updated: 2026-11-18T14:02:11Z
`)

	if err := f.RecordRun("algorithms", "a01-x", "python", KindSuite, ResultPass, now); err != nil {
		t.Fatalf("RecordRun: %v", err)
	}
	want := content{"algorithms": {"a01-x": {"python": {
		Status:        StatusCompleted,
		LastRunKind:   KindSuite,
		LastRunResult: ResultPass,
		Updated:       time.Date(2026, 11, 18, 14, 2, 11, 0, time.UTC),
	}}}}
	if diff := cmp.Diff(want, Open(path).data); diff != "" {
		t.Errorf("mismatch after reopening (-want, +got):\n%s", diff)
	}
}

func TestRecordRun_KeepsOtherInstanceChanges(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.yaml")
	a, b := Open(path), Open(path)
	now := time.Now()

	if err := b.RecordRun("algorithms", "a01-x", "go", KindSuite, ResultPass, now); err != nil {
		t.Fatalf("recordRun b: %v", err)
	}
	if err := a.RecordRun("algorithms", "a01-x", "python", KindTests, ResultPass, now); err != nil {
		t.Fatalf("recordRun a: %v", err)
	}

	// a picks up b's change on its own write, and the file keeps both.
	for name, f := range map[string]*File{"a": a, "reopened": Open(path)} {
		if got := f.Status("algorithms", "a01-x", "go"); got != StatusCompleted {
			t.Errorf("%s: go: got %q; want %q", name, got, StatusCompleted)
		}
		if got := f.Status("algorithms", "a01-x", "python"); got != StatusInProgress {
			t.Errorf("%s: python: got %q; want %q", name, got, StatusInProgress)
		}
	}
}

func TestRecordRun_FileTurnsBad(t *testing.T) {
	const good = "algorithms:\n  a01-x:\n    python:\n      status: completed\n"
	tests := []struct {
		name string
		bad  string
		want func(err error) bool
	}{
		{name: "parse error", bad: "algorithms:\n  a01-x:\n    python:\n      status: done\n", want: isParseError},
		{name: "missing status", bad: good + "  a02-y:\n    python:\n      last_run_kind: suite\n", want: isInvalidError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeTemp(t, good)
			f := Open(path)
			if err := f.ReadOnly(); err != nil {
				t.Fatalf("got read-only: %v", err)
			}

			// The file goes bad mid-session.
			if err := os.WriteFile(path, []byte(tt.bad), 0o644); err != nil {
				t.Fatal(err)
			}

			err := f.RecordRun("algorithms", "a01-x", "python", KindTests, ResultPass, time.Now())
			if !errors.Is(err, ErrReadOnly) {
				t.Fatalf("RecordRun: got %v; want ErrReadOnly", err)
			}
			if err := f.ReadOnly(); err == nil || !tt.want(err) {
				t.Errorf("unexpected read-only error: %v", err)
			}
			if got := f.Status("algorithms", "a01-x", "python"); got != StatusTodo {
				t.Errorf("status: got %q; want %q", got, StatusTodo)
			}
			assertFileContent(t, path, tt.bad)
		})
	}
}

func TestRecordRun_WriteFailure(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root ignores directory permissions")
	}
	dir := t.TempDir()
	f := Open(filepath.Join(dir, "progress.yaml"))

	if err := os.Chmod(dir, 0o555); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chmod(dir, 0o755) })

	if err := f.RecordRun("algorithms", "a01-x", "python", KindTests, ResultPass, time.Now()); err == nil {
		t.Fatal("want an error")
	}
	if err := f.ReadOnly(); err != nil {
		t.Errorf("a failed write must not switch to read-only: %v", err)
	}
	if got := f.Status("algorithms", "a01-x", "python"); got != StatusTodo {
		t.Errorf("status: got %q; want %q", got, StatusTodo)
	}
}

func TestReset(t *testing.T) {
	path := writeTemp(t, `algorithms:
  a01-x:
    go:
      status: completed
    python:
      status: completed
      last_run_kind: suite
      last_run_result: pass
      updated: 2026-11-18T14:02:11Z
  a02-y:
    python:
      status: in progress
challenges:
  c01-z:
    python:
      status: todo
`)
	f := Open(path)

	for _, r := range []struct{ cat, ex string }{
		{"algorithms", "a01-x"}, // the exercise keeps its go entry
		{"algorithms", "a02-y"}, // the exercise goes, the category keeps a01-x
		{"challenges", "c01-z"}, // the category goes too
	} {
		if err := f.Reset(r.cat, r.ex, "python"); err != nil {
			t.Fatalf("Reset %s/%s: %v", r.cat, r.ex, err)
		}
	}

	// Only the selected language's entries go, along with the parents they leave empty.
	assertFileContent(t, path, `algorithms:
  a01-x:
    go:
      status: completed
`)
	if got := f.Status("algorithms", "a01-x", "python"); got != StatusTodo {
		t.Errorf("python: got %q; want %q", got, StatusTodo)
	}
	if got := f.Status("algorithms", "a01-x", "go"); got != StatusCompleted {
		t.Errorf("go: got %q; want %q", got, StatusCompleted)
	}
}

func TestReset_MissingEntry(t *testing.T) {
	path := filepath.Join(t.TempDir(), "progress.yaml")
	f := Open(path)

	if err := f.Reset("algorithms", "a01-x", "python"); err != nil {
		t.Fatalf("Reset: %v", err)
	}
	if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("want no file written, got stat error %v", err)
	}
}

func isParseError(err error) bool {
	_, ok := errors.AsType[*store.ParseError](err)
	return ok
}

func isInvalidError(err error) bool {
	_, ok := errors.AsType[*invalidError](err)
	return ok
}

func writeTemp(t *testing.T, data string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "progress.yaml")
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func assertFileContent(t *testing.T, path, want string) {
	t.Helper()
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if diff := cmp.Diff(want, string(got)); diff != "" {
		t.Errorf("file content mismatch (-want, +got):\n%s", diff)
	}
}
