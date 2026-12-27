package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

// typeText sends each character the way a terminal does: Bubble Tea reports a
// typed space as KeySpace, not as KeyRunes.
func typeText(m Model, text string) Model {
	for _, r := range text {
		msg := tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}}
		if r == ' ' {
			msg.Type = tea.KeySpace
		}
		next, _ := m.Update(msg)
		m = next.(Model)
	}
	return m
}

func TestSpaceCanBeTyped(t *testing.T) {
	t.Run("command", func(t *testing.T) {
		m := testModel()
		m.focusArea = focusCommand
		if got := typeText(m, "start web").cmdInput; got != "start web" {
			t.Errorf("command = %q", got)
		}
	})
	t.Run("search", func(t *testing.T) {
		m := testModel()
		m.searchMode = newSearchMode()
		if got := typeText(m, "GET /api").searchMode.pattern; got != "GET /api" {
			t.Errorf("search = %q", got)
		}
	})
	t.Run("filter", func(t *testing.T) {
		m := testModel()
		m.filterMode = newFilterMode()
		if got := typeText(m, "GET /api").filterMode.pattern; got != "GET /api" {
			t.Errorf("filter = %q", got)
		}
	})
}
