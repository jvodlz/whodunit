package winproc

import (
	"fmt"

	"github.com/jvodlz/whodunit/internal/process"
)

// List returns the processes running now. Only PID, PPID, and Name are filled
func List() ([]process.Info, error) {
	processes, _, err := snapshot()
	if err != nil {
		return nil, fmt.Errorf("list processes: %w", err)
	}
	return processes, nil
}
