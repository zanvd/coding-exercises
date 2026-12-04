package ui

import (
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"
)

// crumbs returns the breadcrumb in m's top border.
func crumbs(m *Model) string {
	top, _, _ := strings.Cut(view(m), "\n")
	return strings.Trim(top, "╭─╮ ")
}

// slot returns the text in the bottom right of m's border.
func slot(m *Model) string {
	v := view(m)
	return strings.Trim(v[strings.LastIndex(v, "\n")+1:], "╰─╯ ")
}

func TestBreadcrumb_Screens(t *testing.T) {
	t.Parallel()
	m := newModel(t, openApp(t, newRepo(t, nil)), "v1.0.0", &fakeUpdater{rel: release})
	steps := []struct {
		keys []string
		want string
	}{
		{want: "Menu"},
		{keys: []string{"s"}, want: "Menu > Settings"},
		{keys: []string{"esc", "down", "down", "enter"}, want: "Menu > About"},
		{keys: []string{"esc", "down", "enter"}, want: "Menu > Update"},
		{keys: []string{"esc", "up", "up", "up", "enter"}, want: "Menu > Go"},
		{keys: []string{"enter"}, want: "Menu > Go > Algorithms"},
	}
	for _, st := range steps {
		sendKeys(m, st.keys...)
		if got := crumbs(m); got != st.want {
			t.Errorf("after %q: breadcrumb %q, want %q", st.keys, got, st.want)
		}
	}

	m = openExercise(t, map[string]string{"tui/config.yaml": runConfig("true", "true")})
	const ex = "Menu > Python > Algorithms > 1. One"
	if got := crumbs(m); got != ex {
		t.Errorf("exercise screen: breadcrumb %q, want %q", got, ex)
	}
	m.s.top().(*exerciseMenu).revealed = true // no confirmation for Solution and Explanation
	items := []struct {
		item string
		want string
	}{
		{"Task", "Task"},
		{"Hints", "Hints"},
		{"Run tests", "Run tests"},
		{"Run full suite", "Run full suite"},
		{"Solution", "Solution"},
		{"Explanation", "Explanation"},
	}
	for _, it := range items {
		choose(m, it.item)
		if got, want := crumbs(m), ex+" > "+it.want; got != want {
			t.Errorf("breadcrumb %q, want %q", got, want)
		}
		sendKeys(m, "esc")
	}
}

func TestBreadcrumb_Truncation(t *testing.T) {
	t.Parallel()
	segs := []string{"Menu", "Go", "Algorithms", "1. Clean palindrome", "Hints"}
	tests := []struct {
		segs  []string
		width int
		want  string
	}{
		{segs, 52, "Menu > Go > Algorithms > 1. Clean palindrome > Hints"},
		{segs, 51, "… > Go > Algorithms > 1. Clean palindrome > Hints"},
		{segs, 40, "… > 1. Clean palindrome > Hints"},
		{segs, 9, "… > Hints"},
		{segs, 8, "… > Hin…"},
		{segs, 6, "… > H…"},
		{segs, 5, "Hints"}, // … > … would show nothing of the segment
		{segs, 4, "Hin…"},
		{segs, 1, "…"},
		{segs, 0, ""},
		{[]string{"Menu"}, 4, "Menu"},
		{[]string{"Menu"}, 3, "Me…"},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.width, tt.segs), func(t *testing.T) {
			got := breadcrumb(tt.segs, tt.width)
			if plain := ansi.Strip(got); plain != tt.want {
				t.Errorf("got %q, want %q", plain, tt.want)
			}
			if w := ansi.StringWidth(got); w > tt.width {
				t.Errorf("%d wide, more than %d", w, tt.width)
			}
		})
	}

	// The ancestors and separators are dim, the last segment highlighted.
	want := styles.dim.Render("… > 1. Clean palindrome > ") + styles.crumb.Render("Hints")
	if got := breadcrumb(segs, 40); got != want {
		t.Errorf("styled breadcrumb %q, want %q", got, want)
	}
}

func TestBreadcrumb_TruncatedInFrame(t *testing.T) {
	t.Parallel()
	m := openExercise(t, map[string]string{"tui/config.yaml": runConfig("true", "true")})
	choose(m, "Hints")
	for _, tt := range []struct {
		width int
		want  string
	}{
		{100, "Menu > Python > Algorithms > 1. One > Hints"},
		{40, "… > Algorithms > 1. One > Hints"},
		{14, "… > Hin…"},
	} {
		send(m, tea.WindowSizeMsg{Width: tt.width, Height: 20})
		if got := crumbs(m); got != tt.want {
			t.Errorf("%d wide: breadcrumb %q, want %q", tt.width, got, tt.want)
		}
	}
}

