package localapi

import (
	"context"
	"crypto/sha256"
	"math"
	"path/filepath"
	"strings"

	ipc "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/fileexchange"
	"github.com/endless-net/client/internal/localipc"
	"github.com/endless-net/client/internal/state"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
)

func folderInputError() error {
	return status.Error(codes.InvalidArgument, "client.files.invalid_grant")
}
func (c *Controller) SetSharedFolderGrant(ctx context.Context, r *ipc.SetSharedFolderGrantRequest) (*ipc.SetSharedFolderGrantResponse, error) {
	if r == nil || len(r.ProtoReflect().GetUnknown()) != 0 || !validID(r.GrantId) || !validID(r.FolderId) || r.Recipient == nil || len(r.Recipient.ProtoReflect().GetUnknown()) != 0 || !fileParticipantID(r.Recipient.UserId) ||
		r.Recipient.NodeId != "" && !fileParticipantID(r.Recipient.NodeId) || r.Mode != ipc.FolderAccessMode_FOLDER_ACCESS_MODE_READ && r.Mode != ipc.FolderAccessMode_FOLDER_ACCESS_MODE_READ_WRITE ||
		r.ExpectedRevision >= math.MaxInt64 || r.ExpiresAt != nil && (r.ExpiresAt.CheckValid() != nil || len(r.ExpiresAt.ProtoReflect().GetUnknown()) != 0) ||
		r.LocalFolder != "" && (r.ExpectedRevision != 0 || !filepath.IsAbs(r.LocalFolder) || filepath.Clean(r.LocalFolder) != r.LocalFolder || len(r.LocalFolder) > 32767 || strings.ContainsRune(r.LocalFolder, 0)) {
		return nil, folderInputError()
	}
	payload := proto.CloneOf(r)
	payload.Mutation = nil
	payload.Profile = nil
	p, err := c.folderIntent(ctx, r.Profile, r.Mutation, r.CommandId, payload, r.FolderId, r.LocalFolder)
	if err != nil {
		return nil, err
	}
	g, err := c.config.FileGrants.SetFolder(ctx, p, r)
	if err != nil {
		return nil, targetError(err)
	}
	if err = c.checkFolderReply(ctx, r.Profile, p, g); err != nil {
		return nil, err
	}
	return &ipc.SetSharedFolderGrantResponse{Grant: g}, nil
}

func (c *Controller) RevokeSharedFolderGrant(ctx context.Context, r *ipc.RevokeSharedFolderGrantRequest) (*ipc.RevokeSharedFolderGrantResponse, error) {
	if r == nil || len(r.ProtoReflect().GetUnknown()) != 0 || !validID(r.GrantId) || r.ExpectedRevision == 0 || r.ExpectedRevision >= math.MaxInt64 {
		return nil, folderInputError()
	}
	payload := proto.CloneOf(r)
	payload.Mutation = nil
	payload.Profile = nil
	p, err := c.folderIntent(ctx, r.Profile, r.Mutation, r.CommandId, payload, "", "")
	if err != nil {
		return nil, err
	}
	g, err := c.config.FileGrants.RevokeFolder(ctx, p, r)
	if err != nil {
		return nil, targetError(err)
	}
	if err = c.checkFolderReply(ctx, r.Profile, p, g); err != nil {
		return nil, err
	}
	return &ipc.RevokeSharedFolderGrantResponse{Grant: g}, nil
}

func (c *Controller) checkFolderReply(ctx context.Context, ref *ipc.ProfileRef, original state.Profile, g *ipc.SharedFolderGrant) error {
	pr, err := localipc.Caller(ctx)
	if err != nil {
		return err
	}
	s, err := c.store.Load(ctx)
	if err != nil {
		return rpcError(err)
	}
	defer clearProfileKeys(s)
	p, err := fileProfile(&s, pr, ref)
	if err != nil {
		return err
	}
	old, e := original.CurrentSession()
	now, err := p.CurrentSession()
	if g == nil || e != nil || err != nil || now.Access == "" || !c.config.Now().Before(now.ExpiresAt) || p.ID != original.ID || p.Attempt.NodeID != original.Attempt.NodeID || p.Attempt.AccountID != original.Attempt.AccountID || p.Attempt.NetworkID != original.Attempt.NetworkID || old.UserID != now.UserID || g.Owner.GetUserId() != now.UserID || g.Owner.GetNodeId() != p.Attempt.NodeID {
		return status.Error(codes.FailedPrecondition, "client.files.profile_changed")
	}
	if root := p.SharedRoots[g.FolderId]; root.Matches(p, c.config.Now()) {
		g.DisplayName = filepath.Base(root.Path)
	}
	return nil
}

// Reserve the exact owner command before contacting Coordinator. A lost reply
// can be replayed with the same ID after the local state revision advances.
func (c *Controller) folderIntent(ctx context.Context, ref *ipc.ProfileRef, m *ipc.MutationContext, id string, payload proto.Message, folder, path string) (state.Profile, error) {
	var empty state.Profile
	pr, err := localipc.Caller(ctx)
	if err != nil {
		return empty, err
	}
	return c.folderIntentAs(ctx, pr, ref, m, id, payload, folder, path)
}

