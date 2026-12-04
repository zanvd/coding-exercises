package runner

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"exercise-tui/internal/flock"
)

// ScratchRoot is the directory below the repository root that holds the scratch directories of suite runs.
const ScratchRoot = ".tmp"

// lockName is the lock file of a scratch directory. In ScratchRoot itself it serialises creating scratch directories
// and cleaning up stale ones.
const lockName = ".lock"

// RunSuite runs a suite run for an exercise.
//
// It creates a scratch directory <root>/.tmp/<name>-<random>/, locks it for the duration of the run, and fills it with
// the exercise directory without solutions/ and suite/, then with the contents of suite/ on top. build turns the
// scratch directory into the command to run there. The scratch directory is removed on every exit path: after the
// run, on timeout, on cancel and on error.
//
// A scratch directory that can't be set up or a failing build is reported as StatusError.
func RunSuite(
	ctx context.Context,
	root, exerciseDir,
	name string,
	build func(dir string) (Command, error),
	onLine func(string),
) Result {
	s, err := newScratch(root, name)
	if err != nil {
		return Result{Status: StatusError, Err: err}
	}
	defer s.remove()

	if err := s.fill(exerciseDir); err != nil {
		return Result{Status: StatusError, Err: err}
	}
	c, err := build(s.dir)
	if err != nil {
		return Result{Status: StatusError, Err: err}
	}
	return Run(ctx, c, onLine)
}

// CleanStale removes the leftovers of crashed runs from the scratch root: every entry that isn't locked by a
// live run. The kernel releases a crashed run's lock, while a concurrent instance's scratch directory stays locked and
// is left alone. Entries without a lock file are removed. A missing scratch root is not an error.
func CleanStale(root string) error {
	scratchRoot := filepath.Join(root, ScratchRoot)
	// A directory that was just created and isn't locked yet must not look stale.
	guard, err := flock.Wait(filepath.Join(scratchRoot, lockName))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	} else if err != nil {
		return err
	}
	defer guard.Unlock()

	entries, err := os.ReadDir(scratchRoot)
	if err != nil {
		return err
	}

	var errs []error
	for _, e := range entries {
		if e.Name() == lockName {
			continue
		}
		path := filepath.Join(scratchRoot, e.Name())
		// An entry without a lock file gets one here, which is as good as having one. Other entries, such as a stray
		// file, can't be locked and are removed all the same.
		l, err := flock.Try(filepath.Join(path, lockName))
		if errors.Is(err, flock.ErrLocked) {
			continue // in use
		}
		errs = append(errs, os.RemoveAll(path))
		if l != nil {
			l.Unlock()
		}
	}
	return errors.Join(errs...)
}

// scratch is a locked scratch directory.
type scratch struct {
	dir  string
	lock *flock.Lock
}

// newScratch creates a scratch directory and locks it.
func newScratch(root, name string) (*scratch, error) {
	scratchRoot := filepath.Join(root, ScratchRoot)
	if err := os.MkdirAll(scratchRoot, 0o755); err != nil {
		return nil, err
	}
	// Held until the new directory is locked, so a concurrent CleanStale can't take it for a stale one.
	guard, err := flock.Wait(filepath.Join(scratchRoot, lockName))
	if err != nil {
		return nil, err
	}
	defer guard.Unlock()

	dir, err := os.MkdirTemp(scratchRoot, name+"-")
	if err != nil {
		return nil, err
	}
	l, err := flock.Wait(filepath.Join(dir, lockName))
	if err != nil {
		_ = os.RemoveAll(dir)
		return nil, err
	}
	return &scratch{dir: dir, lock: l}, nil
}

// fill copies the exercise directory into s without solutions/ and suite/, then the contents of suite/ on top.
func (s *scratch) fill(exerciseDir string) error {
	err := copyTree(exerciseDir, s.dir, func(rel string) bool { return rel == "solutions" || rel == "suite" })
	if err != nil {
		return fmt.Errorf("copy exercise: %w", err)
	}
	if err := copyTree(filepath.Join(exerciseDir, "suite"), s.dir, nil); err != nil {
		return fmt.Errorf("copy suite: %w", err)
	}
	return nil
}

func (s *scratch) remove() {
	_ = os.RemoveAll(s.dir)
	s.lock.Unlock()
}

// copyTree copies the directory src into the existing directory dst, replacing files that exist. skip is asked about
// each path relative to src, and a path it returns true for is left out, with everything below it. Only directories
// and regular files are copied; anything else, such as a symlink, is an error.
func copyTree(src, dst string, skip func(rel string) bool) error {
	if info, err := os.Stat(src); err != nil {
		return err
	} else if !info.IsDir() {
		return fmt.Errorf("%s: not a directory", src)
	}
	return filepath.WalkDir(src, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		if skip != nil && skip(rel) {
			if d.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		target := filepath.Join(dst, rel)
		info, err := d.Info()
		if err != nil {
			return err
		}
		switch mode := info.Mode(); {
		case mode.IsDir():
			// Writable, so a read-only source directory can't prevent writing and deleting in the copy.
			return os.MkdirAll(target, mode.Perm()|0o700)
		case mode.IsRegular():
			return copyFile(path, target, mode.Perm())
		default:
			return fmt.Errorf("%s: unsupported file type %v", path, mode.Type())
		}
	})
}

func copyFile(src, dst string, perm fs.FileMode) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}
