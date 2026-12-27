package main

import (
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"syscall"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"

	"github.com/GeorgeQLe/hum/internal/api"
	"github.com/GeorgeQLe/hum/internal/config"
	"github.com/GeorgeQLe/hum/internal/ipc"
	"github.com/GeorgeQLe/hum/internal/tui"
	"github.com/GeorgeQLe/hum/internal/xdg"
)

func newRootCmd() *cobra.Command {
	var startAll bool
	var restore bool

	cmd := &cobra.Command{
		Use:   "humrun",
		Short: "Multi-app dev server manager",
		Long:  "humrun — A TUI for managing multiple local development servers",
		RunE: func(cmd *cobra.Command, args []string) error {
			return runTUI(startAll, restore)
		},
	}

	cmd.Flags().BoolVar(&startAll, "start-all", false, "Start all apps on launch")
	cmd.Flags().BoolVar(&restore, "restore", false, "Restore previous session")

	return cmd
}

func runTUI(startAll, restore bool) error {
	projectRoot, err := findProjectRoot()
	if err != nil {
		return fmt.Errorf("could not find project root: %w", err)
	}

	apps, err := config.Load(projectRoot)
	if err != nil {
		return fmt.Errorf("could not load config: %w", err)
	}

	model := tui.New(projectRoot, apps, startAll, restore)

	p := tea.NewProgram(
		model,
		tea.WithAltScreen(),
	)

	// Handle SIGTERM/SIGHUP — forward to Bubble Tea as an interrupt
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGTERM, syscall.SIGHUP)
	defer signal.Stop(sigCh)

	// Handle SIGUSR1 — dev reload (graceful restart without killing managed apps)
	devReloadCh := make(chan os.Signal, 1)
	signal.Notify(devReloadCh, syscall.SIGUSR1)
	defer signal.Stop(devReloadCh)

	done := make(chan struct{})
	go func() {
		select {
		case <-sigCh:
			defer func() { recover() }()
			p.Send(tea.KeyMsg{Type: tea.KeyCtrlC})
		case <-devReloadCh:
			defer func() { recover() }()
			p.Send(tui.DevReloadMsg{})
		case <-done:
			return
		}
	}()
	defer close(done)

	// Panic recovery to restore terminal state and clean up resources
	defer func() {
		if r := recover(); r != nil {
			p.Kill()
			stack := debug.Stack()
			fmt.Fprintf(os.Stderr, "humrun panic: %v\n%s\n", r, stack)

			// Write crash log to user-local cache dir (not shared /tmp)
			crashDir := filepath.Join(xdg.CacheDir(), "crashes")
			if err := xdg.EnsureDir(crashDir); err == nil {
				crashFile := filepath.Join(crashDir, fmt.Sprintf("crash-%d.log", time.Now().Unix()))
				content := fmt.Sprintf("humrun panic: %v\n\n%s", r, stack)
				// Use O_CREATE|O_EXCL to prevent symlink attacks
				f, ferr := os.OpenFile(crashFile, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
				if ferr == nil {
					f.Write([]byte(content)) //nolint:errcheck // best-effort crash log
					f.Close()
					fmt.Fprintf(os.Stderr, "crash log written to %s\n", crashFile)
				}
			}

			// Clean up IPC socket and API PID file
			ipc.Cleanup(projectRoot)
			api.RemovePIDFile()

			os.Exit(1)
		}
	}()

	if _, err := p.Run(); err != nil {
		return fmt.Errorf("error running TUI: %w", err)
	}

	return nil
}
