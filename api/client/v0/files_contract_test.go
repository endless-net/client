package clientv0_test

import (
	"testing"

	filesv1 "github.com/endless-net/client/api/client/files/v1"
	clientv0 "github.com/endless-net/client/api/client/v0"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

func TestFileLocalMethodsRequireExistingOwner(t *testing.T) {
	svc := clientv0.File_client_v0_service_proto.Services().ByName("ClientService")
	for _, name := range []protoreflect.Name{
		"StartFileTransfer", "AcceptFileTransfer", "GetFileTransfer", "ListFileTransfers", "CancelFileTransfer",
		"SetSharedFolderGrant", "RevokeSharedFolderGrant", "ListSharedFolderGrants",
		"ListSharedFolderEntries", "StartSharedFileOperation", "GetSharedFileResult",
	} {
		method := svc.Methods().ByName(name)
		if method == nil {
			t.Fatalf("missing local method %s", name)
		}
		if proto.GetExtension(method.Options(), clientv0.E_Access) != clientv0.Access_ACCESS_OWNER ||
			proto.GetExtension(method.Options(), clientv0.E_AllowsInitialOwnershipClaim) != false {
			t.Errorf("%s must require an established owner", name)
		}
	}
}

func TestFilePayloadIsStreamedOnlyOnThePeerService(t *testing.T) {
	svc := filesv1.File_client_files_v1_exchange_proto.Services().ByName("FileExchangeService")
	offer := svc.Methods().ByName("OfferFile")
	if offer == nil || offer.IsStreamingClient() || offer.IsStreamingServer() || offer.Input().Fields().Len() != 3 ||
		offer.Input().Fields().ByName("binding") == nil || offer.Input().Fields().ByName("file") == nil ||
		offer.Input().Fields().ByName("size_bytes") == nil || offer.Output().Fields().Len() != 1 {
		t.Fatal("offer must carry only binding, display metadata and size and return only a decision")
	}
	write := svc.Methods().ByName("WriteFile")
	read := svc.Methods().ByName("ReadFile")
	if !write.IsStreamingClient() || write.IsStreamingServer() || read.IsStreamingClient() || !read.IsStreamingServer() {
		t.Fatal("file content must be streamed in the direction of the operation")
	}
	header := &filesv1.FileWriteHeader{
		Binding:   &filesv1.FileOperationBinding{OperationId: "transfer", GrantId: "grant", ResourceId: "resource", GrantRevision: 3},
		SizeBytes: 1 << 30, Target: &filesv1.FileWriteHeader_Transfer{Transfer: &filesv1.OfferedFile{DisplayName: "report"}},
	}
	data, err := proto.Marshal(header)
	if err != nil {
		t.Fatal(err)
	}
	var got filesv1.FileWriteHeader
	if err := proto.Unmarshal(data, &got); err != nil || !proto.Equal(header, &got) {
		t.Fatalf("lost transfer binding or size: %v", err)
	}
}
