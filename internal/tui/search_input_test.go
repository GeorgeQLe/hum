package tui

import (
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestSearchTextAndNavigation(t *testing.T) {
	m := testModel()
	m.searchMode = newSearchMode()
	m.procManager.GetLogBuffer(m.getSelectedBufName()).Append("Nginx and nginx", false)
	send := func(msg tea.KeyMsg) {
		next, _ := m.Update(msg)
		m = next.(Model)
	}
	for _, r := range "Nginx" {
		send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	if got := m.searchMode.pattern; got != "Nginx" {
		t.Fatalf("search text = %q", got)
	}
	for _, step := range []struct {
		key   tea.KeyType
		index int
	}{{tea.KeyCtrlN, 1}, {tea.KeyCtrlP, 0}, {tea.KeyUp, 1}, {tea.KeyDown, 0}} {
		send(tea.KeyMsg{Type: step.key})
		if m.searchMode.matchIdx != step.index || m.searchMode.pattern != "Nginx" {
			t.Fatalf("key %v left index %d, text %q", step.key, m.searchMode.matchIdx, m.searchMode.pattern)
		}
	}
	send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("é")})
	send(tea.KeyMsg{Type: tea.KeyBackspace})
	if got := m.searchMode.pattern; got != "Nginx" {
		t.Errorf("backspace left %q", got)
	}
}
