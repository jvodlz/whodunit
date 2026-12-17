/* Package process describes processes and how they are related. */
package process

import "time"

type Field[T any] struct {
	value  T
	known  bool
	reason string
}

// Observed returns a field holding a value that was read successfully. Fields are private.
func Observed[T any](value T) Field[T] {
	return Field[T]{value: value, known: true}
}

// Unknown returns a field that could not be read, and says why.
func Unknown[T any](reason string) Field[T] {
	return Field[T]{reason: reason}
}

func (field Field[T]) Get() (T, bool) {
	return field.value, field.known
}

// Reason explains why the value is unknown.
func (field Field[T]) Reason() string {
	return field.reason
}

// Info describes one process at the moment it was inspected.
type Info struct {
	PID         uint32
	PPID        uint32
	Name        string
	Created     Field[time.Time]
	Path        Field[string]
	CommandLine Field[string]
	User        Field[string]
}
