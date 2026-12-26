package clientv0_test

import (
	"bytes"
	"testing"

	clientv0 "github.com/endless-net/client/api/client/v0"
	remotev1 "github.com/endless-net/client/api/remote/v1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func TestRemoteAccessRequiresEstablishedOwner(t *testing.T) {
	local := clientv0.File_client_v0_service_proto.Services().ByName("ClientService")
	for _, name := range []protoreflect.Name{"WatchRemoteAssistance"} {
		method := local.Methods().ByName(name)
		if method == nil || proto.GetExtension(method.Options(), clientv0.E_Access) != clientv0.Access_ACCESS_OWNER ||
			proto.GetExtension(method.Options(), clientv0.E_AllowsInitialOwnershipClaim) != false {
			t.Errorf("%s must require the established owner", name)
		}
	}
	peer := remotev1.File_client_remote_v1_remote_access_proto.Services().ByName("RemoteAccessPeerService")
	exchange := peer.Methods().ByName("ExchangeRemoteAccess")
	if local.Methods().ByName("ExchangeRemoteAccess") != nil || peer.Methods().Len() != 1 ||
		exchange == nil || !exchange.IsStreamingClient() || !exchange.IsStreamingServer() {
		t.Fatal("peer channel boundary changed")
	}
}

func TestCoreBoundary(t *testing.T) {
	core := clientv0.File_client_v0_core_proto.Services().ByName("CoreService")
	const (
		shell = clientv0.LaunchCaller_LAUNCH_CALLER_SHELL
		app   = clientv0.LaunchCaller_LAUNCH_CALLER_APPLICATION
		both  = clientv0.LaunchCaller_LAUNCH_CALLER_PARTICIPANT
	)
	want := map[protoreflect.Name]clientv0.LaunchCaller{
		"ListDeviceResources": shell, "BindLaunch": shell, "PrepareAccess": app, "WatchAccess": both,
		"GetConfirmation": shell, "ConfirmAccess": shell, "OpenStream": app, "CloseAccess": both,
	}
	if core.Methods().Len() != len(want) {
		t.Fatal("unexpected surface")
	}
	for name, role := range want {
		m := core.Methods().ByName(name)
		if m == nil || proto.GetExtension(m.Options(), clientv0.E_LaunchCaller) != role ||
			proto.GetExtension(m.Options(), clientv0.E_Access) != clientv0.Access_ACCESS_OWNER ||
			m.IsStreamingClient() != (name == "OpenStream") || m.IsStreamingServer() != (name == "OpenStream" || name == "WatchAccess") {
			t.Errorf("unsafe boundary: %s", name)
		}
	}
	for _, msg := range []proto.Message{&clientv0.PrepareAccessRequest{}, &clientv0.OpenStreamRequest{}, &clientv0.AccessSnapshot{}} {
		fields := msg.ProtoReflect().Descriptor().Fields()
		for _, name := range []protoreflect.Name{"port", "address", "protocol", "target", "totp_code", "attach_secret"} {
			if fields.ByName(name) != nil {
				t.Errorf("%T exposes %s", msg, name)
			}
		}
	}
}

func TestStreamBindingRequiresExplicitProfileAttemptAndSecret(t *testing.T) {
	const id = "611fb038-329c-4de5-872a-89bcab17287a"
	view := &clientv0.StreamAttachment{Profile: &clientv0.ProfileRef{ProfileId: id}, AttemptId: id, AttachSecret: bytes.Repeat([]byte{7}, 32)}
	if !view.ValidBinding() {
		t.Fatal("valid view rejected")
	}
	for name, mutate := range map[string]func(*clientv0.StreamAttachment){
		"implicit profile":        func(v *clientv0.StreamAttachment) { v.Profile = nil },
		"wrong attempt":           func(v *clientv0.StreamAttachment) { v.AttemptId = "bad" },
		"zero secret":             func(v *clientv0.StreamAttachment) { clear(v.AttachSecret) },
		"short secret":            func(v *clientv0.StreamAttachment) { v.AttachSecret = v.AttachSecret[:31] },
		"unknown owner semantics": func(v *clientv0.StreamAttachment) { v.Profile.ProtoReflect().SetUnknown([]byte{0x10, 1}) },
		"unknown view semantics":  func(v *clientv0.StreamAttachment) { v.ProtoReflect().SetUnknown([]byte{0x20, 1}) },
	} {
		input := proto.Clone(view).(*clientv0.StreamAttachment)
		mutate(input)
		if input.ValidBinding() {
			t.Errorf("accepted %s", name)
		}
	}
}

func TestProofBoundToPhaseAndRevision(t *testing.T) {
	state := &clientv0.AccessSnapshot{AttemptId: "attempt", Revision: 2, Phase: clientv0.AccessPhase_ACCESS_PHASE_AWAITING_STEP_UP}
	req := &clientv0.ConfirmAccessRequest{AttemptId: "attempt", RequestId: "request", ExpectedRevision: 2}
	for _, code := range []string{"", "12345", "12345a", "012345"} {
		req.Proof = &clientv0.ConfirmAccessRequest_TotpCode{TotpCode: code}
		if req.ValidProof(state) != (code == "012345") {
			t.Fatal("wrong code shape accepted or valid code rejected")
		}
	}
	req.Proof = &clientv0.ConfirmAccessRequest_ApproveStart{ApproveStart: true}
	if req.ValidProof(state) {
		t.Fatal("approval cannot replace step-up")
	}
	state.Phase = clientv0.AccessPhase_ACCESS_PHASE_AWAITING_START
	if !req.ValidProof(state) {
		t.Fatal("explicit approval denied")
	}
	state.Revision++
	if req.ValidProof(state) {
		t.Fatal("stale confirmation accepted")
	}
	state.Revision--
	state.Phase = clientv0.AccessPhase_ACCESS_PHASE_CLOSED
	if req.ValidProof(state) {
		t.Fatal("closed attempt reopened")
	}
}
