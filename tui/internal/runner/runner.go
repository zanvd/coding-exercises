// Package runner runs an exercise's command, in a process group or in a Docker container, with a timeout, and passes
// its output on line by line.
package runner

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"
)

// Kind is the kind of run. Its value is exported to the command as EXERCISES_RUN_KIND.
type Kind string

// The kinds of run.
const (
	KindTests Kind = "tests"
	KindSuite Kind = "suite"
)

const runKindEnv = "EXERCISES_RUN_KIND"

// OutputLimit is the number of output bytes passed on. Output beyond it is dropped.
const OutputLimit = 1 << 20

// truncatedNote is the last line passed on when the output is over OutputLimit.
const truncatedNote = "[output truncated: over 1 MiB]"

// waitDelay bounds how long a run waits for its output to close after the command exited, in case a process that
// left the process group still holds it.
const waitDelay = 2 * time.Second

// afterFunc starts a timer and returns the channel it fires on, like time.After. Tests pass their own to control the
// timers of a run.
type afterFunc func(time.Duration) <-chan time.Time

// Command is a fully resolved command.
type Command struct {
	Kind Kind
	// Argv is the command and its arguments. Argv[0] is looked up on the run's PATH unless it contains a slash. With
	// Docker set, it's the command in the container instead, looked up there.
	Argv []string
	// Dir is the absolute working directory. With Docker set, it's where the docker client runs.
	Dir string
	// Env holds "KEY=value" entries added to the inherited environment, after EXERCISES_RUN_KIND. With Docker set,
	// they're the container's.
	Env []string
	// Path holds directories prepended to PATH. It's ignored with Docker set.
	Path []string
	// Timeout bounds the run. It must be positive.
	Timeout time.Duration
	// Docker, if set, runs the command in a container.
	Docker *Docker
}

// environ returns base with EXERCISES_RUN_KIND, c.Env and c.Path applied. Later entries override earlier ones, as with
// exec.Cmd.Env.
func (c Command) environ(base []string) []string {
	env := slices.Concat(base, []string{runKindEnv + "=" + string(c.Kind)}, c.Env)
	if len(c.Path) > 0 {
		dirs := slices.Clone(c.Path)
		if p := lookupEnv(env, "PATH"); p != "" {
			dirs = append(dirs, p)
		}
		env = append(env, "PATH="+strings.Join(dirs, string(os.PathListSeparator)))
	}
	return env
}

// Status is the outcome of a run.
type Status int

const (
	// StatusPass means the command exited with 0.
	StatusPass Status = iota
	// StatusFail means the command exited with a non-zero code.
	StatusFail
	// StatusTimeout means the command was killed for running longer than its timeout.
	StatusTimeout
	// StatusError means the command couldn't be started or run, such as a
	// missing program, or in Docker mode a missing client or a failed image build.
	StatusError
	// StatusCancelled means the run's context was cancelled before the command finished.
	StatusCancelled
)

// String returns the status in capitals, as shown to the user.
func (s Status) String() string {
	switch s {
	case StatusPass:
		return "PASS"
	case StatusFail:
		return "FAIL"
	case StatusTimeout:
		return "TIMEOUT"
	case StatusError:
		return "ERROR"
	case StatusCancelled:
		return "CANCELLED"
	default:
		return fmt.Sprintf("Status(%d)", int(s))
	}
}

// Result is what a run came to.
type Result struct {
	Status Status
	// ExitCode is the exit code for StatusFail, -1 if the command was killed by a signal.
	ExitCode int
	// Err is the reason for StatusError.
	Err error
}

// Run runs c in its own process group and waits for it. Its merged stdout and stderr is passed to onLine one line at a
// time, without the newline, up to OutputLimit bytes. onLine is called sequentially, from a goroutine other than the
// caller's, and never after Run returns. A slow onLine delays Run's return but loses no output; once ctx is cancelled,
// the lines not yet passed on are dropped.
//
// On timeout or when ctx is cancelled, the whole process group is killed. So are any processes left in the group once
// the command exits. The result is decided when the command exits, except that a cancelled ctx always gives
// StatusCancelled.
//
// With c.Docker set, the command runs in a container instead, as described at Docker.
func Run(ctx context.Context, c Command, onLine func(string)) Result {
	return runWith(ctx, c, onLine, time.After)
}

