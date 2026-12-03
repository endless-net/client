package localapi

import (
	"context"
	"path/filepath"
	"testing"

	ipc "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/localipc"
	"github.com/endless-net/client/internal/state"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestStartFileBindsOwnerSelectionAndReplaysOneOperation(t *testing.T) {
	c, _, _, owner := revocationFixture(t)
	s, err := c.store.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	r := &ipc.StartFileTransferRequest{OperationId: "021bd239-ed77-4d22-a000-b3be4332597b", Mutation: connectionMutation(s.Revision),
		LocalSource: filepath.Join(t.TempDir(), "selected.txt"), Recipient: &ipc.FileRecipient{UserId: "friend", NodeId: "other"}}
	opens, commits, wakes := 0, 0, 0
	c.config.FileSource = func(_ context.Context, pr localipc.Principal, profile, op, path string) (string, uint64, func(bool), error) {
		opens++
		if pr != owner || profile != s.ActiveProfileID || op != r.OperationId || path != r.LocalSource {
			t.Fatal("wrong selection context")
		}
		return "file-id", 4, func(commit bool) {
			if commit {
				commits++
			}
		}, nil
	}
	c.config.NotifyFileSend = func() { wakes++ }
	if _, err = c.startFile(t.Context(), localipc.Principal{SID: "outsider"}, r); status.Code(err) != codes.PermissionDenied || opens != 0 {
		t.Fatal("outsider reached selection", err)
	}
	for range 2 {
		d, e := c.startFile(t.Context(), owner, r)
		if e != nil || d.State != ipc.FileDeliveryState_FILE_DELIVERY_STATE_PENDING || d.ReceivedLocalPath != "" {
			t.Fatal(d, e)
		}
	}
	if opens != 1 || commits != 1 || wakes != 1 {
		t.Fatal("duplicate dispatch", opens, commits, wakes)
	}
	r.Recipient.NodeId = "other-device"
	if _, e := c.startFile(t.Context(), owner, r); status.Code(e) != codes.FailedPrecondition || opens != 1 {
		t.Fatal("operation rebound", e)
	}
	s, err = c.store.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	send := s.Profiles[s.ActiveProfileID].OutgoingFiles[r.OperationId]
	if send.Source.Identity != "file-id" || send.Offer.Grant == "" || send.Offer.Resource == "" {
		t.Fatal("missing durable binding")
	}
	d, e := c.decideFile(t.Context(), owner, nil, connectionMutation(s.Revision), r.OperationId, "11618a95-4359-434c-a23b-d7f2e31ee18a", "", false)
	if e != nil || d.State != state.FileCancelled {
		t.Fatal("pre-dispatch cancel", d, e)
	}
}
