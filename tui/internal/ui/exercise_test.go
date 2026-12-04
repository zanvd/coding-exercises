package ui

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"exercise-tui/internal/runner"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// runConfig is a config whose Python commands are shell scripts set by the test. Go is configured too, so its sections
// are dropped from explanations, but no exercise supports it.
func runConfig(testCmd, suiteCmd string) string {
	return `languages:
  python:
    name: Python
    stub_file: "{id}.py"
    test_file: "test_{id}.py"
    suite_file: "test_{id}_suite.py"
    test_cmd: [sh, -c, '` + testCmd + `']
    suite_cmd: [sh, -c, '` + suiteCmd + `']
    dockerfile: docker/python.Dockerfile
  go:
    name: Go
    stub_file: "{id}.unsupported"
    test_file: "{id}_test.go"
    suite_file: "{id}_suite_test.go"
    test_cmd: [go, test]
    suite_cmd: [go, test]
    dockerfile: docker/go.Dockerfile
`
}

// secondExercise adds a second Python exercise to a repository.
var secondExercise = map[string]string{
	"algorithms/a02-two/a02.py":                  "",
	"algorithms/a02-two/test_a02.py":             "",
	"algorithms/a02-two/solutions/a02.py":        "",
	"algorithms/a02-two/suite/test_a02_suite.py": "",
	"algorithms/a02-two/TASK.md":                 "---\ntitle: Second\ntier: 2\nskills: [maps]\n---\n# Two\n",
}

// openExercise opens a01 in Python from the root menu of a repository with files, and returns the model.
func openExercise(t *testing.T, files map[string]string) *Model {
	t.Helper()
	m := newModel(t, openApp(t, newRepo(t, files)), "v1.0.0", &fakeUpdater{})
	sendKeys(m, "enter", "enter", "enter")
	if _, ok := m.s.top().(*exerciseMenu); !ok {
		t.Fatalf("top is %T, want the exercise menu", m.s.top())
	}
	return m
}

// choose moves the exercise menu's cursor to item and selects it.
func choose(m *Model, item string) {
	e := m.s.top().(*exerciseMenu)
	e.menu.cursor = slices.IndexFunc(e.items, func(it menuItem) bool { return it.label == item })
	sendKeys(m, "enter")
}

func TestExerciseList(t *testing.T) {
	t.Parallel()
	files := map[string]string{"tui/config.yaml": runConfig("true", "true"),
		"tui/progress.yaml": "algorithms:\n  a02-two:\n    python:\n      status: completed\n"}
	maps.Copy(files, secondExercise)
	m := newModel(t, openApp(t, newRepo(t, files)), "v1.0.0", &fakeUpdater{})

	sendKeys(m, "enter")
	if v := view(m); !strings.Contains(v, "> Algorithms (2)") {
		t.Errorf("category list:\n%s", v)
	}

	sendKeys(m, "enter")
	v := view(m)
	for _, want := range []string{"1. One      ○ todo", "2. Second   ● completed"} {
		if !strings.Contains(v, want) {
			t.Errorf("exercise list has no %q:\n%s", want, v)
		}
	}

	// q is part of a filter, not a quit.
	sendKeys(m, "/", "s", "e", "q")
	if !m.s.top().capturesKeys() {
		t.Error("the list doesn't capture keys while a filter is typed")
	}
	send(m, tea.KeyPressMsg{Code: tea.KeyBackspace})
	sendKeys(m, "enter")
	if v := view(m); strings.Contains(v, "1. One") || !strings.Contains(v, "2. Second") {
		t.Errorf("filter \"se\" applied:\n%s", v)
	}

	// The first esc clears the filter, the second goes back.
	sendKeys(m, "esc")
	if v := view(m); !strings.Contains(v, "1. One") {
		t.Errorf("esc didn't clear the filter:\n%s", v)
	}
	sendKeys(m, "esc")
	if _, ok := m.s.top().(*categoryList); !ok {
		t.Errorf("second esc: top is %T, want the category list", m.s.top())
	}
}

