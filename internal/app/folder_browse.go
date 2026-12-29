package app

import (
	"context"
	"time"

	"github.com/endless-net/client/internal/diagnostics"

	"connectrpc.com/connect"
	files "github.com/endless-net/client/api/client/files/v1"
	rpc "github.com/endless-net/client/api/client/files/v1/filesv1connect"
	ipc "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/fileexchange"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	"github.com/google/uuid"
)

// folderProfile reloads the protected registration after a potentially long
// wait. Every IPC result remains bound to the OS caller's original profile.
func (f *fileTransfers) folderProfile(ctx context.Context, original state.Profile) (state.Profile, func(), error) {
	s, err := f.store.Load(ctx)
	p := s.Profiles[original.ID]
	old, e1 := original.CurrentSession()
	current, e2 := p.CurrentSession()
	if err != nil || e1 != nil || e2 != nil || s.ActiveProfileID != original.ID ||
		current.UserID != old.UserID || current.UserID == "" || current.Access == "" || !f.now().Before(current.ExpiresAt) ||
		original.Attempt == nil || p.Attempt == nil || p.Attempt.NodeID != original.Attempt.NodeID || p.Attempt.NetworkID != original.Attempt.NetworkID || p.Attempt.AccountID != original.Attempt.AccountID ||
		p.ControlOrigin != original.ControlOrigin || p.Secrets.RegistrationID != original.Secrets.RegistrationID {
		clearConnectionKeys(s)
		return state.Profile{}, nil, control.ErrTargetDenied
	}
	return p, func() { clearConnectionKeys(s) }, nil
}

func (f *fileTransfers) folderDecision(ctx context.Context, p state.Profile, a control.FileAccess, key []byte) (fileexchange.PeerLease, bool, error) {
	hash, err := fileexchange.EndpointFingerprint(key)
	if err != nil {
		return fileexchange.PeerLease{}, false, err
	}
	d, err := f.control.AuthorizeFolder(ctx, p, a, hash, f.maxPages)
	if err != nil {
		return fileexchange.PeerLease{}, false, err
	}
	lease := fileexchange.PeerLease{Operation: a.Operation, Grant: a.Grant, Resource: a.Resource, Revision: a.Revision, Action: a.Action, PeerKey: d.PeerKey, Until: d.Until}
	return lease, d.State == wire.FileOperationState_FILE_OPERATION_STATE_AUTHORIZED, nil
}

type folderPeer struct {
	client  rpc.FileExchangeServiceClient
	binding *files.FileOperationBinding
	check   func(context.Context) error
	confirm func(context.Context) error
}

func (f *fileTransfers) withFolderPeer(parent context.Context, original state.Profile, operation, grant string, revision uint64, action wire.FileOperationAction, admit func(control.FileAccess) error, run func(context.Context, folderPeer) error) error {
	if len(original.FileTLSSeed) == 0 {
		if err := f.store.EnsureFileKey(parent, original.ID); err != nil {
			return err
		}
	}
	p, release, err := f.folderProfile(parent, original)
	if err != nil {
		return err
	}
	defer release()
	a, err := f.control.ResolveFolder(parent, p, operation, grant, revision, p.Attempt.NodeID, action, false, f.maxPages)
	if err != nil {
		return err
	}
	key, err := p.FileEndpointKey(a.Operation)
	if err != nil {
		return err
	}
	defer clear(key)
	local, remote, ok := fileAddresses(p, f.routes.ConnectionSnapshot(), a.OwnerNode, f.now())
	if !ok {
		return fileexchange.ErrStorage
	}
	lease, ready, err := f.folderDecision(parent, p, a, key)
	if err != nil {
		return err
	}
	if err := admit(a); err != nil {
		return err
	}
	ctx, cancel := context.WithDeadline(parent, lease.Until)
	defer cancel()
	for !ready {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(f.retry):
		}
		fresh, closeProfile, e := f.folderProfile(ctx, p)
		if e != nil {
			return e
		}
		lease, ready, e = f.folderDecision(ctx, fresh, a, key)
		closeProfile()
		if e != nil {
			return e
		}
	}
	ctx, stop := context.WithDeadline(ctx, lease.Until)
	defer stop()
	peer, closePeer, err := fileexchange.PeerClient(key, lease, local, remote, f.now)
	if err != nil {
		return err
	}
	defer closePeer()
	b := &files.FileOperationBinding{OperationId: a.Operation, GrantId: a.Grant, ResourceId: a.Resource, GrantRevision: a.Revision}

	check := func(ctx context.Context) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		src, dst, ok := fileAddresses(p, f.routes.ConnectionSnapshot(), a.OwnerNode, f.now())
		if !ok || src != local || dst != remote || !f.now().Before(lease.Until) {
			return control.ErrTargetDenied
		}
		return nil
	}
	confirm := func(ctx context.Context) error {
		if err := check(ctx); err != nil {
			return err
		}
		current, closeCurrent, err := f.folderProfile(ctx, p)
		if err != nil {
			return err
		}
		defer closeCurrent()
		last, ok, err := f.folderDecision(ctx, current, a, key)
		if err != nil {
			return err
		}
		if !ok || last.PeerKey != lease.PeerKey || !f.now().Before(last.Until) {
			return control.ErrTargetDenied
		}
		return nil
	}
	if err := check(ctx); err != nil {
		return err
	}
	return run(ctx, folderPeer{client: peer, binding: b, check: check, confirm: confirm})
}

func (f *fileTransfers) browseFolder(parent context.Context, original state.Profile, r *ipc.ListSharedFolderEntriesRequest) (*ipc.ListSharedFolderEntriesResponse, error) {
	var admitted control.FileAccess
	var out *ipc.ListSharedFolderEntriesResponse
	finishing := false
	err := f.withFolderPeer(parent, original, uuid.NewString(), r.GrantId, r.GrantRevision, wire.FileOperationAction_FILE_OPERATION_ACTION_LIST,
		func(a control.FileAccess) error { admitted = a; return nil }, func(ctx context.Context, p folderPeer) error {
			reply, err := p.client.BrowseFolder(ctx, connect.NewRequest(&files.BrowseFolderRequest{Binding: p.binding, Directory: r.Directory, PageSize: r.PageSize, PageToken: r.PageToken}))
			if err != nil {
				if connect.CodeOf(err) == connect.CodePermissionDenied {
					return control.ErrTargetDenied
				}
				return fileexchange.ErrStorage
			}
			if err = fileexchange.ValidateFolderPage(reply.Msg, r.PageSize, r.PageToken); err != nil {
				return err
			}
			if err = p.confirm(ctx); err != nil {
				return err
			}
			finishing = true
			if err = f.control.ReportFolderOutcome(ctx, original, admitted, true); err != nil {
				return err
			}
			if err = ctx.Err(); err != nil {
				return err
			}
			out = &ipc.ListSharedFolderEntriesResponse{Entries: reply.Msg.Entries, NextPageToken: reply.Msg.NextPageToken}
			return nil
		})
	if err != nil && admitted.Operation != "" && !finishing {
		diagnostics.Report(parent, "file.folder_browse.outcome", f.control.ReportFolderOutcome(context.WithoutCancel(parent), original, admitted, false))
	}
	return out, err
}
