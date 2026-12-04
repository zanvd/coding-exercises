package store

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"testing/synctest"

	"exercise-tui/internal/flock"
	"exercise-tui/internal/testutil"
)

type testState struct {
	Name  string `yaml:"name"`
	Count int    `yaml:"count"`
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func perm(t *testing.T, path string) os.FileMode {
	t.Helper()
	fi, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return fi.Mode().Perm()
}

func TestParseError(t *testing.T) {
	inner := errors.New("bad")
	e := &ParseError{Path: "/p", Err: inner}
	if got, want := e.Error(), "parse /p: bad"; got != want {
		t.Errorf("Error() = %q; want %q", got, want)
	}
	if !errors.Is(e, inner) {
		t.Error("Unwrap does not expose inner error")
	}
}

func TestFresh(t *testing.T) {
	t.Run("nil defaults gives zero value", func(t *testing.T) {
		if v := fresh[testState](nil); *v != (testState{}) {
			t.Errorf("got %+v", *v)
		}
	})

	t.Run("copies without aliasing", func(t *testing.T) {
		d := &testState{Name: "d", Count: 1}
		v := fresh(d)
		if v == d || *v != *d {
			t.Errorf("got %+v (%p); want copy of %+v (%p)", *v, v, *d, d)
		}
		v.Count = 2
		if d.Count != 1 {
			t.Error("defaults modified through copy")
		}
	})
}

func TestDecode(t *testing.T) {
	t.Run("decodes over existing values", func(t *testing.T) {
		v := testState{Name: "keep"}
		if err := decode(strings.NewReader("count: 3\n"), &v, true); err != nil {
			t.Fatal(err)
		}
		if want := (testState{Name: "keep", Count: 3}); v != want {
			t.Errorf("got %+v; want %+v", v, want)
		}
	})

	t.Run("empty input leaves value", func(t *testing.T) {
		v := testState{Name: "keep"}
		if err := decode(strings.NewReader(""), &v, true); err != nil {
			t.Fatal(err)
		}
		if v != (testState{Name: "keep"}) {
			t.Errorf("got %+v", v)
		}
	})

	t.Run("only first document", func(t *testing.T) {
		const data = `count: 1
---
count: 2
`
		var v testState
		if err := decode(strings.NewReader(data), &v, true); err != nil {
			t.Fatal(err)
		}
		if v.Count != 1 {
			t.Errorf("count = %d; want 1", v.Count)
		}
	})

	t.Run("unknown keys", func(t *testing.T) {
		var v testState
		if err := decode(strings.NewReader("bogus: 1\n"), &v, false); err != nil {
			t.Errorf("non-strict: %v", err)
		}
		if err := decode(strings.NewReader("bogus: 1\n"), &v, true); err == nil {
			t.Error("strict: want error")
		}
	})

	t.Run("malformed", func(t *testing.T) {
		var v testState
		if err := decode(strings.NewReader("count: [\n"), &v, false); err == nil {
			t.Error("want error")
		}
	})
}

func TestReadYAML(t *testing.T) {
	t.Run("missing file", func(t *testing.T) {
		v, _, err := readYAML[testState](filepath.Join(t.TempDir(), "x.yaml"), nil, false)
		if !errors.Is(err, fs.ErrNotExist) || v != nil {
			t.Errorf("got %v, %v; want nil, ErrNotExist", v, err)
		}
	})

	t.Run("decodes over defaults copy and reports mode", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "x.yaml")
		testutil.WriteFile(t, path, "count: 5\n", 0o600)
		d := &testState{Name: "d"}
		v, mode, err := readYAML(path, d, true)
		if err != nil {
			t.Fatal(err)
		}
		if want := (testState{Name: "d", Count: 5}); *v != want {
			t.Errorf("got %+v; want %+v", *v, want)
		}
		if d.Count != 0 {
			t.Error("defaults modified")
		}
		if mode != 0o600 {
			t.Errorf("mode %v; want 0600", mode)
		}
	})

	t.Run("decode error is ParseError with path", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "x.yaml")
		testutil.WriteFile(t, path, "bogus: 1\n", 0o644)
		v, _, err := readYAML[testState](path, nil, true) // also checks strict is passed on
		pe, ok := errors.AsType[*ParseError](err)
		if !ok || pe.Path != path || v != nil {
			t.Errorf("got %v, %v; want nil, *ParseError", v, err)
		}
	})
}

