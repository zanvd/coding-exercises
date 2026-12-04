package runner

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
)

// testDockerfile's image is exercises-python:bb57c7da.
const testDockerfile = "FROM scratch\n"

func TestRunArgs(t *testing.T) {
	t.Parallel()
	c := Command{
		Kind:    KindSuite,
		Argv:    []string{"pytest", "-o", "addopts=", "."},
		Dir:     "/repo/.tmp/a01-python-1",
		Env:     []string{"A=/work/x", "B=y"},
		Path:    []string{"/repo/.venv/bin"},
		Timeout: 1500 * time.Millisecond,
		Docker:  &Docker{Language: "python", Root: "/repo", Workdir: "/work/.tmp/a01-python-1"},
	}
	user := strconv.Itoa(os.Getuid()) + ":" + strconv.Itoa(os.Getgid())
	want := []string{
		"docker", "run", "--rm", "--pull=never", "--name", "the-name",
		"--user", user, "-e", "HOME=/tmp",
		"-e", "EXERCISES_RUN_KIND=suite", "-e", "A=/work/x", "-e", "B=y",
		"-v", "/repo:/work", "-w", "/work/.tmp/a01-python-1",
		"exercises-python:abcd1234",
		"timeout", "-s", "KILL", "6.5s",
		"pytest", "-o", "addopts=", ".",
	}
	if diff := cmp.Diff(want, runArgs(c, "exercises-python:abcd1234", "the-name")); diff != "" {
		t.Errorf("mismatch (-want, +got):\n%s", diff)
	}
}

func TestImageTag(t *testing.T) {
	t.Parallel()
	if got, want := imageTag("python", []byte(testDockerfile)), "exercises-python:bb57c7da"; got != want {
		t.Errorf("imageTag = %q, want %q", got, want)
	}
}

func TestContainerName(t *testing.T) {
	t.Parallel()
	re := regexp.MustCompile(`^exercises-python-` + strconv.Itoa(os.Getpid()) + `-[a-z0-9]{8}$`)
	a, b := containerName("python"), containerName("python")
	if !re.MatchString(a) {
		t.Errorf("containerName = %q, want a match for %s", a, re)
	}
	if a == b {
		t.Errorf("containerName returned %q twice", a)
	}
}

// fakeDocker is a docker command on PATH that logs its invocations, one line of arguments each.
type fakeDocker struct {
	dir string
}

// The default behaviors of fakeDocker's subcommands.
const (
	inspectMissing = `echo "Error response from daemon: No such image: $5" >&2; exit 1`
	inspectPresent = `exit 0`
	buildOK        = `echo built`
	runOK          = `echo in container`
)

// newFakeDocker puts a fake docker command first on PATH. The scripts are the behaviors of `docker image inspect`,
// `docker build`, which also saves its stdin to the file dockerfile, and `docker run`. `docker rm` does nothing.
func newFakeDocker(t *testing.T, inspect, build, run string) *fakeDocker {
	t.Helper()
	f := &fakeDocker{dir: t.TempDir()}
	writeScript(t, f.dir, "docker", `echo "$*" >> "`+f.dir+`/log"
case "$1" in
image) `+inspect+` ;;
build) cat > "`+f.dir+`/dockerfile"; `+build+` ;;
run) `+run+` ;;
esac
`)
	t.Setenv("PATH", f.dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	return f
}

// calls returns the subcommands docker was called with, in order.
func (f *fakeDocker) calls(t *testing.T) []string {
	t.Helper()
	var calls []string
	for _, line := range f.log(t) {
		calls = append(calls, strings.Fields(line)[0])
	}
	return calls
}

func (f *fakeDocker) log(t *testing.T) []string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(f.dir, "log"))
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSuffix(string(data), "\n"), "\n")
}

