package main

import (
	"errors"

	"github.com/endless-net/client/internal/localipc"
)

var openPlatform = localipc.OpenDarwin

const platformHelp = ""

func platformCommand(args []string) (bool, error) {
	if len(args) == 1 && (args[0] == "--help" || args[0] == "help") {
		println("endlessnet up | status | down | --print-contract")
		return true, nil
	}
	if len(args) != 1 || args[0] != "up" && args[0] != "down" && args[0] != "status" && args[0] != "--print-contract" {
		return true, errors.New("используйте endlessnet up, status или down")
	}
	return false, nil
}
