package control

import (
	"testing"

	ipc "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
)

func TestFolderGrantProjectionBindsViewAndKeepsAppliedRevision(t *testing.T) {
	g := &wire.FileGrant{GrantId: "800f508d-dfd8-41c7-9283-46aea81fa175", ResourceId: "11618a95-4359-434c-a23b-d7f2e31ee18a", AccountId: "a", NetworkId: "n", OwnerNodeId: "host", OwnerUserId: "owner", RecipientUserId: "friend", RecipientNodeId: "client", Revision: 2, AppliedRevision: 1, Mode: wire.FileGrantMode_FILE_GRANT_MODE_READ}
	p := state.Profile{Attempt: &enrollment.Attempt{NodeID: "client", AccountID: "a", NetworkID: "n"}}
	v, e := folderProjection(g, p, "friend", false)
	if e != nil || v.Mode != ipc.FolderAccessMode_FOLDER_ACCESS_MODE_READ || v.AppliedRevision != 1 || v.Revision != 2 {
		t.Fatal(v, e)
	}
	if v, e := folderProjection(g, p, "other", false); v != nil || e == nil {
		t.Fatal("foreign recipient")
	}
	if v, e := folderProjection(g, p, "friend", true); v != nil || e == nil {
		t.Fatal("recipient obtained owner view")
	}
	p.Attempt.NodeID = "other"
	if v, e := folderProjection(g, p, "friend", false); v != nil || e == nil {
		t.Fatal("wrong device")
	}
	p.Attempt.NodeID = "host"
	g.Mode = wire.FileGrantMode_FILE_GRANT_MODE_RECEIVE
	if v, e := folderProjection(g, p, "owner", true); v != nil || e != nil {
		t.Fatal("single file listed as folder", v, e)
	}
}
