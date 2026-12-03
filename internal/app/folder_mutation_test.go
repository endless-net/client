package app

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/fileexchange"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
)

type mutationReportUnit struct {
	transferControl
	reports, reads int
	accept         bool
	result         wire.FileOperationState
}

func (u *mutationReportUnit) ReportFolderOutcome(_ context.Context, p state.Profile, a control.FileAccess, ok bool) error {
	u.reports++
	if !ok || a.OwnerNode != p.Attempt.NodeID || a.Action != wire.FileOperationAction_FILE_OPERATION_ACTION_DELETE || !u.accept {
		return errors.New("unconfirmed")
	}
	return nil
}
func (u *mutationReportUnit) FolderResult(_ context.Context, p state.Profile, a control.FileAccess) (wire.FileOperationState, error) {
	u.reads++
	if a.RecipientNode != p.Attempt.NodeID || a.Action != wire.FileOperationAction_FILE_OPERATION_ACTION_RENAME {
		return 0, errors.New("wrong operation")
	}
	return u.result, nil
}

func TestFolderMutationRecoversWithoutRepeatingOrDeletingAReplacement(t *testing.T) {
	const op = "a76476d1-be7f-4dd1-89a2-bcefc4b02619"
	const cmd = "f3592ce4-4fcc-4432-8209-ac7e292270b5"
	const resource = "e1193101-32a8-4610-9049-9a53ae113d87"
	const grant = "d2808c9e-9a9a-4b61-98b1-ce451e310e94"
	now := time.Now().UTC()
	base := t.TempDir()
	store, _ := workerStorePrepared(t, func(p *state.Profile) {
		p.Secrets.UserID = "native"
		p.Secrets.SessionID = op
		p.Secrets.Access, p.Secrets.Renewal = strings.Repeat("a", 43), strings.Repeat("r", 43)
		p.Secrets.SessionExpiresAt, p.Secrets.RenewalExpiresAt = now.Add(time.Hour), now.Add(2*time.Hour)
		p.SharedRoots = map[string]state.FolderRoot{resource: {Path: base, Identity: "root", User: "native", Node: p.Attempt.NodeID, Account: p.Attempt.AccountID, Network: p.Attempt.NetworkID}}
		p.FolderMutations = map[string]state.FolderMutation{op: {Grant: grant, Resource: resource, Revision: 2, Action: wire.FileOperationAction_FILE_OPERATION_ACTION_DELETE, User: "native", Node: p.Attempt.NodeID, Account: p.Attempt.AccountID, Network: p.Attempt.NetworkID, Registration: p.Secrets.RegistrationID, RecipientNode: "peer", Source: "file", Object: state.FolderObject{Object: "file-id", Parent: "parent", Stash: "stored"}, Attempted: true}}
		p.SharedFiles = map[string]state.SharedFileCommand{cmd: {Request: [32]byte{4}, Grant: grant, Resource: resource, OwnerNode: "peer", Revision: 3, Action: wire.FileOperationAction_FILE_OPERATION_ACTION_RENAME, Dispatched: true, User: "native", Node: p.Attempt.NodeID, Account: p.Attempt.AccountID, Network: p.Attempt.NetworkID, Registration: p.Secrets.RegistrationID}}
	})
	load := func() state.Profile {
		s, e := store.Load(t.Context())
		if e != nil {
			t.Fatal(e)
		}
		return s.Profiles[s.ActiveProfileID]
	}
	p := load()
	report := new(mutationReportUnit)
	proved, cleaned := false, false
	dir := &fileexchange.Directory{RecoverChange: func(_ context.Context, from, to string, want state.FolderObject, cleanup bool) (bool, bool, error) {
		if from != "file" || to != "" || want.Object != "file-id" {
			t.Fatal("wrong recovery target")
		}
		if cleanup {
			if !load().FolderMutations[op].Completed {
				t.Fatal("cleanup before durable receipt")
			}
			cleaned = true
		}
		return proved, proved, nil
	}}
	f := fileTransfers{store: store, control: report, maxActive: 1, now: func() time.Time { return now }, directories: map[directoryKey]*fileexchange.Directory{{profile: p.ID, resource: resource, root: p.SharedRoots[resource]}: dir}}
	f.recoverFolderMutations(t.Context(), p)
	if report.reports != 0 || cleaned || load().FolderMutations[op].Confirmed {
		t.Fatal("uncertain result committed")
	}
	proved = true
	f.recoverFolderMutations(t.Context(), load())
	if !cleaned || !load().FolderMutations[op].Completed || load().FolderMutations[op].Reported {
		t.Fatal("lost receipt damaged confirmed result")
	}
	report.accept = true
	f.recoverFolderMutations(t.Context(), load())
	f.recoverFolderMutations(t.Context(), load())
	if !load().FolderMutations[op].Reported || report.reports != 2 {
		t.Fatal("receipt retry", report.reports)
	}
	report.result = wire.FileOperationState_FILE_OPERATION_STATE_RESTRICTED
	f.recoverShared(t.Context(), load())
	if load().SharedFiles[cmd].Confirmed {
		t.Fatal("restriction asserted a past filesystem outcome")
	}
	report.result = wire.FileOperationState_FILE_OPERATION_STATE_COMPLETED
	f.recoverShared(t.Context(), load())
	f.recoverShared(t.Context(), load())
	if !load().SharedFiles[cmd].Completed || report.reads != 2 {
		t.Fatal("wrong remote result")
	}
}
