package ui

import (
	"context"
	"errors"
	"fmt"
	"slices"

	"exercise-tui/internal/catalog"
	"exercise-tui/internal/exercises"
	"exercise-tui/internal/progress"
	"exercise-tui/internal/runner"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

var cancelKey = key.NewBinding(key.WithKeys("esc"), key.WithHelp("esc", "cancel"))

// maxOutputBatch bounds the lines delivered to the screen in one message.
const maxOutputBatch = 1000

// runOutputMsg and runDoneMsg carry a run's output and result back to the screen that started it.
type (
	runOutputMsg struct {
		from  *runScreen
		lines []string
	}
	runDoneMsg struct {
		from *runScreen
		res  runner.Result
	}
)

type runState int

const (
	runRunning runState = iota
	runCancelling
	runDone
)

type runScreen struct {
	screenDefaults
	s         *session
	lang      exercises.Language
	ex        catalog.Exercise
	kind      runner.Kind
	state     runState
	spinner   spinner.Model
	vp        viewport.Model
	lines     []string
	res       runner.Result
	recordErr error
	cancel    context.CancelFunc
	output    chan string
	done      chan runner.Result
}

func newRunScreen(s *session, lang exercises.Language, ex catalog.Exercise, kind runner.Kind) *runScreen {
	vp := viewport.New()
	vp.SoftWrap = true
	return &runScreen{
		s: s, lang: lang, ex: ex, kind: kind,
		spinner: spinner.New(spinner.WithSpinner(spinner.Dot)),
		vp:      vp,
		cancel:  func() {},
	}
}

// init starts the run. The run's goroutine hands its lines to the update loop through output, and a cancelled run
// stops handing them over, so the goroutine never blocks on a screen that has gone.
func (r *runScreen) init() tea.Cmd {
	ctx, cancel := context.WithCancel(context.Background())
	r.cancel = cancel
	r.output = make(chan string, maxOutputBatch)
	r.done = make(chan runner.Result, 1)
	run := r.s.app.Run(r.ex, r.lang.Key, r.kind)
	go func() {
		res := run(ctx, func(line string) {
			select {
			case r.output <- line:
			case <-ctx.Done():
			}
		})
		close(r.output)
		r.done <- res
	}()
	return tea.Batch(r.spinner.Tick, r.next())
}

// next waits for the run's next lines, or for its result once the output is closed.
func (r *runScreen) next() tea.Cmd {
	output, done := r.output, r.done
	return func() tea.Msg {
		line, ok := <-output
		if !ok {
			return runDoneMsg{from: r, res: <-done}
		}
		lines := []string{line}
		for len(lines) < maxOutputBatch {
			select {
			case line, ok := <-output:
				if !ok {
					return runOutputMsg{from: r, lines: lines}
				}
				lines = append(lines, line)
			default:
				return runOutputMsg{from: r, lines: lines}
			}
		}
		return runOutputMsg{from: r, lines: lines}
	}
}

// close cancels the run, which then shows as cancelling until it stops, for example while the TUI quits.
func (r *runScreen) close() {
	if r.state == runRunning {
		r.state = runCancelling
	}
	r.cancel()
}

func (r *runScreen) busy() bool { return r.state != runDone }

// capturesKeys keeps q and ? from doing anything while the run is going: only esc, scrolling and ctrl+c work.
func (r *runScreen) capturesKeys() bool { return r.state != runDone }

func (r *runScreen) update(msg tea.Msg) tea.Cmd {
	switch msg := msg.(type) {
	case runOutputMsg:
		if msg.from != r {
			return nil
		}
		follow := r.vp.AtBottom()
		r.lines = append(r.lines, msg.lines...)
		// The viewport may rewrite the slice it is given (it splits entries that contain newlines), so it gets a copy.
		r.vp.SetContentLines(slices.Clone(r.lines))
		if follow {
			r.vp.GotoBottom()
		}
		return r.next()
	case runDoneMsg:
		if msg.from == r {
			r.finish(msg.res)
		}
	case spinner.TickMsg:
		if r.state != runDone && len(r.lines) == 0 {
			var cmd tea.Cmd
			r.spinner, cmd = r.spinner.Update(msg)
			return cmd
		}
	case tea.KeyPressMsg:
		if key.Matches(msg, keys.Back) {
			switch r.state {
			case runRunning:
				r.state = runCancelling
				r.cancel()
			case runDone:
				return r.s.back()
			default:
				return nil
			}
		}
		var cmd tea.Cmd
		r.vp, cmd = r.vp.Update(msg)
		return cmd
	}
	return nil
}

// finish records the result in progress. Only a pass, a fail and a timeout change it.
func (r *runScreen) finish(res runner.Result) {
	r.state, r.res = runDone, res
	r.cancel()
	// A read-only progress file isn't recorded as an error: the banner says why.
	if err := r.s.app.RecordRun(r.ex, r.lang.Key, r.kind, res); !errors.Is(err, progress.ErrReadOnly) {
		r.recordErr = err
	}
}

func (r *runScreen) title() string {
	if r.kind == runner.KindSuite {
		return "Run full suite"
	}
	return "Run tests"
}

func (r *runScreen) header() string {
	h := ""
	spin := ""
	if len(r.lines) == 0 {
		spin = r.spinner.View() + " "
	}
	switch r.state {
	case runRunning:
		if len(r.lines) == 0 {
			h = spin + "Running…"
		}
	case runCancelling:
		h = spin + "Cancelling…"
	case runDone:
		h = r.banner()
		if r.recordErr != nil {
			h += "\n" + errorText(r.recordErr)
		}
	}
	return h
}

func (r *runScreen) banner() string {
	var st lipgloss.Style
	text := r.res.Status.String()
	switch r.res.Status {
	case runner.StatusPass:
		st = styles.bannerPass
	case runner.StatusFail:
		st = styles.bannerFail
		if r.res.ExitCode > 0 {
			text += fmt.Sprintf(" (exit code %d)", r.res.ExitCode)
		}
	case runner.StatusTimeout:
		st = styles.bannerFail
		text += fmt.Sprintf(" after %s", r.s.app.Timeout())
	case runner.StatusError:
		st = styles.bannerWarn
	default:
		st = styles.bannerOther
	}
	b := st.Render(text)
	if r.res.Status == runner.StatusError && r.res.Err != nil {
		b += " " + errorText(r.res.Err)
	}
	return b
}

// resize keeps followed output at its last line, since the header's height changes with the run's state and the
// viewport doesn't adjust its offset to a new height.
func (r *runScreen) resize(width, height int) {
	follow := r.vp.AtBottom()
	r.vp.SetWidth(width)
	r.vp.SetHeight(bodyHeight(height, r.header()))
	if follow {
		r.vp.GotoBottom()
	}
}

func (r *runScreen) crumb() string { return r.title() }

func (r *runScreen) view() string {
	return above(r.header(), r.vp.View())
}

func (r *runScreen) ShortHelp() []key.Binding {
	switch r.state {
	case runRunning:
		return append([]key.Binding{cancelKey}, scrollKeys...)
	case runCancelling:
		return scrollKeys
	}
	return append(scrollKeys, keys.Back)
}

func (r *runScreen) FullHelp() [][]key.Binding { return [][]key.Binding{r.ShortHelp()} }