func (c *Controller) folderIntentAs(ctx context.Context, pr localipc.Principal, ref *ipc.ProfileRef, m *ipc.MutationContext, id string, payload proto.Message, folder, path string) (state.Profile, error) {
	var empty state.Profile
	if !validID(id) || m == nil || len(m.ProtoReflect().GetUnknown()) != 0 {
		return empty, folderInputError()
	}
	if err := c.mutation(m); err != nil {
		return empty, err
	}
	if c.config.FileGrants == nil {
		return empty, status.Error(codes.Unavailable, "client.files.grants_unavailable")
	}
	s, err := c.store.Load(ctx)
	if err != nil {
		return empty, rpcError(err)
	}
	// Grant commands use only the native user session. Device private keys
	// are cleared before this method returns.
	defer clearProfileKeys(s)
	p, err := fileProfile(&s, pr, ref)
	if err != nil {
		return empty, err
	}
	session, err := p.CurrentSession()
	if err != nil || session.Access == "" || session.UserID == "" || !c.config.Now().Before(session.ExpiresAt) {
		return empty, status.Error(codes.Unauthenticated, "client.files.login_required")
	}
	raw, err := (proto.MarshalOptions{Deterministic: true}).Marshal(payload)
	if err != nil {
		return empty, folderInputError()
	}
	label := append([]byte(payload.ProtoReflect().Descriptor().FullName()), 0)
	cmd := state.FolderCommand{Digest: sha256.Sum256(append(label, raw...)), User: session.UserID, Node: p.Attempt.NodeID, Account: p.Attempt.AccountID, Network: p.Attempt.NetworkID}
	if old, ok := p.FolderCommands[id]; ok {
		if old != cmd {
			return empty, status.Error(codes.FailedPrecondition, "client.files.command_conflict")
		}
		if path == "" {
			return p, nil
		}
		root, bound := p.SharedRoots[folder]
		if !bound || root.Path != path || !root.Matches(p, c.config.Now()) {
			return empty, status.Error(codes.FailedPrecondition, "client.files.different_folder")
		}
		if root.OSOwner != "" {
			if c.config.RestoreSharedRoot == nil || c.config.OpenSharedRoot == nil {
				return empty, status.Error(codes.FailedPrecondition, "client.files.folder_unavailable")
			}
			err = c.config.RestoreSharedRoot(ctx, p, folder, func() (*fileexchange.Directory, error) {
				return c.config.OpenSharedRoot(ctx, pr, path)
			})
			if err != nil {
				return empty, status.Error(codes.FailedPrecondition, "client.files.folder_unavailable")
			}
			return p, nil
		}
		// Upgrade an older selection only through the caller's verified OS handle.
	} else if m.ExpectedRevision != s.Revision {
		return empty, rpcError(state.ErrStale)
	}
	var chosen state.FolderRoot
	var opened *fileexchange.Directory
	defer func() {
		if opened != nil {
			opened.Close()
		}
	}()
	if folder != "" {
		root, exists := p.SharedRoots[folder]
		if exists {
			if !root.Matches(p, c.config.Now()) || path != "" && root.Path != path {
				return empty, status.Error(codes.FailedPrecondition, "client.files.different_folder")
			}
		}
		if !exists || path != "" {
			if path == "" || c.config.OpenSharedRoot == nil || c.config.PublishSharedRoot == nil {
				return empty, status.Error(codes.FailedPrecondition, "client.files.select_folder")
			}
			opened, err = c.config.OpenSharedRoot(ctx, pr, path)
			if err != nil || opened == nil || opened.Identity == "" || opened.OSOwner == "" || len(opened.Identity) > 1024 || exists && (opened.Identity != root.Identity || root.OSOwner != "" && opened.OSOwner != root.OSOwner) {
				return empty, status.Error(codes.FailedPrecondition, "client.files.folder_unavailable")
			}
			chosen = state.FolderRoot{Path: path, Identity: opened.Identity, OSOwner: opened.OSOwner, User: cmd.User, Node: cmd.Node, Account: cmd.Account, Network: cmd.Network}
		}
	}
	err = c.store.Update(ctx, s.Revision, func(current *state.State) error {
		active, e := fileProfile(current, pr, ref)
		if e != nil {
			return e
		}
		if active.FolderCommands == nil {
			active.FolderCommands = make(map[string]state.FolderCommand)
		}
		active.FolderCommands[id] = cmd
		if chosen.Identity != "" {
			if active.SharedRoots == nil {
				active.SharedRoots = make(map[string]state.FolderRoot)
			}
			active.SharedRoots[folder] = chosen
		}
		current.Profiles[active.ID] = active
		return nil
	})
	if err != nil {
		return empty, rpcError(err)
	}
	if opened != nil {
		c.config.PublishSharedRoot(p.ID, folder, chosen, opened)
		opened = nil
	}
	return p, nil
}
