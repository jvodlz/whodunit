package winproc

import (
	"time"

	"github.com/jvodlz/whodunit/internal/process"
)

// creationField turns a process start time into a field
// it is unknown if the time is missing or later than the moment the process list was taken
func creationField(created, snapshotTaken time.Time) process.Field[time.Time] {
	if created.IsZero() {
		return process.Unknown[time.Time]("start time not available")
	}
	if created.After(snapshotTaken) {
		return process.Unknown[time.Time]("process ID now belongs to a newer process")
	}
	return process.Observed(created)
}