// dockerCommand returns a command for a container run whose Dockerfile is testDockerfile.
func dockerCommand(t *testing.T) Command {
	t.Helper()
	dir := t.TempDir()
	dockerfile := filepath.Join(dir, "python.Dockerfile")
	if err := os.WriteFile(dockerfile, []byte(testDockerfile), 0o644); err != nil {
		t.Fatal(err)
	}
	return Command{
		Kind:    KindTests,
		Argv:    []string{"pytest", "test_a01.py"},
		Dir:     dir,
		Timeout: 10 * time.Second,
		Docker:  &Docker{Language: "python", Dockerfile: dockerfile, Root: dir, Workdir: DockerRoot},
	}
}

func TestRun_Docker_BuildsMissingImage(t *testing.T) {
	f := newFakeDocker(t, inspectMissing, buildOK, runOK)

	res, lines := run(t.Context(), dockerCommand(t))
	if res.Status != StatusPass {
		t.Fatalf("got %+v, want PASS", res)
	}
	want := []string{"Building the Docker image exercises-python:bb57c7da", "built", "in container"}
	if diff := cmp.Diff(want, lines); diff != "" {
		t.Errorf("output mismatch (-want, +got):\n%s", diff)
	}
	log := f.log(t)
	if got, want := log[1], "build -t exercises-python:bb57c7da -"; got != want {
		t.Errorf("build call = %q, want %q", got, want)
	}
	if data, err := os.ReadFile(filepath.Join(f.dir, "dockerfile")); err != nil || string(data) != testDockerfile {
		t.Errorf("build stdin = %q, %v, want the Dockerfile", data, err)
	}
	if diff := cmp.Diff([]string{"image", "build", "run"}, f.calls(t)); diff != "" {
		t.Errorf("calls mismatch (-want, +got):\n%s", diff)
	}
}

func TestRun_Docker_UsesExistingImage(t *testing.T) {
	f := newFakeDocker(t, inspectPresent, buildOK, runOK)

	res, lines := run(t.Context(), dockerCommand(t))
	if res.Status != StatusPass {
		t.Fatalf("got %+v, want PASS", res)
	}
	if diff := cmp.Diff([]string{"in container"}, lines); diff != "" {
		t.Errorf("output mismatch (-want, +got):\n%s", diff)
	}
	if diff := cmp.Diff([]string{"image", "run"}, f.calls(t)); diff != "" {
		t.Errorf("calls mismatch (-want, +got):\n%s", diff)
	}
}

func TestRun_Docker_BuildFails(t *testing.T) {
	f := newFakeDocker(t, inspectMissing, `echo "no such base image"; exit 1`, runOK)

	res, lines := run(t.Context(), dockerCommand(t))
	if res.Status != StatusError || !strings.Contains(res.Err.Error(), "was not built") {
		t.Fatalf("got %+v, want ERROR for the build", res)
	}
	if !slices.Contains(lines, "no such base image") {
		t.Errorf("output %q is missing the build output", lines)
	}
	if diff := cmp.Diff([]string{"image", "build"}, f.calls(t)); diff != "" {
		t.Errorf("calls mismatch (-want, +got):\n%s", diff)
	}
}

func TestRun_Docker_CancelBuild(t *testing.T) {
	f := newFakeDocker(t, inspectMissing, `echo building; exec sleep 10`, runOK)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	res := Run(ctx, dockerCommand(t), func(l string) {
		if l == "building" {
			cancel()
		}
	})
	if res.Status != StatusCancelled {
		t.Fatalf("got %+v, want CANCELLED", res)
	}
	if diff := cmp.Diff([]string{"image", "build"}, f.calls(t)); diff != "" {
		t.Errorf("calls mismatch (-want, +got):\n%s", diff)
	}
}

func TestRun_Docker_DaemonUnavailable(t *testing.T) {
	f := newFakeDocker(t, `echo "Cannot connect to the Docker daemon" >&2; exit 1`, buildOK, runOK)

	res, _ := run(t.Context(), dockerCommand(t))
	want := "docker is not available: Cannot connect to the Docker daemon"
	if res.Status != StatusError || res.Err.Error() != want {
		t.Fatalf("got %+v, want ERROR %q", res, want)
	}
	if diff := cmp.Diff([]string{"image"}, f.calls(t)); diff != "" {
		t.Errorf("calls mismatch (-want, +got):\n%s", diff)
	}
}

