package process

import (
	"errors"
	"slices"
	"testing"
	"time"
)

// fakeLookup returns a Lookup that only knows the given processes.
func fakeLookup(processes ...Info) Lookup {
	byPID := map[uint32]Info{}
	for _, info := range processes {
		byPID[info.PID] = info
	}
	return func(pid uint32) (Info, bool) {
		info, found := byPID[pid]
		return info, found
	}
}

// Follows Parents to the Top
func TestAncestry_FullChain(t *testing.T) {
	start := time.Now()
	lookup := fakeLookup(
		Info{PID: 100, PPID: 0, Name: "explorer.exe", Created: Observed(start)},
		Info{PID: 200, PPID: 100, Name: "powershell.exe", Created: Observed(start.Add(time.Second))},
		Info{PID: 300, PPID: 200, Name: "go.exe", Created: Observed(start.Add(2 * time.Second))},
	)

	chain, err := Ancestry(300, lookup)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	var names []string
	for _, link := range chain.Links {
		names = append(names, link.Info.Name)
		if !link.Verified {
			t.Errorf("%s: verified = false, want true", link.Info.Name)
		}
	}

	want := []string{"go.exe", "powershell.exe", "explorer.exe"}
	if !slices.Equal(names, want) {
		t.Errorf("names = %v, want %v", names, want)
	}
	if chain.Stop != StopRoot {
		t.Errorf("stop reason = %q, want %q", chain.Stop, StopRoot)
	}
}

// Reports Unknown PID
func TestAncestry_UnknownPID(t *testing.T) {
	_, err := Ancestry(300, fakeLookup())

	if !errors.Is(err, ErrNotFound) {
		t.Errorf("error = %v, want %v", err, ErrNotFound)
	}
}

// Stops when Parent has Exited
func TestAncestry_ParentExited(t *testing.T) {
	lookup := fakeLookup(Info{PID: 300, PPID: 200, Name: "go.exe"})

	chain, err := Ancestry(300, lookup)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(chain.Links) != 1 {
		t.Errorf("links = %d, want 1", len(chain.Links))
	}
	if chain.Stop != StopParentExited {
		t.Errorf("stop reason = %q, want %q", chain.Stop, StopParentExited)
	}
}

// Rejects Parent Started After Child
func TestAncestryRejectsParentStartedAfterChild(t *testing.T) {
	start := time.Now()
	lookup := fakeLookup(
		Info{PID: 200, Name: "notepad.exe", Created: Observed(start.Add(time.Minute))},
		Info{PID: 300, PPID: 200, Name: "go.exe", Created: Observed(start)},
	)

	chain, err := Ancestry(300, lookup)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(chain.Links) != 1 {
		t.Errorf("links = %d, want 1", len(chain.Links))
	}
	if chain.Stop != StopPIDReused {
		t.Errorf("stop reason = %q, want %q", chain.Stop, StopPIDReused)
	}
}

// Stops on Loop
func TestAncestryStopsOnLoop(t *testing.T) {
	lookup := fakeLookup(
		Info{PID: 200, PPID: 300, Name: "powershell.exe"},
		Info{PID: 300, PPID: 200, Name: "go.exe"},
	)

	chain, err := Ancestry(300, lookup)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(chain.Links) != 2 {
		t.Errorf("links = %d, want 2", len(chain.Links))
	}
	if chain.Stop != StopCycle {
		t.Errorf("stop reason = %q, want %q", chain.Stop, StopCycle)
	}
}

// Marks Link Unverified when Start Time Unknown
func TestAncestry_UnknownStartTime(t *testing.T) {
	lookup := fakeLookup(
		Info{PID: 200, Name: "powershell.exe", Created: Unknown[time.Time]("access denied")},
		Info{PID: 300, PPID: 200, Name: "go.exe", Created: Observed(time.Now())},
	)

	chain, err := Ancestry(300, lookup)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(chain.Links) != 2 {
		t.Fatalf("links = %d, want 2", len(chain.Links))
	}
	if chain.Links[1].Verified {
		t.Error("parent verified = true, want false")
	}
}

// Stops walk after Max Depth
func TestAncestry_DepthLimit(t *testing.T) {
	start := time.Now()
	var processes []Info
	for pid := uint32(1); pid <= maxDepth+10; pid++ {
		processes = append(processes, Info{
			PID:     pid,
			PPID:    pid - 1,
			Name:    "chain.exe",
			Created: Observed(start.Add(time.Duration(pid) * time.Second)),
		})
	}

	chain, err := Ancestry(maxDepth+10, fakeLookup(processes...))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(chain.Links) != maxDepth {
		t.Errorf("links = %d, want %d", len(chain.Links), maxDepth)
	}
	if chain.Stop != StopDepth {
		t.Errorf("stop reason = %q, want %q", chain.Stop, StopDepth)
	}
}
