package localipc

import (
	"context"
	"unsafe"

	"golang.org/x/sys/windows"
)

// BindLoggedInDirectory retains an impersonation-only handle for the fixed
// directory operation. The WTS primary token is closed before returning.
func BindLoggedInDirectory(ctx context.Context, owner string, access func() error) (func() error, func(), error) {
	want, err := windows.StringToSid(owner)
	if err != nil || want.String() != owner || access == nil || ctx.Err() != nil {
		return nil, nil, errPipe
	}
	var sessions *windows.WTS_SESSION_INFO
	var count uint32
	if windows.WTSEnumerateSessions(0, 0, 1, &sessions, &count) != nil {
		return nil, nil, errPipe
	}
	defer windows.WTSFreeMemory(uintptr(unsafe.Pointer(sessions)))
	for _, session := range unsafe.Slice(sessions, count) {
		if ctx.Err() != nil {
			break
		}
		if !folderLoginSession(session) {
			continue
		}
		token, err := sessionDirectoryToken(session.SessionID, want)
		if err == nil {
			bound := &fileCallerToken{token: token, refs: 1}
			return func() error { return bound.selectFile(access) }, bound.close, nil
		}
	}
	return nil, nil, errPipe
}

func folderLoginSession(session windows.WTS_SESSION_INFO) bool {
	return session.SessionID != 0 && (session.State == windows.WTSActive || session.State == windows.WTSDisconnected)
}

func sessionDirectoryToken(session uint32, want *windows.SID) (windows.Token, error) {
	var login windows.Token
	if windows.WTSQueryUserToken(session, &login) != nil {
		return 0, errPipe
	}
	defer func() { _ = login.Close() }()
	if !directoryTokenOwner(login, want) {
		return 0, errPipe
	}
	token := login
	var elevation, size uint32
	if windows.GetTokenInformation(login, windows.TokenElevationType, (*byte)(unsafe.Pointer(&elevation)), 4, &size) != nil || size != 4 {
		return 0, errPipe
	}
	// TokenElevationTypeFull is the elevated half of a split user token.
	switch elevation {
	case 1, 3: // Default or limited.
	case 2:
		limited, err := login.GetLinkedToken()
		if err != nil {
			return 0, errPipe
		}
		defer func() { _ = limited.Close() }()
		if !directoryTokenOwner(limited, want) {
			return 0, errPipe
		}
		token = limited
	default:
		return 0, errPipe
	}
	var result windows.Token
	if windows.DuplicateTokenEx(token, windows.TOKEN_IMPERSONATE, nil, windows.SecurityImpersonation, windows.TokenImpersonation, &result) != nil {
		return 0, errPipe
	}
	return result, nil
}

func directoryTokenOwner(token windows.Token, want *windows.SID) bool {
	user, err := token.GetTokenUser()
	return err == nil && user.User.Sid.Equals(want) && !want.IsWellKnown(windows.WinLocalSystemSid) &&
		!want.IsWellKnown(windows.WinLocalServiceSid) && !want.IsWellKnown(windows.WinNetworkServiceSid)
}
