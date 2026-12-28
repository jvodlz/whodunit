package process

import (
	"slices"
	"testing"
)

// TestFindByName_PartialMatch checks that part of a name is enough to match
func TestFindByName_PartialMatch(t *testing.T) {
	processes := []Info{
		{PID: 100, Name: "node.exe"},
		{PID: 200, Name: "nodemon.exe"},
		{PID: 300, Name: "pwsh.exe"},
	}

	var got []string
	for _, info := range FindByName(processes, "node") {
		got = append(got, info.Name)
	}

	want := []string{"node.exe", "nodemon.exe"}
	if !slices.Equal(got, want) {
		t.Errorf("names = %q, want %q", got, want)
	}
}

// TestFindByName_DifferentCase checks that letter case is ignored
// and names are not changed
func TestFindByName_DifferentCase(t *testing.T) {
	processes := []Info{{PID: 100, Name: "Node.exe"}}

	got := FindByName(processes, "NODE")

	if len(got) != 1 || got[0].Name != "Node.exe" {
		t.Errorf("FindByName = %+v, want one process", got)
	}
}

// TestFindByName_EmptyTerm checks that an empty term matches nothing
func TestFindByName_EmptyTerm(t *testing.T) {
	processes := []Info{{PID: 100, Name: "node.exe"}}

	got := FindByName(processes, "")

	if len(got) != 0 {
		t.Errorf("FindByName = %+v, want no processes", got)
	}
}

// TestFindByName_SpacesAndAccents checks that case is ignored for accented letters
func TestFindByName_SpacesAndAccents(t *testing.T) {
	// u\00e9 is lower e aigu and \u00c9 is the upper
	processes := []Info{{PID: 100, Name: "caf\u00e9 tool.exe"}}

	got := FindByName(processes, "CAF\u00c9 T")

	if len(got) != 1 {
		t.Errorf("FindByName = %+v, want one process", got)
	}
}

// TestFindByName_SortedByNameThenPID checks that results have a predictable order
func TestFindByName_SortedByNameThenPID(t *testing.T) {
	processes := []Info{
		{PID: 30, Name: "Zed.exe"},
		{PID: 20, Name: "node.exe"},
		{PID: 10, Name: "Node.exe"},
		{PID: 40, Name: "alpha.exe"},
	}

	var got []uint32
	for _, info := range FindByName(processes, ".exe") {
		got = append(got, info.PID)
	}

	// alpha, then node entries by PID, then Zed
	want := []uint32{40, 10, 20, 30}
	if !slices.Equal(got, want) {
		t.Errorf("PIDs = %v, want %v", got, want)
	}
}
