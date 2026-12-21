package winproc

import (
	"testing"
	"time"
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
