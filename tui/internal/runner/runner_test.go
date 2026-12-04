package runner

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

// writeScript writes an executable shell script named name into dir.
func writeScript(t *testing.T, dir, name, body string) string {
	t.Helper()
	path := filepath.Join(dir, name)
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+body), 0o755); err != nil {
		t.Fatal(err)
	}
	return path
}

// shell returns a command running script with sh in a temporary directory.
func shell(t *testing.T, script string) Command {
	t.Helper()
	return Command{Kind: KindTests, Argv: []string{"sh", "-c", script}, Dir: t.TempDir(), Timeout: 10 * time.Second}
}

func run(ctx context.Context, c Command) (Result, []string) {
	var lines []string
	res := Run(ctx, c, func(l string) { lines = append(lines, l) })
	return res, lines
}

// waitGone fails the test unless the process with the pid written to pidFile is gone within a few seconds. A killed
// process can linger briefly as a zombie until it's reaped.
func waitGone(t *testing.T, pidFile string) {
	t.Helper()
	data, err := os.ReadFile(pidFile)
	if err != nil {
		t.Fatal(err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(string(data)))
	if err != nil {
		t.Fatal(err)
	}
	for deadline := time.Now().Add(5 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		if errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
			return
		}
	}
	_ = syscall.Kill(pid, syscall.SIGKILL)
	t.Errorf("process %d is still running", pid)
}

func TestRun_Result(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		script string
		want   Result
	}{
		{name: "exit 0 is pass", script: "exit 0", want: Result{Status: StatusPass}},
		{name: "non-zero exit is fail", script: "exit 3", want: Result{Status: StatusFail, ExitCode: 3}},
		{name: "killed by a signal is fail", script: "kill -9 $$", want: Result{Status: StatusFail, ExitCode: -1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, _ := run(t.Context(), shell(t, tt.script))
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("mismatch (-want, +got):\n%s", diff)
			}
		})
	}
}

func TestRun_Output(t *testing.T) {
	t.Parallel()
	_, got := run(t.Context(), shell(t, `echo one; echo two >&2; printf '\033[31mred\033[0m\n'; printf 'no newline'`))
	want := []string{"one", "two", "\033[31mred\033[0m", "no newline"}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want, +got):\n%s", diff)
	}
}

func TestRun_OutputLimit(t *testing.T) {
	t.Parallel()
	// 2 MiB of 1 KiB lines.
	res, lines := run(t.Context(), shell(t,
		`i=0; l=$(printf '%01023d' 0); while [ $i -lt 2048 ]; do echo "$l"; i=$((i+1)); done`))
	if res.Status != StatusPass {
		t.Fatalf("status = %v, want PASS", res.Status)
	}
	if got, want := len(lines), 1024+1; got != want {
		t.Errorf("got %d lines, want %d", got, want)
	}
	if got := lines[len(lines)-1]; got != truncatedNote {
		t.Errorf("last line = %q, want %q", got, truncatedNote)
	}
}

func TestRun_Environment(t *testing.T) {
	t.Setenv("INHERITED", "yes")
	t.Setenv("OVERRIDDEN", "no")
	c := shell(t, `echo "$EXERCISES_RUN_KIND $INHERITED $OVERRIDDEN $EXTRA"; pwd -P`)
	c.Kind = KindSuite
	c.Env = []string{"OVERRIDDEN=yes", "EXTRA=extra"}
	dir, err := filepath.EvalSymlinks(c.Dir)
	if err != nil {
		t.Fatal(err)
	}

	_, got := run(t.Context(), c)
	want := []string{"suite yes yes extra", dir}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("mismatch (-want, +got):\n%s", diff)
	}
}

func TestRun_LooksUpOnRunPath(t *testing.T) {
	t.Parallel()
	bin := t.TempDir()
	writeScript(t, bin, "exercises-test-tool", `echo "$0 $1"`)

	c := shell(t, "")
	c.Argv = []string{"exercises-test-tool", "arg"}
	c.Path = []string{bin}
	res, got := run(t.Context(), c)
	if res.Status != StatusPass {
		t.Fatalf("status = %v (%v), want PASS", res.Status, res.Err)
	}
	if diff := cmp.Diff([]string{filepath.Join(bin, "exercises-test-tool") + " arg"}, got); diff != "" {
		t.Errorf("mismatch (-want, +got):\n%s", diff)
	}
}

