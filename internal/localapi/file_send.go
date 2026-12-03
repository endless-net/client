package localapi

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	client "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/fileexchange"
	"github.com/endless-net/client/internal/localipc"
	"github.com/endless-net/client/internal/state"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// FileSource binds a regular file under the authenticated caller's rights.
// Selecting the file obtains its identity and length without reading content.
type FileSource func(context.Context, localipc.Principal, string, string, string) (identity string, size uint64, finish func(bool), err error)

func fileParticipantID(s string) bool {
	return len(s) > 0 && len(s) <= 256 && utf8.ValidString(s) && strings.TrimSpace(s) == s && !strings.ContainsFunc(s, unicode.IsControl)
}

func (c *Controller) cancelOutgoing(ctx context.Context, caller localipc.Principal, ref *client.ProfileRef, m *client.MutationContext, s *state.State, send state.FileSend, command string) (*client.FileDelivery, error) {
	if send.CancelCommand == command {
		return send.Projection(), nil
	}
	if send.Terminal() || send.CancelCommand != "" {
		return nil, status.Error(codes.FailedPrecondition, "client.files.decision_conflict")
	}
	if s.Revision != m.ExpectedRevision {
		return nil, rpcError(state.ErrStale)
	}
	send.CancelCommand = command
	send.State = state.FileCancelled
	if send.Dispatched {
		send.State = client.FileDeliveryState_FILE_DELIVERY_STATE_UNCONFIRMED
	}
	err := c.store.Update(ctx, s.Revision, func(current *state.State) error {
		p, err := fileProfile(current, caller, ref)
		if err != nil {
			return err
		}
		if !p.FileSender(send.Offer, c.config.Now()) {
			return state.ErrFileRestricted
		}
		p.OutgoingFiles[send.Offer.Operation] = send
		current.Profiles[p.ID] = p
		return nil
	})
	if err != nil {
		return nil, rpcError(err)
	}
	if c.config.NotifyFileSend != nil {
		c.config.NotifyFileSend()
	}
	return send.Projection(), nil
}

func (c *Controller) StartFileTransfer(ctx context.Context, r *client.StartFileTransferRequest) (*client.StartFileTransferResponse, error) {
	caller, err := localipc.Caller(ctx)
	if err != nil {
		return nil, err
	}
	d, err := c.startFile(ctx, caller, r)
	if err != nil {
		return nil, err
	}
	return &client.StartFileTransferResponse{Transfer: d}, nil
}

