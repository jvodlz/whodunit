// Package winproc reads process details from Windows.
package winproc

import (
	"errors"
	"fmt"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/jvodlz/whodunit/internal/process"
)

// snapshot lists the running processes and reports when the list was taken.
// Only PID, PPID, and Name are filled in.
func snapshot() ([]process.Info, time.Time, error) {
	handle, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, time.Time{}, fmt.Errorf("take process snapshot: %w", err)
	}
	defer func() { _ = windows.CloseHandle(handle) }()
	taken := time.Now()

	// Windows requires the structure's size to be set before the first call.
	var entry windows.ProcessEntry32
	entry.Size = uint32(unsafe.Sizeof(entry))

	var processes []process.Info
	err = windows.Process32First(handle, &entry)
	for err == nil {
		processes = append(processes, process.Info{
			PID:  entry.ProcessID,
			PPID: entry.ParentProcessID,
			Name: windows.UTF16ToString(entry.ExeFile[:]),
		})
		err = windows.Process32Next(handle, &entry)
	}

	// Windows signals the normal end of the list with this error.
	if !errors.Is(err, windows.ERROR_NO_MORE_FILES) {
		return nil, time.Time{}, fmt.Errorf("read process snapshot: %w", err)
	}
	return processes, taken, nil
}