func TestExerciseMenu_Details(t *testing.T) {
	t.Parallel()
	goFiles := func(dir, id string) map[string]string {
		return map[string]string{
			dir + "/" + id + ".go":                  "",
			dir + "/" + id + "_test.go":             "",
			dir + "/solutions/" + id + ".go":        "",
			dir + "/suite/" + id + "_suite_test.go": "",
		}
	}
	files := map[string]string{
		"algorithms/a01-one/TASK.md": "---\ntitle: One\ntier: 1\ntime: O(n)\nspace: O(1) extra\n" +
			"skills: [strings]\n---\n# One\n",
		"algorithms/a02-two/TASK.md":   "---\ntitle: Two\ntier: 2\ntime: O(1) per get/put\nskills: [maps]\n---\n# Two\n",
		"algorithms/a03-three/TASK.md": "---\ntitle: Three\ntime: O(n)\nskills: [x]\n---\n# Three\n",
		"challenges/c01-ch/TASK.md":    "---\ntitle: Ch\nest_time: 2 h\nskills: [a, b]\n---\n# Ch\n",
	}
	maps.Copy(files, goFiles("algorithms/a02-two", "a02"))
	maps.Copy(files, goFiles("algorithms/a03-three", "a03"))
	maps.Copy(files, goFiles("challenges/c01-ch", "c01"))
	tests := []struct {
		name      string
		keys      []string
		want, not []string
	}{
		{"algorithm", []string{"enter", "enter", "enter"},
			[]string{"Status", "○ todo", "Tier", "Time complexity   O(n)", "Space complexity  O(1) extra", "Skills", "strings"},
			[]string{"Est. time"}},
		{"algorithm without space", []string{"enter", "enter", "down", "enter"},
			[]string{"Time complexity  O(1) per get/put"}, []string{"Space complexity", "Est. time"}},
		{"algorithm without tier", []string{"enter", "enter", "down", "down", "enter"},
			[]string{"Time complexity  O(n)", "Skills"}, []string{"Tier", "Est. time"}},
		{"challenge", []string{"enter", "down", "enter", "enter"},
			[]string{"Status", "Est. time  2 h", "Skills     a, b"}, []string{"Tier", "Time complexity"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m := newModel(t, openApp(t, newRepo(t, files)), "v1.0.0", &fakeUpdater{})
			sendKeys(m, tt.keys...)
			v := view(m)
			for _, w := range tt.want {
				if !strings.Contains(v, w) {
					t.Errorf("no %q:\n%s", w, v)
				}
			}
			for _, w := range tt.not {
				if strings.Contains(v, w) {
					t.Errorf("unexpected %q:\n%s", w, v)
				}
			}
		})
	}
}

func TestDetailsView_WrapsSkills(t *testing.T) {
	t.Parallel()
	rows := []detail{{"Status", "○ todo"}, {"Skills", "alpha, beta, gamma, delta"}}
	got := strings.ReplaceAll(ansi.Strip(detailsView(rows, 20)), "       \n", "\n")
	got = strings.ReplaceAll(got, "      \n", "\n")
	want := "Status  ○ todo\nSkills  alpha, beta,\n        gamma, delta"
	if got != want {
		t.Errorf("got\n%s\nwant\n%s", got, want)
	}
	// No room for values: must not panic.
	_ = detailsView(rows, 0)
}

