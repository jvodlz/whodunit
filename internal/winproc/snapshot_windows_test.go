package winproc

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// TestSnapshot_ContainsCurrentProcess asserts the snapshot lists the running test process with:
// the correct PID, name, and parent PID, and the time taken falls inside the call
func TestSnapshot_ContainsCurrentProcess(t *testing.T) {
	before := time.Now()
	processes, taken, err := snapshot()
	after := time.Now()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	t.Logf("snapshot listed %d processes", len(processes))

	if taken.Before(before) || taken.After(after) {
		t.Errorf("taken = %v, want between %v and %v", taken, before, after)
	}

	executable, err := os.Executable()
	if err != nil {
		t.Fatalf("find test executable: %v", err)
	}
	wantName := filepath.Base(executable)

	for _, info := range processes {
		if int(info.PID) != os.Getpid() {
			continue
		}
		t.Logf("found PID %d. parent %d, name %s", info.PID, info.PPID, info.Name)
		if !strings.EqualFold(info.Name, wantName) {
			t.Errorf("name = %q, want %q", info.Name, wantName)
		}
		if int(info.PPID) != os.Getppid() {
			t.Errorf("parent PID = %d, want %d", info.PPID, os.Getppid())
		}
		return
	}
	t.Errorf("current process (PID %d) not in snapshot", os.Getppid())
}
