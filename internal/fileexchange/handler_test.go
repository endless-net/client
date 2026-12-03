package fileexchange

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"testing"
	"time"

	"connectrpc.com/connect"
	files "github.com/endless-net/client/api/client/files/v1"
	client "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
)

type renameUnit struct {
	FolderAccess
	called bool
}

func (r *renameUnit) Rename(_ context.Context, _ *files.FileOperationBinding, _, _ string) error {
	r.called = true
	return ErrAccess
}

func TestFolderRenameValidatesBothEndpointsBeforeMutation(t *testing.T) {
	safe := &client.SharedFolderPath{Components: []string{"folder", "note.txt"}}
	external := &client.SharedFolderPath{Components: []string{"..", "other"}}
	for _, c := range []struct {
		from, to *client.SharedFolderPath
		call     bool
	}{
		{safe, external, false}, {external, safe, false}, {safe, safe, true},
	} {
		owner := &renameUnit{}
		h := Handler{Folders: owner}
		b := offered(0).GetHeader().Binding
		r, err := h.RenameFile(authorizedUnit(t.Context(), b, wire.FileOperationAction_FILE_OPERATION_ACTION_RENAME), connect.NewRequest(&files.RenameFileRequest{Binding: b, Source: c.from, Destination: c.to}))
		if r != nil || connect.CodeOf(err) != connect.CodePermissionDenied || owner.called != c.call {
			t.Fatal("mutation without local authority", c.call, r, err)
		}
	}
}

func TestUnacceptedTransferStopsBeforeStagingOrReadingPayload(t *testing.T) {
	authority := &authorityUnit{stage: new(stageUnit)}
	frames := 0
	ctx := authorizedUnit(t.Context(), offered(7).GetHeader().Binding, wire.FileOperationAction_FILE_OPERATION_ACTION_RECEIVE)
	_, err := Receive(ctx, func() (*files.WriteFileRequest, error) {
		frames++
		if frames != 1 {
			t.Fatal("read content before accepting the offer")
		}
		return offered(7), nil
	}, consentWrite{WriteAuthority: authority, publish: func(context.Context, state.FileReceipt, *os.File, [32]byte) error {
		t.Fatal("published without consent")
		return nil
	}})
	if !errors.Is(err, ErrAccess) || frames != 1 || authority.checks != 0 ||
		authority.stage.n != 0 || authority.stage.committed || authority.stage.aborted {
		t.Fatalf("missing recipient consent reached the storage authority: %v", err)
	}
}

func TestFolderReadLeaseRefusesMutationsBeforeOpeningStorage(t *testing.T) {
	b := offered(0).GetHeader().Binding
	ctx := authorizedUnit(t.Context(), b, wire.FileOperationAction_FILE_OPERATION_ACTION_READ)
	file := &client.SharedFolderPath{Components: []string{"note"}}
	h := Handler{Folders: &renameUnit{}}
	_, renameErr := h.RenameFile(ctx, connect.NewRequest(&files.RenameFileRequest{Binding: b, Source: file, Destination: file}))
	_, deleteErr := h.DeleteFile(ctx, connect.NewRequest(&files.DeleteFileRequest{Binding: b, Path: file}))
	if connect.CodeOf(renameErr) != connect.CodePermissionDenied || connect.CodeOf(deleteErr) != connect.CodePermissionDenied || h.Folders.(*renameUnit).called {
		t.Fatal("read authority permitted a mutation")
	}
	writer := new(authorityUnit)
	w := consentWrite{WriteAuthority: writer}
	for _, replace := range []bool{false, true} {
		header := &files.FileWriteHeader{Binding: b, Target: &files.FileWriteHeader_Folder{Folder: &files.FolderWrite{Path: file, Replace: replace}}}
		if !errors.Is(w.CheckWrite(ctx, header), ErrAccess) || writer.checks != 0 {
			t.Fatal("read authority reached the writer", replace)
		}
	}
}

