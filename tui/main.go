// Command exercises is the TUI for the coding exercises. With --check it validates the exercises instead.
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	"exercise-tui/internal/exercises"
	"exercise-tui/internal/runner"
	"exercise-tui/internal/ui"
	"exercise-tui/internal/update"

	tea "charm.land/bubbletea/v2"
)

// version is set with -ldflags "-X main.version=...".
var version = "dev"

func main() {
	cwd, err := os.Getwd()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	os.Exit(run(os.Args[1:], cwd, os.Stdout, os.Stderr))
}

// run executes the tool started in cwd and returns the exit code.
func run(args []string, cwd string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("exercises", flag.ContinueOnError)
	fs.SetOutput(stderr)
	check := fs.Bool("check", false, "scan the exercises for problems and exit non-zero if there are errors")
	showVersion := fs.Bool("version", false, "print the version and exit")
	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0
		}
		return 2
	}

	if *showVersion {
		fmt.Fprintln(stdout, version)
		return 0
	}

	app, err := exercises.Open(cwd)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}

	if *check {
		return runCheck(app, stdout)
	}

	// Best effort: the next start tries again, and there's nowhere to show an error before the TUI takes over the screen.
	_ = runner.CleanStale(app.Root())

	if _, err := tea.NewProgram(ui.New(app, version, &update.Client{})).Run(); err != nil {
		fmt.Fprintln(stderr, err)
		return 1
	}
	return 0
}

// runCheck prints the findings to stdout, errors first, each prefixed with its level. It fails only if there are
// errors.
func runCheck(app *exercises.App, stdout io.Writer) int {
	errs, warns := app.Findings()
	for _, e := range errs {
		fmt.Fprintln(stdout, "error: "+e)
	}
	for _, w := range warns {
		fmt.Fprintln(stdout, "warning: "+w)
	}
	if len(errs) > 0 {
		return 1
	}
	return 0
}
