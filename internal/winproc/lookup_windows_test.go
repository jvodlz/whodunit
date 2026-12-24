package winproc

import (
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
)

// TestNewLookup_FindsCurrentProcess asserts that the lookup finds the
// running test process by its PID and reports its the executable name
func TestNewLookup_FindsCurrentProcess(t *testing.T) {
	lookup, err := NewLookup()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	info, found := lookup(windows.GetCurrentProcessId())
	if !found {
		t.Fatalf("current process not found, want found")
	}

	executable, err := os.Executable()
	if err != nil {
		t.Fatalf("find test executable: %v", err)
	}
	wantName := filepath.Base(executable)
	if !strings.EqualFold(info.Name, wantName) {
		t.Errorf("name = %q, want %q", info.Name, wantName)
	}
}

// TestNewLookup_UnknownPID asserts that the lookup reports a PID
// that no process has as not found.
func TestNewLookup_UnknownPID(t *testing.T) {
	lookup, err := NewLookup()
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}

	if _, found := lookup(math.MaxUint32); found {
		t.Error("found = true, want false")
	}
}

// TestNewLookup_ReadsStartTime asserts that the lookup returns a known
// start time for the running test process
func TestNewLookup_ReadsStartTime(t *testing.T) {
	lookup, err := NewLookup()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	info, found := lookup(windows.GetCurrentProcessId())
	if !found {
		t.Fatal("current process not found, want found")
	}

	if _, known := info.Created.Get(); !known {
		t.Errorf("start time known = false (reason %q), want true", info.Created.Reason())
	}
}