func TestFolderLeaseBindsEveryRequestFieldAndLifetime(t *testing.T) {
	b := offered(0).GetHeader().Binding
	action := wire.FileOperationAction_FILE_OPERATION_ACTION_LIST
	ctx, cancel := context.WithCancel(authorizedUnit(t.Context(), b, action))
	defer cancel()
	if !permitsRPC(ctx, b, action) {
		t.Fatal("exact grant denied")
	}
	const other = "1107656b-f6b1-4eb8-ab96-89709aa4dc6f"
	for _, change := range []func(*files.FileOperationBinding){
		func(m *files.FileOperationBinding) { m.OperationId = other },
		func(m *files.FileOperationBinding) { m.GrantId = other },
		func(m *files.FileOperationBinding) { m.ResourceId = other },
		func(m *files.FileOperationBinding) { m.GrantRevision++ },
	} {
		changed := offered(0).GetHeader().Binding
		change(changed)
		if permitsRPC(ctx, changed, action) {
			t.Fatal("mismatched binding accepted")
		}
	}
	l := ctx.Value(channelContext{}).(PeerLease)
	l.Until = time.Now().Add(-time.Second)
	if permitsRPC(context.WithValue(ctx, channelContext{}, l), b, action) || permitsRPC(ctx, b, wire.FileOperationAction_FILE_OPERATION_ACTION_READ) || permitsRPC(t.Context(), b, action) {
		t.Fatal("expired, foreign or unverified decision accepted")
	}
	cancel()
	if permitsRPC(ctx, b, action) {
		t.Fatal("cancelled stream remained authorized")
	}
}

func TestFolderPageContainsOnlyDistinctImmediateChildren(t *testing.T) {
	p := &files.BrowseFolderResponse{Entries: []*client.SharedFolderEntry{{Name: "one"}, {Name: "two"}}, NextPageToken: "next"}
	if ValidateFolderPage(p, 2, "previous") != nil {
		t.Fatal("valid page refused")
	}
	if ValidateFolderPage(p, 1, "") == nil || ValidateFolderPage(p, 2, "next") == nil {
		t.Fatal("oversized or repeated page accepted")
	}
	for _, name := range []string{"one", "..", "dir/sub", "NUL.txt"} {
		p.Entries[1].Name = name
		if ValidateFolderPage(p, 2, "") == nil {
			t.Fatal("invalid child", name)
		}
	}
}

func TestIncomingStageRechecksBeforePublishingAndClosesItsHandle(t *testing.T) {
	for _, allowed := range []bool{true, false} {
		f, err := os.CreateTemp(t.TempDir(), "unit-stage")
		if err != nil {
			t.Fatal(err)
		}
		content := []byte("complete")
		hash := sha256.Sum256(content)
		called := false
		s := incomingStage{file: f, receipt: state.FileReceipt{Offer: state.FileOffer{Size: uint64(len(content))}},
			check: func(context.Context) error {
				if !allowed {
					return ErrAccess
				}
				return nil
			},
			publish: func(_ context.Context, _ state.FileReceipt, src *os.File, digest [32]byte) error {
				got, err := io.ReadAll(src)
				if err != nil || !bytes.Equal(got, content) || hash != digest {
					t.Fatal("incomplete source for publication")
				}
				called = true
				return nil
			},
		}
		if _, err := s.Write(content); err != nil {
			t.Fatal(err)
		}
		err = s.Publish(t.Context(), uint64(len(content)), hash)
		if allowed != called || (err == nil) != allowed || s.Abort() != nil {
			t.Fatal("wrong terminal outcome", allowed, called, err)
		}
		if f.Fd() != ^uintptr(0) {
			t.Fatal("staging handle remained open")
		}
	}
}

func TestSendPayloadRejectsChangedLengthAndStopsOnWithdrawal(t *testing.T) {
	data := bytes.Repeat([]byte{9}, ChunkSize+1)
	for _, c := range []struct {
		length      int
		allowChecks int
		ok          bool
	}{{len(data), 0, true}, {len(data) - 1, 0, false}, {len(data) + 1, 0, false}, {len(data), 1, false}} {
		calls := 0
		var sent bytes.Buffer
		ended := false
		check := func(context.Context) error {
			calls++
			if c.allowChecks > 0 && calls > c.allowChecks {
				return ErrAccess
			}
			return nil
		}
		err := sendPayload(t.Context(), bytes.NewReader(data), uint64(c.length), check, func(chunk *files.FilePayloadChunk) error {
			if chunk.Offset != uint64(sent.Len()) {
				return errors.New("offset")
			}
			_, err := sent.Write(chunk.Data)
			return err
		}, func(end *files.FilePayloadEnd) error {
			hash := sha256.Sum256(data)
			if !bytes.Equal(end.Sha256, hash[:]) || end.SizeBytes != uint64(len(data)) {
				return ErrIntegrity
			}
			ended = true
			return nil
		})
		if c.ok != (err == nil) || ended != c.ok || c.ok && !bytes.Equal(sent.Bytes(), data) {
			t.Fatal("frame completion", c, err, ended)
		}
		if c.allowChecks == 1 && sent.Len() != 0 {
			t.Fatal("emitted a chunk after authority changed during the read")
		}
	}
}
