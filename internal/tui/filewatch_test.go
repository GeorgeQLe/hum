package tui

import (
	"testing"

	"github.com/georgele/hum/internal/config"
	"github.com/georgele/hum/internal/process"
)

// One listener serves every app, so a change that is ignored must not end it.
func TestFileWatchKeepsListeningAfterIgnoredChange(t *testing.T) {
	for _, name := range []string{"stopped", "removed"} {
		m := testModel(config.App{Name: "stopped", Dir: ".", Command: "true"})
		m.fileWatchManager = process.NewFileWatchManager()
		_, cmd := m.Update(fileWatchRestartMsg{appName: name, filePath: "main.go"})
		if cmd == nil {
			t.Errorf("change for %s app: file watching stopped", name)
		}
	}
}
