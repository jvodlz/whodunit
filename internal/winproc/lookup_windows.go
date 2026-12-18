package winproc

import (
	"fmt"

	"github.com/jvodlz/whodunit/internal/process"
)

// NewLookup takes a snapshot of the running process
// Returns a process.Lookup. Every call to the returned function sees the same state
func NewLookup() (process.Lookup, error) {
	processes, _, err := snapshot()
	if err != nil {
		return nil, fmt.Errorf("build process lookup: %w", err)
	}

	byPID := make(map[uint32]process.Info, len(processes))
	for _, info := range processes {
		byPID[info.PID] = info
	}

	return func(pid uint32) (process.Info, bool) {
		info, found := byPID[pid]
		return info, found
	}, nil
}