func TestExerciseMenu_RevealConfirmation(t *testing.T) {
	t.Parallel()
	files := map[string]string{
		"tui/config.yaml":                     runConfig("true", "true"),
		"algorithms/a01-one/solutions/a01.py": "def solve():\n    return 42\n",
		"algorithms/a01-one/solutions/EXPLANATION.md": "# One\n\nShared text.\n\n## Python\n\nPython notes.\n\n" +
			"## Go\n\nGo notes.\n",
	}
	m := openExercise(t, files)
	const prompt = "View the solution and explanation? This is not recorded in your progress."

	choose(m, "Solution")
	if v := view(m); !strings.Contains(v, prompt) {
		t.Fatalf("no confirmation for the solution:\n%s", v)
	}
	sendKeys(m, "n")
	if _, ok := m.s.top().(*exerciseMenu); !ok || strings.Contains(view(m), prompt) {
		t.Fatalf("declining: top %T, view:\n%s", m.s.top(), view(m))
	}

	choose(m, "Solution")
	sendKeys(m, "y")
	if v := view(m); !strings.Contains(v, "return 42") || !strings.Contains(v, "a01.py") {
		t.Errorf("solution screen:\n%s", v)
	}

	// Confirmed once, the explanation opens without asking.
	sendKeys(m, "esc")
	choose(m, "Explanation")
	v := view(m)
	if !strings.Contains(v, "Python notes.") || strings.Contains(v, "Go notes.") || !strings.Contains(v, "Shared text.") {
		t.Errorf("explanation screen, filtered for Python:\n%s", v)
	}

	// Leaving the exercise menu forgets the confirmation.
	sendKeys(m, "esc", "esc", "enter")
	choose(m, "Explanation")
	if v := view(m); !strings.Contains(v, prompt) {
		t.Errorf("no confirmation after leaving the exercise menu:\n%s", v)
	}
}

func TestExerciseMenu_MissingContent(t *testing.T) {
	t.Parallel()
	m := openExercise(t, map[string]string{"tui/config.yaml": runConfig("true", "true")})
	tests := []struct {
		item string
		want string
	}{
		{"Task", "No task description for this exercise."},
		{"Hints", "No hints for this exercise."},
		{"Explanation", "No explanation for this exercise."},
	}
	for _, tt := range tests {
		choose(m, tt.item)
		sendKeys(m, "y") // confirms the explanation, a no-op elsewhere
		if v := view(m); !strings.Contains(v, tt.want) {
			t.Errorf("no %q:\n%s", tt.want, v)
		}
		sendKeys(m, "esc")
	}
}

func TestTask(t *testing.T) {
	t.Parallel()
	m := openExercise(t, map[string]string{
		"tui/config.yaml":            runConfig("true", "true"),
		"algorithms/a01-one/TASK.md": "---\ntitle: One\nid: secret-front-matter\n---\n# The task\n\nDo the thing.\n",
	})
	choose(m, "Task")
	v := view(m)
	if !strings.Contains(v, "The task") || !strings.Contains(v, "Do the thing.") ||
		strings.Contains(v, "secret-front-matter") {
		t.Errorf("task screen:\n%s", v)
	}
}

func TestHints(t *testing.T) {
	t.Parallel()
	m := openExercise(t, map[string]string{
		"tui/config.yaml": runConfig("true", "true"),
		"algorithms/a01-one/hints.yaml": "hints:\n  - level: 2\n    text: Second `hint`.\n" +
			"  - level: 1\n    text: First hint.\n",
	})
	choose(m, "Hints")
	if v := view(m); strings.Contains(v, "First hint.") {
		t.Fatalf("a hint is shown before any is revealed:\n%s", v)
	}

	sendKeys(m, "n")
	if v := view(m); !strings.Contains(v, "First hint.") || strings.Contains(v, "Second") {
		t.Errorf("after one reveal:\n%s", v)
	}
	sendKeys(m, "enter")
	v := view(m)
	if !strings.Contains(v, "First hint.") || !strings.Contains(v, "Second") || !strings.Contains(v, "No more hints.") {
		t.Errorf("after two reveals:\n%s", v)
	}

	// Leaving the screen forgets the revealed hints.
	sendKeys(m, "esc")
	choose(m, "Hints")
	if v := view(m); strings.Contains(v, "First hint.") {
		t.Errorf("hints still revealed after reopening:\n%s", v)
	}
}

