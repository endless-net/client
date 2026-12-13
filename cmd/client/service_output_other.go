//go:build !windows

package main

import (
	"io"
	"os"
)

func commandOutput(string) io.Writer { return os.Stderr }
