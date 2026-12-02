package remotev1_test

import (
	"testing"

	remotev1 "github.com/endless-net/client/api/remote/v1"
)

func TestPeerHeadersAreBoundAndCannotCarryData(t *testing.T) {
	binding := &remotev1.RemoteAccessAttachment{SessionId: "session-A", StreamId: "stream-A"}
	req := &remotev1.ExchangeRemoteAccessRequest{Frame: &remotev1.ExchangeRemoteAccessRequest_Attach{Attach: binding}}
	res := &remotev1.ExchangeRemoteAccessResponse{Frame: &remotev1.ExchangeRemoteAccessResponse_Ready{Ready: binding}}
	for _, tc := range []struct {
		session, stream string
		valid           bool
	}{
		{"session-A", "stream-A", true}, {"session-B", "stream-A", false},
		{"session-A", "stream-B", false}, {"", "", false},
	} {
		if req.MatchesAttach(tc.session, tc.stream) != tc.valid || res.MatchesReady(tc.session, tc.stream) != tc.valid {
			t.Errorf("header binding for %q/%q", tc.session, tc.stream)
		}
	}
	if req.ValidDataFrame() || res.ValidDataFrame() {
		t.Fatal("a repeated header passed as data")
	}
	binding.ProtoReflect().SetUnknown([]byte{0x18, 0x01})
	if req.MatchesAttach("session-A", "stream-A") || res.MatchesReady("session-A", "stream-A") {
		t.Fatal("unknown attachment semantics accepted")
	}
}

func TestPeerPayloadBoundsAndFrameOrder(t *testing.T) {
	for _, size := range []int{0, 1, 65536, 65537} {
		payload := make([]byte, size)
		req := &remotev1.ExchangeRemoteAccessRequest{Frame: &remotev1.ExchangeRemoteAccessRequest_Data{Data: payload}}
		res := &remotev1.ExchangeRemoteAccessResponse{Frame: &remotev1.ExchangeRemoteAccessResponse_Data{Data: payload}}
		want := size == 1 || size == 65536
		if req.ValidDataFrame() != want || res.ValidDataFrame() != want {
			t.Errorf("unexpected payload validation for %d bytes", size)
		}
		if req.MatchesAttach("session", "stream") || res.MatchesReady("session", "stream") {
			t.Fatal("early data passed as a header")
		}
		req.ProtoReflect().SetUnknown([]byte{0x18, 0x01})
		res.ProtoReflect().SetUnknown([]byte{0x18, 0x01})
		if req.ValidDataFrame() || res.ValidDataFrame() {
			t.Fatal("unknown payload semantics accepted")
		}
	}
}
