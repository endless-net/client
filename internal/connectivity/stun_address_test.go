package connectivity

import "testing"

func TestSTUNAddress(t *testing.T) {
	for _, raw := range []string{"stun.example.org:3478", "edge-1.example:65535", "192.0.2.1:3478"} {
		if !validSTUNAddress(raw) {
			t.Errorf("rejected %q", raw)
		}
	}
	for _, raw := range []string{"host:3478", "stun.example:0", "stun.example:65536", "stun.example:03478", "stun.example", "stun:example.org:3478", "a..example:80", "-a.example:80", "[a.example]:80", "[::1]:3478", "999.1.2.3:3478", "127.0.0.1:3478", "a.example.:80", "*.example:3478"} {
		if validSTUNAddress(raw) {
			t.Errorf("accepted %q", raw)
		}
	}
}
