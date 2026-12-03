package fileexchange

import (
	"context"
	"errors"
	"os"
	"time"

	"connectrpc.com/connect"
	files "github.com/endless-net/client/api/client/files/v1"
	client "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
)

// ResolveOffer verifies the TLS peer and the current Coordinator decision. It
// supplies both participants and the grant scope, never a peer-provided identity.
type ResolveOffer func(context.Context, *files.FileOperationBinding) (profile string, offer state.FileOffer, err error)

type InboxStore interface {
	Load(context.Context) (state.State, error)
	UpdateCurrent(context.Context, func(*state.State) error) error
	NewFileStage(context.Context) (*os.File, error)
}

type Inbox struct {
	Store   InboxStore
	Resolve ResolveOffer
	Now     func() time.Time
}

var errOfferReplay = errors.New("identical incoming file offer")

func (i *Inbox) resolve(ctx context.Context, b *files.FileOperationBinding, name string, size uint64) (string, state.FileOffer, error) {
	if i == nil || i.Resolve == nil || i.Store == nil || i.Now == nil {
		return "", state.FileOffer{}, ErrAccess
	}
	p, o, err := i.Resolve(ctx, b)
	if err != nil {
		return "", state.FileOffer{}, err
	}
	if p == "" || o.Operation != b.OperationId || o.Grant != b.GrantId || o.Revision != b.GrantRevision || o.Resource != b.ResourceId {
		return "", state.FileOffer{}, ErrAccess
	}
	o.Name, o.Size = name, size
	return p, o, nil
}

func (i *Inbox) record(ctx context.Context, m *files.OfferFileRequest) (client.FileDeliveryState, error) {
	profile, o, err := i.resolve(ctx, m.Binding, m.File.DisplayName, m.SizeBytes)
	if err != nil {
		return 0, err
	}
	var decision client.FileDeliveryState
	err = i.Store.UpdateCurrent(ctx, func(s *state.State) error {
		p := s.Profiles[profile]
		if s.ActiveProfileID != profile || !p.FileRecipient(o, i.Now()) {
			return ErrAccess
		}
		r, changed, e := p.ReceiveOffer(o)
		if e != nil {
			return ErrAccess
		}
		decision = r.Projection().State
		if !changed {
			return errOfferReplay
		}
		s.Profiles[profile] = p
		return nil
	})
	if errors.Is(err, errOfferReplay) {
		err = nil
	}
	return decision, err
}

func (h *Handler) OfferFile(ctx context.Context, req *connect.Request[files.OfferFileRequest]) (*connect.Response[files.OfferFileResponse], error) {
	m := req.Msg
	if m == nil || len(m.ProtoReflect().GetUnknown()) != 0 || !validBinding(m.Binding) || m.File == nil || len(m.File.ProtoReflect().GetUnknown()) != 0 || !ValidName(m.File.DisplayName) {
		return nil, publicError(ErrProtocol)
	}
	if m.SizeBytes > MaxFileSize {
		return nil, publicError(ErrSize)
	}
	if !permitsRPC(ctx, m.Binding, wire.FileOperationAction_FILE_OPERATION_ACTION_RECEIVE) {
		return nil, publicError(ErrAccess)
	}
	decision, err := h.Inbox.record(ctx, m)
	if err != nil {
		return nil, publicError(err)
	}
	return connect.NewResponse(&files.OfferFileResponse{State: decision}), nil
}

// The protected receipt is reloaded before staging, on each frame and before
// final publication. A folder write has its own per-operation authority.
func (i *Inbox) accepted(ctx context.Context, h *files.FileWriteHeader) (state.FileReceipt, error) {
	profile, o, err := i.resolve(ctx, h.Binding, h.GetTransfer().GetDisplayName(), h.SizeBytes)
	if err != nil {
		return state.FileReceipt{}, err
	}
	s, err := i.Store.Load(ctx)
	if err != nil {
		return state.FileReceipt{}, ErrStorage
	}
	p := s.Profiles[profile]
	r, ok := p.IncomingFiles[o.Operation]
	if !ok || s.ActiveProfileID != profile || !p.FileRecipient(o, i.Now()) || r.Offer != o || r.State != state.FileAccepted || r.Publication != "" {
		return state.FileReceipt{}, ErrAccess
	}
	return r, nil
}

type consentWrite struct {
	WriteAuthority
	inbox   *Inbox
	publish PublishTransfer
	begin   func(context.Context, state.FileReceipt) (func(bool), error)
}

func (w consentWrite) CheckWrite(ctx context.Context, h *files.FileWriteHeader) error {
	if h.GetTransfer() != nil {
		if w.publish == nil || !permitsRPC(ctx, h.Binding, wire.FileOperationAction_FILE_OPERATION_ACTION_RECEIVE) {
			return ErrAccess
		}
		_, err := w.inbox.accepted(ctx, h)
		return err
	}
	action := wire.FileOperationAction_FILE_OPERATION_ACTION_CREATE
	if h.GetFolder().GetReplace() {
		action = wire.FileOperationAction_FILE_OPERATION_ACTION_REPLACE
	}
	if w.WriteAuthority == nil || !permitsRPC(ctx, h.Binding, action) {
		return ErrAccess
	}
	return w.WriteAuthority.CheckWrite(ctx, h)
}
