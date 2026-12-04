package exercises

import (
	"errors"
	"os"
	"path/filepath"
)

var configRelPath = filepath.Join("tui", "config.yaml")

var errNoRoot = errors.New("not inside an exercises repository (no tui/config.yaml here or in any parent directory)")

// findRoot returns the nearest directory, starting at start and walking up, that contains tui/config.yaml. The walk
// doesn't leave the git repository it started in: it stops at the first directory holding a .git entry (a directory,
// or a file in a worktree) that lacks tui/config.yaml. It returns errNoRoot if nothing was found.
func findRoot(start string) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	for {
		if fi, err := os.Stat(filepath.Join(dir, configRelPath)); err == nil && fi.Mode().IsRegular() {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if _, err := os.Lstat(filepath.Join(dir, ".git")); err == nil || parent == dir {
			return "", errNoRoot
		}
		dir = parent
	}
}
