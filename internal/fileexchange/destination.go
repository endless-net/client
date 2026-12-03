package fileexchange

import (
	"context"
	"crypto/sha256"
	"errors"
	"io"
	"os"
	"sync"
	"time"

	"github.com/endless-net/client/internal/localipc"
	"github.com/endless-net/client/internal/state"
)

// The candidate is opened through the owner's explicit selection, has no
// usable public name, and can only be published to that exact new destination.
type Destination struct {
	ParentID, CandidateID      string
	PreviousID, ProofID, Stash string
	File                       *os.File
	Commit                     func(context.Context) error
	Close                      func()
}

type OpenDestination func(context.Context, localipc.Principal, string) (*Destination, error)
type RecoverDestination func(state.FileReceipt) (bool, error)

var errNameOccupied = errors.New("selected destination already exists")

func DestinationOccupied(err error) bool { return errors.Is(err, errNameOccupied) }

type boundDestination struct {
	mu          sync.Mutex
	destination *Destination
	path        string
	closed      bool
	receiving   bool
}

// Begin reserves the only incoming stream allowed to use this selection.
// A failed stream can report failure only while its original acceptance is
// still current. A concurrent cancellation or prepared publication wins.
func (d *Destinations) Begin(ctx context.Context, profile string, r state.FileReceipt) (func(bool), error) {
	d.mu.Lock()
	b := d.active[sourceKey{profile, r.Offer.Operation}]
	d.mu.Unlock()
	if b == nil {
		return nil, ErrAccess
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.closed || b.receiving || b.destination == nil || b.destination.ParentID != r.DestinationParent || b.path != r.Destination {
		return nil, ErrAccess
	}
	b.receiving = true
	return func(delivered bool) {
		if !delivered {
			record, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
			defer cancel()
			failed := r
			failed.State = state.FileFailed
			_ = d.update(record, profile, r, failed, nil)
		}
		d.release(sourceKey{profile, r.Offer.Operation}, b)
	}, nil
}

type Destinations struct {
	mu     sync.Mutex
	active map[sourceKey]*boundDestination
	closed bool
	max    int
	open   OpenDestination
	store  InboxStore
	now    func() time.Time
}

func NewDestinations(store InboxStore, max int, open OpenDestination, now func() time.Time) *Destinations {
	return &Destinations{store: store, max: max, open: open, now: now, active: make(map[sourceKey]*boundDestination)}
}

func (d *Destinations) Bind(ctx context.Context, owner localipc.Principal, profile, op, path string) (string, func(bool), error) {
	key := sourceKey{profile, op}
	d.mu.Lock()
	if _, ok := d.active[key]; ok || d.closed || d.open == nil || len(d.active) >= d.max {
		d.mu.Unlock()
		return "", nil, ErrStorage
	}
	b := &boundDestination{path: path}
	d.active[key] = b
	d.mu.Unlock()
	dest, err := d.open(ctx, owner, path)
	if err != nil || dest == nil || dest.File == nil || dest.ParentID == "" || dest.CandidateID == "" || dest.Commit == nil || dest.Close == nil {
		if dest != nil && dest.Close != nil {
			dest.Close()
		}
		d.release(key, b)
		return "", nil, ErrStorage
	}
	b.mu.Lock()
	if b.closed {
		b.mu.Unlock()
		dest.Close()
		return "", nil, ErrStorage
	}
	b.destination = dest
	b.mu.Unlock()
	return dest.ParentID, func(commit bool) {
		if !commit {
			d.release(key, b)
		}
	}, nil
}

func (d *Destinations) Release(profile, op string) {
	key := sourceKey{profile, op}
	d.mu.Lock()
	b := d.active[key]
	d.mu.Unlock()
	d.release(key, b)
}

func (d *Destinations) release(key sourceKey, b *boundDestination) {
	d.mu.Lock()
	if d.active[key] != b {
		d.mu.Unlock()
		return
	}
	delete(d.active, key)
	d.mu.Unlock()
	if b != nil {
		b.mu.Lock()
		defer b.mu.Unlock()
		b.closed = true
		if b.destination != nil {
			b.destination.Close()
			b.destination = nil
		}
	}
}

func (d *Destinations) Close() {
	d.mu.Lock()
	d.closed = true
	d.mu.Unlock()
	d.DropOtherProfiles("")
}

func (d *Destinations) DropOtherProfiles(profile string) {
	d.mu.Lock()
	keys := make([]sourceKey, 0, len(d.active))
	for k := range d.active {
		if k.profile != profile {
			keys = append(keys, k)
		}
	}
	d.mu.Unlock()
	for _, k := range keys {
		d.Release(k.profile, k.operation)
	}
}

func (d *Destinations) update(ctx context.Context, profile string, old, next state.FileReceipt, commit func() error) error {
	return d.store.UpdateCurrent(ctx, func(s *state.State) error {
		p := s.Profiles[profile]
		if s.ActiveProfileID != profile || !p.FileRecipient(old.Offer, d.now()) || p.IncomingFiles[old.Offer.Operation] != old {
			return ErrAccess
		}
		if commit != nil {
			if err := commit(); err != nil {
				return err
			}
		}
		p.IncomingFiles[old.Offer.Operation] = next
		s.Profiles[profile] = p
		return nil
	})
}

func (d *Destinations) Publish(ctx context.Context, profile string, r state.FileReceipt, src *os.File, digest [sha256.Size]byte, check func(context.Context) error) error {
	d.mu.Lock()
	b := d.active[sourceKey{profile, r.Offer.Operation}]
	d.mu.Unlock()
	if b == nil {
		return ErrAccess
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	dest := b.destination
	if b.closed || dest == nil || r.State != state.FileAccepted || r.Destination != b.path || dest.ParentID != r.DestinationParent || r.Publication != "" {
		return ErrAccess
	}
	if err := check(ctx); err != nil {
		return err
	}
	if _, err := dest.File.Seek(0, io.SeekStart); err != nil {
		return ErrStorage
	}
	if err := dest.File.Truncate(0); err != nil {
		return ErrStorage
	}
	hash := sha256.New()
	dst := io.MultiWriter(dest.File, hash)
	// The source is service-private and was verified before copying any bytes
	// to this target volume. The candidate stays invisible until commit.
	n, err := io.Copy(dst, io.LimitReader(src, int64(r.Offer.Size)+1))
	if err != nil || n != int64(r.Offer.Size) || !equalDigest(hash.Sum(nil), digest) {
		return ErrIntegrity
	}
	if err = dest.File.Sync(); err != nil {
		return ErrStorage
	}
	if err = check(ctx); err != nil {
		return err
	}
	prepared := r
	prepared.Publication = dest.CandidateID
	if err = d.update(ctx, profile, r, prepared, nil); err != nil {
		return err
	}
	if err = check(ctx); err != nil {
		d.notPublished(ctx, profile, prepared)
		return err
	}
	done := prepared
	done.State = state.FileDelivered
	// Serialize the exclusive publish against a local decline. After a crash
	// the prepared identity distinguishes our file from any pre-existing copy.
	attempted := false
	err = d.update(ctx, profile, prepared, done, func() error { attempted = true; return dest.Commit(ctx) })
	if err != nil && (!attempted || errors.Is(err, errNameOccupied)) {
		d.notPublished(ctx, profile, prepared)
	}
	return err
}

func (d *Destinations) notPublished(ctx context.Context, profile string, r state.FileReceipt) {
	local, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	failed := r
	failed.State = state.FileFailed
	_ = d.update(local, profile, r, failed, nil)
}

func equalDigest(p []byte, want [sha256.Size]byte) bool {
	return len(p) == sha256.Size && [sha256.Size]byte(p) == want
}

// A lost user handle before preparation proves that this attempt did not
// publish. After preparation only a matching object proves delivery.
func (d *Destinations) Reconcile(ctx context.Context, profile string, r state.FileReceipt, inspect RecoverDestination) error {
	if r.State != state.FileAccepted {
		return ErrAccess
	}
	key := sourceKey{profile, r.Offer.Operation}
	d.mu.Lock()
	b := d.active[key]
	d.mu.Unlock()
	if b != nil {
		if r.Publication == "" || !b.mu.TryLock() {
			return ErrAccess
		}
		b.mu.Unlock()
		// The publisher has finished. Close the temporary name before
		// checking the final identity, including on Windows.
		d.release(key, b)
	}
	if r.Publication == "" {
		failed := r
		failed.State = state.FileFailed
		return d.update(ctx, profile, r, failed, nil)
	}
	if inspect == nil {
		return ErrAccess
	}
	ok, err := inspect(r)
	if err != nil || !ok {
		return errors.Join(ErrStorage, err)
	}
	done := r
	done.State = state.FileDelivered
	return d.update(ctx, profile, r, done, nil)
}