func TestRun_Error(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		edit func(*Command)
		want error
	}{
		{name: "empty command", edit: func(c *Command) { c.Argv = nil }},
		{
			name: "command not found", want: exec.ErrNotFound,
			edit: func(c *Command) { c.Argv = []string{"exercises-no-such-tool"} },
		},
		{
			name: "missing directory", want: os.ErrNotExist,
			edit: func(c *Command) { c.Dir = filepath.Join(c.Dir, "missing") },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := shell(t, "exit 0")
			tt.edit(&c)
			got, _ := run(t.Context(), c)
			if got.Status != StatusError || got.Err == nil {
				t.Fatalf("got %+v, want ERROR with a reason", got)
			}
			if tt.want != nil && !errors.Is(got.Err, tt.want) {
				t.Errorf("err = %v, want %v", got.Err, tt.want)
			}
		})
	}
}

func TestRun_CancelledBeforeStart(t *testing.T) {
	t.Parallel()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	c := shell(t, "touch ran")
	if got, _ := run(ctx, c); got.Status != StatusCancelled {
		t.Errorf("got %+v, want CANCELLED", got)
	}
	if _, err := os.Stat(filepath.Join(c.Dir, "ran")); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("the command ran: %v", err)
	}
}

func TestRun_TimeoutKillsProcessGroup(t *testing.T) {
	t.Parallel()
	tm := fakeTimers()
	c := shell(t, `sleep 60 & echo $! > child.pid; echo started; sleep 60`)

	got := tm.run(guard(t), c, func(l string) {
		if l == "started" {
			close(tm.timeout)
		}
	})
	if got.Status != StatusTimeout {
		t.Errorf("status = %v, want TIMEOUT", got.Status)
	}
	waitGone(t, filepath.Join(c.Dir, "child.pid"))
}

func TestRun_CancelKillsProcessGroup(t *testing.T) {
	t.Parallel()
	c := shell(t, `sleep 60 & echo $! > child.pid; echo started; sleep 60`)
	ctx, cancel := context.WithCancel(t.Context())
	got := Run(ctx, c, func(l string) {
		if l == "started" {
			cancel()
		}
	})
	if got.Status != StatusCancelled {
		t.Errorf("status = %v, want CANCELLED", got.Status)
	}
	waitGone(t, filepath.Join(c.Dir, "child.pid"))
}

func TestRun_KillsLeftoverProcesses(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		script string
	}{
		{name: "output redirected", script: `sleep 60 >/dev/null 2>&1 & echo $! > child.pid`},
		{name: "holding the output", script: `sleep 60 & echo $! > child.pid`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tm := fakeTimers() // the wait for output never ends, so the run only ends once the leftover is killed
			c := shell(t, tt.script)
			if got := tm.run(guard(t), c, func(string) {}); got.Status != StatusPass {
				t.Errorf("status = %v, want PASS", got.Status)
			}
			waitGone(t, filepath.Join(c.Dir, "child.pid"))
		})
	}
}

func TestRun_StopsWaitingForEscapedOutput(t *testing.T) {
	t.Parallel()
	tm := fakeTimers()
	// The wait for output ends once the output was read, which the escaped helper never lets end.
	read := make(chan struct{})
	go func() {
		<-tm.draining
		<-read
		close(tm.drain)
	}()
	c := escaped(t, "echo done")

	var lines []string
	got := tm.run(guard(t), c, func(l string) {
		lines = append(lines, l)
		if l == "done" {
			close(read)
		}
	})
	if got.Status != StatusPass {
		t.Errorf("got %+v, want PASS", got)
	}
	if diff := cmp.Diff([]string{"done"}, lines); diff != "" {
		t.Errorf("mismatch (-want, +got):\n%s", diff)
	}
	if tm.drainDelay != waitDelay {
		t.Errorf("waited up to %v for the output, want %v", tm.drainDelay, waitDelay)
	}
}

func TestRun_ResultDecidedAtExit(t *testing.T) {
	t.Parallel()
	// The timeout passes while the run waits for the escaped helper's output, after the command failed.
	tm := fakeTimers()
	go func() {
		<-tm.draining
		close(tm.timeout)
		close(tm.drain)
	}()
	c := escaped(t, "exit 1")

	if got := tm.run(guard(t), c, func(string) {}); got != (Result{Status: StatusFail, ExitCode: 1}) {
		t.Errorf("got %+v, want FAIL with exit code 1", got)
	}
}

