//go:build !windows && !linux

package app

func platformPosture() (string, string, string) { return "", "", "" }

func scanProcesses(func(string, string)) bool { return false }
