package api

import (
	"os/exec"
	"syscall"
	"testing"
	"time"
)

// startSleeper starts a process that outlives the test unless it is killed.
func startSleeper(t *testing.T, ownGroup bool) (pid int, exited chan struct{}) {
	t.Helper()
	cmd := exec.Command("sleep", "60")
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: ownGroup}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	exited = make(chan struct{})
	go func() { cmd.Wait(); close(exited) }()
	t.Cleanup(func() { cmd.Process.Kill(); <-exited })
	return cmd.Process.Pid, exited
}

// deadPID returns the PID of a process that has already exited.
func deadPID(t *testing.T) int {
	t.Helper()
	cmd := exec.Command("true")
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	return cmd.Process.Pid
}

func TestCleanupOrphans(t *testing.T) {
	for _, tc := range []struct {
		name      string
		startedAt time.Time
		ownGroup  bool
		wantKill  bool
	}{
		{"process humrun started", time.Now(), true, true},
		{"PID reused by a later process", time.Now().Add(-time.Hour), true, false},
		{"start time not recorded", time.Time{}, true, false},
		{"not a group leader", time.Now(), false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("HOME", t.TempDir())
			pid, exited := startSleeper(t, tc.ownGroup)
			err := WritePIDFile(PIDFile{
				HumrunPID: deadPID(t),
				Entries:   []PIDEntry{{AppName: "app", PID: pid, StartedAt: tc.startedAt}},
			})
			if err != nil {
				t.Fatal(err)
			}

			if got := len(CleanupOrphans()) == 1; got != tc.wantKill {
				t.Errorf("reported as cleaned up: %v, want %v", got, tc.wantKill)
			}
			killed := false
			select {
			case <-exited:
				killed = true
			case <-time.After(300 * time.Millisecond):
			}
			if killed != tc.wantKill {
				t.Errorf("killed: %v, want %v", killed, tc.wantKill)
			}
		})
	}
}
