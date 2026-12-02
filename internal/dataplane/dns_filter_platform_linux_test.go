package dataplane

import "testing"

func TestDNSFilterRequiresUbuntu2604NativeAMD64(t *testing.T) {
	const ubuntu = "ID=ubuntu\nVERSION_ID=\"26.04\"\n"
	for _, tc := range []struct {
		name, arch, machine, release string
		want                         bool
	}{
		{"supported", "amd64", "x86_64", ubuntu, true},
		{"previous", "amd64", "x86_64", "ID=ubuntu\nVERSION_ID=24.04", false},
		{"derivative", "amd64", "x86_64", "ID=other\nID_LIKE=ubuntu\nVERSION_ID=26.04", false},
		{"emulated", "amd64", "aarch64", ubuntu, false},
		{"missing", "amd64", "x86_64", "", false},
	} {
		if got := supportsUbuntuDNSFilter(tc.arch, tc.machine, tc.release); got != tc.want {
			t.Fatal(tc.name, got)
		}
	}
}
