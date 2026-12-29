package app

import (
	"context"
	"time"

	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/diagnostics"
	"github.com/endless-net/client/internal/fileexchange"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
)

type fileRequest struct {
	profile string
	offer   state.FileOffer
	folder  control.FileAccess
	cancel  func()
}

func (f *fileTransfers) enter(op string, cancel func()) (func(), error) {
	f.mu.Lock()
	defer f.mu.Unlock()
	o, ok := f.incoming[op]
	folder, found := f.folderOps[op]
	if ok == found || len(f.activeRequests) >= f.maxActive {
		return nil, fileexchange.ErrAccess
	}
	r := &fileRequest{offer: o, folder: folder, profile: f.incomingProfile, cancel: cancel}
	if f.activeRequests == nil {
		f.activeRequests = map[*fileRequest]bool{}
	}
	f.activeRequests[r] = true
	return func() { f.mu.Lock(); delete(f.activeRequests, r); f.mu.Unlock() }, nil
}

func stopsOffer(g *wire.FileGrant, o state.FileOffer, now time.Time) bool {
	return stopsRevision(g, o.Grant, o.Revision, now)
}

func stopsRevision(g *wire.FileGrant, grant string, revision uint64, now time.Time) bool {
	return g.GrantId == grant && (revision < g.Revision || revision == g.Revision && (g.RevokedAt != nil || g.ExpiresAt != nil && !now.Before(g.ExpiresAt.AsTime())))
}

// Block new streams and cancel old ones before acknowledging a restriction.
// The tracking entry is released after the handler has closed private staging.
func (f *fileTransfers) drainGrant(profile string, g *wire.FileGrant, now time.Time) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.incomingProfile != profile {
		return false
	}
	for op, o := range f.incoming {
		if stopsOffer(g, o, now) {
			delete(f.incoming, op)
		}
	}
	for id, a := range f.folderOps {
		if stopsRevision(g, a.Grant, a.Revision, now) {
			delete(f.folderOps, id)
		}
	}
	drained := true
	for r := range f.activeRequests {
		if r.profile == profile && (stopsOffer(g, r.offer, now) || stopsRevision(g, r.folder.Grant, r.folder.Revision, now)) {
			r.cancel()
			drained = false
		}
	}
	return drained
}

func (f *fileTransfers) applyGrant(ctx context.Context, p state.Profile, g *wire.FileGrant) {
	if !f.drainGrant(p.ID, g, f.now()) {
		return
	}
	if g.Mode != wire.FileGrantMode_FILE_GRANT_MODE_RECEIVE {
		// Reload after draining: a finishing handler may just have journalled
		// an OS operation for which the helper lost its reply.
		if f.store != nil {
			s, e := f.store.Load(ctx)
			defer clearConnectionKeys(s)
			diagnostics.Report(ctx, "file.grant.load", e)
			if e != nil || s.ActiveProfileID != p.ID {
				return
			}
			for id, m := range s.Profiles[p.ID].FolderMutations {
				if m.Attempted && !m.Confirmed && stopsRevision(g, m.Grant, m.Revision, f.now()) {
					d := f.directory(p, m.Resource)
					if d == nil || d.Drain == nil {
						diagnostics.Report(ctx, "file.grant.drain", fileexchange.ErrAccess)
						return
					}
					if err := d.Drain(ctx, id); err != nil {
						diagnostics.Report(ctx, "file.grant.drain", err)
						return
					}
				}
			}
		}
		if g.RevokedAt == nil && (g.ExpiresAt == nil || f.now().Before(g.ExpiresAt.AsTime())) && f.directory(p, g.ResourceId) == nil {
			return
		}
		diagnostics.Report(ctx, "file.grant.ack", f.control.AckFileGrant(ctx, p, g))
		return
	}
	for _, r := range p.IncomingFiles {
		if !stopsOffer(g, r.Offer, f.now()) || r.Publication != "" || r.State != state.FilePending && r.State != state.FileAccepted {
			continue
		}
		if err := f.stopReceipt(ctx, p.ID, r); err != nil {
			diagnostics.Report(ctx, "file.grant.stop_receipt", err)
			return
		}
	}
	diagnostics.Report(ctx, "file.grant.ack", f.control.AckFileGrant(ctx, p, g))
}

func (f *fileTransfers) stopReceipt(ctx context.Context, profile string, r state.FileReceipt) error {
	op := r.Offer.Operation
	err := f.store.UpdateCurrent(ctx, func(s *state.State) error {
		p := s.Profiles[profile]
		if s.ActiveProfileID != profile || !p.FileRecipient(r.Offer, f.now()) || p.IncomingFiles[op] != r || r.Publication != "" {
			return state.ErrStale
		}
		r.State = state.FileFailed
		p.IncomingFiles[op] = r
		s.Profiles[profile] = p
		return nil
	})
	if err == nil {
		f.destinations.Release(profile, op)
		f.notifyReceipt()
	}
	return err
}
