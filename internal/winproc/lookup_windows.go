package winproc

import (
	"fmt"

	"github.com/jvodlz/whodunit/internal/process"
)

// NewLookup takes a snapshot of the running process returns a process.Lookup
// List of processes are fixed at time of snapshot
// Start time is read when a process is looked up
func NewLookup() (process.Lookup, error) {
	processes, snapshotTaken, err := snapshot()
	if err != nil {
		return nil, fmt.Errorf("build process lookup: %w", err)
	}

	byPID := make(map[uint32]process.Info, len(processes))
	for _, info := range processes {
		byPID[info.PID] = info
	}

	return func(pid uint32) (process.Info, bool) {
		info, found := byPID[pid]
		if !found {
			return process.Info{}, false
		}
		info.Created = readCreationField(pid, snapshotTaken)
		return info, true
	}, nil
}
