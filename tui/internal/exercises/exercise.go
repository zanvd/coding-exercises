package exercises

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"exercise-tui/internal/catalog"
	"exercise-tui/internal/config"
	"exercise-tui/internal/progress"
	"exercise-tui/internal/runner"
)

// Categories returns the categories that have an exercise in the language lang, with those exercises.
func (a *App) Categories(lang string) []catalog.Category {
	return a.catalog.CategoriesFor(lang)
}

// Status returns the progress of an exercise in the language lang.
func (a *App) Status(ex catalog.Exercise, lang string) progress.Status {
	return a.progress.Status(ex.CategoryDir(), ex.Dir(), lang)
}

// RecordRun stores the outcome of a run in progress.yaml. It is the last step of a run, after the function from Run
// has returned res, and must be called on the update loop. Outcomes that say nothing about the solution (an error
// starting the command, a cancel) are not recorded and return nil. It returns progress.ErrReadOnly when the write isn't
// applied because of read-only mode, which a bad file turns on for the session, and every status then reads as todo.
// Any other failed write is returned as is.
func (a *App) RecordRun(ex catalog.Exercise, lang string, kind runner.Kind, res runner.Result) error {
	var result progress.Result
	switch res.Status {
	case runner.StatusPass:
		result = progress.ResultPass
	case runner.StatusFail, runner.StatusTimeout:
		result = progress.ResultFail
	default:
		return nil
	}
	var k progress.Kind
	switch kind {
	case runner.KindTests:
		k = progress.KindTests
	case runner.KindSuite:
		k = progress.KindSuite
	default:
		return fmt.Errorf("unknown run kind %q", kind)
	}
	return a.progress.RecordRun(ex.CategoryDir(), ex.Dir(), lang, k, result, time.Now())
}

// ResetProgress sets an exercise in the language lang back to todo, forgetting its last run. It returns
// progress.ErrReadOnly when the write isn't applied because of read-only mode.
func (a *App) ResetProgress(ex catalog.Exercise, lang string) error {
	return a.progress.Reset(ex.CategoryDir(), ex.Dir(), lang)
}

// Run prepares a run of kind for an exercise in the language lang. It works in three steps, which also decide which
// goroutine does what:
//
//  1. Call Run on the update loop. It takes a snapshot of the Docker setting there, so a later change to the setting
//     doesn't affect a run already started.
//  2. The returned function may run on any goroutine. It runs the command (a tests run in the exercise directory, a
//     suite run in a scratch copy of it), calls onLine for each line of output as in [runner.Run], and returns the
//     result. It reads only what Open fixed, not the settings.
//  3. The caller then passes the result to [App.RecordRun], back on the update loop.
func (a *App) Run(
	ex catalog.Exercise, lang string, kind runner.Kind,
) func(ctx context.Context, onLine func(string)) runner.Result {
	docker := a.settings.Docker
	dir := a.exerciseDir(ex)
	build := func(dir string) (runner.Command, error) { return a.command(ex, lang, kind, dir, docker) }
	return func(ctx context.Context, onLine func(string)) runner.Result {
		if kind == runner.KindSuite {
			return runner.RunSuite(ctx, a.root, dir, ex.ID()+"-"+lang, build, onLine)
		}
		c, err := build(dir)
		if err != nil {
			return runner.Result{Status: runner.StatusError, Err: err}
		}
		return runner.Run(ctx, c, onLine)
	}
}

// Task returns the body of the exercise's TASK.md, without the front matter.
func (a *App) Task(ex catalog.Exercise) (string, error) {
	data, err := a.readFile(ex, "TASK.md")
	if err != nil {
		return "", err
	}
	return catalog.TaskBody(data), nil
}

// Hints returns the texts of the exercise's hints in order, or nil if it has no hints.yaml.
func (a *App) Hints(ex catalog.Exercise) ([]string, error) {
	data, err := a.readFile(ex, "hints.yaml")
	if err != nil || data == "" {
		return nil, err
	}
	hints, err := catalog.ParseHints([]byte(data))
	if err != nil {
		return nil, err
	}
	texts := make([]string, len(hints))
	for i, h := range hints {
		texts[i] = h.Text
	}
	return texts, nil
}

// Solution returns the name and the code of the exercise's solution in the language lang, read from its solutions
// directory. The error is a read error, such as fs.ErrNotExist if there is no solution.
func (a *App) Solution(ex catalog.Exercise, lang string) (name, code string, err error) {
	l, err := a.language(lang)
	if err != nil {
		return "", "", err
	}
	name = config.NewPlaceholders(ex.ID(), ex.Slug()).Expand(l.StubFile)
	data, err := os.ReadFile(filepath.Join(a.exerciseDir(ex), "solutions", name))
	return name, string(data), err
}

// Explanation returns the explanation of the exercise's solution, cut down to the sections for the language lang and
// those that aren't specific to a language. It is empty if the exercise has no explanation.
func (a *App) Explanation(ex catalog.Exercise, lang string) (string, error) {
	l, err := a.language(lang)
	if err != nil {
		return "", err
	}
	md, err := a.readFile(ex, filepath.Join("solutions", "EXPLANATION.md"))
	if err != nil || md == "" {
		return "", err
	}
	var names []string
	for _, cl := range a.config.Languages {
		names = append(names, cl.Name)
	}
	return catalog.FilterExplanation(md, l.Name, names), nil
}

func (a *App) exerciseDir(ex catalog.Exercise) string {
	return filepath.Join(a.root, ex.CategoryDir(), ex.Dir())
}

func (a *App) readFile(ex catalog.Exercise, name string) (string, error) {
	data, err := os.ReadFile(filepath.Join(a.exerciseDir(ex), name))
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	return string(data), err
}
