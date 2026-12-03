package control

import (
	"net/http"
	"testing"
	"time"

	"github.com/endless-net/client/internal/enrollment"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	rpc "github.com/endless-net/coordinator/api/publicquery/v1/publicqueryv1connect"
	"google.golang.org/protobuf/proto"
)

func TestFolderRecipientChecksOneGrantWithoutLearningOtherEntries(t *testing.T) {
	f := newRegistrationFixture(t)
	p := f.p
	p.Attempt.Phase, p.Attempt.NodeID = enrollment.Registered, "reader-node"
	p.Secrets.SessionID, p.Secrets.UserID = "sid", "reader"
	const operation = "b45ce6bf-9ef9-417e-8bce-87f2ea31076d"
	const grant = "d7ad5a30-3aa8-41ef-8ed9-a4932bf2e220"
	lookup := &wire.FolderGrantLookup{OperationId: operation, GrantId: grant, ExpectedRevision: 3, Action: wire.FileOperationAction_FILE_OPERATION_ACTION_DELETE}
	result := &wire.ListFileGrantsResponse{}
	calls := 0
	client, err := NewFileGrants(&http.Client{Transport: transport(func(r *http.Request) (*http.Response, error) {
		calls++
		req := new(wire.ListFileGrantsRequest)
		readRPC(t, r, req)
		if r.URL.Path != rpc.FileGrantServiceListFileGrantsProcedure || r.Header.Get("Authorization") != "Bearer "+p.Secrets.Access ||
			req.AccountId != p.Attempt.AccountID || req.NetworkId != p.Attempt.NetworkID || req.NodeId != p.Attempt.NodeID ||
			req.View != wire.FileGrantView_FILE_GRANT_VIEW_RECEIVED || req.PageToken != "" || req.PageSize != 0 || !proto.Equal(req.Lookup, lookup) {
			t.Fatal("unexpected exact lookup")
		}
		return rpcResponse(t, r, result), nil
	})}, staticAnnouncement{f.announcement}, 65536, func() time.Time { return f.now })
	if err != nil {
		t.Fatal(err)
	}
	resolve := func() (FileAccess, error) {
		return client.ResolveFolder(t.Context(), p, operation, grant, 3, p.Attempt.NodeID, lookup.Action, false, 5)
	}
	if a, e := resolve(); a != (FileAccess{}) || e != ErrTargetDenied || calls != 1 {
		t.Fatal("empty response", a, e, calls)
	}
	g := &wire.FileGrant{GrantId: grant, ResourceId: "8083f96e-271c-41f5-85b1-ad8689fbc68a", Revision: 3, OwnerUserId: "owner", OwnerNodeId: "host", RecipientUserId: "reader",
		AccountId: p.Attempt.AccountID, NetworkId: p.Attempt.NetworkID, Mode: wire.FileGrantMode_FILE_GRANT_MODE_READ_WRITE}
	result.Grants = []*wire.FileGrant{g}
	if a, e := resolve(); e != nil || a.Grant != grant || a.OwnerNode != g.OwnerNodeId || a.Action != lookup.Action {
		t.Fatal("valid result", a, e)
	}
	g.GrantId = operation
	if a, e := resolve(); e != ErrTargetProtocol || a != (FileAccess{}) {
		t.Fatal("unrequested grant", a, e)
	}
	g.GrantId = grant
	result.NextPageToken = "unexpected"
	if a, e := resolve(); e != ErrTargetProtocol || a != (FileAccess{}) || calls != 4 {
		t.Fatal("paginated result", a, e, calls)
	}
}
