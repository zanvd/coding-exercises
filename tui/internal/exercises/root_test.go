package exercises

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestFindRoot(t *testing.T) {
	base := t.TempDir()
	repo := filepath.Join(base, "repo")
	deep := filepath.Join(repo, "algorithms", "a01-clean-palindrome")
	for _, d := range []string{filepath.Join(repo, "tui"), deep} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(repo, "tui", "config.yaml"), nil, 0o644); err != nil {
		t.Fatal(err)
	}

	t.Run("found in the start directory", func(t *testing.T) {
		got, err := findRoot(repo)
		if err != nil {
			t.Fatalf("got error: %v", err)
		}
		if got != repo {
			t.Errorf("got %q, want %q", got, repo)
		}
	})

	t.Run("found in an ancestor", func(t *testing.T) {
		got, err := findRoot(deep)
		if err != nil {
			t.Fatalf("got error: %v", err)
		}
		if got != repo {
			t.Errorf("got %q, want %q", got, repo)
		}
	})

	t.Run("stops at the git root", func(t *testing.T) {
		// The enclosing repo has tui/config.yaml, but the walk must not leave the inner one.
		inner := filepath.Join(repo, "inner")
		if err := os.MkdirAll(filepath.Join(inner, "sub"), 0o755); err != nil {
			t.Fatal(err)
		}
		// A worktree's .git is a file.
		if err := os.WriteFile(filepath.Join(inner, ".git"), []byte("gitdir: elsewhere\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if got, err := findRoot(filepath.Join(inner, "sub")); !errors.Is(err, errNoRoot) {
			t.Errorf("got %q, %v, want errNoRoot", got, err)
		}
	})

	t.Run("the git root itself is the root when it has the config", func(t *testing.T) {
		if err := os.Mkdir(filepath.Join(repo, ".git"), 0o755); err != nil {
			t.Fatal(err)
		}
		got, err := findRoot(deep)
		if err != nil {
			t.Fatalf("got error: %v", err)
		}
		if got != repo {
			t.Errorf("got %q, want %q", got, repo)
		}
	})

	t.Run("not found", func(t *testing.T) {
		// Keeps the walk inside the temp dir.
		if err := os.Mkdir(filepath.Join(base, ".git"), 0o755); err != nil {
			t.Fatal(err)
		}
		got, err := findRoot(base)
		if !errors.Is(err, errNoRoot) {
			t.Fatalf("got %q, %v, want errNoRoot", got, err)
		}
		want := "not inside an exercises repository (no tui/config.yaml here or in any parent directory)"
		if err.Error() != want {
			t.Errorf("got message %q, want %q", err, want)
		}
	})

	t.Run("a directory named config.yaml doesn't count", func(t *testing.T) {
		other := filepath.Join(base, "other")
		if err := os.MkdirAll(filepath.Join(other, "tui", "config.yaml"), 0o755); err != nil {
			t.Fatal(err)
		}
		if _, err := findRoot(other); !errors.Is(err, errNoRoot) {
			t.Errorf("got %v, want errNoRoot", err)
		}
	})
}
