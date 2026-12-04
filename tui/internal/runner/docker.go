package runner

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// DockerRoot is where the repository root is mounted in the container. It is the root a Docker run expands {root} to.
const DockerRoot = "/work"

// containerTimeoutGrace is how much longer than the run's timeout the container's own timeout is. Acts as a backstop
// for when the TUI dies, since the run's timeout removes the container first.
const containerTimeoutGrace = 5 * time.Second

// removeTimeout bounds `docker rm -f`, so a hung daemon can't hold up the end of a run.
const removeTimeout = 10 * time.Second

// Docker holds the options of a command run in a container.
//
// The image is exercises-<language>:<sha8>, where <sha8> is the first 8 hex digits of the Dockerfile's SHA-256, so an
// edited Dockerfile gives a new image. A missing image is built first, with the build output passed to onLine and
// without a timeout. The container runs as the current user, with the repository root mounted at DockerRoot, and the
// command runs under `timeout -s KILL` for the run's timeout plus containerTimeoutGrace. On timeout and cancel, the
// container is removed, since killing the docker client doesn't stop it.
type Docker struct {
	// Language names the image and the container.
	Language string
	// Dockerfile is the absolute path of the image's Dockerfile. It's built without a context, so it can't copy files.
	Dockerfile string
	// Root is the absolute host directory mounted at DockerRoot.
	Root string
	// Workdir is the working directory in the container.
	Workdir string
}

// ErrNoDocker is what LookDocker returns when the docker client isn't on PATH.
var ErrNoDocker = errors.New("docker isn't on PATH")

// LookDocker returns the path of the docker client on PATH. Running in Docker needs it, so the callers that check
// whether it's available use this.
func LookDocker() (string, error) {
	path, err := lookPath("docker", os.Getenv("PATH"))
	if err != nil {
		return "", ErrNoDocker
	}
	return path, nil
}

func runDocker(ctx context.Context, c Command, onLine func(string), after afterFunc) Result {
	docker, err := LookDocker()
	if err != nil {
		return Result{Status: StatusError, Err: fmt.Errorf("docker mode is on, but %w", err)}
	}
	image, err := ensureImage(ctx, docker, *c.Docker, onLine, after)
	if ctx.Err() != nil {
		return Result{Status: StatusCancelled}
	}
	if err != nil {
		return Result{Status: StatusError, Err: err}
	}

	name := containerName(c.Docker.Language)
	res := process{path: docker, argv: runArgs(c, image, name), dir: c.Dir, env: os.Environ(), timeout: c.Timeout,
		after: after}.run(ctx, onLine)
	switch {
	case res.Status == StatusTimeout || res.Status == StatusCancelled:
		removeContainer(docker, name)
	case res.Status == StatusFail && res.ExitCode >= 125 && res.ExitCode <= 127:
		// docker run exits with 125 when the container can't be run, and docker run and timeout both exit with 126
		// and 127 when the command can't be invoked or found. Like a native command that can't be started, that's no
		// fail.
		res = Result{Status: StatusError, Err: fmt.Errorf("the command couldn't be run in the container (exit code %d)",
			res.ExitCode)}
	}
	return res
}

// ensureImage returns the image for d, building it first if it doesn't exist. It fails if the Dockerfile can't be
// read, the daemon isn't available, or the build fails.
func ensureImage(ctx context.Context, docker string, d Docker, onLine func(string), after afterFunc) (string, error) {
	dockerfile, err := os.ReadFile(d.Dockerfile)
	if err != nil {
		return "", fmt.Errorf("read Dockerfile: %w", err)
	}
	image := imageTag(d.Language, dockerfile)

	inspect := exec.CommandContext(ctx, docker, "image", "inspect", "--format", "{{.Id}}", image)
	// A child of the client, such as ssh for an ssh:// DOCKER_HOST, can hold the output open after a cancel kills it.
	inspect.WaitDelay = waitDelay
	out, err := inspect.CombinedOutput()
	if err == nil {
		return image, nil
	}
	if !bytes.Contains(out, []byte("No such image")) {
		msg := strings.TrimSpace(string(out))
		if msg == "" {
			msg = err.Error()
		}
		return "", fmt.Errorf("docker is not available: %s", msg)
	}

	onLine("Building the Docker image " + image)
	// The Dockerfile is passed on stdin, which is the same content as the tag is derived from.
	build := process{
		path:  docker,
		argv:  []string{"docker", "build", "-t", image, "-"},
		env:   os.Environ(),
		stdin: dockerfile,
		after: after,
	}
	if res := build.run(ctx, onLine); res.Status != StatusPass {
		if res.Err != nil {
			return "", fmt.Errorf("build Docker image %s: %w", image, res.Err)
		}
		return "", fmt.Errorf("docker image %s was not built", image)
	}
	return image, nil
}

// imageTag returns exercises-<language>:<sha8> for the Dockerfile content.
func imageTag(language string, dockerfile []byte) string {
	sum := sha256.Sum256(dockerfile)
	return "exercises-" + language + ":" + hex.EncodeToString(sum[:])[:8]
}

// containerName returns a container name that is unique to this run.
func containerName(language string) string {
	return fmt.Sprintf("exercises-%s-%d-%s", language, os.Getpid(), strings.ToLower(rand.Text()[:8]))
}

// runArgs returns the docker run command that runs c in a container named name from image.
func runArgs(c Command, image, name string) []string {
	argv := []string{
		// The image was just checked, so it's never pulled: if it's gone since, the run fails at once instead.
		"docker", "run", "--rm", "--pull=never", "--name", name,
		"--user", strconv.Itoa(os.Getuid()) + ":" + strconv.Itoa(os.Getgid()), "-e", "HOME=/tmp",
		"-e", runKindEnv + "=" + string(c.Kind),
	}
	for _, kv := range c.Env {
		argv = append(argv, "-e", kv)
	}
	argv = append(argv,
		"-v", c.Docker.Root+":"+DockerRoot, "-w", c.Docker.Workdir,
		image,
		"timeout", "-s", "KILL", strconv.FormatFloat((c.Timeout+containerTimeoutGrace).Seconds(), 'f', -1, 64)+"s",
	)
	return append(argv, c.Argv...)
}

// removeContainer force-removes the container name, which also stops it. Errors are ignored: the container may not
// have been created yet, or have been removed already. A client killed while the daemon is still creating the
// container can leave it behind, created but never started.
func removeContainer(docker, name string) {
	ctx, cancel := context.WithTimeout(context.Background(), removeTimeout)
	defer cancel()
	_ = exec.CommandContext(ctx, docker, "rm", "-f", name).Run()
}
