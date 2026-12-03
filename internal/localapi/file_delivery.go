package localapi

import (
	"context"
	"errors"
	"sort"

	client "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/localipc"
	"github.com/endless-net/client/internal/state"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// FileDestination binds the selected object under the effective OS caller's
// rights. It rejects occupied destinations and must not expose a partial file.
type FileDestination func(context.Context, localipc.Principal, string, string, string) (parentIdentity string, finish func(bool), err error)

func fileProfile(s *state.State, caller localipc.Principal, ref *client.ProfileRef) (state.Profile, error) {
	if err := owner(s, caller, false); err != nil {
		return state.Profile{}, err
	}
	if !validRevocationProfile(ref) {
		return state.Profile{}, status.Error(codes.InvalidArgument, "client.files.profile_required")
	}
	id := profileID(ref, s.ActiveProfileID)
	p, ok := s.Profiles[id]
	if !ok || id != s.ActiveProfileID || p.Attempt == nil || p.Attempt.Phase != enrollment.Registered {
		return state.Profile{}, status.Error(codes.FailedPrecondition, "client.files.registered_profile_required")
	}
	return p, nil
}

func (c *Controller) GetFileTransfer(ctx context.Context, r *client.GetFileTransferRequest) (*client.GetFileTransferResponse, error) {
	pr, err := localipc.Caller(ctx)
	if err != nil {
		return nil, err
	}
	if r == nil || len(r.ProtoReflect().GetUnknown()) != 0 || !validID(r.OperationId) {
		return nil, status.Error(codes.InvalidArgument, "client.files.invalid_operation")
	}
	s, err := c.store.Load(ctx)
	defer clearProfileKeys(s)
	if err != nil {
		return nil, rpcError(err)
	}
	p, err := fileProfile(&s, pr, r.Profile)
	if err != nil {
		return nil, err
	}
	v := p.FileDelivery(r.OperationId, c.config.Now())
	if v == nil {
		return nil, status.Error(codes.NotFound, "client.files.unknown_operation")
	}
	return &client.GetFileTransferResponse{Transfer: v}, nil
}

func (c *Controller) ListFileTransfers(ctx context.Context, r *client.ListFileTransfersRequest) (*client.ListFileTransfersResponse, error) {
	pr, err := localipc.Caller(ctx)
	if err != nil {
		return nil, err
	}
	if r == nil || len(r.ProtoReflect().GetUnknown()) != 0 || r.PageSize > 100 || r.PageToken != "" && !validID(r.PageToken) {
		return nil, status.Error(codes.InvalidArgument, "client.files.invalid_page")
	}
	s, err := c.store.Load(ctx)
	defer clearProfileKeys(s)
	if err != nil {
		return nil, rpcError(err)
	}
	p, err := fileProfile(&s, pr, r.Profile)
	if err != nil {
		return nil, err
	}
	var ids []string
	now := c.config.Now()
	for id, v := range p.IncomingFiles {
		if id > r.PageToken && p.FileRecipient(v.Offer, now) {
			ids = append(ids, id)
		}
	}
	for id, v := range p.OutgoingFiles {
		if id > r.PageToken && p.FileSender(v.Offer, now) {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	size := r.PageSize
	if size == 0 {
		size = 50
	}
	out := new(client.ListFileTransfersResponse)
	if len(ids) > int(size) {
		ids = ids[:size]
		out.NextPageToken = ids[len(ids)-1]
	}
	for _, id := range ids {
		out.Transfers = append(out.Transfers, p.FileDelivery(id, now))
	}
	return out, nil
}

func (c *Controller) AcceptFileTransfer(ctx context.Context, r *client.AcceptFileTransferRequest) (*client.AcceptFileTransferResponse, error) {
	if r == nil || len(r.ProtoReflect().GetUnknown()) != 0 || r.LocalDestination == "" {
		return nil, status.Error(codes.InvalidArgument, "client.files.destination_required")
	}
	p, err := localipc.Caller(ctx)
	if err != nil {
		return nil, err
	}
	d, err := c.decideFile(ctx, p, r.Profile, r.Mutation, r.OperationId, r.CommandId, r.LocalDestination, true)
	if err != nil {
		return nil, err
	}
	return &client.AcceptFileTransferResponse{Transfer: d}, nil
}

func (c *Controller) CancelFileTransfer(ctx context.Context, r *client.CancelFileTransferRequest) (*client.CancelFileTransferResponse, error) {
	if r == nil || len(r.ProtoReflect().GetUnknown()) != 0 {
		return nil, status.Error(codes.InvalidArgument, "client.files.invalid_operation")
	}
	p, err := localipc.Caller(ctx)
	if err != nil {
		return nil, err
	}
	d, err := c.decideFile(ctx, p, r.Profile, r.Mutation, r.OperationId, r.CommandId, "", false)
	if err != nil {
		return nil, err
	}
	return &client.CancelFileTransferResponse{Transfer: d}, nil
}

func (c *Controller) decideFile(ctx context.Context, pr localipc.Principal, ref *client.ProfileRef, m *client.MutationContext, id, command, destination string, accept bool) (*client.FileDelivery, error) {
	if !validID(id) || !validID(command) || m == nil || len(m.ProtoReflect().GetUnknown()) != 0 {
		return nil, status.Error(codes.InvalidArgument, "client.files.invalid_decision")
	}
	if err := c.mutation(m); err != nil {
		return nil, err
	}
	s, err := c.store.Load(ctx)
	defer clearProfileKeys(s)
	if err != nil {
		return nil, rpcError(err)
	}
	p, err := fileProfile(&s, pr, ref)
	if err != nil {
		return nil, err
	}
	for otherID, other := range p.IncomingFiles {
		if otherID != id && (other.AcceptCommand == command || other.CancelCommand == command) {
			return nil, status.Error(codes.FailedPrecondition, "client.files.decision_conflict")
		}
	}
	for otherID, other := range p.OutgoingFiles {
		if otherID != id && other.CancelCommand == command {
			return nil, status.Error(codes.FailedPrecondition, "client.files.decision_conflict")
		}
	}
	if outgoing, exists := p.OutgoingFiles[id]; exists && !accept && p.FileSender(outgoing.Offer, c.config.Now()) {
		return c.cancelOutgoing(ctx, pr, ref, m, &s, outgoing, command)
	}
	r, ok := p.IncomingFiles[id]
	if !ok || !p.FileRecipient(r.Offer, c.config.Now()) {
		return nil, status.Error(codes.NotFound, "client.files.unknown_operation")
	}
	changed, err := r.DecideFile(command, destination, accept)
	if err != nil {
		return nil, status.Error(codes.FailedPrecondition, "client.files.decision_conflict")
	}
	if !changed {
		return r.Projection(), nil
	}
	if s.Revision != m.ExpectedRevision {
		return nil, rpcError(state.ErrStale)
	}
	var finish func(bool)
	committed := false
	defer func() {
		if finish != nil && !committed {
			finish(false)
		}
	}()
	if accept {
		if c.config.FileDestination == nil {
			return nil, status.Error(codes.Unavailable, "client.files.user_filesystem_unavailable")
		}
		r.DestinationParent, finish, err = c.config.FileDestination(ctx, pr, p.ID, id, destination)
		if err != nil || finish == nil || r.DestinationParent == "" || len(r.DestinationParent) > 1024 {
			return nil, status.Error(codes.FailedPrecondition, "client.files.destination_unavailable")
		}
	}
	err = c.store.Update(ctx, s.Revision, func(current *state.State) error {
		active, e := fileProfile(current, pr, ref)
		if e != nil {
			return e
		}
		if !active.FileRecipient(r.Offer, c.config.Now()) {
			return state.ErrFileRestricted
		}
		active.IncomingFiles[id] = r
		current.Profiles[active.ID] = active
		return nil
	})
	if errors.Is(err, state.ErrUncertain) {
		latest, e := c.store.Load(ctx)
		defer clearProfileKeys(latest)
		active := latest.Profiles[p.ID]
		if e == nil && latest.ActiveProfileID == p.ID && active.FileRecipient(r.Offer, c.config.Now()) && active.IncomingFiles[id] == r {
			err = nil
		}
	}
	if errors.Is(err, state.ErrFileRestricted) {
		return nil, status.Error(codes.PermissionDenied, "client.files.recipient_required")
	}
	if err != nil {
		return nil, rpcError(err)
	}
	if r.Reportable() && c.config.NotifyFileReceipt != nil {
		c.config.NotifyFileReceipt()
	}
	if finish != nil {
		finish(true)
		committed = true
	}
	return r.Projection(), nil
}
