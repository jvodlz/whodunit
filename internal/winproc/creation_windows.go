package winproc

import (
	"time"

	"github.com/jvodlz/whodunit/internal/process"
)

// creationField turns a process start time into a field
// judges it against the moment the process list was taken.
func creationField(created, snapshotTaken time.Time) process.Field[time.Time] {
	if created.After(snapshotTaken) {
		return process.Unknown[time.Time]("process ID now belongs to a newer process")
	}
	return process.Observed(created)
}
