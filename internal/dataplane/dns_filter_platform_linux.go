package dataplane

import (
	"os"
	"runtime"
	"strings"

	"golang.org/x/sys/unix"
)

func nativeDNSFilterPlatform() bool {
	raw, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return false
	}
	var u unix.Utsname
	if unix.Uname(&u) != nil {
		return false
	}
	return supportsUbuntuDNSFilter(runtime.GOARCH, unix.ByteSliceToString(u.Machine[:]), string(raw))
}

func supportsUbuntuDNSFilter(arch, machine, release string) bool {
	var id, version string
	for line := range strings.SplitSeq(release, "\n") {
		key, value, _ := strings.Cut(line, "=")
		value = strings.Trim(strings.TrimSpace(value), "\"'")
		switch key {
		case "ID":
			id = value
		case "VERSION_ID":
			version = value
		}
	}
	return arch == "amd64" && machine == "x86_64" && id == "ubuntu" && version == "26.04"
}
