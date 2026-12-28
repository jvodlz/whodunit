package process

import (
	"cmp"
	"slices"
	"strings"
)

// FindByName returns the process whose names contain term, ignoring case
// Sorted by name, then PID. Empty term matches nothing
func FindByName(processes []Info, term string) []Info {
	if term == "" {
		return nil
	}
	wanted := strings.ToLower(term)

	var matches []Info
	for _, info := range processes {
		if strings.Contains(strings.ToLower(info.Name), wanted) {
			matches = append(matches, info)
		}
	}

	slices.SortFunc(matches, func(first, second Info) int {
		return cmp.Or(
			cmp.Compare(strings.ToLower(first.Name), strings.ToLower(second.Name)),
			cmp.Compare(first.PID, second.PID),
		)
	})

	return matches
}
