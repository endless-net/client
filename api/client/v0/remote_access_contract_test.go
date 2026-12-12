package clientv0_test

import (
	"testing"

	clientv0 "github.com/endless-net/client/api/client/v0"
	remotev1 "github.com/endless-net/client/api/remote/v1"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func TestRemoteAccessRequiresEstablishedOwner(t *testing.T) {
	local := clientv0.File_client_v0_service_proto.Services().ByName("ClientService")
	for _, name := range []protoreflect.Name{
		"ListRemoteAccessOptions", "PrepareRemoteAccess", "SubmitRemoteAccessCode",
		"ActivateRemoteAccess", "GetRemoteAccessState", "OpenRemoteAccessStream", "CloseRemoteAccess", "WatchRemoteAssistance",
	} {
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

func TestRemoteAccessSnapshotFields(t *testing.T) {
	fields := (&clientv0.RemoteAccessSnapshot{}).ProtoReflect().Descriptor().Fields()
	names := []protoreflect.Name{"attempt_id", "session_id", "target", "target_server_name", "phase", "reason",
		"challenge_expires_at", "access_until", "close_accepted_at", "stop_confirmed_at"}
	if fields.Len() != len(names) {
		t.Fatalf("review public snapshot for disclosure: got %d fields", fields.Len())
	}
	for i, name := range names {
		if field := fields.ByNumber(protoreflect.FieldNumber(i + 1)); field == nil || field.Name() != name {
			t.Errorf("unexpected public snapshot field %d", i+1)
		}
	}
}

func TestWidgetBindingRequiresExplicitProfileAttemptAndSecret(t *testing.T) {
	const id = "611fb038-329c-4de5-872a-89bcab17287a"
	view := &clientv0.RemoteAccessView{Profile: &clientv0.ProfileRef{ProfileId: id}, AttemptId: id, ViewSecret: make([]byte, 32)}
	if !view.ValidBinding() {
		t.Fatal("valid view rejected")
	}
	for name, mutate := range map[string]func(*clientv0.RemoteAccessView){
		"implicit profile":        func(v *clientv0.RemoteAccessView) { v.Profile = nil },
		"wrong attempt":           func(v *clientv0.RemoteAccessView) { v.AttemptId = "bad" },
		"short secret":            func(v *clientv0.RemoteAccessView) { v.ViewSecret = v.ViewSecret[:31] },
		"unknown owner semantics": func(v *clientv0.RemoteAccessView) { v.Profile.ProtoReflect().SetUnknown([]byte{0x10, 1}) },
		"unknown view semantics":  func(v *clientv0.RemoteAccessView) { v.ProtoReflect().SetUnknown([]byte{0x20, 1}) },
	} {
		input := proto.Clone(view).(*clientv0.RemoteAccessView)
		mutate(input)
		if input.ValidBinding() {
			t.Errorf("accepted %s", name)
		}
	}
}
