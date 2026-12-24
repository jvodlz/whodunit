package winproc

import (
	"math"
	"testing"
	"time"

	"github.com/jvodlz/whodunit/internal/process"
	"golang.org/x/sys/windows"
)

// TestReadDetails_OwnProcess asserts that the start time of the
// running test is known, not after the snapshot, and within the last day
func TestReadDetails_OwnProcess(t *testing.T) {
	snapshotTaken := time.Now()

	info := readDetails(process.Info{PID: windows.GetCurrentProcessId()}, snapshotTaken)

	created, known := info.Created.Get()
	if !known {
		t.Fatalf("start time known = false (reason %q), want true", info.Created.Reason())
	}
	if created.After(snapshotTaken) {
		t.Errorf("created = %v, want no later than %v", created, snapshotTaken)
	}
	if age := snapshotTaken.Sub(created); age > 24*time.Hour {
		t.Errorf("age = %v, want at most 24h", age)
	}
}

// TestReadDetails_UnknownPID asserts that a PID with no process
// gives an unknown start time with a reason
func TestReadDetails_UnknownPID(t *testing.T) {
	info := readDetails(process.Info{PID: math.MaxUint32}, time.Now())

	if _, known := info.Created.Get(); known {
		t.Error("start time known = true, want false")
	}
	if info.Created.Reason() == "" {
		t.Error("start time reason is empty, want an explanation")
	}
}

// TestReadDetails_StartedAfterSnapshot asserts that a process that
// started after the snapshot has na unknown start time
func TestReadDetails_StartedAfterSnapshot(t *testing.T) {
	snapshotTaken := time.Now().Add(-time.Hour)

	info := readDetails(process.Info{PID: windows.GetCurrentProcessId()}, snapshotTaken)

	if _, known := info.Created.Get(); known {
		t.Error("start time known = true, want false")
	}
	if info.Created.Reason() == "" {
		t.Error("start time reason is empty, want an explanation")
	}
}
