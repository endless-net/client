package app

import "testing"

func TestParseListenPort(t *testing.T) {
	for _, tt := range []struct {
		setting string
		port    uint16
		random  bool
		invalid bool
	}{
		{setting: ""},
		{setting: "auto"},
		{setting: "0"},
		{setting: "default", port: 52888},
		{setting: "random", random: true},
		{setting: "53000", port: 53000},
		{setting: "65536", invalid: true},
		{setting: "ephemeral", invalid: true},
	} {
		port, random, err := ParseListenPort(tt.setting)
		if port != tt.port || random != tt.random || (err != nil) != tt.invalid {
			t.Errorf("%q: port=%d, random=%t, err=%v", tt.setting, port, random, err)
		}
	}
}
