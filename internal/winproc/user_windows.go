package winproc

import (
	"github.com/jvodlz/whodunit/internal/process"
	"golang.org/x/sys/windows"
)

// userField turns the result of an account lookup into the user of a process
func userField(account, domain, sid string, lookupErr error) process.Field[string] {
	if lookupErr != nil {
		return process.Observed(sid)
	}
	if domain == "" {
		return process.Observed(account)
	}
	return process.Observed(domain + `\` + account)
}

// readUser returns the account that the process behind
// processHandle reuns as
func readUser(processHandle windows.Handle) process.Field[string] {
	const unreadableUser = "user could not be read"

	var token windows.Token
	if err := windows.OpenProcessToken(processHandle, windows.TOKEN_QUERY, &token); err != nil {
		return process.Unknown[string](unreadableUser)
	}
	defer func() { _ = token.Close() }()

	tokenUser, err := token.GetTokenUser()
	if err != nil {
		return process.Unknown[string](unreadableUser)
	}

	sid := tokenUser.User.Sid
	account, domain, _, err := sid.LookupAccount("")
	return userField(account, domain, sid.String(), err)
}
