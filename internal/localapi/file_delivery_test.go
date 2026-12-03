package localapi

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	client "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/localipc"
	"github.com/endless-net/client/internal/state"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func TestFileDecisionBelongsToLocalOwnerAndSurvivesReplay(t *testing.T) {
	c, _, _, owner := revocationFixture(t)
	s, err := c.store.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	o := state.FileOffer{Operation: "021bd239-ed77-4d22-a000-b3be4332597b", Grant: "11618a95-4359-434c-a23b-d7f2e31ee18a", Resource: "c27eaa4f-39ac-4c33-a4a1-a4363aad8a3c", Revision: 1, Account: "account", Network: "network", SenderUser: "sender", SenderNode: "other", RecipientUser: "user", RecipientNode: "available", Name: "notes.txt", Size: 42}
	if err = c.store.UpdateCurrent(t.Context(), func(s *state.State) error {
		p := s.Profiles[s.ActiveProfileID]
		p.IncomingFiles = map[string]state.FileReceipt{o.Operation: {Offer: o, State: state.FilePending}}
		s.Profiles[s.ActiveProfileID] = p
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	pending, e := c.store.Load(t.Context())
	if e != nil {
		t.Fatal(e)
	}
	recorded := func() state.FileReceipt {
		v, e := c.store.Load(t.Context())
		if e != nil {
			t.Fatal(e)
		}
		return v.Profiles[v.ActiveProfileID].IncomingFiles[o.Operation]
	}
	mutation := connectionMutation(pending.Revision)
	command := "f574116c-40a1-4811-a564-5b382093775c"
	path := filepath.Join(t.TempDir(), "chosen.txt")
	decide := func(caller localipc.Principal, dest string) (*client.FileDelivery, error) {
		return c.decideFile(t.Context(), caller, nil, mutation, o.Operation, command, dest, true)
	}
	calls := 0
	c.config.FileDestination = func(_ context.Context, p localipc.Principal, profile, op, dest string) (string, func(bool), error) {
		calls++
		if p != owner || op != o.Operation || profile != s.ActiveProfileID || path != dest {
			return "", nil, errors.New("invalid selection")
		}
		if calls == 1 {
			return "", nil, errors.New("occupied destination")
		}
		return "selected-parent-id", func(bool) {}, nil
	}
	if _, e := decide(localipc.Principal{SID: "other"}, path); status.Code(e) != codes.PermissionDenied || calls != 0 {
		t.Fatal("foreign caller reached filesystem", e)
	}
	if _, e := decide(owner, path); status.Code(e) != codes.FailedPrecondition {
		t.Fatal("occupied path accepted", e)
	}
	if recorded().State != state.FilePending {
		t.Fatal("failed selection changed decision", e)
	}
	if res, e := decide(owner, path); e != nil || res.State != state.FileAccepted || res.ReceivedLocalPath != "" {
		t.Fatal("decision is not delivery", res, e)
	}
	if r := recorded(); r.State != state.FileAccepted || r.DestinationParent != "selected-parent-id" {
		t.Fatal("decision and parent were not persisted", r)
	}
	if _, e := decide(owner, path); e != nil || calls != 2 {
		t.Fatal("retried decision reopened file", e, calls)
	}
	if _, e := decide(owner, path+"2"); status.Code(e) != codes.FailedPrecondition {
		t.Fatal("command rebound to different path", e)
	}
	s, err = c.store.Load(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	decline := "59771020-460c-42c8-bbe0-53329b6cb7a2"
	if _, e := c.decideFile(t.Context(), owner, nil, connectionMutation(s.Revision), o.Operation, decline, "", false); e != nil {
		t.Fatal(e)
	}
	if recorded().State != state.FileCancelled {
		t.Fatal("decline was lost", e)
	}
}
