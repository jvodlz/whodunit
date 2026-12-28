package winproc

import (
	"slices"
	"testing"

	"golang.org/x/sys/windows"

	"github.com/jvodlz/whodunit/internal/process"
)

// TestList_ContainsCurrentProcess checks the list includes this test
func TestList_ContainsCurrentProcess(t *testing.T) {
	processes, err := List()
	if err != nil {
		t.Fatalf("List: %v", err)
	}

	// Test process is the one process certain to be running
	ownPID := windows.GetCurrentProcessId()
	found := slices.ContainsFunc(processes, func(info process.Info) bool {
		return info.PID == ownPID
	})
	if !found {
		t.Errorf("PID %d is missing from %d processes", ownPID, len(processes))
	}
}