func TestRun_SlowOutputHandlerLosesNoOutput(t *testing.T) {
	t.Parallel()
	tm := fakeTimers()
	// About 60 KB: more than one read, but it fits in the pipe, so the command exits while the first line is handled.
	c := shell(t, "seq 1 12000")

	// The wait for output ends while the first line is still being handled, but after the output could be read.
	var lines []string
	got := tm.run(guard(t), c, func(l string) {
		if len(lines) == 0 {
			select {
			case <-tm.draining:
			case <-time.After(5 * time.Second):
				t.Error("the run didn't wait for output")
			}
			time.Sleep(50 * time.Millisecond)
			close(tm.drain)
			time.Sleep(10 * time.Millisecond)
		}
		lines = append(lines, l)
	})
	if got.Status != StatusPass {
		t.Errorf("got %+v, want PASS", got)
	}
	if len(lines) != 12000 || lines[11999] != "12000" {
		t.Errorf("got %d lines, want 12000 ending in \"12000\"", len(lines))
	}
}

func TestRun_CancelWhileWaitingForOutput(t *testing.T) {
	t.Parallel()
	tm := fakeTimers()
	ctx, cancel := context.WithCancel(guard(t))
	c := escaped(t, "echo done")

	// The wait for output never ends, so only the cancel can end the run.
	res := make(chan Result, 1)
	go func() {
		res <- tm.run(ctx, c, func(string) {})
	}()
	select {
	case <-tm.draining:
	case got := <-res:
		t.Fatalf("got %+v before the run waited for output", got)
	}
	cancel()
	select {
	case got := <-res:
		if got.Status != StatusCancelled {
			t.Errorf("status = %v, want CANCELLED", got.Status)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("the run didn't end after the cancel")
	}
}

// timers stands in for a run's timers. Neither fires until the test closes its channel.
type timers struct {
	timeout chan time.Time // the run times out once it's closed
	drain   chan time.Time // the wait for output ends once it's closed
	// draining is closed once the run starts waiting for output, after the command exited.
	draining chan struct{}
	// drainDelay is how long the run asked to wait for output.
	drainDelay time.Duration
	calls      int
}

// fakeTimers returns the timers for a single run, which the test starts with run.
//
// A run with a timeout starts both timers, in this order: the timeout, then the wait for output. It always starts the
// timeout, since a select evaluates all its cases, even when the command exits first. A run without a timeout, such as
// an image build, starts only the wait for output, so the fake timers don't fit it.
func fakeTimers() *timers {
	return &timers{timeout: make(chan time.Time), drain: make(chan time.Time), draining: make(chan struct{})}
}

func (tm *timers) after(d time.Duration) <-chan time.Time {
	tm.calls++
	switch tm.calls {
	case 1:
		return tm.timeout
	case 2:
		tm.drainDelay = d
		close(tm.draining)
		return tm.drain
	default:
		panic("fakeTimers: more than one run")
	}
}

// run is Run with the fake timers.
func (tm *timers) run(ctx context.Context, c Command, onLine func(string)) Result {
	return runWith(ctx, c, onLine, tm.after)
}

// guard returns a context that ends a run left waiting on a fake timer, which then fails as CANCELLED instead of
// hanging.
func guard(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	t.Cleanup(cancel)
	return ctx
}

// helperPIDFileEnv makes TestHelperProcess act as a process that leaves its process group, writes its pid to the
// named file, and sleeps.
const helperPIDFileEnv = "RUNNER_TEST_HELPER_PID_FILE"

func TestHelperProcess(t *testing.T) {
	pidFile := os.Getenv(helperPIDFileEnv)
	if pidFile == "" {
		return
	}
	if err := syscall.Setpgid(0, 0); err != nil {
		os.Exit(2)
	}
	if err := os.WriteFile(pidFile, []byte(strconv.Itoa(os.Getpid())), 0o644); err != nil {
		os.Exit(2)
	}
	time.Sleep(time.Minute)
	os.Exit(0)
}

// escaped returns a command that starts the helper process in the background, so it holds the output from outside
// the process group, waits for it to write its pid, and then runs script. The helper is killed at cleanup.
func escaped(t *testing.T, script string) Command {
	t.Helper()
	c := shell(t, `"$0" -test.run='^TestHelperProcess$' & while [ ! -s helper.pid ]; do sleep 0.01; done; `+script)
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	c.Argv = append(c.Argv, exe)
	pidFile := filepath.Join(c.Dir, "helper.pid")
	c.Env = []string{helperPIDFileEnv + "=" + pidFile}
	t.Cleanup(func() {
		data, err := os.ReadFile(pidFile)
		if err != nil {
			return
		}
		if pid, err := strconv.Atoi(string(data)); err == nil {
			_ = syscall.Kill(pid, syscall.SIGKILL)
		}
	})
	return c
}

func TestCommand_Environ(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		cmd  Command
		base []string
		want []string
	}{
		{
			name: "adds the run kind after the inherited environment",
			cmd:  Command{Kind: KindTests},
			base: []string{"A=1"},
			want: []string{"A=1", "EXERCISES_RUN_KIND=tests"},
		},
		{
			name: "adds env after the run kind",
			cmd:  Command{Kind: KindSuite, Env: []string{"B=2"}},
			base: []string{"A=1"},
			want: []string{"A=1", "EXERCISES_RUN_KIND=suite", "B=2"},
		},
		{
			name: "prepends path to the inherited PATH",
			cmd:  Command{Kind: KindTests, Path: []string{"/a", "/b"}},
			base: []string{"PATH=/usr/bin:/bin"},
			want: []string{"PATH=/usr/bin:/bin", "EXERCISES_RUN_KIND=tests", "PATH=/a:/b:/usr/bin:/bin"},
		},
		{
			name: "prepends path to a PATH from env",
			cmd:  Command{Kind: KindTests, Env: []string{"PATH=/env"}, Path: []string{"/a"}},
			base: []string{"PATH=/usr/bin"},
			want: []string{"PATH=/usr/bin", "EXERCISES_RUN_KIND=tests", "PATH=/env", "PATH=/a:/env"},
		},
		{
			name: "path without an inherited PATH",
			cmd:  Command{Kind: KindTests, Path: []string{"/a"}},
			want: []string{"EXERCISES_RUN_KIND=tests", "PATH=/a"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if diff := cmp.Diff(tt.want, tt.cmd.environ(tt.base)); diff != "" {
				t.Errorf("mismatch (-want, +got):\n%s", diff)
			}
		})
	}
}

