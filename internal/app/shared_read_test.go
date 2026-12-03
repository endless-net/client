package app

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
)

type readReportUnit struct {
	transferControl
	calls     int
	available bool
	completed bool
}

func (u *readReportUnit) ReportFolderOutcome(_ context.Context, p state.Profile, a control.FileAccess, completed bool) error {
	u.calls++
	u.completed = completed
	if !u.available {
		return errors.New("lost receipt")
	}
	if a.RecipientNode != p.Attempt.NodeID || a.OwnerNode != "owner" || a.Action != wire.FileOperationAction_FILE_OPERATION_ACTION_READ {
		return errors.New("incorrect binding")
	}
	return nil
}

func TestSharedReadRecoveryConfirmsOnlyOriginalLocalCopyAndRetriesReceipt(t *testing.T) {
	const op = "44af0458-24ad-409b-86d2-a96ce0b80dcc"
	now := time.Now().UTC()
	report := new(readReportUnit)
	copyPath := filepath.Join(t.TempDir(), "copy")
	store, _ := workerStorePrepared(t, func(p *state.Profile) {
		p.Secrets.UserID = "friend"
		p.Secrets.SessionID = op
		p.Secrets.Access, p.Secrets.Renewal = strings.Repeat("a", 43), strings.Repeat("r", 43)
		p.Secrets.SessionExpiresAt, p.Secrets.RenewalExpiresAt = now.Add(time.Hour), now.Add(2*time.Hour)
		p.SharedFiles = map[string]state.SharedFileCommand{op: {Request: [32]byte{1}, Account: p.Attempt.AccountID, Network: p.Attempt.NetworkID, Node: p.Attempt.NodeID, Registration: p.Secrets.RegistrationID, User: "friend",
			Grant: "09a64961-f704-4c16-875e-33b178df487a", Resource: "78ed1ae7-a3f6-4b82-87a2-860d65dff298", OwnerNode: "owner", Revision: 2, Destination: copyPath, Parent: "folder", Candidate: "saved"}}
	})
	matched := false
	f := fileTransfers{store: store, control: report, maxActive: 2, now: func() time.Time { return now }, inspect: func(r state.FileReceipt) (bool, error) {
		if r.Destination != copyPath || r.Publication != "saved" || r.DestinationParent != "folder" {
			t.Fatal("wrong recovery evidence")
		}
		return matched, nil
	}}
	load := func() state.Profile {
		s, e := store.Load(t.Context())
		if e != nil {
			t.Fatal(e)
		}
		return s.Profiles[s.ActiveProfileID]
	}
	f.recoverShared(t.Context(), load())
	if load().SharedFiles[op].Confirmed || report.calls != 0 {
		t.Fatal("uncertain copy became terminal")
	}
	matched = true
	f.recoverShared(t.Context(), load())
	r := load().SharedFiles[op]
	if !r.Completed || !r.Confirmed || r.Reported || report.calls != 1 || !report.completed {
		t.Fatal("lost report lost a committed copy", r)
	}
	report.available = true
	f.recoverShared(t.Context(), load())
	f.recoverShared(t.Context(), load())
	if !load().SharedFiles[op].Reported || report.calls != 2 {
		t.Fatal("receipt replay", report.calls)
	}
}