// runWith is Run with after starting the run's timers.
func runWith(ctx context.Context, c Command, onLine func(string), after afterFunc) Result {
	if len(c.Argv) == 0 {
		return Result{Status: StatusError, Err: errors.New("empty command")}
	}
	if c.Docker != nil {
		return runDocker(ctx, c, onLine, after)
	}
	env := c.environ(os.Environ())
	path, err := lookPath(c.Argv[0], lookupEnv(env, "PATH"))
	if err != nil {
		return Result{Status: StatusError, Err: err}
	}
	return process{path: path, argv: c.Argv, dir: c.Dir, env: env, timeout: c.Timeout, after: after}.run(ctx, onLine)
}

// process is a resolved command to run as Run describes.
type process struct {
	// path is the resolved executable, and argv the command with argv[0] as given.
	path string
	argv []string
	dir  string
	env  []string
	// stdin is the process's input. Without it, the input is empty.
	stdin []byte
	// timeout bounds the run. Zero means no timeout.
	timeout time.Duration
	// after starts the run's timers: first the timeout, then the wait for output.
	after afterFunc
}

func (p process) run(ctx context.Context, onLine func(string)) Result {
	// Run owns the pipe instead of leaving it to exec, whose Wait would also wait for every process holding the pipe,
	// and only then could the leftovers be killed.
	pr, pw, err := os.Pipe()
	if err != nil {
		return Result{Status: StatusError, Err: err}
	}
	defer pr.Close()

	cmd := exec.Command(p.path, p.argv[1:]...)
	cmd.Args[0] = p.argv[0]
	cmd.Dir = p.dir
	cmd.Env = p.env
	if p.stdin != nil {
		cmd.Stdin = bytes.NewReader(p.stdin)
	}
	// One pipe for both keeps the streams in the order they were written.
	cmd.Stdout = pw
	cmd.Stderr = pw
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

	if ctx.Err() != nil {
		_ = pw.Close()
		return Result{Status: StatusCancelled}
	}
	err = cmd.Start()
	_ = pw.Close()
	if err != nil {
		return Result{Status: StatusError, Err: err}
	}

	// The reader only queues lines, so a slow onLine holds up neither the command nor the drain below.
	q := &lineQueue{ready: make(chan struct{}, 1)}
	readDone := make(chan struct{})
	go func() {
		defer close(readDone)
		out := &lineWriter{limit: OutputLimit, onLine: q.push}
		_, _ = io.Copy(out, pr)
		out.flush()
		q.close()
	}()
	delivered := make(chan struct{})
	go func() {
		defer close(delivered)
		q.deliver(ctx, onLine)
	}()

	timedOut, err := wait(ctx, cmd, p.timeout, p.after)
	_ = killGroup(cmd.Process.Pid)

	select {
	case <-readDone:
	case <-p.after(waitDelay):
	case <-ctx.Done():
	}
	_ = pr.Close() // unblocks the reader if a process outside the group still holds the pipe
	<-readDone
	<-delivered

	switch {
	case ctx.Err() != nil:
		return Result{Status: StatusCancelled}
	case cmd.ProcessState == nil:
		return Result{Status: StatusError, Err: fmt.Errorf("wait for command: %w", err)}
	case cmd.ProcessState.Success():
		return Result{Status: StatusPass}
	case timedOut:
		return Result{Status: StatusTimeout}
	default:
		return Result{Status: StatusFail, ExitCode: cmd.ProcessState.ExitCode()}
	}
}

// wait waits for the started cmd to exit, killing its process group when ctx is done or a positive timeout passes. It
// reports whether the group was killed because of the timeout, and the error from cmd.Wait.
func wait(ctx context.Context, cmd *exec.Cmd, timeout time.Duration, after afterFunc) (timedOut bool, err error) {
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()

	var expired <-chan time.Time // nil, so never ready, without a timeout
	if timeout > 0 {
		expired = after(timeout)
	}
	select {
	case err = <-done:
		return false, err
	case <-expired:
		timedOut = true
	case <-ctx.Done():
	}
	_ = killGroup(cmd.Process.Pid)
	return timedOut, <-done
}

