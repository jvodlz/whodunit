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

// readCreationField reads the start time of the process with the give PID
// and checks it against the time the process list was taken
func readCreationField(pid uint32, snapshotTaken time.Time) process.Field[time.Time] {
	const unreadable = "start time could not be read"

	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return process.Unknown[time.Time](unreadable)
	}
	defer func() { _ = windows.CloseHandle(handle) }()

	var creation, exit, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(handle, &creation, &exit, &kernel, &user); err != nil {
		return process.Unknown[time.Time](unreadable)
	}

	return creationField(creationTimeFromFiletime(creation), snapshotTaken)
}
