package winproc

import (
	"time"

	"github.com/jvodlz/whodunit/internal/process"
	"golang.org/x/sys/windows"
)

// readDeatils opens the process once and returns info with the
// details that are read from the running process filled in
func readDetails(info process.Info, snapshotTaken time.Time) process.Info {
	const unreadable = "start time could not be read"

	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, info.PID)
	if err != nil {
		info.Created = process.Unknown[time.Time](unreadable)
		return info
	}
	defer func() { _ = windows.CloseHandle(handle) }()

	var creation, exit, kernel, user windows.Filetime
	if err := windows.GetProcessTimes(handle, &creation, &exit, &kernel, &user); err != nil {
		info.Created = process.Unknown[time.Time](unreadable)
		return info
	}

	info.Created = creationField(creationTimeFromFiletime(creation), snapshotTaken)
	return info
}
