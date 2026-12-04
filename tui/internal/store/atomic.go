// Package store reads and writes YAML files: strict decoding, and updates that are locked and atomic, so concurrent
// processes can't corrupt a file.
package store

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"go.yaml.in/yaml/v3"

	"exercise-tui/internal/flock"
)

const (
	defaultMode os.FileMode = 0o644
	lockTimeout             = 5 * time.Second
)

var (
	// ErrNoChange is returned by an Update callback to skip the write. Update then returns the state it read,
	// with a nil error.
	ErrNoChange = errors.New("no change")
	// ErrLockTimeout means another process held the file lock for too long.
	ErrLockTimeout = flock.ErrTimeout
)

// ParseError means the file exists but could not be decoded. Callers can tell it apart from I/O errors with
// errors.AsType and decide what to do.
type ParseError struct {
	Path string
	Err  error
}

// Error implements error.
func (e *ParseError) Error() string { return fmt.Sprintf("parse %s: %v", e.Path, e.Err) }

// Unwrap returns the decoding error.
func (e *ParseError) Unwrap() error { return e.Err }

// Load decodes the YAML file at path over a copy of defaults.
//
// defaults may be nil (zero T). It is never modified and the returned *T never aliases it at the top level: callers
// get a fresh value and adopt it. A missing file returns an error satisfying errors.Is(err, fs.ErrNotExist). An empty
// file yields the copy of defaults. On any error the result is nil.
//
// Load takes no lock. Writers replace the file by rename, so a reader sees either the old file or the new one,
// never a partial one.
func Load[T any](path string, defaults *T, strict bool) (*T, error) {
	v, _, err := readYAML(path, defaults, strict)
	return v, err
}

// Update is a locked read-modify-write of the YAML file at path.
//
// Under an exclusive lock on path+".lock" it re-reads the file (so changes made by other processes are never
// overwritten), decodes it over a copy of defaults, calls fn on that private copy and atomically replaces the file.
// A missing file starts from the copy of defaults alone. The file's existing permission bits are kept; a new file
// gets 0644.
//
//   - fn returns nil: the file is written and the new state is returned.
//   - fn returns ErrNoChange: nothing is written; the state as read is returned.
//   - anything else (fn error, parse error, lock timeout, write failure): the result is nil and the file is untouched.
//
// Because fn only ever sees a private copy, the caller's own state changes only when it chooses to adopt the returned
// value after a successful update.
//
// Contract for defaults: the copy is shallow. That is right for flat structs. Do not pass defaults that hold non-nil
// maps or pointers, since decoding and fn would then modify the caller's data; pass nil and let fn initialise maps.
// fn runs while the lock is held, so keep it fast and free of I/O.
func Update[T any](path string, defaults *T, strict bool, fn func(*T) error) (*T, error) {
	// The lock lives on a sidecar because the data file is replaced by rename, which would swap the locked inode out
	// from under the next waiter. The sidecar is never deleted: removing it would let two processes lock different
	// files. The wait is bounded so a stuck process cannot freeze the UI.
	lock, err := flock.WaitFor(path+".lock", lockTimeout)
	if err != nil {
		return nil, err
	}
	defer lock.Unlock()

	v, mode, err := readYAML(path, defaults, strict)
	switch {
	case err == nil:
	case errors.Is(err, fs.ErrNotExist):
		v, mode = fresh(defaults), defaultMode // first write
	default:
		return nil, err
	}

	if err := fn(v); err != nil {
		if errors.Is(err, ErrNoChange) {
			return v, nil
		}
		return nil, err
	}
	if err := saveYAML(path, v, mode); err != nil {
		return nil, err
	}
	return v, nil
}

// fresh returns a new T initialised from a shallow copy of defaults.
func fresh[T any](defaults *T) *T {
	v := new(T)
	if defaults != nil {
		*v = *defaults
	}
	return v
}

// readYAML decodes path over a fresh copy of defaults and reports the file's permission bits. The file is closed
// before it returns. Open errors are returned as is (so errors.Is(err, fs.ErrNotExist) works), decode errors as
// *ParseError, and the value is nil on error.
func readYAML[T any](path string, defaults *T, strict bool) (*T, os.FileMode, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, 0, err
	}
	defer f.Close()

	v := fresh(defaults)
	if err := decode(f, v, strict); err != nil {
		return nil, 0, &ParseError{Path: path, Err: err}
	}
	mode := defaultMode
	if fi, err := f.Stat(); err == nil {
		mode = fi.Mode().Perm()
	}
	return v, mode, nil
}

// decode reads the first YAML document into v. An empty document leaves v as it is. With strict set, unknown keys are
// an error.
func decode(r io.Reader, v any, strict bool) error {
	dec := yaml.NewDecoder(r)
	dec.KnownFields(strict)
	if err := dec.Decode(v); err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}

// saveYAML atomically replaces path with the YAML encoding of v.
func saveYAML(path string, v any, mode os.FileMode) error {
	err := WriteAtomic(path, mode, func(w io.Writer) error {
		enc := yaml.NewEncoder(w)
		enc.SetIndent(2)
		if err := enc.Encode(v); err != nil {
			return err
		}
		return enc.Close()
	})
	if err != nil {
		return fmt.Errorf("save %s: %w", path, err)
	}
	return nil
}

// WriteAtomic replaces path with whatever fill writes, using a temp file in the same directory: write, chmod, fsync,
// close, rename, then fsync the directory so the rename itself survives a power loss. If anything fails before the
// rename, the temp file is removed and path is untouched.
//
// It is byte oriented on purpose: the binary updater needs the same steps with mode 0755 and a download stream source.
func WriteAtomic(path string, mode os.FileMode, fill func(writer io.Writer) error) (err error) {
	dir := filepath.Dir(path)

	tmp, err := os.CreateTemp(dir, "."+filepath.Base(path)+".tmp-*")
	if err != nil {
		return err
	}
	name := tmp.Name()
	defer func() {
		if err != nil {
			_ = tmp.Close() // no-op if already closed
			_ = os.Remove(name)
		}
	}()

	if err = fill(tmp); err != nil {
		return fmt.Errorf("write: %w", err)
	}
	if err = tmp.Chmod(mode); err != nil {
		return err
	}
	if err = tmp.Sync(); err != nil {
		return err
	}
	if err = tmp.Close(); err != nil {
		return err
	}
	if err = os.Rename(name, path); err != nil {
		return err
	}
	syncDir(dir)
	return nil
}

// syncDir flushes the directory entry so a completed rename is durable. Best effort: the rename has already happened,
// so a failure here must not make the write look failed, and some filesystems reject fsync on directories.
func syncDir(dir string) {
	d, err := os.Open(dir)
	if err != nil {
		return
	}
	defer d.Close()
	_ = d.Sync()
}