func TestLoad(t *testing.T) {
	t.Run("returns decoded value", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "x.yaml")
		testutil.WriteFile(t, path, "name: a\n", 0o644)
		v, err := Load[testState](path, nil, true)
		if err != nil || *v != (testState{Name: "a"}) {
			t.Errorf("got %+v, %v", v, err)
		}
	})

	t.Run("returns error", func(t *testing.T) {
		v, err := Load[testState](filepath.Join(t.TempDir(), "x.yaml"), nil, true)
		if !errors.Is(err, fs.ErrNotExist) || v != nil {
			t.Errorf("got %v, %v", v, err)
		}
	})
}

func TestWriteAtomic(t *testing.T) {
	t.Run("writes content and mode", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "bin")
		err := WriteAtomic(path, 0o755, func(w io.Writer) error {
			_, err := io.WriteString(w, "hello")
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		if got := readFile(t, path); got != "hello" {
			t.Errorf("content %q", got)
		}
		if got := perm(t, path); got != 0o755 {
			t.Errorf("mode %v", got)
		}
	})

	t.Run("replaces existing file", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "f")
		testutil.WriteFile(t, path, "old", 0o644)
		if err := WriteAtomic(path, 0o644, func(w io.Writer) error {
			_, err := io.WriteString(w, "new")
			return err
		}); err != nil {
			t.Fatal(err)
		}
		if got := readFile(t, path); got != "new" {
			t.Errorf("content %q", got)
		}
		if entries, _ := os.ReadDir(dir); len(entries) != 1 {
			t.Errorf("leftover files: %v", entries)
		}
	})

	t.Run("fill error leaves path untouched and no temp files", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "f")
		testutil.WriteFile(t, path, "old", 0o644)
		fillErr := errors.New("boom")
		err := WriteAtomic(path, 0o644, func(w io.Writer) error {
			_, _ = io.WriteString(w, "partial")
			return fillErr
		})
		if !errors.Is(err, fillErr) {
			t.Errorf("got %v", err)
		}
		if got := readFile(t, path); got != "old" {
			t.Errorf("file changed: %q", got)
		}
		if entries, _ := os.ReadDir(dir); len(entries) != 1 {
			t.Errorf("leftover files: %v", entries)
		}
	})

	t.Run("missing directory", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "nope", "f")
		if err := WriteAtomic(path, 0o644, func(io.Writer) error { return nil }); err == nil {
			t.Error("want error")
		}
	})
}

func TestSaveYAML(t *testing.T) {
	t.Run("writes YAML with mode", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "x.yaml")
		if err := saveYAML(path, testState{Name: "a", Count: 2}, 0o600); err != nil {
			t.Fatal(err)
		}
		const want = `name: a
count: 2
`
		if got := readFile(t, path); got != want {
			t.Errorf("content %q; want %q", got, want)
		}
		if got := perm(t, path); got != 0o600 {
			t.Errorf("mode %v", got)
		}
	})

	t.Run("indents with two spaces", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "x.yaml")
		v := map[string]map[string]int{"a": {"b": 1}}
		if err := saveYAML(path, v, 0o644); err != nil {
			t.Fatal(err)
		}
		const want = `a:
  b: 1
`
		if got := readFile(t, path); got != want {
			t.Errorf("content %q; want %q", got, want)
		}
	})

	t.Run("wraps error with path", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "nope", "x.yaml")
		err := saveYAML(path, testState{}, 0o644)
		if err == nil || !strings.HasPrefix(err.Error(), "save "+path+": ") {
			t.Errorf("got %v", err)
		}
	})
}

