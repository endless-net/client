package dataplane

import (
	"debug/pe"
	"runtime"

	"golang.org/x/sys/windows"
)

func nativeDNSFilterPlatform() bool {
	var process, native uint16
	if windows.IsWow64Process2(windows.CurrentProcess(), &process, &native) != nil {
		return false
	}
	return supportsWindowsDNSFilter(runtime.GOARCH, native, windows.RtlGetVersion())
}

func supportsWindowsDNSFilter(arch string, native uint16, v *windows.OsVersionInfoEx) bool {
	const workstation = 1
	return arch == "amd64" && native == pe.IMAGE_FILE_MACHINE_AMD64 && v != nil && v.ProductType == workstation && v.MajorVersion == 10 && v.MinorVersion == 0 && v.BuildNumber >= 22000
}