func TestLookPath(t *testing.T) {
	t.Parallel()
	first, second := t.TempDir(), t.TempDir()
	writeScript(t, second, "tool", "")
	writeScript(t, second, "shadowed", "")
	if err := os.WriteFile(filepath.Join(first, "shadowed"), nil, 0o644); err != nil { // not executable
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(first, "dir"), 0o755); err != nil {
		t.Fatal(err)
	}
	path := strings.Join([]string{"", "relative", first, second}, string(os.PathListSeparator))

	tests := []struct {
		name    string
		file    string
		want    string
		wantErr bool
	}{
		{name: "found", file: "tool", want: filepath.Join(second, "tool")},
		{name: "skips files that aren't executable", file: "shadowed", want: filepath.Join(second, "shadowed")},
		{name: "skips directories", file: "dir", wantErr: true},
		{name: "not found", file: "missing", wantErr: true},
		{name: "path with a slash is kept", file: "./missing", want: "./missing"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := lookPath(tt.file, path)
			if tt.wantErr {
				if !errors.Is(err, exec.ErrNotFound) {
					t.Errorf("err = %v, want ErrNotFound", err)
				}
				return
			}
			if err != nil || got != tt.want {
				t.Errorf("lookPath(%q) = %q, %v, want %q", tt.file, got, err, tt.want)
			}
		})
	}
}

func TestLookPath_SkipsRelativeDirs(t *testing.T) {
	dir := t.TempDir()
	writeScript(t, dir, "tool", "")
	t.Chdir(dir)
	if _, err := lookPath("tool", ".:"); !errors.Is(err, exec.ErrNotFound) {
		t.Errorf("err = %v, want ErrNotFound", err)
	}
}

func TestLineWriter(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		limit  int
		writes []string
		want   []string
	}{
		{name: "splits lines", limit: 100, writes: []string{"a\nb\n"}, want: []string{"a", "b"}},
		{name: "joins lines across writes", limit: 100, writes: []string{"a", "b\nc", "\n"}, want: []string{"ab", "c"}},
		{name: "flushes the last line", limit: 100, writes: []string{"a\nb"}, want: []string{"a", "b"}},
		{name: "keeps empty lines", limit: 100, writes: []string{"\n\n"}, want: []string{"", ""}},
		{name: "exactly at the limit", limit: 4, writes: []string{"a\nb\n"}, want: []string{"a", "b"}},
		{name: "truncates at a whole line", limit: 4, writes: []string{"a\nbc\nd\n"}, want: []string{"a", truncatedNote}},
		{name: "drops writes after truncating", limit: 3, writes: []string{"abcd", "\nx\n"}, want: []string{truncatedNote}},
		{name: "last line over the limit", limit: 3, writes: []string{"a\nbcd"}, want: []string{"a", truncatedNote}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			w := &lineWriter{limit: tt.limit, onLine: func(l string) { got = append(got, l) }}
			for _, s := range tt.writes {
				if n, err := w.Write([]byte(s)); n != len(s) || err != nil {
					t.Fatalf("Write(%q) = %d, %v", s, n, err)
				}
			}
			w.flush()
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("mismatch (-want, +got):\n%s", diff)
			}
		})
	}
}
