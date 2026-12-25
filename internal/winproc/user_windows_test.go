package winproc

import (
	"testing"

	"golang.org/x/sys/windows"
)

// TestUserField_DomainAndAccount asserts that a successful lookup
// is show as the domain and account name
func TestUserField_DomainAndAccount(t *testing.T) {
	field := userField("alice", "WORKSTATION", "S-1-5-21-1-2-3-1001", nil)

	got, known := field.Get()
	if !known {
		t.Fatal("user known = false, want true")
	}
	if want := `WORKSTATION\alice`; got != want {
		t.Errorf("user = %q, want %q", got, want)
	}
}

// TestUserField_EmptyDomain asserts that an account with no domain
// is show without a leading backslash
func TestUserField_EmptyDomain(t *testing.T) {
	field := userField("Everyone", "", "S-1-1-0", nil)

	got, known := field.Get()
	if !known {
		t.Fatal("user known = false, want true")
	}
	if want := "Everyone"; got != want {
		t.Errorf("user = %q, want %q", got, want)
	}
}

// TestUserField_LookupFailed asserts that the SID is shown when
// no account name can be found
func TestUserField_LookupFailed(t *testing.T) {
	const sid = "S-1-5-21-1111111111-2222222222-3333333333-1001"

	field := userField("", "", sid, windows.ERROR_NONE_MAPPED)

	got, known := field.Get()
	if !known {
		t.Fatal("user known = false, want true")
	}
	if got != sid {
		t.Errorf("user = %q, want %q", got, sid)
	}
}
