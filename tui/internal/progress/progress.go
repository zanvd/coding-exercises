// Package progress keeps progress.yaml: the status of every exercise in every language, and how a run changes it. A
// file that is bad, or can't be read at startup, puts the progress in read-only mode instead of failing the TUI. A
// write that fails for any other reason returns its error, and the session stays writable.
package progress

import (
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"slices"
	"time"

	"exercise-tui/internal/store"

	"go.yaml.in/yaml/v3"
)

// Status is the progress of an exercise in a language.
type Status string

// The statuses of an exercise. A run moves between them as described at transition.
const (
	StatusTodo       Status = "todo"
	StatusInProgress Status = "in progress"
	StatusCompleted  Status = "completed"
)

// UnmarshalYAML decodes a status and rejects any value that isn't one of the constants.
func (s *Status) UnmarshalYAML(node *yaml.Node) error {
	return decodeEnum(node, s, StatusTodo, StatusInProgress, StatusCompleted)
}

// Kind is the kind of a recorded run. It has its own type, rather than runner.Kind, so that it is decoded strictly.
type Kind string

// The kinds of a recorded run.
const (
	KindTests Kind = "tests"
	KindSuite Kind = "suite"
)

// UnmarshalYAML decodes a kind and rejects any value that isn't one of the constants.
func (k *Kind) UnmarshalYAML(node *yaml.Node) error {
	return decodeEnum(node, k, KindTests, KindSuite)
}

// Result is the result of a recorded run. A timeout is a fail.
type Result string

// The results of a recorded run.
const (
	ResultPass Result = "pass"
	ResultFail Result = "fail"
)

// UnmarshalYAML decodes a result and rejects any value that isn't one of the constants.
func (r *Result) UnmarshalYAML(node *yaml.Node) error {
	return decodeEnum(node, r, ResultPass, ResultFail)
}

func decodeEnum[T ~string](node *yaml.Node, dst *T, valid ...T) error {
	var raw string
	if err := node.Decode(&raw); err != nil {
		return err
	}
	if !slices.Contains(valid, T(raw)) {
		return fmt.Errorf("line %d: invalid value %q, want one of %q", node.Line, raw, valid)
	}
	*dst = T(raw)
	return nil
}

// transition returns the status after a run.
func transition(cur Status, kind Kind, result Result) Status {
	switch {
	case result == ResultFail:
		return StatusInProgress // also demotes completed
	case kind == KindSuite:
		return StatusCompleted // suite pass is completed
	case cur == StatusTodo:
		return StatusInProgress // tests pass moves to in progress
	default:
		return cur // tests pass never sets completed and never takes it away
	}
}

type entry struct {
	Status        Status    `yaml:"status"`
	LastRunKind   Kind      `yaml:"last_run_kind,omitempty"`
	LastRunResult Result    `yaml:"last_run_result,omitempty"`
	Updated       time.Time `yaml:"updated,omitempty"`
}

// content is the content of progress.yaml: category dir -> exercise dir -> language key -> entry.
type content map[string]map[string]map[string]entry

// get returns the entry for an exercise in a language. A missing entry is todo.
func (p content) get(cat, ex, lang string) entry {
	if e, ok := p[cat][ex][lang]; ok {
		return e
	}
	return entry{Status: StatusTodo}
}

// set stores the entry for an exercise in a language, creating the parent maps as needed. p must not be nil.
func (p content) set(cat, ex, lang string, e entry) {
	if p[cat] == nil {
		p[cat] = map[string]map[string]entry{}
	}
	if p[cat][ex] == nil {
		p[cat][ex] = map[string]entry{}
	}
	p[cat][ex][lang] = e
}

// remove deletes the entry for an exercise in a language, along with any parent maps left empty. It reports whether
// there was an entry.
func (p content) remove(cat, ex, lang string) bool {
	if _, ok := p[cat][ex][lang]; !ok {
		return false
	}
	delete(p[cat][ex], lang)
	if len(p[cat][ex]) == 0 {
		delete(p[cat], ex)
	}
	if len(p[cat]) == 0 {
		delete(p, cat)
	}
	return true
}

