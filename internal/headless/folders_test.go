package headless

import (
	"bytes"
	"context"
	"strings"
	"testing"

	api "github.com/endless-net/client/api/client/v0"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type directoryCLIUnit struct {
	FolderClient
	pages   int
	failure error
}

func (*directoryCLIUnit) GetStatus(ctx context.Context, r *api.GetStatusRequest, opts ...grpc.CallOption) (*api.GetStatusResponse, error) {
	return new(fileCLIUnit).GetStatus(ctx, r, opts...)
}
func (c *directoryCLIUnit) ListSharedFolderEntries(_ context.Context, r *api.ListSharedFolderEntriesRequest, _ ...grpc.CallOption) (*api.ListSharedFolderEntriesResponse, error) {
	c.pages++
	if c.failure != nil {
		return nil, c.failure
	}
	if r.GrantRevision != 2 || r.Directory.GetComponents()[0] != "sub" || r.Profile.GetProfileId() == "" {
		return nil, context.Canceled
	}
	if c.pages == 1 && r.PageToken == "" {
		return &api.ListSharedFolderEntriesResponse{Entries: []*api.SharedFolderEntry{{Name: "child", Directory: true}}, NextPageToken: "next"}, nil
	}
	if c.pages == 2 && r.PageToken == "next" {
		return &api.ListSharedFolderEntriesResponse{Entries: []*api.SharedFolderEntry{{Name: "note", SizeBytes: 17}}}, nil
	}
	return nil, context.Canceled
}
func TestFolderCLIListsTheSelectedGrantAndSubdirectory(t *testing.T) {
	c := new(directoryCLIUnit)
	args := []string{"ls", "-grant", "17e4a509-0d50-460c-8c75-e29f4dd5e94b", "-revision", "2", "sub"}
	var out bytes.Buffer
	if err := Folders(t.Context(), c, args, &out); err != nil || c.pages != 2 || !strings.Contains(out.String(), "child") || !strings.Contains(out.String(), "17 Б") {
		t.Fatal(out.String(), err)
	}
	for code, want := range map[codes.Code]string{codes.Unavailable: "временно недоступна", codes.DeadlineExceeded: "временно недоступна", codes.PermissionDenied: "доступ к папке запрещён"} {
		c.failure = status.Error(code, "folder")
		out.Reset()
		if e := Folders(t.Context(), c, args, &out); e == nil || !strings.Contains(e.Error(), want) || out.Len() != 0 {
			t.Fatal(code, e, out.String())
		}
	}
	before := c.pages
	args[len(args)-1] = ".."
	if err := Folders(t.Context(), c, args, &out); err == nil || c.pages != before {
		t.Fatal("invalid path reached the service")
	}
}

func TestFolderSetAndRevokeProjection(t *testing.T) {
	r, err := ParseFolderSet([]string{"-path", "chosen", "-user", "recipient", "-mode", "read", "-until", "2030-12-01T00:00:00Z"})
	if err != nil || !fileID(r.FolderId) || !fileID(r.GrantId) || !fileID(r.CommandId) || r.Mode != api.FolderAccessMode_FOLDER_ACCESS_MODE_READ || r.Recipient.UserId != "recipient" || r.ExpiresAt == nil {
		t.Fatal(r, err)
	}
	change := []string{"-folder", r.FolderId, "-grant", r.GrantId, "-revision", "1", "-user", "recipient", "-mode", "write"}
	u, err := ParseFolderSet(change)
	if err != nil || u.Mode != api.FolderAccessMode_FOLDER_ACCESS_MODE_READ_WRITE || u.GrantId != r.GrantId || u.LocalFolder != "" || u.ExpectedRevision != 1 {
		t.Fatal(u, err)
	}
	if _, err = ParseFolderSet(append(change, "-path", "different")); err == nil {
		t.Fatal("root rebound")
	}
	g := &api.SharedFolderGrant{GrantId: r.GrantId, FolderId: r.FolderId, Recipient: r.Recipient, Mode: u.Mode, RevokedAt: timestamppb.Now(), Revision: 3, AppliedRevision: 2}
	var out bytes.Buffer
	if err = printFolder(&out, g); err != nil || !strings.Contains(out.String(), "Отзыв ожидает подтверждения") {
		t.Fatal(out.String(), err)
	}
	g.AppliedRevision = 3
	out.Reset()
	if err = printFolder(&out, g); err != nil || !strings.Contains(out.String(), "Отозвано") || strings.Contains(out.String(), "ожидает") {
		t.Fatal(out.String(), err)
	}
}

func TestFolderNameCommandsKeepPathsRelativeAndIDStable(t *testing.T) {
	const id = "033748ae-624d-4136-97cd-d24db98a9c36"
	flags := []string{"-grant", id, "-revision", "2", "-id", id}
	for _, tc := range []struct {
		action string
		args   []string
		ok     bool
	}{
		{"rename", []string{"sub/old", "new"}, true}, {"delete", []string{"sub/file"}, true},
		{"rename", []string{"old", "../outside"}, false}, {"rename", []string{"x", "x"}, false},
		{"delete", []string{"/root"}, false}, {"delete", []string{"x", "y"}, false},
	} {
		args := append(append([]string{}, flags...), tc.args...)
		r, e := parseFolderCommand(tc.action, args)
		if tc.ok != (e == nil) {
			t.Fatal(tc, e)
		}
		if tc.ok && (r.OperationId != id || r.GrantRevision != 2 || len(r.Path.Components) != 2 || (r.GetDelete() != nil) != (tc.action == "delete")) {
			t.Fatal(tc, r)
		}
	}
}

func TestFolderPutSeparatesCreateFromReplace(t *testing.T) {
	const id = "033748ae-624d-4136-97cd-d24db98a9c36"
	for _, replace := range []bool{false, true} {
		args := []string{"-grant", id, "-revision", "2", "-from", "local", "-id", id}
		if replace {
			args = append(args, "-replace")
		}
		r, e := ParseFolderWrite(append(args, "--", "sub/file"))
		if e != nil || r.GetWrite().LocalSource != "local" || r.GetWrite().Replace != replace || len(r.Path.Components) != 2 || r.OperationId != id {
			t.Fatal(r, e)
		}
	}
}
