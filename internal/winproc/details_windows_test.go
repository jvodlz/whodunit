package winproc

import (
	"math"
	"os"
	"os/user"
	"testing"
	"time"

	"github.com/jvodlz/whodunit/internal/process"
	"golang.org/x/sys/windows"
)

// TestReadDetails_OwnProcess asserts that the running test process
// has a plausible start time and a path pointing to the test executable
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

	path, known := info.Path.Get()
	if !known {
		t.Fatalf("path known = false (reason %q), want true", info.Path.Reason())
	}

	executable, err := os.Executable()
	if err != nil {
		t.Fatalf("find test executable: %v", err)
	}
	wantFile, err := os.Stat(executable)
	if err != nil {
		t.Fatalf("stat test executable: %v", err)
	}
	gotFile, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat reported path: %v", err)
	}
	if !os.SameFile(gotFile, wantFile) {
		t.Errorf("path = %q, want the file %q", path, executable)
	}

	gotUser, known := info.User.Get()
	if !known {
		t.Fatalf("user known = false (reason %q), want true", info.User.Reason())
	}
	current, err := user.Current()
	if err != nil {
		t.Fatalf("find current user: %v", err)
	}
	if gotUser != current.Username {
		t.Errorf("user = %q, want %q", gotUser, current.Username)
	}

	gotCommandLine, known := info.CommandLine.Get()
	if !known {
		t.Fatalf("command line known = false (reason %q), want true", info.CommandLine.Reason())
	}
	// GetCommandLine is how a process asks Windows for its own command line
	wantCommandLine := windows.UTF16PtrToString(windows.GetCommandLine())
	if gotCommandLine != wantCommandLine {
		t.Errorf("command line = %q, want %q", gotCommandLine, wantCommandLine)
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

	if _, known := info.Path.Get(); known {
		t.Error("path known = true, want false")
	}
	if info.Path.Reason() == "" {
		t.Error("path reason is empty, want an explanation")
	}

	if _, known := info.User.Get(); known {
		t.Error("user known = true, want false")
	}
	if info.User.Reason() == "" {
		t.Error("user reason is empty, want an explanation")
	}

	if _, known := info.CommandLine.Get(); known {
		t.Error("command line known = true, want false")
	}
	if info.CommandLine.Reason() == "" {
		t.Error("command line reason is empty, want an explanation")
	}
}

// TestReadDetails_StartedAfterSnapshot asserts that a process that
// started after the snapshot has an unknown start time
func TestReadDetails_StartedAfterSnapshot(t *testing.T) {
	snapshotTaken := time.Now().Add(-time.Hour)

	info := readDetails(process.Info{PID: windows.GetCurrentProcessId()}, snapshotTaken)

	if _, known := info.Created.Get(); known {
		t.Error("start time known = true, want false")
	}
	if info.Created.Reason() == "" {
		t.Error("start time reason is empty, want an explanation")
	}

	if _, known := info.Path.Get(); known {
		t.Error("path known = true, want false")
	}
	if info.Path.Reason() == "" {
		t.Error("path reason is empty, want an explanation")
	}

	if _, known := info.User.Get(); known {
		t.Error("user known = true, want false")
	}
	if info.User.Reason() == "" {
		t.Error("user reason is empty, want an explanation")
	}

	if _, known := info.CommandLine.Get(); known {
		t.Error("command line known = true, want false")
	}
	if info.CommandLine.Reason() == "" {
		t.Error("command line reason is empty, want an explanation")
	}
}
