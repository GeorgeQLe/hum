package process

import (
	"strings"
	"testing"
	"time"
)

// runToExit starts a command and returns its log once it has exited.
func runToExit(t *testing.T, command string) []LogLine {
	t.Helper()
	m := NewManager(t.TempDir())
	go func() {
		for range m.Events() {
		}
	}()
	if err := m.Start("app", command, ".", nil); err != nil {
		t.Fatal(err)
	}
	select {
	case <-m.GetEntry("app").doneCh:
	case <-time.After(20 * time.Second):
		m.Stop("app")
		t.Fatal("process did not exit")
	}
	lines, _, _ := m.GetLogBuffer("app").Snapshot()
	return lines
}

func TestOutputContinuesAfterVeryLongLine(t *testing.T) {
	lines := runToExit(t, "head -c 1500000 /dev/zero | tr '\\0' x; echo; echo after")
	var long, after bool
	for _, l := range lines {
		long = long || strings.HasSuffix(l.Text, "[truncated]")
		after = after || l.Text == "after"
	}
	if !long || !after {
		t.Errorf("long line shown: %v, output after it shown: %v", long, after)
	}
}

// The last lines usually say why a process crashed.
func TestLastOutputIsLoggedBeforeExit(t *testing.T) {
	for i := 0; i < 30; i++ {
		lines := runToExit(t, "seq 1 300; echo last-words >&2; exit 3")
		last := len(lines) - 1
		if !strings.Contains(lines[last].Text, "exited (code=3)") {
			t.Fatalf("run %d: last line = %q, want the exit message", i, lines[last].Text)
		}
		var numbers, words bool
		for _, l := range lines {
			numbers = numbers || l.Text == "300"
			words = words || l.Text == "last-words"
		}
		if !numbers || !words {
			t.Fatalf("run %d: end of stdout logged: %v, stderr logged: %v", i, numbers, words)
		}
	}
}

// A background child that keeps the output open must not delay the exit.
func TestExitIsNotDelayedByBackgroundChild(t *testing.T) {
	start := time.Now()
	runToExit(t, "sleep 8 & echo started; exit 1")
	if d := time.Since(start); d > 5*time.Second {
		t.Errorf("exit noticed after %v", d)
	}
}
