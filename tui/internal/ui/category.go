package ui

import (
	"fmt"

	"exercise-tui/internal/exercises"

	"charm.land/bubbles/v2/key"
	tea "charm.land/bubbletea/v2"
)

type categoryList struct {
	screenDefaults
	s     *session
	lang  exercises.Language
	items []menuItem
	menu  menu
}

func newCategoryList(s *session, lang exercises.Language) *categoryList {
	c := &categoryList{s: s, lang: lang}
	for _, cat := range s.app.Categories(lang.Key) {
		label := fmt.Sprintf("%s (%d)", cat.Name(), len(cat.Exercises()))
		c.items = append(c.items, menuItem{label, func() tea.Cmd { return s.push(newExerciseList(s, lang, cat)) }})
	}
	return c
}

func (c *categoryList) update(msg tea.Msg) tea.Cmd {
	k, ok := msg.(tea.KeyPressMsg)
	if !ok || c.menu.move(k, len(c.items)) {
		return nil
	}
	switch {
	case key.Matches(k, keys.Back):
		return c.s.back()
	case key.Matches(k, keys.Select):
		return c.items[c.menu.cursor].action()
	}
	return nil
}

func (c *categoryList) crumb() string { return c.lang.Name }

func (c *categoryList) view() string { return c.menu.view(c.items) }

func (c *categoryList) ShortHelp() []key.Binding { return []key.Binding{keys.Select, keys.Back} }

func (c *categoryList) FullHelp() [][]key.Binding { return [][]key.Binding{moveKeys, c.ShortHelp()} }
