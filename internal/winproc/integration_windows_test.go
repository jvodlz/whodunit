//go:build integration

package winproc

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/jvodlz/whodunit/internal/process"
	"golang.org/x/sys/windows"
)

const helperRoleVariable = "WHODUNIT_HELPER_ROLE"

const (
	roleChild        = "child"
	roleGrandchild   = "grandchild"
	roleExitingChild = "exiting-child"
)

// TestMain runs a helper role if one was requested, and the tests otherwise
func TestMain(m *testing.M) {
	switch os.Getenv(helperRoleVariable) {
	case roleChild:
		os.Exit(runChild(true))
	case roleExitingChild:
		os.Exit(runChild(false))
	case roleGrandchild:
		waitForInputToClose()
		os.Exit(0)
	default:
		os.Exit(m.Run())
	}
}

// helperCommand prepares a copy of this test program to play the given role
func helperCommand(role string) (*exec.Cmd, error) {
	executable, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("find test program: %w", err)
	}
	command := exec.Command(executable) //nolint:gosec // G204: runs this test program itself
	command.Env = append(os.Environ(), helperRoleVariable+"="+role)
	command.Stderr = os.Stderr
	return command, nil
}

// runChild starts the grandchild, reports its PID, then exits or waits to be released
func runChild(stayRunning bool) int {
	grandchild, err := helperCommand(roleGrandchild)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	grandchild.Stdin = os.Stdin
	grandchild.Stdout = os.Stdout
	if err := grandchild.Start(); err != nil {
		fmt.Fprintln(os.Stderr, "start grandchild:", err)
		return 1
	}
	fmt.Println(grandchild.Process.Pid)

	if !stayRunning {
		return 0
	}

	waitForInputToClose()
	if err := grandchild.Wait(); err != nil {
		fmt.Fprintln(os.Stderr, "wait for grandchild:", err)
		return 1
	}
	return 0
}

// waitForInputToClose blocks until test closes the shared input pipe
func waitForInputToClose() {
	_, _ = io.Copy(io.Discard, os.Stdin)
}

// startFamily starts a child and a grandchild, returns their PIDs
// and arranges for both to be stopped when the test ends
func startFamily(t *testing.T, childRole string) (childPID, grandchildPID uint32) {
	t.Helper()

	child, err := helperCommand(childRole)
	if err != nil {
		t.Fatal(err)
	}
	inputReader, inputWriter, err := os.Pipe()
	if err != nil {
		t.Fatalf("create input pipe: %v", err)
	}
	child.Stdin = inputReader
	output, err := child.StdoutPipe()
	if err != nil {
		t.Fatalf("create output pipe: %v", err)
	}
	if err := child.Start(); err != nil {
		t.Fatalf("start child: %v", err)
	}
	t.Cleanup(func() {
		if err := inputWriter.Close(); err != nil {
			t.Errorf("close input pipe: %v", err)
		}
		// Output ends once both helpers have released it
		if _, err := io.Copy(io.Discard, output); err != nil {
			t.Errorf("drain helper output: %v", err)
		}
		if err := child.Wait(); err != nil {
			t.Errorf("wait for child: %v", err)
		}
	})
	if err := inputReader.Close(); err != nil {
		t.Fatalf("close unused pipe end: %v", err)
	}

	line, err := bufio.NewReader(output).ReadString('\n')
	if err != nil {
		t.Fatalf("read grandchild PID: %v", err)
	}
	grandchild, err := strconv.ParseUint(strings.TrimSpace(line), 10, 32)
	if err != nil {
		t.Fatalf("parse grandchild PID %q: %v", line, err)
	}
	return uint32(child.Process.Pid), uint32(grandchild) //nolint:gosec // G115: a PID fits in 32 bits
}

// TestAncestry_ThreeGenerations checks processes are traced in order.
// from grandchild to child to this test. Both parent links verified
func TestAncestry_ThreeGenerations(t *testing.T) {
	childPID, grandchildPID := startFamily(t, roleChild)

	// Snapshot taken after helpers have started
	lookup, err := NewLookup()
	if err != nil {
		t.Fatalf("NewLookup: %v", err)
	}
	chain, err := process.Ancestry(grandchildPID, lookup)
	if err != nil {
		t.Fatalf("Ancestry: %v", err)
	}

	wantPIDs := []uint32{grandchildPID, childPID, uint32(os.Getpid())} //nolint:gosec // G115: a PID fits in 32 bits
	if len(chain.Links) < len(wantPIDs) {
		t.Fatalf("got %d links, want at least %d", len(chain.Links), len(wantPIDs))
	}
	for index, wantPID := range wantPIDs {
		link := chain.Links[index]
		if link.Info.PID != wantPID {
			t.Errorf("link %d: got PID %d want %d", index, link.Info.PID, wantPID)
		}
		if !link.Verified {
			t.Errorf("link %d: not verified", index)
		}
	}
}

