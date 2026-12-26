//go:build integration

package winproc

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"testing"

	"github.com/jvodlz/whodunit/internal/process"
)

const helperRoleVariable = "WHODUNIT_HELPER_ROLE"

const (
	roleChild      = "child"
	roleGrandchild = "grandchild"
)

// TestMain runs a helper role if one was requested, and the tests otherwise
func TestMain(m *testing.M) {
	switch os.Getenv(helperRoleVariable) {
	case roleChild:
		os.Exit(runChild())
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

// runChild starts the grandchild, reports its PID, and waits to be released
func runChild() int {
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
func startFamily(t *testing.T) (childPID, grandchildPID uint32) {
	t.Helper()

	child, err := helperCommand(roleChild)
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
	childPID, grandchildPID := startFamily(t)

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
