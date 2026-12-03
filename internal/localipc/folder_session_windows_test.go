package localipc

import (
	"testing"

	"golang.org/x/sys/windows"
)

func TestDirectoryTokenMustBelongToSavedOwner(t *testing.T) {
	token := windows.GetCurrentProcessToken()
	user, err := token.GetTokenUser()
	if err != nil {
		t.Fatal(err)
	}
	for _, kind := range []windows.WELL_KNOWN_SID_TYPE{windows.WinLocalSystemSid, windows.WinLocalServiceSid, windows.WinNetworkServiceSid, windows.WinBuiltinGuestsSid} {
		sid, err := windows.CreateWellKnownSid(kind)
		if err != nil || directoryTokenOwner(token, sid) {
			t.Fatal("accepted non-owner SID", kind, err)
		}
	}
	sid := user.User.Sid
	if !sid.IsWellKnown(windows.WinLocalSystemSid) && !sid.IsWellKnown(windows.WinNetworkServiceSid) && !sid.IsWellKnown(windows.WinLocalServiceSid) && !directoryTokenOwner(token, sid) {
		t.Fatal("refused the logged-in owner")
	}
}

func TestDirectoryAcceptsOnlyLoggedInWindowsSessions(t *testing.T) {
	for _, tc := range []struct {
		id, state uint32
		want      bool
	}{
		{0, windows.WTSActive, false}, {1, windows.WTSListen, false},
		{2, windows.WTSConnected, false}, {3, windows.WTSInit, false},
		{4, windows.WTSActive, true}, {5, windows.WTSDisconnected, true},
	} {
		if got := folderLoginSession(windows.WTS_SESSION_INFO{SessionID: tc.id, State: tc.state}); got != tc.want {
			t.Fatal(tc, got)
		}
	}
}
