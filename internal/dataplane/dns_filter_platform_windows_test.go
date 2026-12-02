package dataplane

import (
	"debug/pe"
	"testing"

	"golang.org/x/sys/windows"
)

func TestDNSFilterRequiresWindows11NativeX64Workstation(t *testing.T) {
	for _, tc := range []struct {
		name, arch string
		machine    uint16
		build      uint32
		product    byte
		want       bool
	}{
		{"Windows 11", "amd64", pe.IMAGE_FILE_MACHINE_AMD64, 22000, 1, true},
		{"Windows 10", "amd64", pe.IMAGE_FILE_MACHINE_AMD64, 19045, 1, false},
		{"Server", "amd64", pe.IMAGE_FILE_MACHINE_AMD64, 26100, 3, false},
		{"Windows 11 ARM", "arm64", pe.IMAGE_FILE_MACHINE_ARM64, 26100, 1, false},
		{"emulated x64", "amd64", pe.IMAGE_FILE_MACHINE_ARM64, 26100, 1, false},
	} {
		if got := supportsWindowsDNSFilter(tc.arch, tc.machine, &windows.OsVersionInfoEx{MajorVersion: 10, MinorVersion: 0, BuildNumber: tc.build, ProductType: tc.product}); got != tc.want {
			t.Fatal(tc.name, got)
		}
	}
}
