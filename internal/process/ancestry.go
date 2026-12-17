package process

import (
	"errors"
	"fmt"
)

// ErrNotFound means there is no process with the requested PID.
var ErrNotFound = errors.New("process not found")

// StopReason tells why the walk up the family tree ended.
type StopReason string

const (
	// StopRoot means we reached a process with no parent.
	StopRoot StopReason = "reached a process with no parent"
	// StopParentExited means the recorded parent could not be found.
	StopParentExited StopReason = "parent is no longer running"
	// StopPIDReused means the parent PID now belongs to a newer process.
	StopPIDReused StopReason = "parent PID now belongs to a newer process"
	// StopCycle means the parent PIDs lead back to a process already seen.
	StopCycle StopReason = "parent PIDs form a loop"
	// StopDepth means the chain was longer than we are willing to follow.
	StopDepth StopReason = "maximum depth reached"
)

const maxDepth = 64

// Link is one process in a chain.
type Link struct {
	Info     Info
	Verified bool // Confirm process is parent of previous link.
}

// Chain is a process followed by its ancestors.
type Chain struct {
	Links []Link
	Stop  StopReason
}

// Lookup finds a process by PID and reports whether it exists.
type Lookup func(pid uint32) (Info, bool)

// Ancestry follows parent PIDs upwards, starting at pid.
func Ancestry(pid uint32, lookup Lookup) (Chain, error) {
	var chain Chain

	info, found := lookup(pid)
	if !found {
		return Chain{}, fmt.Errorf("pid %d: %w", pid, ErrNotFound)
	}
	chain.Links = append(chain.Links, Link{Info: info, Verified: true})

	seen := map[uint32]bool{pid: true}

	for info.PPID != 0 {
		if len(chain.Links) >= maxDepth {
			chain.Stop = StopDepth
			return chain, nil
		}

		if seen[info.PPID] {
			chain.Stop = StopCycle
			return chain, nil
		}
		parent, found := lookup(info.PPID)
		if !found {
			chain.Stop = StopParentExited
			return chain, nil
		}
		childStarted, childKnown := info.Created.Get()
		parentStarted, parentKnown := parent.Created.Get()
		if childKnown && parentKnown && parentStarted.After(childStarted) {
			chain.Stop = StopPIDReused
			return chain, nil
		}
		chain.Links = append(chain.Links, Link{Info: parent, Verified: childKnown && parentKnown})
		seen[info.PPID] = true
		info = parent
	}

	chain.Stop = StopRoot
	return chain, nil
}
