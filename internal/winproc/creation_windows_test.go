package winproc

import (
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

func TestCreationField_StartedBeforeSnapshot(t *testing.T) {
	snapshotTaken := time.Now()
	created := snapshotTaken.Add(-time.Minute)

	field := creationField(created, snapshotTaken)

	got, known := field.Get()
	if !known {
		t.Fatalf("known = false (reason %q), want true", field.Reason())
	}
	if !got.Equal(created) {
		t.Errorf("created = %v, want %v", got, created)
	}
}

// Start time after snapshot is unknown (PID belongs to newer process)
func TestCreationField_StartedAfterSnapshot(t *testing.T) {
	snapshotTaken := time.Now()
	created := snapshotTaken.Add(time.Minute)

	field := creationField(created, snapshotTaken)

	if _, known := field.Get(); known {
		t.Error("known = true, want false")
	}
	if field.Reason() == "" {
		t.Error("reason is empty, want an explanation")
	}
}

// Start time equal to the moment the snapshot is taken
func TestCreationField_StartedAtSnapshot(t *testing.T) {
	snapshotTaken := time.Now()

	field := creationField(snapshotTaken, snapshotTaken)

	got, known := field.Get()
	if !known {
		t.Fatalf("known = false (reason %q), want true", field.Reason())
	}
	if !got.Equal(snapshotTaken) {
		t.Errorf("created = %v, want %v", got, snapshotTaken)
	}
}

// TestCreationField_ZeroStartTime asserts that a missing start time
// is reported as unknown with a reason, not as an observed fact.
func TestCreationField_ZeroStartTime(t *testing.T) {
	snapshotTaken := time.Now()

	field := creationField(time.Time{}, snapshotTaken)

	if _, known := field.Get(); known {
		t.Error("known = true, want false")
	}
	if field.Reason() == "" {
		t.Error("reason is empty, want an explanation")
	}
}

// TestCreationTimeFromFiletime_KnownValue asserts that a Windows time
// is converted to the exact moment
func TestCreationTimeFromFiletime_KnownValue(t *testing.T) {
	filetime := windows.Filetime{HighDateTime: 0x019DB1DE, LowDateTime: 0xD5D71681}
	want := time.Unix(1, 100)

	got := creationTimeFromFiletime(filetime)

	if !got.Equal(want) {
		t.Errorf("time = %v, want %v", got, want)
	}
}

// TestCreationTimeFromFiletime_Empty asserts that an empty
// Windows time converts to Go's zero time

func TestCreationTimeFromFiletime_Empty(t *testing.T) {
	got := creationTimeFromFiletime(windows.Filetime{})

	if !got.IsZero() {
		t.Errorf("time = %v, want the zero time", got)
	}
}
