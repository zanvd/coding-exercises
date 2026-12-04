package exercises

import (
	"errors"
	"maps"
	"os"
	"path/filepath"
	"testing"

	"exercise-tui/internal/catalog"
	"exercise-tui/internal/progress"
	"exercise-tui/internal/runner"
	"exercise-tui/internal/testutil"

	"github.com/google/go-cmp/cmp"
)

// openTestApp opens a repository with one Python exercise, a01-one, plus files (path -> content), and returns the
// app and the exercise.
func openTestApp(t *testing.T, files map[string]string) (*App, catalog.Exercise) {
	t.Helper()
	all := map[string]string{
		"algorithms/a01-one/a01.py":                  "",
		"algorithms/a01-one/test_a01.py":             "",
		"algorithms/a01-one/solutions/a01.py":        "",
		"algorithms/a01-one/suite/test_a01_suite.py": "",
	}
	maps.Copy(all, files)
	root := testutil.NewRepo(t, testutil.Config(testutil.Python, testutil.Go), all)
	app, err := Open(root)
	if err != nil {
		t.Fatal(err)
	}
	cats := app.Categories("python")
	if len(cats) != 1 || len(cats[0].Exercises()) != 1 {
		t.Fatalf("Categories(python) = %+v, want one category with one exercise", cats)
	}
	return app, cats[0].Exercises()[0]
}

func TestApp_Categories(t *testing.T) {
	app, ex := openTestApp(t, map[string]string{"algorithms/a01-one/TASK.md": "---\ntitle: First one\n---\n"})
	if got := app.Categories("go"); got != nil {
		t.Errorf("Categories(go) = %+v, want none", got)
	}
	if name := app.Categories("python")[0].Name(); name != "Algorithms" {
		t.Errorf("category name %q", name)
	}
	if ex.Title() != "1. First one" {
		t.Errorf("exercise title %q", ex.Title())
	}
}

func TestApp_RecordRun(t *testing.T) {
	tests := []struct {
		name string
		kind runner.Kind
		res  runner.Result
		want progress.Status
	}{
		{name: "tests pass", kind: runner.KindTests, res: runner.Result{Status: runner.StatusPass},
			want: progress.StatusInProgress},
		{name: "suite pass", kind: runner.KindSuite, res: runner.Result{Status: runner.StatusPass},
			want: progress.StatusCompleted},
		{name: "fail", kind: runner.KindSuite, res: runner.Result{Status: runner.StatusFail},
			want: progress.StatusInProgress},
		{name: "timeout", kind: runner.KindTests, res: runner.Result{Status: runner.StatusTimeout},
			want: progress.StatusInProgress},
		{name: "error", kind: runner.KindSuite, res: runner.Result{Status: runner.StatusError},
			want: progress.StatusTodo},
		{name: "cancelled", kind: runner.KindSuite, res: runner.Result{Status: runner.StatusCancelled},
			want: progress.StatusTodo},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			app, ex := openTestApp(t, nil)
			if err := app.RecordRun(ex, "python", tt.kind, tt.res); err != nil {
				t.Fatal(err)
			}
			if got := app.Status(ex, "python"); got != tt.want {
				t.Errorf("status %q, want %q", got, tt.want)
			}
			_, err := os.Stat(filepath.Join(app.Root(), "tui", "progress.yaml"))
			if written := err == nil; written != (tt.want != progress.StatusTodo) {
				t.Errorf("progress.yaml written: %v", written)
			}
		})
	}
}

func TestApp_RecordRun_UnknownKind(t *testing.T) {
	app, ex := openTestApp(t, nil)
	if err := app.RecordRun(ex, "python", "other", runner.Result{Status: runner.StatusPass}); err == nil {
		t.Error("want an error")
	}
	if _, err := os.Stat(filepath.Join(app.Root(), "tui", "progress.yaml")); err == nil {
		t.Error("progress.yaml written")
	}
}

func TestApp_ResetProgress(t *testing.T) {
	app, ex := openTestApp(t, map[string]string{
		"tui/progress.yaml": "algorithms:\n  a01-one:\n    python:\n      status: completed\n",
	})
	if err := app.ResetProgress(ex, "python"); err != nil {
		t.Fatal(err)
	}
	if got := app.Status(ex, "python"); got != progress.StatusTodo {
		t.Errorf("status %q after reset, want todo", got)
	}
}

func TestApp_Content(t *testing.T) {
	app, ex := openTestApp(t, map[string]string{
		"algorithms/a01-one/TASK.md":                  "---\ntitle: One\n---\n# Task\n",
		"algorithms/a01-one/hints.yaml":               "hints:\n  - level: 2\n    text: two\n  - level: 1\n    text: one\n",
		"algorithms/a01-one/solutions/a01.py":         "pass\n",
		"algorithms/a01-one/solutions/EXPLANATION.md": "Shared.\n## Python\nPy.\n## Go\nGo.\n",
	})

	task, err := app.Task(ex)
	if err != nil || task != "# Task\n" {
		t.Errorf("Task() = %q, %v", task, err)
	}
	hints, err := app.Hints(ex)
	if diff := cmp.Diff([]string{"one", "two"}, hints); diff != "" || err != nil {
		t.Errorf("Hints() error %v, mismatch (-want +got):\n%s", err, diff)
	}
	name, code, err := app.Solution(ex, "python")
	if name != "a01.py" || code != "pass\n" || err != nil {
		t.Errorf("Solution() = %q, %q, %v", name, code, err)
	}
	md, err := app.Explanation(ex, "python")
	if md != "Shared.\n## Python\nPy.\n" || err != nil {
		t.Errorf("Explanation() = %q, %v", md, err)
	}
}

func TestApp_Content_Missing(t *testing.T) {
	app, ex := openTestApp(t, nil)
	if err := os.Remove(filepath.Join(app.Root(), "algorithms/a01-one/solutions/a01.py")); err != nil {
		t.Fatal(err)
	}

	if task, err := app.Task(ex); task != "" || err != nil {
		t.Errorf("Task() = %q, %v, want empty", task, err)
	}
	if hints, err := app.Hints(ex); hints != nil || err != nil {
		t.Errorf("Hints() = %q, %v, want none", hints, err)
	}
	if md, err := app.Explanation(ex, "python"); md != "" || err != nil {
		t.Errorf("Explanation() = %q, %v, want empty", md, err)
	}
	if _, _, err := app.Solution(ex, "python"); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("Solution() error %v, want not exist", err)
	}
}

func TestApp_UnknownLanguage(t *testing.T) {
	app, ex := openTestApp(t, nil)
	if _, _, err := app.Solution(ex, "cobol"); err == nil {
		t.Error("Solution() with an unknown language: want error")
	}
	if _, err := app.Explanation(ex, "cobol"); err == nil {
		t.Error("Explanation() with an unknown language: want error")
	}
}