// lookupEnv returns the last value of key in env.
func lookupEnv(env []string, key string) string {
	for _, kv := range slices.Backward(env) {
		if k, v, ok := strings.Cut(kv, "="); ok && k == key {
			return v
		}
	}
	return ""
}

// lookPath resolves file against path like exec.LookPath does against the process PATH. A file containing a slash is
// returned as is. Relative directories in path are skipped, since they would resolve against the run directory.
func lookPath(file, path string) (string, error) {
	if strings.Contains(file, "/") {
		return file, nil
	}
	for _, dir := range filepath.SplitList(path) {
		if !filepath.IsAbs(dir) {
			continue
		}
		p := filepath.Join(dir, file)
		if fi, err := os.Stat(p); err == nil && !fi.IsDir() && fi.Mode()&0o111 != 0 {
			return p, nil
		}
	}
	return "", fmt.Errorf("command %q not found on PATH: %w", file, exec.ErrNotFound)
}

// killGroup kills the process group led by pid.
func killGroup(pid int) error {
	err := syscall.Kill(-pid, syscall.SIGKILL)
	if errors.Is(err, syscall.ESRCH) {
		return os.ErrProcessDone
	}
	return err
}

// lineWriter splits what is written to it into lines and passes them on until limit bytes, newlines included, have
// been passed. Only whole lines are passed on. Once a line doesn't fit, it passes truncatedNote and drops the rest.
type lineWriter struct {
	limit     int
	onLine    func(string)
	written   int
	buf       []byte
	truncated bool
}

// Write never fails, so the command never blocks or gets SIGPIPE once the output is truncated.
func (w *lineWriter) Write(p []byte) (int, error) {
	if w.truncated {
		return len(p), nil
	}
	// The bytes buffered before this write hold no newline, so only the new ones are searched.
	from := len(w.buf)
	w.buf = append(w.buf, p...)
	for {
		i := bytes.IndexByte(w.buf[from:], '\n')
		if i < 0 {
			break
		}
		i += from
		from = 0
		if w.written+i+1 > w.limit {
			w.truncate()
			return len(p), nil
		}
		w.written += i + 1
		w.onLine(string(w.buf[:i]))
		w.buf = w.buf[i+1:]
	}
	if w.written+len(w.buf) > w.limit {
		w.truncate()
	}
	return len(p), nil
}

// flush passes on the last line if it has no newline.
func (w *lineWriter) flush() {
	if !w.truncated && len(w.buf) > 0 {
		w.onLine(string(w.buf))
		w.buf = nil
	}
}

func (w *lineWriter) truncate() {
	w.truncated = true
	w.buf = nil
	w.onLine(truncatedNote)
}

// lineQueue hands lines from the reader to the goroutine calling onLine. It holds at most OutputLimit bytes of lines,
// since the lineWriter in front of it stops there.
type lineQueue struct {
	mu     sync.Mutex
	lines  []string
	closed bool
	// ready has a value once lines or closed changed since the last take.
	ready chan struct{}
}

func (q *lineQueue) push(line string) {
	q.mu.Lock()
	q.lines = append(q.lines, line)
	q.mu.Unlock()
	q.signal()
}

// close marks that no more lines will be pushed.
func (q *lineQueue) close() {
	q.mu.Lock()
	q.closed = true
	q.mu.Unlock()
	q.signal()
}

func (q *lineQueue) signal() {
	select {
	case q.ready <- struct{}{}:
	default:
	}
}

// deliver passes the queued lines to onLine until the queue is closed and empty, or ctx is done.
func (q *lineQueue) deliver(ctx context.Context, onLine func(string)) {
	for {
		select {
		case <-q.ready:
		case <-ctx.Done():
			return
		}
		q.mu.Lock()
		lines, closed := q.lines, q.closed
		q.lines = nil
		q.mu.Unlock()
		for _, line := range lines {
			if ctx.Err() != nil {
				return
			}
			onLine(line)
		}
		if closed {
			return
		}
	}
}
