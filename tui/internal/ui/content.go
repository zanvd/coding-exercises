package ui

import (
	"strings"

	"charm.land/bubbles/v2/key"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"charm.land/glamour/v2"
	"charm.land/lipgloss/v2"
	"github.com/alecthomas/chroma/v2/formatters"
	"github.com/alecthomas/chroma/v2/lexers"
	chromastyles "github.com/alecthomas/chroma/v2/styles"
	"github.com/charmbracelet/x/ansi"
)

var scrollKeys = []key.Binding{
	key.NewBinding(key.WithKeys("up", "down"), key.WithHelp("↑/↓", "scroll")),
	key.NewBinding(key.WithKeys("pgup", "pgdown"), key.WithHelp("pgup/pgdn", "page")),
}

type pager struct {
	vp viewport.Model
	// render renders the content for a width. It is called again when the width changes.
	render func(width int) string
	width  int
}

func newPager(render func(width int) string) pager {
	return pager{vp: viewport.New(), render: render}
}

func (p *pager) resize(width, height int) {
	p.vp.SetHeight(height)
	if width != p.width {
		p.width = width
		p.vp.SetWidth(width)
		p.refresh()
	}
}

func (p *pager) refresh() {
	p.vp.SetContent(p.render(p.width))
}

func (p *pager) update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	p.vp, cmd = p.vp.Update(msg)
	return cmd
}

type docScreen struct {
	screenDefaults
	s      *session
	title  string // the breadcrumb segment
	header string // pinned above the viewport, with a blank line after it; empty for none
	pager  pager
}

func newDocScreen(s *session, title, header string, render func(width int) string) *docScreen {
	return &docScreen{s: s, title: title, header: header, pager: newPager(render)}
}

func (d *docScreen) update(msg tea.Msg) tea.Cmd {
	if k, ok := msg.(tea.KeyPressMsg); ok && key.Matches(k, keys.Back) {
		return d.s.back()
	}
	return d.pager.update(msg)
}

func (d *docScreen) resize(width, height int) {
	d.pager.resize(width, bodyHeight(height, d.head()))
}

func (d *docScreen) crumb() string { return d.title }

func (d *docScreen) head() string {
	if d.header == "" {
		return ""
	}
	return styles.dim.Render(d.header)
}

func (d *docScreen) view() string { return above(d.head(), d.pager.vp.View()) }

func (d *docScreen) ShortHelp() []key.Binding { return append(scrollKeys, keys.Back) }

func (d *docScreen) FullHelp() [][]key.Binding { return [][]key.Binding{d.ShortHelp()} }

// above puts head over body with a blank line between them. An empty head leaves the body alone.
func above(head, body string) string {
	if head == "" {
		return body
	}
	return head + "\n\n" + body
}

// bodyHeight is the height left for a body below head, as laid out by above.
func bodyHeight(height int, head string) int {
	if head == "" {
		return height
	}
	return max(height-lipgloss.Height(head)-1, 0)
}

func markdown(md string, width int, dark bool) string {
	style := "light"
	if dark {
		style = "dark"
	}
	r, err := glamour.NewTermRenderer(glamour.WithStandardStyle(style), glamour.WithWordWrap(width))
	if err == nil {
		md, err = r.Render(md)
	}
	if err != nil {
		return errorText(err)
	}
	return trimBlankLines(md)
}

// trimBlankLines drops the blank lines around s, including the margin lines glamour pads its output with.
func trimBlankLines(s string) string {
	lines := strings.Split(s, "\n")
	blank := func(l string) bool { return strings.TrimSpace(ansi.Strip(l)) == "" }
	for len(lines) > 0 && blank(lines[0]) {
		lines = lines[1:]
	}
	for len(lines) > 0 && blank(lines[len(lines)-1]) {
		lines = lines[:len(lines)-1]
	}
	return strings.Join(lines, "\n")
}

// highlight renders the code in the file name with syntax highlighting, in the style for the background. The language
// is picked from the file name, with plain text as the fallback.
func highlight(name, code string, dark bool) string {
	lexer := lexers.Match(name)
	if lexer == nil {
		lexer = lexers.Fallback
	}
	style := chromastyles.Get("github")
	if dark {
		style = chromastyles.Get("monokai")
	}
	it, err := lexer.Tokenise(nil, code)
	if err != nil {
		return code
	}
	var b strings.Builder
	if err := formatters.TTY256.Format(&b, style, it); err != nil {
		return code
	}
	return b.String()
}

func errorText(err error) string {
	return styles.err.Render(err.Error())
}
