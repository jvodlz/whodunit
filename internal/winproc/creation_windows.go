package winproc

import (
	"time"

	"github.com/jvodlz/whodunit/internal/process"
	"golang.org/x/sys/windows"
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

// creationTimeFromFiletime converts a process creation time from the
// Windows format to a Go time
func creationTimeFromFiletime(filetime windows.Filetime) time.Time {
	// Nanoseconds overflows on an empty value, hence check first
	if filetime == (windows.Filetime{}) {
		return time.Time{}
	}
	return time.Unix(0, filetime.Nanoseconds())
}
