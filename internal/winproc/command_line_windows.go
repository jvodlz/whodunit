package winproc

import (
	"errors"
	"unsafe"

	"github.com/jvodlz/whodunit/internal/process"
	"golang.org/x/sys/windows"
)

const (
	// commandLineHeaderSize is the size (bytes) of the block in front of the text
	commandLineHeaderSize = uint32(unsafe.Sizeof(windows.NTUnicodeString{}))
	maxCommandLineSize    = 1 << 17
)

// queryProcessProcedure is used to check that Windows still has the function
var queryProcessProcedure = windows.NewLazySystemDLL("ntdll.dll").NewProc("NtQueryInformationProcess")

// usableSize reports whether a size from Windows is safe to use for a buffer
func usableSize(size uint32) bool {
	return size >= commandLineHeaderSize && size <= maxCommandLineSize
}

// readCommandLine returns the command line of the process behind processHandle
func readCommandLine(processHandle windows.Handle) process.Field[string] {
	const unreadableCommandLine = "command line could not be read"

	// Without this check, a missing function would crash the program
	if err := queryProcessProcedure.Find(); err != nil {
		return process.Unknown[string](unreadableCommandLine)
	}

	// The first call has no buffer. It fails, and reports the size as needed
	var size uint32
	err := windows.NtQueryInformationProcess(processHandle, windows.ProcessCommandLineInformation, nil, 0, &size)
	if !errors.Is(err, windows.STATUS_INFO_LENGTH_MISMATCH) || !usableSize(size) {
		return process.Unknown[string](unreadableCommandLine)
	}

	// A slice of uint64 keeps the buffer 8-byte aligned
	buffer := make([]uint64, (size+7)/8)
	//nolint:gosec // G103 reviewed: the buffer holds at least size bytes
	if err := windows.NtQueryInformationProcess(processHandle, windows.ProcessCommandLineInformation, unsafe.Pointer(&buffer[0]), size, &size); err != nil {
		return process.Unknown[string](unreadableCommandLine)
	}

	//nolint:gosec // G103 reviewed: size was checked to hold the header
	text := (*windows.NTUnicodeString)(unsafe.Pointer(&buffer[0]))
	return process.Observed(text.String())
}
