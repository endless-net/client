package control

import (
	"bytes"
	"testing"
	"time"

	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	"google.golang.org/protobuf/proto"
)

func TestFileReportContainsOnlyBoundReceiverOutcome(t *testing.T) {
	now := time.Now()
	o := state.FileOffer{Operation: "021bd239-ed77-4d22-a000-b3be4332597b", Grant: "11618a95-4359-434c-a23b-d7f2e31ee18a", Resource: "c27eaa4f-39ac-4c33-a4a1-a4363aad8a3c", Revision: 2, Account: "account", Network: "network", SenderUser: "sender", SenderNode: "from", RecipientUser: "receiver", RecipientNode: "to", Name: "private-name", Size: 42}
	p := state.Profile{Attempt: &enrollment.Attempt{Phase: enrollment.Registered, AccountID: o.Account, NetworkID: o.Network, NodeID: o.RecipientNode}, Secrets: state.RemoteSecrets{Access: "secret-bearer", SessionExpiresAt: now.Add(time.Minute), UserID: o.RecipientUser}}
	r := state.FileReceipt{Offer: o, Destination: "private-path", State: state.FileDelivered}
	req, expected, err := receiptRequest(p, r, now)
	if err != nil || req.EventId != o.Operation || req.Result != wire.FileOperationResult_FILE_OPERATION_RESULT_COMPLETED || expected != wire.FileOperationState_FILE_OPERATION_STATE_COMPLETED {
		t.Fatal("lost completion", err)
	}
	data, err := proto.Marshal(req)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{o.Name, r.Destination, p.Secrets.Access, o.SenderUser, o.RecipientUser} {
		if bytes.Contains(data, []byte(s)) {
			t.Fatal("private data in audit")
		}
	}
	op := &wire.FileOperation{OperationId: o.Operation, GrantId: o.Grant, ResourceId: o.Resource, GrantRevision: o.Revision, OwnerNodeId: o.SenderNode, RecipientNodeId: o.RecipientNode, Action: wire.FileOperationAction_FILE_OPERATION_ACTION_RECEIVE}
	if !matchingTransfer(o, op) {
		t.Fatal("correct participant binding rejected")
	}
	for _, change := range []func(*wire.FileOperation){func(v *wire.FileOperation) { v.GrantRevision++ }, func(v *wire.FileOperation) { v.RecipientNodeId = o.SenderNode }, func(v *wire.FileOperation) { v.Action = wire.FileOperationAction_FILE_OPERATION_ACTION_READ }} {
		wrong := proto.CloneOf(op)
		change(wrong)
		if matchingTransfer(o, wrong) {
			t.Fatal("unrelated receipt accepted")
		}
	}
	r.State = state.FileAccepted
	if _, _, err := receiptRequest(p, r, now); err == nil {
		t.Fatal("acceptance reported as delivery")
	}
	r.State = state.FileCancelled
	r.CancelCommand = "f574116c-40a1-4811-a564-5b382093775c"
	req, _, err = receiptRequest(p, r, now)
	if err != nil || req.EventId != r.CancelCommand || req.Result != wire.FileOperationResult_FILE_OPERATION_RESULT_CANCELLED {
		t.Fatal("decline", err)
	}
	p.Attempt.NodeID = "foreign"
	if _, _, err = receiptRequest(p, r, now); err == nil {
		t.Fatal("unrelated registration could report")
	}
}