func TestExerciseMenu_Reset(t *testing.T) {
	t.Parallel()
	m := openExercise(t, map[string]string{
		"tui/config.yaml":   runConfig("true", "true"),
		"tui/progress.yaml": "algorithms:\n  a01-one:\n    python:\n      status: completed\n",
	})
	choose(m, "Reset progress")
	sendKeys(m, "n")
	if got := menuStatus(m); got != "● completed" {
		t.Fatalf("declined reset changed the status to %q", got)
	}

	choose(m, "Reset progress")
	if v := view(m); !strings.Contains(v, "Reset your Python progress on this exercise to todo? (y/n)") {
		t.Fatalf("no reset confirmation:\n%s", v)
	}
	m.s.noteTTL = time.Millisecond
	_, cmd := m.Update(press("y"))
	if v := view(m); menuStatus(m) != "○ todo" || !strings.Contains(v, "Progress reset.") {
		t.Errorf("after reset (%s):\n%s", menuStatus(m), v)
	}
	send(m, run(cmd)...)
	if v := view(m); strings.Contains(v, "Progress reset.") {
		t.Errorf("note still shown after it expired:\n%s", v)
	}
	data, err := os.ReadFile(filepath.Join(m.s.app.Root(), "tui", "progress.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), "a01-one") {
		t.Errorf("progress.yaml still has the entry:\n%s", data)
	}

	// The list shows the new status on return.
	sendKeys(m, "esc")
	if v := view(m); !strings.Contains(v, "1. One   ○ todo") {
		t.Errorf("exercise list after reset:\n%s", v)
	}
}

func TestExerciseMenu_ResetReadOnly(t *testing.T) {
	t.Parallel()
	m := openExercise(t, map[string]string{
		"tui/config.yaml":   runConfig("true", "true"),
		"tui/progress.yaml": "algorithms:\n  a01-one:\n    python:\n      status: done\n",
	})
	choose(m, "Reset progress")
	m.Update(press("y")) // the note's expiry tick is not run
	v := view(m)
	if !strings.Contains(v, "Progress is read-only, so it wasn't reset.") {
		t.Errorf("no read-only note:\n%s", v)
	}
	if strings.Contains(v, "progress is read-only") {
		t.Errorf("the error is shown besides the banner:\n%s", v)
	}
}

func TestRun_ReadOnlyShowsNoError(t *testing.T) {
	t.Parallel()
	m := openExercise(t, map[string]string{
		"tui/config.yaml":   runConfig("true", "true"),
		"tui/progress.yaml": "algorithms:\n  a01-one:\n    python:\n      status: done\n",
	})
	choose(m, "Run tests")
	v := view(m)
	if !strings.Contains(v, "PASS") || strings.Contains(v, "progress is read-only") {
		t.Errorf("run screen:\n%s", v)
	}
}

func TestRun(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		item       string
		testCmd    string
		suiteCmd   string
		want       []string
		wantStatus string
	}{
		{
			name:       "tests pass",
			item:       "Run tests",
			testCmd:    `echo "kind $EXERCISES_RUN_KIND"; ls`,
			want:       []string{"PASS", "kind tests", "test_a01.py"},
			wantStatus: "◐ in progress",
		},
		{
			name:       "suite pass",
			item:       "Run full suite",
			suiteCmd:   `echo "kind $EXERCISES_RUN_KIND"; ls`,
			want:       []string{"PASS", "kind suite", "test_a01_suite.py"},
			wantStatus: "● completed",
		},
		{
			name:       "tests fail",
			item:       "Run tests",
			testCmd:    "echo broken; exit 3",
			want:       []string{"FAIL (exit code 3)", "broken"},
			wantStatus: "◐ in progress",
		},
		{
			name:       "command not found is no fail",
			item:       "Run full suite",
			suiteCmd:   "true",
			want:       []string{"ERROR", "not found"},
			wantStatus: "○ todo",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := runConfig(tt.testCmd, tt.suiteCmd)
			if tt.name == "command not found is no fail" {
				cfg = strings.Replace(cfg, "suite_cmd: [sh, -c, 'true']", "suite_cmd: [no-such-command-here]", 1)
			}
			m := openExercise(t, map[string]string{"tui/config.yaml": cfg})
			choose(m, tt.item)
			v := view(m)
			for _, want := range tt.want {
				if !strings.Contains(v, want) {
					t.Errorf("run screen has no %q:\n%s", want, v)
				}
			}
			if _, ok := m.s.top().(*runScreen); !ok || m.s.top().busy() {
				t.Fatalf("top %T is still busy after the run", m.s.top())
			}

			sendKeys(m, "esc")
			if got := menuStatus(m); got != tt.wantStatus {
				t.Errorf("status after the run = %q, want %q", got, tt.wantStatus)
			}
		})
	}
}

