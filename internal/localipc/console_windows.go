package localipc

import "golang.org/x/sys/windows"

func (p Principal) ActiveConsole() bool {
	return p.ConsoleSession != 0 && p.ConsoleSession != ^uint32(0) && p.ConsoleSession == windows.WTSGetActiveConsoleSessionId()
}
