//go:build !windows

package localipc

func (Principal) ActiveConsole() bool { return false }
