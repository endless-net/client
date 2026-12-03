package fileexchange

import (
	"context"
	"testing"
	"time"

	"connectrpc.com/connect"
	files "github.com/endless-net/client/api/client/files/v1"
	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
)

type offerStore struct {
	InboxStore
	value  state.State
	writes int
}

func (s *offerStore) UpdateCurrent(_ context.Context, f func(*state.State) error) error {
	err := f(&s.value)
	if err == nil {
		s.writes++
	}
	return err
}
func TestOfferReturnsOnlyTheConfirmedRecipientsRecordedDecision(t *testing.T) {
	b := offered(42).GetHeader().Binding
	o := state.FileOffer{Operation: b.OperationId, Grant: b.GrantId, Resource: b.ResourceId, Revision: b.GrantRevision, Account: "account", Network: "network", SenderUser: "sender", SenderNode: "remote", RecipientUser: "foreign", RecipientNode: "local"}
	now := time.Now()
	p := state.Profile{ID: "profile", Attempt: &enrollment.Attempt{AccountID: "account", NetworkID: "network", NodeID: "local", Phase: enrollment.Registered}, Secrets: state.RemoteSecrets{Access: "unit", UserID: "recipient", SessionExpiresAt: now.Add(time.Hour)}}
	store := &offerStore{value: state.State{ActiveProfileID: p.ID, Profiles: map[string]state.Profile{p.ID: p}}}
	h := Handler{Inbox: &Inbox{Store: store, Now: func() time.Time { return now }, Resolve: func(context.Context, *files.FileOperationBinding) (string, state.FileOffer, error) {
		return p.ID, o, nil
	}}}
	m := &files.OfferFileRequest{Binding: b, File: &files.OfferedFile{DisplayName: "notes.txt"}, SizeBytes: 42}
	offer := func() (*connect.Response[files.OfferFileResponse], error) {
		return h.OfferFile(authorizedUnit(t.Context(), b, wire.FileOperationAction_FILE_OPERATION_ACTION_RECEIVE), connect.NewRequest(m))
	}
	if _, e := offer(); connect.CodeOf(e) != connect.CodePermissionDenied || store.writes != 0 {
		t.Fatal("foreign recipient", e)
	}
	o.RecipientUser = "recipient"
	for range 2 {
		if r, e := offer(); e != nil || r.Msg.State != state.FilePending || store.writes != 1 {
			t.Fatal("duplicate or invalid pending offer", r, e)
		}
	}
	m.SizeBytes++
	if _, e := offer(); connect.CodeOf(e) != connect.CodePermissionDenied || store.writes != 1 {
		t.Fatal("changed metadata", e)
	}
	m.SizeBytes--
	p = store.value.Profiles[p.ID]
	for _, want := range []state.FileReceipt{{State: state.FileAccepted}, {State: state.FileCancelled}, {State: state.FileDelivered}} {
		r := p.IncomingFiles[o.Operation]
		r.State = want.State
		p.IncomingFiles[o.Operation] = r
		if got, e := offer(); e != nil || got.Msg.State != want.State || store.writes != 1 {
			t.Fatal("offer replay changed local decision", got, e)
		}
	}
}
