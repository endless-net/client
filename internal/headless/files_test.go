package headless

import (
	"bytes"
	"context"
	"path/filepath"
	"strings"
	"testing"

	api "github.com/endless-net/client/api/client/v0"
	"google.golang.org/grpc"
)

type fileCLIUnit struct {
	FileClient
	accept *api.AcceptFileTransferRequest
}

func (*fileCLIUnit) GetStatus(context.Context, *api.GetStatusRequest, ...grpc.CallOption) (*api.GetStatusResponse, error) {
	return &api.GetStatusResponse{Status: &api.Status{ActiveProfileId: "profile", Metadata: &api.SnapshotMetadata{InstanceId: "instance", Revision: 7}}}, nil
}
func (f *fileCLIUnit) AcceptFileTransfer(_ context.Context, m *api.AcceptFileTransferRequest, _ ...grpc.CallOption) (*api.AcceptFileTransferResponse, error) {
	f.accept = m
	return &api.AcceptFileTransferResponse{Transfer: &api.FileDelivery{OperationId: m.OperationId, State: api.FileDeliveryState_FILE_DELIVERY_STATE_ACCEPTED, Sender: &api.FileRecipient{UserId: "sender"}, Recipient: &api.FileRecipient{UserId: "recipient"}, DisplayName: "document", SizeBytes: 7}}, nil
}
func TestFilesAcceptBindsDestinationWithoutReportingDelivery(t *testing.T) {
	const operation = "800f508d-dfd8-41c7-9283-46aea81fa175"
	const command = "a7ffa178-2829-4995-97a1-a6ad665131d3"
	c := new(fileCLIUnit)
	var out bytes.Buffer
	dest := filepath.Join(t.TempDir(), "choice")
	err := Files(t.Context(), c, []string{"accept", operation, dest, command}, &out)
	if err != nil || c.accept.GetLocalDestination() != dest || c.accept.GetCommandId() != command || c.accept.GetMutation().GetExpectedRevision() != 7 || c.accept.GetProfile().GetProfileId() != "profile" {
		t.Fatal("invalid acceptance", err, c.accept)
	}
	if !strings.Contains(out.String(), "Принято к сохранению") || strings.Contains(out.String(), "Доставлено") || !strings.Contains(out.String(), command) {
		t.Fatal(out.String())
	}
}
