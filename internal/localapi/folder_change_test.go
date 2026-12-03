package localapi

import (
	"context"
	"path/filepath"
	"testing"

	ipc "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/fileexchange"
	"github.com/endless-net/client/internal/localipc"
	"github.com/endless-net/client/internal/state"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type unusedFolderRPC struct{ FolderGrants }

func TestFolderIntentBindsOneRootToTheOriginalOwnersCommand(t *testing.T) {
	c, _, _, owner := revocationFixture(t)
	s, err := c.store.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	r := &ipc.SetSharedFolderGrantRequest{CommandId: "021bd239-ed77-4d22-a000-b3be4332597b", FolderId: "11618a95-4359-434c-a23b-d7f2e31ee18a", LocalFolder: filepath.Join(t.TempDir(), "root"), Mode: ipc.FolderAccessMode_FOLDER_ACCESS_MODE_READ}
	c.config.FileGrants = unusedFolderRPC{}
	opened := 0
	osOwner := "verified-os-user"
	available := false
	c.config.PublishSharedRoot = func(string, string, state.FolderRoot, *fileexchange.Directory) { available = true }
	c.config.RestoreSharedRoot = func(_ context.Context, p state.Profile, folder string, open func() (*fileexchange.Directory, error)) error {
		if folder != r.FolderId || p.SharedRoots[folder].OSOwner != "verified-os-user" {
			t.Fatal("replay lost the saved selection")
		}
		if !available {
			d, err := open()
			if err != nil {
				return err
			}
			d.Close()
			available = true
		}
		return nil
	}
	c.config.OpenSharedRoot = func(_ context.Context, pr localipc.Principal, path string) (*fileexchange.Directory, error) {
		if pr != owner || path != r.LocalFolder {
			t.Fatal("unexpected selection")
		}
		opened++
		return &fileexchange.Directory{Identity: "unit-root", OSOwner: osOwner, Close: func() {}}, nil
	}
	m := connectionMutation(s.Revision)
	intent := func(pr localipc.Principal) error {
		_, err := c.folderIntentAs(t.Context(), pr, nil, m, r.CommandId, r, r.FolderId, r.LocalFolder)
		return err
	}
	if err := intent(localipc.Principal{SID: "foreign"}); status.Code(err) != codes.PermissionDenied || opened != 0 {
		t.Fatal("foreign owner", err)
	}
	for range 2 {
		if err := intent(owner); err != nil {
			t.Fatal(err)
		}
	}
	if opened != 1 {
		t.Fatal("command reopened its root", opened)
	}
	before, err := c.store.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	available = false
	if err := intent(owner); err != nil || opened != 2 || !available {
		t.Fatal("replay after service restart", err, opened)
	}
	after, err := c.store.Load(t.Context())
	if err != nil || after.Revision != before.Revision || len(after.Profiles[after.ActiveProfileID].FolderCommands) != 1 {
		t.Fatal("replay changed durable state", err)
	}
	r.Mode = ipc.FolderAccessMode_FOLDER_ACCESS_MODE_READ_WRITE
	if err := intent(owner); status.Code(err) != codes.FailedPrecondition {
		t.Fatal("changed replay", err)
	}
	s, err = c.store.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	m = connectionMutation(s.Revision)
	r.CommandId = "c27eaa4f-39ac-4c33-a4a1-a4363aad8a3c"
	osOwner = "different-os-user"
	if err := intent(owner); status.Code(err) != codes.FailedPrecondition || opened != 3 {
		t.Fatal("rebound operating system identity", err)
	}
	r.LocalFolder = filepath.Join(t.TempDir(), "another")
	if err := intent(owner); status.Code(err) != codes.FailedPrecondition || opened != 3 {
		t.Fatal("rebound root", err)
	}
	p := s.Profiles[s.ActiveProfileID]
	if p.SharedRoots[r.FolderId].Identity != "unit-root" || p.SharedRoots[r.FolderId].OSOwner != "verified-os-user" || len(p.FolderCommands) != 1 {
		t.Fatal("unexpected durable intents")
	}
}
