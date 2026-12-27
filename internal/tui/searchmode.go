package tui

import (
	"regexp"
	"strings"

	"github.com/GeorgeQLe/hum/internal/process"
)

// SearchMode holds the state for log search.
type SearchMode struct {
	pattern  string
	matches  []SearchMatch
	matchIdx int
	regex    *regexp.Regexp
}

// SearchMatch records a match location in the log buffer.
type SearchMatch struct {
	LineIdx int
	Start   int
	End     int
}

func newSearchMode() *SearchMode {
	return &SearchMode{
		matchIdx: -1,
	}
}

func (sm *SearchMode) updateMatches(logBuf *process.LogBuffer) {
	sm.matches = nil
	sm.matchIdx = -1

	if sm.pattern == "" {
		sm.regex = nil
		return
	}

	// Always escape user input to prevent ReDoS from pathological patterns.
	// This gives safe substring matching while remaining fast on any input.
	escaped := regexp.QuoteMeta(sm.pattern)
	re, _ := regexp.Compile("(?i)" + escaped)
	sm.regex = re

	if re == nil {
		return
	}

	lines, _, _ := logBuf.Snapshot()
	for i, line := range lines {
		stripped := process.StripAnsi(line.Text)
		locs := re.FindAllStringIndex(stripped, -1)
		for _, loc := range locs {
			sm.matches = append(sm.matches, SearchMatch{
				LineIdx: i,
				Start:   loc[0],
				End:     loc[1],
			})
		}
	}

	if len(sm.matches) > 0 {
		sm.matchIdx = 0
	}
}

func (sm *SearchMode) navigate(delta int) {
	if len(sm.matches) == 0 {
		return
	}
	sm.matchIdx += delta
	if sm.matchIdx < 0 {
		sm.matchIdx = len(sm.matches) - 1
	} else if sm.matchIdx >= len(sm.matches) {
		sm.matchIdx = 0
	}
}

func (sm *SearchMode) currentMatch() *SearchMatch {
	if sm.matchIdx < 0 || sm.matchIdx >= len(sm.matches) {
		return nil
	}
	return &sm.matches[sm.matchIdx]
}

// highlightSearch returns the row's text with search matches highlighted.
// Matches are found in the whole log line, so one that is split by wrapping is
// highlighted on both rows.
func (m *Model) highlightSearch(vl visualLine) string {
	sm := m.searchMode
	if sm == nil || sm.regex == nil {
		return vl.text
	}

	stripped := process.StripAnsi(vl.text)
	rowEnd := vl.offset + len(stripped)
	current := sm.currentMatch()
	var result strings.Builder
	lastEnd := 0
	found := false

	for _, loc := range sm.regex.FindAllStringIndex(vl.line, -1) {
		start := max(loc[0], vl.offset) - vl.offset
		end := min(loc[1], rowEnd) - vl.offset
		if start >= end {
			continue // on another row
		}
		found = true
		result.WriteString(stripped[lastEnd:start])

		if current != nil && current.LineIdx == vl.lineIdx && current.Start == loc[0] {
			// Magenta background for current match
			result.WriteString("\x1b[45m\x1b[37m")
		} else {
			// Yellow background for other matches
			result.WriteString("\x1b[43m\x1b[30m")
		}
		result.WriteString(stripped[start:end] + "\x1b[0m")
		lastEnd = end
	}
	if !found {
		return vl.text
	}
	result.WriteString(stripped[lastEnd:])
	return result.String()
}