// startRun opens the run screen for item without running its commands, which wait for the run, and returns them.
func startRun(m *Model, item string) tea.Cmd {
	e := m.s.top().(*exerciseMenu)
	e.menu.cursor = slices.IndexFunc(e.items, func(it menuItem) bool { return it.label == item })
	_, cmd := m.Update(press("enter"))
	return cmd
}

func TestRun_Cancel(t *testing.T) {
	t.Parallel()
	m := openExercise(t, map[string]string{"tui/config.yaml": runConfig("sleep 10", "true")})
	pending := startRun(m, "Run tests")

	// Only esc and scrolling work while running.
	sendKeys(m, "q", "?")
	if m.s.quitting || m.help.ShowAll {
		t.Fatal("q or ? worked during a run")
	}
	if v := view(m); !strings.Contains(v, "Running…") {
		t.Errorf("no spinner while running:\n%s", v)
	}

	sendKeys(m, "esc")
	if v := view(m); !strings.Contains(v, "Cancelling…") {
		t.Errorf("not cancelling after esc:\n%s", v)
	}
	send(m, run(pending)...)
	if v := view(m); !strings.Contains(v, "CANCELLED") {
		t.Errorf("no CANCELLED banner:\n%s", v)
	}

	sendKeys(m, "esc")
	if got := menuStatus(m); got != "○ todo" {
		t.Errorf("a cancelled run changed progress: %q", got)
	}
	if _, err := os.Stat(filepath.Join(m.s.app.Root(), "tui", "progress.yaml")); err == nil {
		t.Error("a cancelled run wrote progress.yaml")
	}
}

func TestRun_SpinnerUntilOutput(t *testing.T) {
	t.Parallel()
	m := openExercise(t, map[string]string{"tui/config.yaml": runConfig("echo started; sleep 10", "true")})
	pending := startRun(m, "Run tests")
	if v := view(m); !strings.Contains(v, "Running…") {
		t.Errorf("no spinner before any output:\n%s", v)
	}

	// The first output comes back without waiting for the run, which is still sleeping.
	var next tea.Cmd
	for _, msg := range run(pending) {
		_, cmd := m.Update(msg)
		if _, ok := msg.(runOutputMsg); ok {
			next = cmd
		}
	}
	if v := view(m); strings.Contains(v, "Running…") || !strings.Contains(v, "started") {
		t.Errorf("spinner shown next to the output:\n%s", v)
	}

	sendKeys(m, "esc")
	if v := view(m); !strings.Contains(v, "Cancelling…") {
		t.Errorf("no cancelling note:\n%s", v)
	}
	send(m, run(next)...)
	if v := view(m); !strings.Contains(v, "CANCELLED") {
		t.Errorf("no CANCELLED banner:\n%s", v)
	}
}

// The header grows when the run ends, so the output must stay followed to its last line.
func TestRun_FollowsOutputAcrossHeaderChanges(t *testing.T) {
	t.Parallel()
	m := openExercise(t, map[string]string{"tui/config.yaml": runConfig("sleep 10", "true")})
	startRun(m, "Run tests")
	r := m.s.top().(*runScreen)

	// Two batches: the first changes the header from the spinner to nothing.
	m.Update(runOutputMsg{from: r, lines: []string{"first"}})
	var lines []string
	for i := 1; i <= 100; i++ {
		lines = append(lines, fmt.Sprintf("line %d", i))
	}
	m.Update(runOutputMsg{from: r, lines: lines})
	m.Update(runDoneMsg{from: r, res: runner.Result{Status: runner.StatusPass}})

	if v := view(m); !strings.Contains(v, "PASS") || !strings.Contains(v, "line 100") {
		t.Errorf("the last line isn't shown after the run:\n%s", v)
	}
}

