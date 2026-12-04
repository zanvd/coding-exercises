package flock

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
	"testing/synctest"
	"time"
)

func TestCreatesFileAndKeepsItAfterUnlock(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.lock")
	l, err := Wait(path)
	if err != nil {
		t.Fatal(err)
	}
	l.Unlock()
	if _, err := os.Stat(path); err != nil {
		t.Errorf("lock file: %v", err)
	}
}

func TestUnlockTwice(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.lock")
	l, err := Wait(path)
	if err != nil {
		t.Fatal(err)
	}
	l.Unlock()
	l.Unlock()
	l, err = Try(path)
	if err != nil {
		t.Fatalf("after unlock: %v", err)
	}
	l.Unlock()
}

func TestOpenError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nope", "x.lock")
	for name, lock := range map[string]func() (*Lock, error){
		"Wait":    func() (*Lock, error) { return Wait(path) },
		"Try":     func() (*Lock, error) { return Try(path) },
		"WaitFor": func() (*Lock, error) { return WaitFor(path, time.Second) },
	} {
		if _, err := lock(); err == nil || errors.Is(err, ErrLocked) || errors.Is(err, ErrTimeout) {
			t.Errorf("%s: got %v; want open error", name, err)
		}
	}
}

func TestTry(t *testing.T) {
	path := filepath.Join(t.TempDir(), "x.lock")
	l, err := Try(path)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Try(path); !errors.Is(err, ErrLocked) {
		t.Errorf("while held: got %v; want ErrLocked", err)
	}
	l.Unlock()
	l, err = Try(path)
	if err != nil {
		t.Fatalf("after unlock: %v", err)
	}
	l.Unlock()
}

func TestWaitForTimesOutWhileHeld(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "x.lock")
		l, err := Wait(path)
		if err != nil {
			t.Fatal(err)
		}
		defer l.Unlock()
		const timeout = 5 * time.Second
		start := time.Now()
		if _, err := WaitFor(path, timeout); !errors.Is(err, ErrTimeout) {
			t.Errorf("got %v; want ErrTimeout", err)
		}
		if waited := time.Since(start); waited < timeout {
			t.Errorf("gave up after %v; want at least %v", waited, timeout)
		}
	})
}

func TestWaitersAcquireAfterRelease(t *testing.T) {
	for name, lock := range map[string]func(path string) (*Lock, error){
		"Wait":    Wait,
		"WaitFor": func(path string) (*Lock, error) { return WaitFor(path, time.Minute) },
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "x.lock")
			held, err := Wait(path)
			if err != nil {
				t.Fatal(err)
			}
			done := make(chan error, 1)
			go func() {
				l, err := lock(path)
				if err == nil {
					l.Unlock()
				}
				done <- err
			}()
			select {
			case err := <-done:
				t.Fatalf("waiter finished while lock held: %v", err)
			case <-time.After(5 * poll):
			}
			held.Unlock()
			if err := <-done; err != nil {
				t.Errorf("waiter: %v", err)
			}
		})
	}
}
