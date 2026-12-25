package winproc

import (
	"time"

	"github.com/jvodlz/whodunit/internal/process"
	"golang.org/x/sys/windows"
)

// pathBufferSize holds the longest path Windows can return (UTF-16 units)
const pathBufferSize = 32768

// readDetails opens the process once and returns info with the
// details that are read from the running process filled in
func readDetails(info process.Info, snapshotTaken time.Time) process.Info {
	const (
		unreadableTime         = "start time could not be read"
		unreadablePath         = "path could not be read"
		unreadableUser         = "user could not be read"
		unreadableCommandLine  = "command line could not be read"
		unconfirmedPath        = "path not reported because the start time is unknown"
		unconfirmedUser        = "user not reported because the start time is unknown"
		unconfirmedCommandLine = "command line not reported because the start time is unknown"
	)

	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, info.PID)
	if err != nil {
		info.Created = process.Unknown[time.Time](unreadableTime)
		info.Path = process.Unknown[string](unreadablePath)
		info.User = process.Unknown[string](unreadableUser)
		info.CommandLine = process.Unknown[string](unreadableCommandLine)
		return info
	}
	defer func() { _ = windows.CloseHandle(handle) }()

	var creation, exit, kernel, userTime windows.Filetime
	if err := windows.GetProcessTimes(handle, &creation, &exit, &kernel, &userTime); err != nil {
		info.Created = process.Unknown[time.Time](unreadableTime)
		info.Path = process.Unknown[string](unreadablePath)
		info.User = process.Unknown[string](unreadableUser)
		info.CommandLine = process.Unknown[string](unreadableCommandLine)
		return info
	}

	info.Created = creationField(creationTimeFromFiletime(creation), snapshotTaken)
	if _, known := info.Created.Get(); !known {
		// PID may belong to a different process, so could its path and user
		info.Path = process.Unknown[string](unconfirmedPath)
		info.User = process.Unknown[string](unconfirmedUser)
		info.CommandLine = process.Unknown[string](unconfirmedCommandLine)
		return info
	}

	// Read user before the path, so failed path read doesn't skip it
	info.User = readUser(handle)
	info.CommandLine = readCommandLine(handle)

	buffer := make([]uint16, pathBufferSize)
	size := uint32(pathBufferSize)
	if err := windows.QueryFullProcessImageName(handle, 0, &buffer[0], &size); err != nil {
		info.Path = process.Unknown[string](unreadablePath)
		return info
	}

	info.Path = process.Observed(windows.UTF16ToString(buffer[:size]))
	return info
}
