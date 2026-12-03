package control

import (
	"testing"
	"time"

	ipc "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestFolderAccessRequiresCurrentHumanDeviceRevisionAndMode(t *testing.T) {
	const id = "17e4a509-0d50-460c-8c75-e29f4dd5e94b"
	now := time.Now()
	p := state.Profile{Attempt: &enrollment.Attempt{Phase: enrollment.Registered, AccountID: "account", NetworkID: "network", NodeID: "reader"}, Secrets: state.RemoteSecrets{UserID: "friend", Access: "access", SessionExpiresAt: now.Add(time.Hour)}}
	g := &ipc.SharedFolderGrant{GrantId: "01c2e94d-ce27-43fd-b3e2-05e7487ff81b", FolderId: "dc28c3ad-29af-44e8-9c20-1dbe6648d650", Revision: 4, Owner: &ipc.FileRecipient{UserId: "publisher", NodeId: "host"}, Recipient: &ipc.FileRecipient{UserId: "friend"}, Mode: ipc.FolderAccessMode_FOLDER_ACCESS_MODE_READ}
	list := wire.FileOperationAction_FILE_OPERATION_ACTION_LIST
	resolve := func(rev uint64, action wire.FileOperationAction) bool {
		_, e := folderAccess(p, g, id, rev, "reader", action, false, now)
		return e == nil
	}
	if !resolve(4, list) || resolve(3, list) || resolve(4, wire.FileOperationAction_FILE_OPERATION_ACTION_CREATE) {
		t.Fatal("recipient, revision or mode")
	}
	refused, e := folderAccess(p, g, id, 4, "reader", wire.FileOperationAction_FILE_OPERATION_ACTION_DELETE, false, now)
	if e != ErrTargetDenied || refused != (FileAccess{}) {
		t.Fatal("refused write returned an admission", refused, e)
	}
	g.Mode = ipc.FolderAccessMode_FOLDER_ACCESS_MODE_READ_WRITE
	if !resolve(4, wire.FileOperationAction_FILE_OPERATION_ACTION_CREATE) {
		t.Fatal("write grant denied")
	}
	g.Recipient.NodeId = "other"
	if resolve(4, list) {
		t.Fatal("wrong device")
	}
	g.Recipient.NodeId = "reader"
	g.Recipient.UserId = "other"
	if resolve(4, list) {
		t.Fatal("wrong user")
	}
	g.Recipient.UserId = "friend"
	g.RevokedAt = timestamppb.New(now)
	if resolve(4, list) {
		t.Fatal("revoked")
	}
	g.RevokedAt = nil
	g.ExpiresAt = timestamppb.New(now)
	if resolve(4, list) {
		t.Fatal("expired")
	}
	g.ExpiresAt = nil
	p.Attempt.NodeID = "host"
	p.Secrets.UserID = "publisher"
	if _, e := folderAccess(p, g, id, 4, "reader", list, true, now); e == nil {
		t.Fatal("missing owner root")
	}
	p.SharedRoots = map[string]state.FolderRoot{g.FolderId: {Account: "account", Network: "network", Node: "host", User: "publisher"}}
	a, e := folderAccess(p, g, id, 4, "reader", list, true, now)
	if e != nil || a.OwnerNode != "host" || a.RecipientNode != "reader" {
		t.Fatal("owner tuple", e)
	}
}