func TestUpdate(t *testing.T) {
	inc := func(s *testState) error { s.Count++; return nil }

	t.Run("lock error is returned", func(t *testing.T) {
		synctest.Test(t, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "x.yaml")
			lock, err := flock.Wait(path + ".lock")
			if err != nil {
				t.Fatal(err)
			}
			defer lock.Unlock()
			if _, err := Update[testState](path, nil, true, inc); !errors.Is(err, ErrLockTimeout) {
				t.Errorf("got %v; want ErrLockTimeout", err)
			}
		})
	})

	t.Run("missing file starts from defaults copy with default mode", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "x.yaml")
		d := &testState{Name: "d"}
		v, err := Update(path, d, true, inc)
		if err != nil {
			t.Fatal(err)
		}
		if want := (testState{Name: "d", Count: 1}); *v != want {
			t.Errorf("got %+v; want %+v", *v, want)
		}
		if d.Count != 0 {
			t.Error("defaults modified")
		}
		if got := perm(t, path); got != defaultMode {
			t.Errorf("mode %v; want %v", got, defaultMode)
		}
	})

	t.Run("existing file is updated and keeps its mode", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "x.yaml")
		testutil.WriteFile(t, path, "count: 1\n", 0o600)
		v, err := Update[testState](path, nil, true, inc)
		if err != nil || v.Count != 2 {
			t.Fatalf("got %+v, %v", v, err)
		}
		if got, err := Load[testState](path, nil, true); err != nil || *got != *v {
			t.Errorf("on disk %+v, %v; returned %+v", got, err, *v)
		}
		if got := perm(t, path); got != 0o600 {
			t.Errorf("mode %v; want 0600", got)
		}
	})

	t.Run("read error is returned without calling fn", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "x.yaml")
		testutil.WriteFile(t, path, "count: [\n", 0o644)
		called := false
		v, err := Update[testState](path, nil, true, func(*testState) error { called = true; return nil })
		if _, ok := errors.AsType[*ParseError](err); !ok || v != nil || called {
			t.Errorf("got %v, %v, called %v", v, err, called)
		}
	})

	t.Run("ErrNoChange returns state without writing", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "x.yaml")
		const content = "count: 1\n"
		testutil.WriteFile(t, path, content, 0o644)
		v, err := Update[testState](path, nil, true, func(*testState) error { return ErrNoChange })
		if err != nil || v == nil || v.Count != 1 {
			t.Errorf("got %+v, %v", v, err)
		}
		if got := readFile(t, path); got != content {
			t.Errorf("file changed: %q", got)
		}
	})

	t.Run("ErrNoChange on missing file creates nothing", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "x.yaml")
		if _, err := Update[testState](path, nil, true, func(*testState) error { return ErrNoChange }); err != nil {
			t.Fatal(err)
		}
		if _, err := os.Stat(path); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("file created: %v", err)
		}
	})

	t.Run("fn error returns nil and leaves file untouched", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "x.yaml")
		testutil.WriteFile(t, path, "count: 1\n", 0o644)
		boom := errors.New("boom")
		v, err := Update[testState](path, nil, true, func(s *testState) error { s.Count = 2; return boom })
		if !errors.Is(err, boom) || v != nil {
			t.Errorf("got %v, %v", v, err)
		}
		if got := readFile(t, path); got != "count: 1\n" {
			t.Errorf("file changed: %q", got)
		}
	})

	t.Run("save error returns nil", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "x.yaml")
		testutil.WriteFile(t, path, "count: 1\n", 0o644)
		// Create the sidecar first, then make the directory read-only so only the temp file creation fails.
		lock, err := flock.Wait(path + ".lock")
		if err != nil {
			t.Fatal(err)
		}
		lock.Unlock()
		if err := os.Chmod(dir, 0o500); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = os.Chmod(dir, 0o700) })
		if os.Getuid() == 0 {
			t.Skip("root ignores directory permissions")
		}
		v, err := Update[testState](path, nil, true, inc)
		if err == nil || v != nil {
			t.Errorf("got %v, %v; want nil, error", v, err)
		}
	})

	t.Run("holds lock across read-modify-write", func(t *testing.T) {
		// Hold the lock until every updater is waiting on it, so they are guaranteed to contend.
		synctest.Test(t, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "x.yaml")
			lock, err := flock.Wait(path + ".lock")
			if err != nil {
				t.Fatal(err)
			}
			const n = 5
			var wg sync.WaitGroup
			errs := make(chan error, n)
			for range n {
				wg.Go(func() {
					_, err := Update[testState](path, nil, true, inc)
					errs <- err
				})
			}
			synctest.Wait()
			lock.Unlock()
			wg.Wait()
			close(errs)
			for err := range errs {
				if err != nil {
					t.Error(err)
				}
			}
			if v, err := Load[testState](path, nil, true); err != nil || v.Count != n {
				t.Errorf("got %+v, %v; want count %d", v, err, n)
			}
		})
	})
}