func TestRun_QuitWaitsForTheRun(t *testing.T) {
	t.Parallel()
	m := openExercise(t, map[string]string{"tui/config.yaml": runConfig("sleep 10", "true")})
	pending := startRun(m, "Run full suite")

	_, cmd := m.Update(press("ctrl+c"))
	if msgs := run(cmd); len(msgs) != 0 {
		t.Fatalf("ctrl+c quit before the run stopped: %v", msgs)
	}
	if v := view(m); !strings.Contains(v, "Cancelling…") {
		t.Errorf("no cancelling note while quitting:\n%s", v)
	}

	// The run's result comes back to the update loop, which then quits.
	var quit bool
	for _, msg := range run(pending) {
		_, cmd := m.Update(msg)
		for _, msg := range run(cmd) {
			quit = quit || msg == tea.QuitMsg{}
		}
	}
	if !quit {
		t.Error("the TUI didn't quit once the run stopped")
	}
	entries, err := os.ReadDir(filepath.Join(m.s.app.Root(), ".tmp"))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if e.Name() != ".lock" {
			t.Errorf("scratch entry %s left behind", e.Name())
		}
	}
}

// menuStatus is the status label of the open exercise, which its screen no longer shows.
func menuStatus(m *Model) string {
	e := m.s.top().(*exerciseMenu)
	return statusLabel(e.s.app.Status(e.ex, e.lang.Key))
}

func TestExerciseList_FilterShowsQuery(t *testing.T) {
	t.Parallel()
	files := map[string]string{"tui/config.yaml": runConfig("true", "true")}
	maps.Copy(files, secondExercise)
	m := newModel(t, openApp(t, newRepo(t, files)), "v1.0.0", &fakeUpdater{})
	sendKeys(m, "enter", "enter", "/", "s", "e")
	v := view(m)
	if !strings.Contains(v, "Filter: se") {
		t.Fatalf("no filter input:\n%s", v)
	}
	if strings.Contains(v, "1. One") || !strings.Contains(v, "2. Second") {
		t.Errorf("filter \"se\" not applied while typing:\n%s", v)
	}
}

// rawBody is the lines below the frame's top edge, with the border and padding stripped but blank lines kept.
func rawBody(m *Model) []string {
	lines := strings.Split(ansi.Strip(m.View().Content), "\n")
	for i, l := range lines {
		if strings.Contains(l, "╭") {
			lines = lines[i+1:]
			break
		}
	}
	for i, l := range lines {
		lines[i] = strings.TrimSpace(strings.Trim(strings.TrimSpace(l), "│"))
	}
	return lines
}

func TestTask_StartsAtTop(t *testing.T) {
	t.Parallel()
	m := openExercise(t, map[string]string{
		"tui/config.yaml":            runConfig("true", "true"),
		"algorithms/a01-one/TASK.md": "---\ntitle: One\n---\n# The task\n\nDo the thing.\n",
	})
	choose(m, "Task")
	if first := rawBody(m)[0]; !strings.Contains(first, "The task") {
		t.Fatalf("the first body line is %q, want the task's heading:\n%s", first, view(m))
	}
}

func TestSolution_HeaderStaysPinned(t *testing.T) {
	t.Parallel()
	code := "def solve():\n" + strings.Repeat("    x = 1\n", 100) + "    return 42\n"
	m := openExercise(t, map[string]string{
		"tui/config.yaml":                     runConfig("true", "true"),
		"algorithms/a01-one/solutions/a01.py": code,
	})
	m.s.top().(*exerciseMenu).revealed = true
	choose(m, "Solution")
	body := rawBody(m)
	if body[0] != "a01.py" || body[1] != "" || !strings.Contains(body[2], "def solve") {
		t.Fatalf("solution layout, first lines %q:\n%s", body[:3], view(m))
	}
	sendKeys(m, "pgdown")
	body = rawBody(m)
	if body[0] != "a01.py" || body[1] != "" || strings.Contains(body[2], "def solve") {
		t.Fatalf("after scrolling, first lines %q:\n%s", body[:3], view(m))
	}
}
