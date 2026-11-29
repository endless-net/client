package dataplane

import (
	"testing"
	"time"

	"github.com/tailscale/wf"
)

func TestWFPSubscriptionTracksConsentRulesAndSession(t *testing.T) {
	for boundary, name := range []string{"consent", "rules", "session"} {
		t.Run(name, func(t *testing.T) {
			done := []chan struct{}{make(chan struct{}), make(chan struct{}), make(chan struct{})}
			registered, exited := make(chan struct{}), make(chan struct{})
			releases := 0
			go func() {
				defer close(exited)
				observeWFPSubscription(done[0], done[1], done[2], func() func() {
					close(registered)
					return func() { releases++ }
				})
			}()
			select {
			case <-registered:
			case <-time.After(time.Second):
				t.Fatal("subscription did not start")
			}
			close(done[boundary])
			select {
			case <-exited:
			case <-time.After(time.Second):
				t.Fatal("subscription outlived", name)
			}
			if releases != 1 {
				t.Fatal("release count", releases)
			}
			observeWFPSubscription(done[0], done[1], done[2], func() func() {
				t.Fatal("registered after", name)
				return nil
			})
		})
	}
}

func TestWFPFlowClassificationBindsDecisionAndDestinationPort(t *testing.T) {
	in := wfpDecision{layer: wf.LayerALEAuthRecvAcceptV4, ingress: true}
	out := wfpDecision{layer: wf.LayerALEAuthConnectV4, allow: true}
	o := wfpFlowObserver{
		scope:  &wfpEventScope{rules: map[uint64]wfpDecision{10: in, 11: out}},
		layers: map[wf.LayerID]uint16{in.layer: 7, out.layer: 8},
	}
	for _, tc := range []struct {
		name        string
		id          uint64
		layer       uint16
		flags, kind uint32
		protocol    uint8
		want        wfpDecision
		port        uint16
		transport   string
	}{
		{"ingress deny", 10, 7, 0x10f, 3, 17, in, 53, "udp"},
		{"egress allow", 11, 8, 0x117, 6, 6, out, 443, "tcp"},
		{"reauthorized egress allow", 11, 8, 0x317, 6, 6, out, 443, "tcp"},
		{"foreign filter", 12, 8, 0x117, 6, 6, wfpDecision{}, 0, ""},
		{"foreign layer", 11, 7, 0x117, 6, 6, wfpDecision{}, 0, ""},
		{"different decision", 11, 8, 0x117, 3, 6, wfpDecision{}, 0, ""},
		{"missing destination port", 11, 8, 0x10f, 6, 6, wfpDecision{}, 0, ""},
		{"missing IP version", 11, 8, 0x17, 6, 6, wfpDecision{}, 0, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := wfpClassifyEvent{flags: tc.flags, kind: tc.kind, protocol: tc.protocol, localPort: 53, remotePort: 443}
			e.classify = &wfpClassifyFields{filterID: tc.id, layerID: tc.layer}
			rule, port, protocol, ok := o.classification(&e)
			if ok != (tc.transport != "") || rule != tc.want || port != tc.port || protocol != tc.transport {
				t.Fatal(rule, port, protocol, ok)
			}
		})
	}
}