func TestFrame_Sizes(t *testing.T) {
	t.Parallel()
	tests := []struct {
		width, height int
		// full is set for sizes with room for everything: the breadcrumb, the help bar and the version.
		full bool
	}{
		{120, 40, true},
		{121, 41, true}, // odd margins
		{100, 30, true},
		{60, 20, true},
		{10, 4, false},
		{3, 2, false},
		{1, 1, false},
		{0, 0, false},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%dx%d", tt.width, tt.height), func(t *testing.T) {
			m := newModel(t, openApp(t, newRepo(t, nil)), "v1.0.0", &fakeUpdater{})
			send(m, tea.WindowSizeMsg{Width: tt.width, Height: tt.height})
			out := m.View().Content
			if tt.width == 0 || tt.height == 0 {
				if out != "" {
					t.Errorf("got %q for an empty terminal", out)
				}
				return
			}

			lines := strings.Split(out, "\n")
			if len(lines) != tt.height {
				t.Fatalf("got %d lines, want %d", len(lines), tt.height)
			}
			for i, l := range lines {
				if w := ansi.StringWidth(l); w != tt.width {
					t.Errorf("line %d is %d wide, want %d: %q", i, w, tt.width, ansi.Strip(l))
				}
			}
			if !tt.full {
				return
			}

			// The box: max 100×30, centered.
			bw, bh := min(tt.width, maxWidth), min(tt.height, maxHeight)
			var rows [][]rune
			for _, l := range lines {
				rows = append(rows, []rune(ansi.Strip(l)))
			}
			x, y := -1, -1
			for i, l := range lines {
				l = ansi.Strip(l)
				if j := strings.Index(l, "╭"); j >= 0 {
					x, y = utf8.RuneCountInString(l[:j]), i
					break
				}
			}
			if d := (tt.width - bw - x) - x; d < 0 || d > 1 {
				t.Errorf("box at column %d of %d, %d wide: not centered", x, tt.width, bw)
			}
			if d := (tt.height - bh - y) - y; d < 0 || d > 1 {
				t.Errorf("box at row %d of %d, %d high: not centered", y, tt.height, bh)
			}

			box := make([]string, bh)
			for i := range bh {
				box[i] = string(rows[y+i][x : x+bw])
			}
			if !strings.HasPrefix(box[0], "╭─ Menu ─") || !strings.HasSuffix(box[0], "─╮") {
				t.Errorf("top border %q", box[0])
			}
			for _, l := range box[1 : bh-1] {
				if !strings.HasPrefix(l, "│ ") || !strings.HasSuffix(l, " │") {
					t.Errorf("side borders missing in %q", l)
				}
			}
			if !strings.Contains(box[bh-2], "q quit") {
				t.Errorf("help bar isn't on the last row inside the border: %q", box[bh-2])
			}
			if strings.TrimSpace(strings.Trim(box[bh-3], "│")) != "" {
				t.Errorf("no blank line above the help bar: %q", box[bh-3])
			}
			if !strings.HasPrefix(box[bh-1], "╰─") || !strings.HasSuffix(box[bh-1], "─ v1.0.0 ─╯") {
				t.Errorf("bottom border %q", box[bh-1])
			}
		})
	}
}

func TestFrame_Slot(t *testing.T) {
	t.Parallel()
	m := newModel(t, openApp(t, newRepo(t, nil)), "v1.0.0", &fakeUpdater{rel: release})
	if got := slot(m); got != "v1.0.0" {
		t.Errorf("before the check: %q, want the version", got)
	}
	if !strings.Contains(m.View().Content, styles.dim.Render("v1.0.0")) {
		t.Error("the version isn't dim")
	}
	send(m, run(m.Init())...)
	if got := slot(m); got != "Update v1.1.0 available" {
		t.Errorf("after finding an update: %q, want the notice", got)
	}
	if !strings.Contains(m.View().Content, styles.warning.Render("Update v1.1.0 available")) {
		t.Error("the notice isn't in the warning color")
	}
	if !strings.Contains(m.View().Content, styles.border.Render("│")) {
		t.Error("the border isn't in the accent color")
	}

	// The notice is on every screen.
	sendKeys(m, "enter", "enter")
	if got := slot(m); got != "Update v1.1.0 available" {
		t.Errorf("on %T: %q, want the notice", m.s.top(), got)
	}

	// The bottom border is too narrow for the notice, but not for the version.
	send(m, tea.WindowSizeMsg{Width: 20, Height: 10})
	if got := slot(m); got != "" {
		t.Errorf("20 wide: %q, want nothing", got)
	}
	m.s.latest = ""
	if got := slot(m); got != "v1.0.0" {
		t.Errorf("20 wide: %q, want the version", got)
	}
}