func TestLookDocker(t *testing.T) {
	f := newFakeDocker(t, inspectPresent, buildOK, runOK)
	if got, err := LookDocker(); err != nil || got != filepath.Join(f.dir, "docker") {
		t.Errorf("LookDocker() = %q, %v, want the fake docker", got, err)
	}

	t.Setenv("PATH", t.TempDir())
	if _, err := LookDocker(); !errors.Is(err, ErrNoDocker) {
		t.Errorf("err = %v, want ErrNoDocker", err)
	}
}

func TestRun_Docker_NotInstalled(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	res, _ := run(t.Context(), dockerCommand(t))
	if res.Status != StatusError || !errors.Is(res.Err, ErrNoDocker) {
		t.Fatalf("got %+v, want ERROR for a missing docker", res)
	}
}

func TestRun_Docker_MissingDockerfile(t *testing.T) {
	newFakeDocker(t, inspectPresent, buildOK, runOK)
	c := dockerCommand(t)
	c.Docker.Dockerfile = filepath.Join(t.TempDir(), "missing.Dockerfile")

	res, _ := run(t.Context(), c)
	if res.Status != StatusError || !errors.Is(res.Err, os.ErrNotExist) {
		t.Fatalf("got %+v, want ERROR for the missing Dockerfile", res)
	}
}

func TestRun_Docker_ExitCodes(t *testing.T) {
	tests := []struct {
		code int
		want Status
	}{
		{0, StatusPass},
		{1, StatusFail},
		{124, StatusFail},
		{125, StatusError},
		{126, StatusError},
		{127, StatusError},
		{137, StatusFail},
	}
	for _, tt := range tests {
		t.Run(strconv.Itoa(tt.code), func(t *testing.T) {
			newFakeDocker(t, inspectPresent, buildOK, "exit "+strconv.Itoa(tt.code))

			res, _ := run(t.Context(), dockerCommand(t))
			if res.Status != tt.want {
				t.Errorf("got %+v, want %v", res, tt.want)
			}
		})
	}
}

// TestRun_Docker_RemovesContainer checks that a container whose client was killed is removed by name.
func TestRun_Docker_RemovesContainer(t *testing.T) {
	tests := []struct {
		name    string
		timeout bool // the run times out instead of being cancelled
		want    Status
	}{
		{name: "timeout", timeout: true, want: StatusTimeout},
		{name: "cancel", want: StatusCancelled},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := newFakeDocker(t, inspectPresent, buildOK, `echo started; exec sleep 10`)
			// The image exists, so docker run is the only run.
			tm := fakeTimers()

			ctx, cancel := context.WithCancel(guard(t))
			defer cancel()
			// Once the container has started, so docker run is in the log.
			res := tm.run(ctx, dockerCommand(t), func(l string) {
				switch {
				case l != "started":
				case tt.timeout:
					close(tm.timeout)
				default:
					cancel()
				}
			})
			if res.Status != tt.want {
				t.Fatalf("got %+v, want %v", res, tt.want)
			}

			log := f.log(t)
			if diff := cmp.Diff([]string{"image", "run", "rm"}, f.calls(t)); diff != "" {
				t.Fatalf("calls mismatch (-want, +got):\n%s", diff)
			}
			name := regexp.MustCompile(`--name (\S+)`).FindStringSubmatch(log[1])
			if name == nil {
				t.Fatalf("run call %q has no --name", log[1])
			}
			if got, want := log[2], "rm -f "+name[1]; got != want {
				t.Errorf("rm call = %q, want %q", got, want)
			}
		})
	}
}

func TestRun_Docker_KeepsContainerOnExit(t *testing.T) {
	f := newFakeDocker(t, inspectPresent, buildOK, `exit 1`)

	if res, _ := run(t.Context(), dockerCommand(t)); res.Status != StatusFail {
		t.Fatalf("got %+v, want FAIL", res)
	}
	if diff := cmp.Diff([]string{"image", "run"}, f.calls(t)); diff != "" {
		t.Errorf("calls mismatch (-want, +got):\n%s", diff)
	}
}