// TestNewLookup_KeepsSpacesAndAccents checks that a program path and arguments
// containing spaces and é are read back unchanged
func TestNewLookup_KeepsSpacesAndAccents(t *testing.T) {
	// TempDir comes first: cleanups run in reverse, so the helper stops before removal
	directory := filepath.Join(t.TempDir(), "folder with é")
	if err := os.Mkdir(directory, 0o700); err != nil {
		t.Fatalf("create folder: %v", err)
	}
	original, err := os.Executable()
	if err != nil {
		t.Fatalf("find test program: %v", err)
	}
	contents, err := os.ReadFile(original) //nolint:gosec // G304: reads this test program itself
	if err != nil {
		t.Fatalf("read test program: %v", err)
	}
	program := filepath.Join(directory, "helper é.exe")
	if err := os.WriteFile(program, contents, 0o700); err != nil { //nolint:gosec // G306: the copy must be runnable
		t.Fatalf("copy test program: %v", err)
	}

	// The grandchild role only waits, which is all this test needs
	helper, err := helperCommand(roleGrandchild)
	if err != nil {
		t.Fatal(err)
	}
	helper.Path = program
	helper.Args = []string{program, "two words", "café"}
	input, err := helper.StdinPipe()
	if err != nil {
		t.Fatalf("create input pipe: %v", err)
	}
	if err := helper.Start(); err != nil {
		t.Fatalf("start helper: %v", err)
	}
	t.Cleanup(func() {
		if err := input.Close(); err != nil {
			t.Errorf("close input pipe: %v", err)
		}
		if err := helper.Wait(); err != nil {
			t.Errorf("wait for helper: %v", err)
		}
	})

	lookup, err := NewLookup()
	if err != nil {
		t.Fatalf("NewLookup: %v", err)
	}
	info, found := lookup(uint32(helper.Process.Pid)) //nolint:gosec // G115: a PID fits in 32 bits
	if !found {
		t.Fatal("helper not found")
	}

	path, known := info.Path.Get()
	if !known {
		t.Fatalf("path unknown: %s", info.Path.Reason())
	}
	wantFile, err := os.Stat(program)
	if err != nil {
		t.Fatalf("stat copy: %v", err)
	}
	gotFile, err := os.Stat(path)
	if err != nil {
		t.Fatalf("stat reported path %q: %v", path, err)
	}
	if !os.SameFile(wantFile, gotFile) {
		t.Errorf("path = %q, want %q", path, program)
	}

	commandLine, known := info.CommandLine.Get()
	if !known {
		t.Fatalf("command line unknown: %s", info.CommandLine.Reason())
	}
	// Windows has one command line string, so Go quotes the arg with a space
	wantArguments := ` "two words" café`
	if !strings.HasSuffix(commandLine, wantArguments) {
		t.Errorf("command line = %q, want it to end with %q", commandLine, wantArguments)
	}
}

// TestAncestry_ParentExited checks that the chain stops, says why when a parent
// exited but its child is still running
func TestAncestry_ParentExited(t *testing.T) {
	childPID, grandchildPID := startFamily(t, roleExitingChild)

	// Handle stays open until the test ends, even after the child exited
	childHandle, err := windows.OpenProcess(windows.SYNCHRONIZE, false, childPID)
	if err != nil {
		t.Fatalf("open child: %v", err)
	}
	t.Cleanup(func() {
		if err := windows.CloseHandle(childHandle); err != nil {
			t.Errorf("close child handle: %v", err)
		}
	})
	const timeoutMilliseconds = 10_000
	event, err := windows.WaitForSingleObject(childHandle, timeoutMilliseconds)
	if err != nil {
		t.Fatalf("wait for child to exit: %v", err)
	}
	if event != windows.WAIT_OBJECT_0 {
		t.Fatalf("child did not exit in time: wait result %#x", event)
	}

	lookup, err := NewLookup()
	if err != nil {
		t.Fatalf("NewLookup: %v", err)
	}
	chain, err := process.Ancestry(grandchildPID, lookup)
	if err != nil {
		t.Fatalf("Ancestry: %v", err)
	}

	if len(chain.Links) != 1 {
		t.Fatalf("got %d links, want only the grandchild", len(chain.Links))
	}
	if parentPID := chain.Links[0].Info.PPID; parentPID != childPID {
		t.Errorf("recorded parent PID = %d, want %d", parentPID, childPID)
	}
	if chain.Stop != process.StopParentExited {
		t.Errorf("stop = %q, want %q", chain.Stop, process.StopParentExited)
	}
}
