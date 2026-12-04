// Package flock takes exclusive advisory file locks (flock(2)). Unix only.
//
// flock conflicts between separate opens even inside one process, so the locks also serialize goroutines.
package flock

import (
	"errors"
	"fmt"
	"os"
	"syscall"
	"time"
)

const (
	mode = 0o644
	poll = 10 * time.Millisecond
)

var (
	// ErrLocked means another holder has the lock and the caller chose not to wait.
	ErrLocked = errors.New("locked by another process")
	// ErrTimeout means the lock was still held when the timeout ran out.
	ErrTimeout = errors.New("timeout waiting for file lock")
)

// Lock is a held lock. Closing the file releases it, which is also what the kernel does when the process dies.
type Lock struct {
	f *os.File
}

// Unlock releases the lock. Calling it again does nothing.
func (l *Lock) Unlock() {
	_ = syscall.Flock(int(l.f.Fd()), syscall.LOCK_UN)
	_ = l.f.Close()
}

// Wait locks the file at path, creating it if needed, and waits as long as it takes.
func Wait(path string) (*Lock, error) {
	return acquire(path, func(fd int) error {
		return retry(func() error { return syscall.Flock(fd, syscall.LOCK_EX) })
	})
}

// Try locks the file at path, creating it if needed. It fails with ErrLocked instead of waiting.
func Try(path string) (*Lock, error) {
	return acquire(path, tryOnce)
}

// WaitFor locks the file at path, creating it if needed, and gives up with ErrTimeout after timeout.
func WaitFor(path string, timeout time.Duration) (*Lock, error) {
	deadline := time.Now().Add(timeout)
	return acquire(path, func(fd int) error {
		for {
			err := tryOnce(fd)
			if !errors.Is(err, ErrLocked) {
				return err
			}
			if time.Now().After(deadline) {
				return ErrTimeout
			}
			time.Sleep(poll)
		}
	})
}

func acquire(path string, lock func(fd int) error) (*Lock, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, mode)
	if err != nil {
		return nil, err
	}
	if err := lock(int(f.Fd())); err != nil {
		_ = f.Close()
		return nil, fmt.Errorf("lock %s: %w", path, err)
	}
	return &Lock{f: f}, nil
}

// tryOnce makes one non-blocking attempt.
func tryOnce(fd int) error {
	err := retry(func() error { return syscall.Flock(fd, syscall.LOCK_EX|syscall.LOCK_NB) })
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return ErrLocked
	}
	return err
}

// retry repeats call while a signal interrupts it.
func retry(call func() error) error {
	for {
		if err := call(); !errors.Is(err, syscall.EINTR) {
			return err
		}
	}
}
