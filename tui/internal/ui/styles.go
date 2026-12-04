package ui

import (
	"image/color"

	"charm.land/bubbles/v2/help"
	"charm.land/bubbles/v2/list"
	"charm.land/lipgloss/v2"
)

type appStyles struct {
	selected, dim, warning, success, err, help lipgloss.Style
	// border is the frame's border, crumb the current breadcrumb segment. The other segments are dim. The update notice
	// in the bottom right is warning, the version shown in its place dim.
	border, crumb lipgloss.Style
	// banner is the read-only banner, bannerWarn without the bold. The run banners add the background of an outcome.
	banner                                          lipgloss.Style
	bannerPass, bannerFail, bannerWarn, bannerOther lipgloss.Style
	// helpKeys colors the key help bar, list and item the exercise list.
	helpKeys help.Styles
	list     list.Styles
	item     list.DefaultItemStyles
}

// styles is replaced when the terminal's background color is known.
var styles = newStyles(true)

// newStyles builds the styles for a dark or light terminal background.
func newStyles(dark bool) appStyles {
	ld := lipgloss.LightDark(dark)
	accent := ld(lipgloss.Color("#047857"), lipgloss.Color("#34D399"))
	onAccent := ld(lipgloss.Color("#FFFFFF"), lipgloss.Color("#1A1A1A"))
	text := ld(lipgloss.Color("#1A1A1A"), lipgloss.Color("#E6E6E6"))
	subtle := ld(lipgloss.Color("#6B6B6B"), lipgloss.Color("#8A8A8A"))
	faint := ld(lipgloss.Color("#B0B0B0"), lipgloss.Color("#4A4A4A"))
	red := ld(lipgloss.Color("#C62828"), lipgloss.Color("#FF6B6B"))
	green := ld(lipgloss.Color("#2E7D32"), lipgloss.Color("#7CD992"))
	amber := ld(lipgloss.Color("#B45309"), lipgloss.Color("#FBBF24"))
	bannerBg := ld(lipgloss.Color("#FFF3C4"), lipgloss.Color("#4A3F00"))
	// Brighter than subtle on dark backgrounds so the help stays readable on lighter dark themes (e.g. #282828).
	helpDesc := ld(lipgloss.Color("#6B6B6B"), lipgloss.Color("#A0A0A0"))

	// Every banner is padded text. The outcome banners are bold on a colored background,
	// the warning banner on bannerBg.
	outcome := lipgloss.NewStyle().Foreground(onAccent).Bold(true).Padding(0, 1)
	warn := lipgloss.NewStyle().Foreground(text).Background(bannerBg).Padding(0, 1)

	return appStyles{
		selected: lipgloss.NewStyle().Foreground(accent).Bold(true),
		dim:      lipgloss.NewStyle().Foreground(subtle),
		warning:  lipgloss.NewStyle().Foreground(amber),
		err:      lipgloss.NewStyle().Foreground(red),
		success:  lipgloss.NewStyle().Foreground(green),
		help:     lipgloss.NewStyle().MarginTop(1),
		border:   lipgloss.NewStyle().Foreground(accent),
		crumb:    lipgloss.NewStyle().Foreground(accent).Bold(true),

		banner:      warn,
		bannerPass:  outcome.Background(green),
		bannerFail:  outcome.Background(red),
		bannerWarn:  warn.Bold(true),
		bannerOther: outcome.Background(subtle),

		helpKeys: helpStyles(text, helpDesc, faint),
		list:     listStyles(dark, accent, subtle, faint),
		item:     itemStyles(dark, accent, text, subtle),
	}
}

// listStyles recolors the Bubbles list defaults, which are purple and pink, from the app's palette.
func listStyles(dark bool, accent, subtle, faint color.Color) list.Styles {
	s := list.DefaultStyles(dark)
	prompt := lipgloss.NewStyle().Foreground(accent)
	s.Filter.Focused.Prompt, s.Filter.Blurred.Prompt = prompt, prompt
	s.Filter.Cursor.Color = accent
	s.Filter.Cursor.Blink = false
	s.StatusBar = s.StatusBar.Foreground(subtle)
	s.StatusEmpty = s.StatusEmpty.Foreground(subtle)
	s.StatusBarFilterCount = s.StatusBarFilterCount.Foreground(faint)
	s.NoItems = s.NoItems.Foreground(subtle)
	s.ActivePaginationDot = s.ActivePaginationDot.Foreground(subtle)
	s.InactivePaginationDot = s.InactivePaginationDot.Foreground(faint)
	s.DividerDot = s.DividerDot.Foreground(faint)
	return s
}

// itemStyles recolors the list items: the selected one in the accent, the others dimmed while a filter is typed.
func itemStyles(dark bool, accent, text, subtle color.Color) list.DefaultItemStyles {
	s := list.NewDefaultItemStyles(dark)
	s.NormalTitle = s.NormalTitle.Foreground(text)
	s.SelectedTitle = s.SelectedTitle.Foreground(accent).BorderForeground(accent)
	s.DimmedTitle = s.DimmedTitle.Foreground(subtle)
	return s
}

// helpStyles colors the key help from the app's palette. The Bubbles defaults are too faint to read, especially on a
// dark background.
func helpStyles(text, subtle, faint color.Color) help.Styles {
	key := lipgloss.NewStyle().Bold(true).Foreground(text)
	desc := lipgloss.NewStyle().Foreground(subtle)
	sep := lipgloss.NewStyle().Foreground(faint)
	return help.Styles{
		ShortKey:       key,
		ShortDesc:      desc,
		ShortSeparator: sep,
		Ellipsis:       sep,
		FullKey:        key,
		FullDesc:       desc,
		FullSeparator:  sep,
	}
}