func (c *Controller) startFile(ctx context.Context, caller localipc.Principal, r *client.StartFileTransferRequest) (*client.FileDelivery, error) {
	if r == nil || !validID(r.OperationId) || len(r.ProtoReflect().GetUnknown()) != 0 || r.Mutation == nil || len(r.Mutation.ProtoReflect().GetUnknown()) != 0 ||
		r.Recipient == nil || len(r.Recipient.ProtoReflect().GetUnknown()) != 0 || !fileParticipantID(r.Recipient.UserId) || !fileParticipantID(r.Recipient.NodeId) ||
		!filepath.IsAbs(r.LocalSource) || filepath.Clean(r.LocalSource) != r.LocalSource || len(r.LocalSource) > 32767 || strings.ContainsRune(r.LocalSource, 0) || !fileexchange.ValidName(filepath.Base(r.LocalSource)) {
		return nil, status.Error(codes.InvalidArgument, "client.files.invalid_source")
	}
	var expiry time.Time
	if r.ExpiresAt != nil {
		if r.ExpiresAt.CheckValid() != nil || len(r.ExpiresAt.ProtoReflect().GetUnknown()) != 0 {
			return nil, status.Error(codes.InvalidArgument, "client.files.invalid_expiry")
		}
		expiry = r.ExpiresAt.AsTime()
	}
	if err := c.mutation(r.Mutation); err != nil {
		return nil, err
	}
	s, err := c.store.Load(ctx)
	defer clearProfileKeys(s)
	if err != nil {
		return nil, rpcError(err)
	}
	p, err := fileProfile(&s, caller, r.Profile)
	if err != nil {
		return nil, err
	}
	session, err := p.CurrentSession()
	if err != nil || session.UserID == "" || session.Access == "" || !c.config.Now().Before(session.ExpiresAt) {
		return nil, status.Error(codes.Unauthenticated, "client.files.login_required")
	}
	if previous, ok := p.OutgoingFiles[r.OperationId]; ok {
		if !p.FileSender(previous.Offer, c.config.Now()) || previous.Offer.RecipientUser != r.Recipient.UserId || previous.Offer.RecipientNode != r.Recipient.NodeId ||
			previous.Source.Path != r.LocalSource || !previous.ExpiresAt.Equal(expiry) {
			return nil, status.Error(codes.FailedPrecondition, "client.files.operation_conflict")
		}
		return previous.Projection(), nil
	}
	if _, incoming := p.IncomingFiles[r.OperationId]; incoming || r.Recipient.NodeId == p.Attempt.NodeID || (!expiry.IsZero() && !c.config.Now().Before(expiry)) {
		return nil, status.Error(codes.FailedPrecondition, "client.files.invalid_offer")
	}
	if s.Revision != r.Mutation.ExpectedRevision {
		return nil, rpcError(state.ErrStale)
	}
	if c.config.FilePeerAvailable != nil && !c.config.FilePeerAvailable(p, r.Recipient.NodeId) {
		return nil, status.Error(codes.Unavailable, "client.files.recipient_offline")
	}
	if c.config.FileSource == nil || c.config.NotifyFileSend == nil {
		return nil, status.Error(codes.Unavailable, "client.files.user_filesystem_unavailable")
	}
	identity, size, finish, err := c.config.FileSource(ctx, caller, p.ID, r.OperationId, r.LocalSource)
	if errors.Is(err, fileexchange.ErrSize) {
		return nil, status.Error(codes.OutOfRange, "client.files.source_too_large")
	}
	if err != nil || finish == nil {
		return nil, status.Error(codes.FailedPrecondition, "client.files.source_unavailable")
	}
	committed := false
	defer func() {
		if !committed {
			finish(false)
		}
	}()
	if identity == "" || len(identity) > 1024 {
		return nil, status.Error(codes.FailedPrecondition, "client.files.source_unavailable")
	}
	if size > fileexchange.MaxFileSize {
		return nil, status.Error(codes.OutOfRange, "client.files.source_too_large")
	}
	grant, err := randomID()
	if err != nil {
		return nil, rpcError(err)
	}
	resource, err := randomID()
	if err != nil {
		return nil, rpcError(err)
	}
	out := state.FileSend{Offer: state.FileOffer{Operation: r.OperationId, Grant: grant, Resource: resource, Revision: 1, Account: p.Attempt.AccountID, Network: p.Attempt.NetworkID,
		SenderUser: session.UserID, SenderNode: p.Attempt.NodeID, RecipientUser: r.Recipient.UserId, RecipientNode: r.Recipient.NodeId, Name: filepath.Base(r.LocalSource), Size: size},
		Source: state.FileSource{Path: r.LocalSource, Identity: identity}, ExpiresAt: expiry, State: client.FileDeliveryState_FILE_DELIVERY_STATE_PENDING}
	err = c.store.Update(ctx, s.Revision, func(current *state.State) error {
		active, e := fileProfile(current, caller, r.Profile)
		if e != nil {
			return e
		}
		if !active.FileSender(out.Offer, c.config.Now()) {
			return state.ErrFileRestricted
		}
		if active.OutgoingFiles == nil {
			active.OutgoingFiles = make(map[string]state.FileSend)
		}
		active.OutgoingFiles[r.OperationId] = out
		current.Profiles[active.ID] = active
		return nil
	})
	if errors.Is(err, state.ErrUncertain) {
		latest, e := c.store.Load(ctx)
		defer clearProfileKeys(latest)
		active := latest.Profiles[p.ID]
		if e == nil && latest.ActiveProfileID == p.ID && active.FileSender(out.Offer, c.config.Now()) && active.OutgoingFiles[r.OperationId] == out {
			err = nil
		}
	}
	if err != nil {
		return nil, rpcError(err)
	}
	finish(true)
	committed = true
	c.config.NotifyFileSend()
	return out.Projection(), nil
}
