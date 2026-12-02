package app

import (
	"errors"
	"strconv"
)

const DefaultListenPort = 52888

var errListenPortConfig = errors.New("invalid UDP listen port setting")

// ParseListenPort reads the service setting. A zero port uses automatic
// binding, with the last successful port preferred unless random is set.
func ParseListenPort(value string) (port uint16, random bool, err error) {
	switch value {
	case "", "auto":
		return 0, false, nil
	case "default":
		return DefaultListenPort, false, nil
	case "random":
		return 0, true, nil
	}
	n, err := strconv.ParseUint(value, 10, 16)
	if err != nil {
		return 0, false, errListenPortConfig
	}
	return uint16(n), false, nil
}
