package tui

import (
	"strings"
	"testing"
)

// highlighted returns the text drawn with a search background on each row.
func highlighted(m *Model, rows []visualLine) []string {
	var out []string
	for _, vl := range rows {
		for _, part := range strings.Split(m.highlightSearch(vl), "\x1b[4")[1:] {
			part = part[strings.Index(part, "m\x1b[")+2:] // skip the colour codes
			part = part[strings.Index(part, "m")+1:]
			out = append(out, part[:strings.Index(part, "\x1b[0m")])
		}
	}
	return out
}

func TestHighlightSearchOnWrappedLines(t *testing.T) {
	const width = 40
	pad := strings.Repeat("x", 80)
	for _, tc := range []struct {
		name, line string
		want       []string
	}{
		{"on the first row", "needle " + pad, []string{"needle"}},
		{"on a later row", pad + " needle", []string{"needle"}},
		{"split between rows", pad[:37] + "needle" + pad, []string{"nee", "dle"}},
		{"coloured line", "\x1b[32m" + pad + "\x1b[0m needle", []string{"needle"}},
		{"wide characters", strings.Repeat("語", 30) + "needle", []string{"needle"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := testModel()
			buf := m.procManager.GetLogBuffer(m.getSelectedBufName())
			buf.Append(tc.line+"\n", false)
			m.searchMode = newSearchMode()
			m.searchMode.pattern = "needle"
			m.searchMode.updateMatches(buf)

			rows := computeVisualLines(buf, 0, 10, width, nil)
			if len(rows) < 2 {
				t.Fatalf("line did not wrap: %d rows", len(rows))
			}
			got := highlighted(&m, rows)
			if strings.Join(got, "|") != strings.Join(tc.want, "|") {
				t.Errorf("highlighted %q, want %q", got, tc.want)
			}
		})
	}
}

// Old lines drop out of a full buffer, so stored match positions can point at
// a different, shorter line by the time it is drawn.
func TestHighlightSearchAfterLogChanged(t *testing.T) {
	m := testModel()
	buf := m.procManager.GetLogBuffer(m.getSelectedBufName())
	buf.Append(strings.Repeat("x", 60)+" needle\n", false)
	m.searchMode = newSearchMode()
	m.searchMode.pattern = "needle"
	m.searchMode.updateMatches(buf)

	buf.Clear()
	buf.Append("short\n", false)
	for _, vl := range computeVisualLines(buf, 0, 10, 100, nil) {
		if got := m.highlightSearch(vl); got != "short" {
			t.Errorf("highlightSearch = %q, want %q", got, "short")
		}
	}
}
