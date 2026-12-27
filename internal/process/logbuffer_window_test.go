package process

import (
	"fmt"
	"math/rand"
	"testing"
)

// Appending past the cap must behave as if the buffer were rebuilt each time.
func TestLogBuffer_SlidingWindowMatchesFullCopy(t *testing.T) {
	r := rand.New(rand.NewSource(1))
	b := NewLogBuffer()
	var want []string
	scroll := 0
	for i := 0; i < 4000; i++ {
		text := ""
		n := 1 + r.Intn(6)
		for k := 0; k < n; k++ {
			line := fmt.Sprintf("line %d.%d", i, k)
			want = append(want, line)
			text += line + "\n"
		}
		indices := b.Append(text, false)
		if excess := len(want) - MaxLogLines; excess > 0 {
			want = want[excess:]
			scroll = max(scroll-excess, 0)
		}
		if len(indices) != n || indices[n-1] != len(want)-1 {
			t.Fatalf("append %d: indices = %v, buffer has %d lines", i, indices, len(want))
		}
		if b.ScrollPos != scroll {
			t.Fatalf("append %d: scroll = %d, want %d", i, b.ScrollPos, scroll)
		}
		if i%500 == 0 {
			b.ScrollTo(r.Intn(len(want)), 1)
			scroll = b.ScrollPos
		}
	}
	lines, _, _ := b.Snapshot()
	if len(lines) != len(want) {
		t.Fatalf("got %d lines, want %d", len(lines), len(want))
	}
	for i := range want {
		if lines[i].Text != want[i] {
			t.Fatalf("line %d = %q, want %q", i, lines[i].Text, want[i])
		}
	}
}

func TestLogBuffer_SnapshotFrom(t *testing.T) {
	b := NewLogBuffer()
	b.Append("a\nb\nc\nd\n", false)
	for _, tc := range []struct {
		start, max int
		want       string
	}{
		{0, 2, "ab"}, {2, 10, "cd"}, {3, 1, "d"}, {4, 1, ""}, {-1, 1, ""}, {0, 0, ""},
	} {
		got := ""
		for _, l := range b.SnapshotFrom(tc.start, tc.max) {
			got += l.Text
		}
		if got != tc.want {
			t.Errorf("SnapshotFrom(%d, %d) = %q, want %q", tc.start, tc.max, got, tc.want)
		}
	}
}

// The word check in front of the regexes must never hide a line they match.
func TestErrorDetector_WordCheckCoversEveryTrigger(t *testing.T) {
	parts := []string{"ERROR", "error", "Error:", "Exception", "failed", "FAILED", "fatal", "Fatal",
		"TypeError", "ReferenceError", "SyntaxError", "at ", "at\t", "  at x", "(a.js:1:2)", " ", "\t",
		"xerror", "e", "f", "a", "at", "ok", "é", "\x1b[31m", "\x1b[0m"}
	r := rand.New(rand.NewSource(2))
	matched := 0
	for i := 0; i < 50000; i++ {
		line := ""
		for k := r.Intn(7); k >= 0; k-- {
			line += parts[r.Intn(len(parts))]
		}
		stripped := StripAnsi(line)
		for _, re := range ErrorPatterns {
			if re.MatchString(stripped) {
				matched++
				if !mayMatchTrigger(stripped) {
					t.Fatalf("%q matches %s but the word check rejects it", stripped, re)
				}
			}
		}
	}
	if matched == 0 {
		t.Fatal("no generated line matched a trigger")
	}
}

func BenchmarkLogBuffer_AppendAtCap(b *testing.B) {
	buf := NewLogBuffer()
	for i := 0; i < MaxLogLines; i++ {
		buf.Append("GET /api/items/42 200 in 13ms", false)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		buf.Append("GET /api/items/42 200 in 13ms", false)
	}
}