// validate checks that every entry has a status. Enum values are already checked by decodeEnum.
func (p content) validate() error {
	for _, cat := range slices.Sorted(maps.Keys(p)) {
		for _, ex := range slices.Sorted(maps.Keys(p[cat])) {
			for _, lang := range slices.Sorted(maps.Keys(p[cat][ex])) {
				if p[cat][ex][lang].Status == "" {
					return fmt.Errorf(`%s/%s/%s: validation error for field "status": required`, cat, ex, lang)
				}
			}
		}
	}
	return nil
}

// ErrReadOnly is returned by a write that isn't applied because progress is in read-only mode, whether the session was
// read-only already or the write found a bad file. ReadOnly reports why.
var ErrReadOnly = errors.New("progress is read-only")

// File is the session's progress, backed by progress.yaml. It is not safe for concurrent use: the UI uses it
// only from the Bubble Tea update loop.
//
// If the file is unparseable or invalid, at startup or on a later write, the session switches to read-only mode for
// good: every status reads as todo, nothing is written, and ReadOnly reports why. A file that can't be read at startup
// does the same, since its content is unknown.
type File struct {
	path        string
	data        content
	readOnlyErr error
}

// Open loads the progress file at path. A missing file is an empty progress. It never fails; a bad file puts
// the session in read-only mode instead.
func Open(path string) *File {
	f := &File{path: path}

	p, err := store.Load[content](path, nil, true)
	if errors.Is(err, fs.ErrNotExist) {
		return f
	}
	if err == nil {
		err = f.validate(*p)
	}
	if err != nil {
		f.readOnlyErr = err
		return f
	}

	f.data = *p
	return f
}

// ReadOnly returns why progress is read-only, or nil if it can be written.
func (f *File) ReadOnly() error {
	return f.readOnlyErr
}

// Status returns the status of an exercise in a language. In read-only mode it is always todo.
func (f *File) Status(cat, ex, lang string) Status {
	if f.readOnlyErr != nil {
		return StatusTodo
	}
	return f.data.get(cat, ex, lang).Status
}

// RecordRun records a finished run (pass, fail or timeout) of an exercise in a language. It sets the new status, the
// run kind and result, and the time of the run.
func (f *File) RecordRun(cat, ex, lang string, kind Kind, result Result, now time.Time) error {
	return f.update(func(p content) error {
		p.set(cat, ex, lang, entry{
			Status:        transition(p.get(cat, ex, lang).Status, kind, result),
			LastRunKind:   kind,
			LastRunResult: result,
			Updated:       now.UTC().Truncate(time.Second),
		})
		return nil
	})
}

// Reset removes the entry of an exercise in a language, so its status falls back to todo until the next run.
func (f *File) Reset(cat, ex, lang string) error {
	return f.update(func(p content) error {
		if !p.remove(cat, ex, lang) {
			return store.ErrNoChange
		}
		return nil
	})
}

// update applies fn to the current content of the file and writes it back, then adopts the result,
// which includes changes made by other instances.
//
// A failed write, such as a lock timeout, returns its error and the change isn't applied. A file found unparseable or
// invalid switches to read-only mode and returns ErrReadOnly; in read-only mode update returns ErrReadOnly without
// writing. fn gets a non-nil content to change in place.
func (f *File) update(fn func(p content) error) error {
	if f.readOnlyErr != nil {
		return ErrReadOnly
	}

	p, err := store.Update(f.path, nil, true, func(p *content) error {
		if err := f.validate(*p); err != nil {
			return err
		}
		if *p == nil {
			*p = content{}
		}
		return fn(*p)
	})
	if isBadFile(err) {
		f.readOnlyErr = err
		return ErrReadOnly
	}
	if err != nil {
		return fmt.Errorf("save progress: %w", err)
	}

	f.data = *p
	return nil
}

func (f *File) validate(p content) error {
	if err := p.validate(); err != nil {
		return &invalidError{path: f.path, err: err}
	}
	return nil
}

// invalidError is a progress file that decodes but breaks a rule of the format, such as an entry without a status.
type invalidError struct {
	path string
	err  error
}

// Error implements error.
func (e *invalidError) Error() string {
	return fmt.Sprintf("invalid %s: %v", e.path, e.err)
}

// Unwrap returns the broken rule.
func (e *invalidError) Unwrap() error {
	return e.err
}

// isBadFile reports whether err means the file's content is bad, as opposed to the file being unreachable.
func isBadFile(err error) bool {
	_, isParse := errors.AsType[*store.ParseError](err)
	_, isInvalid := errors.AsType[*invalidError](err)
	return isParse || isInvalid
}
