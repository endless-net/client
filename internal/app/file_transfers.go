package app

import (
	"context"
	"crypto/sha256"
	"errors"
	"net"
	"net/http"
	"net/netip"
	"os"
	"sync"
	"time"

	"connectrpc.com/connect"
	files "github.com/endless-net/client/api/client/files/v1"
	"github.com/endless-net/client/api/client/files/v1/filesv1connect"
	ipc "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/diagnostics"
	"github.com/endless-net/client/internal/fileexchange"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	"golang.org/x/net/netutil"
)

type transferControl interface {
	FolderResult(context.Context, state.Profile, control.FileAccess) (wire.FileOperationState, error)
	ResolveFolder(context.Context, state.Profile, string, string, uint64, string, wire.FileOperationAction, bool, int) (control.FileAccess, error)
	AuthorizeFolder(context.Context, state.Profile, control.FileAccess, [sha256.Size]byte, int) (control.FilePeerDecision, error)
	ReportFolderOutcome(context.Context, state.Profile, control.FileAccess, bool) error
	IncomingFileWork(context.Context, state.Profile, int) (control.FileWork, error)
	AckFileGrant(context.Context, state.Profile, *wire.FileGrant) error
	TransferResult(context.Context, state.Profile, state.FileOffer) (wire.FileOperationState, error)
	AuthorizeTransfer(context.Context, state.Profile, state.FileOffer, [sha256.Size]byte) (control.FilePeerDecision, error)
	PrepareSend(context.Context, state.Profile, state.FileSend) error
}

type fileTransfers struct {
	lifetime              context.Context
	openDestination       fileexchange.OpenDestination
	openLoggedInDirectory func(context.Context, state.FolderRoot) (*fileexchange.Directory, error)
	restoringDirectories  bool
	nextDirectoryAttempt  time.Time
	workingShared         map[sharedKey]bool
	store                 *state.Store
	control               transferControl
	routes                connectivity.ObservationSource
	sources               *fileexchange.Sources
	destinations          *fileexchange.Destinations
	inspect               fileexchange.RecoverDestination
	handler               *fileexchange.Handler
	retry                 time.Duration
	maxPages, maxActive   int
	now                   func() time.Time
	wake                  chan struct{}
	notifyReceipt         func()
	mu                    sync.Mutex
	incoming              map[string]state.FileOffer
	folderOps             map[string]control.FileAccess
	directories           map[directoryKey]*fileexchange.Directory
	incomingProfile       string
	activeRequests        map[*fileRequest]bool
	sending               map[string]bool
	jobs                  sync.WaitGroup
	server                *http.Server
	stopped               chan struct{}
	address               netip.Addr
}

func newFileTransfers(store *state.Store, control transferControl, routes connectivity.ObservationSource, sources *fileexchange.Sources, open fileexchange.OpenDestination, inspect fileexchange.RecoverDestination, retry time.Duration, pages, active int, notifyReceipt func()) *fileTransfers {
	f := &fileTransfers{openDestination: open, store: store, control: control, routes: routes, sources: sources, destinations: fileexchange.NewDestinations(store, active, open, time.Now), inspect: inspect, retry: retry, maxPages: pages, maxActive: active, now: time.Now, wake: make(chan struct{}, 1), sending: map[string]bool{}, notifyReceipt: notifyReceipt}
	f.handler = &fileexchange.Handler{Writes: f, Folders: f, Readers: f, Directory: f.listDirectory, Inbox: &fileexchange.Inbox{Store: store, Resolve: f.resolveOffer, Now: f.now}, Publish: f.publish, Begin: f.begin}
	return f
}

func (f *fileTransfers) begin(ctx context.Context, r state.FileReceipt) (func(bool), error) {
	p, _, s, err := f.incomingOffer(ctx, r.Offer.Operation)
	defer clearConnectionKeys(s)
	if err != nil {
		return nil, err
	}
	finish, err := f.destinations.Begin(ctx, p.ID, r)
	if err != nil {
		return nil, err
	}
	return func(saved bool) { finish(saved); f.notifyReceipt(); f.notify() }, nil
}

func (f *fileTransfers) publish(ctx context.Context, r state.FileReceipt, src *os.File, digest [sha256.Size]byte) error {
	o := r.Offer
	b := &files.FileOperationBinding{OperationId: o.Operation, GrantId: o.Grant, ResourceId: o.Resource, GrantRevision: o.Revision}
	profile, _, err := f.resolveOffer(ctx, b)
	if err != nil {
		return err
	}
	check := func(ctx context.Context) error {
		id, current, e := f.resolveOffer(ctx, b)
		current.Name, current.Size = o.Name, o.Size
		if e != nil || id != profile || current != o {
			return fileexchange.ErrAccess
		}
		return nil
	}
	err = f.destinations.Publish(ctx, profile, r, src, digest, check)
	f.notify()
	f.notifyReceipt()
	return err
}

func (f *fileTransfers) notify() {
	select {
	case f.wake <- struct{}{}:
	default:
	}
}

func (f *fileTransfers) peerAvailable(p state.Profile, node string) bool {
	_, _, ready := fileAddresses(p, f.routes.ConnectionSnapshot(), node, f.now())
	return ready
}

func (f *fileTransfers) Run(ctx context.Context) error {
	defer f.sources.Close()
	defer f.dropDirectories("")
	defer f.destinations.Close()
	defer f.jobs.Wait()
	f.mu.Lock()
	f.lifetime = ctx
	f.mu.Unlock()
	defer func() { f.mu.Lock(); f.lifetime = nil; f.mu.Unlock(); f.closeServer() }()
	for ctx.Err() == nil {
		f.sync(ctx)
		select {
		case <-ctx.Done():
		case <-f.wake:
		case <-time.After(f.retry):
		}
	}
	return ctx.Err()
}

func (f *fileTransfers) closeServer() {
	if f.server != nil {
		_ = f.server.Close()
		f.server = nil
		f.address = netip.Addr{}
	}
}

func (f *fileTransfers) listen(ctx context.Context, local netip.Addr) error {
	if f.server != nil && f.address == local {
		select {
		case <-f.stopped:
		default:
			return nil
		}
	}
	f.closeServer()
	l, err := new(net.ListenConfig).Listen(ctx, "tcp4", netip.AddrPortFrom(local, fileexchange.FilePort).String())
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	path, handler := filesv1connect.NewFileExchangeServiceHandler(f.handler, connect.WithReadMaxBytes(2*fileexchange.ChunkSize), connect.WithSendMaxBytes(2*fileexchange.ChunkSize))
	mux.Handle(path, handler)
	s := &http.Server{Handler: fileexchange.BindPeer(mux, f.channel, f.now, f.enter), TLSConfig: fileexchange.PeerServerTLS(f.channel, f.now), ReadHeaderTimeout: f.retry, MaxHeaderBytes: 16384,
		ErrorLog: diagnostics.HTTPErrorLog(ctx, "file.server"), BaseContext: func(net.Listener) context.Context { return ctx }}
	s.HTTP2 = &http.HTTP2Config{MaxConcurrentStreams: 1}
	done := make(chan struct{})
	f.server, f.address, f.stopped = s, local, done
	f.jobs.Go(func() {
		defer close(done)
		if err := s.ServeTLS(netutil.LimitListener(l, f.maxActive), "", ""); err != http.ErrServerClosed {
			diagnostics.Report(ctx, "file.server.serve", err)
		}
	})
	return nil
}

func (f *fileTransfers) sync(ctx context.Context) {
	s, err := f.store.Load(ctx)
	diagnostics.Report(ctx, "file.transfer.load", err)
	defer clearConnectionKeys(s)
	p := s.Profiles[s.ActiveProfileID]
	if err == nil {
		f.scheduleDirectoryRestore(ctx, p)
		f.recoverFolderMutations(ctx, p)
		f.recoverShared(ctx, p)
		f.dropDirectories(s.ActiveProfileID)
		f.sources.DropOtherProfiles(s.ActiveProfileID)
		f.destinations.DropOtherProfiles(s.ActiveProfileID)
		for op, r := range p.IncomingFiles {
			if r.State == state.FilePending {
				continue
			}
			if r.State != state.FileAccepted || !p.FileRecipient(r.Offer, f.now()) {
				f.destinations.Release(p.ID, op)
				continue
			}
			if err := f.destinations.Reconcile(ctx, p.ID, r, f.inspect); err == nil {
				f.notifyReceipt()
			} else {
				diagnostics.Report(ctx, "file.destination.reconcile", err)
			}
		}
	}
	local, _, ready := fileAddresses(p, f.routes.ConnectionSnapshot(), "", f.now())
	if err != nil || !ready {
		f.setIncoming("", control.FileWork{})
		f.closeServer()
	}
	var work control.FileWork
	if err == nil && ready {
		work, err = f.control.IncomingFileWork(ctx, p, f.maxPages)
		diagnostics.Report(ctx, "file.transfer.incoming", err)
		if err != nil {
			work = control.FileWork{}
		}
	}
	incoming := work.Transfers
	if len(incoming) > 0 || len(work.Folders) > 0 || len(p.OutgoingFiles) > 0 {
		if len(p.FileTLSSeed) == 0 {
			if err := f.store.EnsureFileKey(ctx, p.ID); err == nil {
				f.notify()
			} else {
				diagnostics.Report(ctx, "file.transfer.ensure_key", err)
			}
			return
		}
	}
	f.setIncoming(p.ID, work)
	if err == nil {
		for _, g := range work.Changes {
			f.applyGrant(ctx, p, g)
		}
		for op, r := range p.IncomingFiles {
			if _, present := incoming[op]; present || r.Publication != "" || r.State != state.FilePending && r.State != state.FileAccepted || !p.FileRecipient(r.Offer, f.now()) {
				continue
			}
			remote, e := f.control.TransferResult(ctx, p, r.Offer)
			diagnostics.Report(ctx, "file.transfer.result", e)
			if e == nil && remote == wire.FileOperationState_FILE_OPERATION_STATE_RESTRICTED {
				diagnostics.Report(ctx, "file.transfer.stop_receipt", f.stopReceipt(ctx, p.ID, r))
			}
		}
	}
	serve := len(incoming) > 0 || len(work.Folders) > 0
	if serve {
		listenErr := f.listen(ctx, local)
		diagnostics.Report(ctx, "file.server.listen", listenErr)
		serve = listenErr == nil
	}
	if serve {
		for _, a := range work.Folders {
			key, _, err := f.folderAuthority(ctx, p, a)
			diagnostics.Report(ctx, "file.folder.authority", err)
			clear(key)
		}
		for _, offer := range incoming {
			if ctx.Err() != nil {
				return
			}
			// Both keys must be registered before the sender learns the peer pin.
			key, _, err := f.authority(ctx, p, offer)
			diagnostics.Report(ctx, "file.transfer.authority", err)
			clear(key)
		}
	} else {
		f.closeServer()
	}
	for op, send := range p.OutgoingFiles {
		f.mu.Lock()
		running := f.sending[op]
		f.mu.Unlock()
		if running {
			continue
		}
		if send.State == ipc.FileDeliveryState_FILE_DELIVERY_STATE_TRANSFERRING {
			unknown := send
			unknown.State = ipc.FileDeliveryState_FILE_DELIVERY_STATE_UNCONFIRMED
			diagnostics.Report(ctx, "file.send.unconfirmed", f.saveSend(ctx, p.ID, send, unknown))
			f.notifyReceipt()
		}
		if send.Terminal() || send.CancelCommand != "" || send.State == ipc.FileDeliveryState_FILE_DELIVERY_STATE_UNCONFIRMED || send.State == ipc.FileDeliveryState_FILE_DELIVERY_STATE_TRANSFERRING {
			f.sources.Release(p.ID, op)
			continue
		}
		if !p.FileSender(send.Offer, f.now()) {
			continue
		}
		f.mu.Lock()
		if f.sending[op] || len(f.sending) >= f.maxActive {
			f.mu.Unlock()
			continue
		}
		f.sending[op] = true
		f.mu.Unlock()
		f.jobs.Go(func() {
			defer func() { f.mu.Lock(); delete(f.sending, op); f.mu.Unlock() }()
			f.send(ctx, p.ID, send)
		})
	}
}

func (f *fileTransfers) setIncoming(profile string, work control.FileWork) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.incomingProfile, f.incoming, f.folderOps = profile, work.Transfers, work.Folders
	for req := range f.activeRequests {
		if req.profile != profile || req.offer.Operation != "" && work.Transfers[req.offer.Operation] != req.offer || req.folder.Operation != "" && work.Folders[req.folder.Operation] != req.folder {
			req.cancel()
		}
	}
}

func (f *fileTransfers) authority(ctx context.Context, p state.Profile, o state.FileOffer) ([]byte, fileexchange.PeerLease, error) {
	node := o.SenderNode
	if p.FileSender(o, f.now()) {
		node = o.RecipientNode
	}
	if _, _, ok := fileAddresses(p, f.routes.ConnectionSnapshot(), node, f.now()); !ok {
		return nil, fileexchange.PeerLease{}, fileexchange.ErrAccess
	}
	key, err := p.FileEndpointKey(o.Operation)
	if err != nil {
		clear(key)
		return nil, fileexchange.PeerLease{}, err
	}
	hash, err := fileexchange.EndpointFingerprint(key)
	if err != nil {
		return nil, fileexchange.PeerLease{}, err
	}
	d, err := f.control.AuthorizeTransfer(ctx, p, o, hash)
	if err != nil {
		clear(key)
		return nil, fileexchange.PeerLease{}, err
	}
	if d.State != wire.FileOperationState_FILE_OPERATION_STATE_AUTHORIZED {
		clear(key)
		return nil, fileexchange.PeerLease{}, errPeerPending
	}
	return key, fileexchange.PeerLease{Operation: o.Operation, Grant: o.Grant, Resource: o.Resource, Revision: o.Revision, Action: wire.FileOperationAction_FILE_OPERATION_ACTION_RECEIVE, PeerKey: d.PeerKey, Until: d.Until}, nil
}

var errPeerPending = errors.New("file peer is preparing its endpoint")

func (f *fileTransfers) incomingOffer(ctx context.Context, op string) (state.Profile, state.FileOffer, state.State, error) {
	f.mu.Lock()
	o, ok := f.incoming[op]
	profile := f.incomingProfile
	f.mu.Unlock()
	if !ok {
		return state.Profile{}, o, state.State{}, fileexchange.ErrAccess
	}
	s, err := f.store.Load(ctx)
	p := s.Profiles[profile]
	if err != nil || s.ActiveProfileID != profile || !p.FileRecipient(o, f.now()) {
		return state.Profile{}, o, s, fileexchange.ErrAccess
	}
	return p, o, s, nil
}

func (f *fileTransfers) channel(ctx context.Context, op string) ([]byte, fileexchange.PeerLease, error) {
	f.mu.Lock()
	a, isFolder := f.folderOps[op]
	profile := f.incomingProfile
	f.mu.Unlock()
	if isFolder {
		s, err := f.store.Load(ctx)
		defer clearConnectionKeys(s)
		if err != nil || profile != s.ActiveProfileID {
			return nil, fileexchange.PeerLease{}, fileexchange.ErrAccess
		}
		return f.folderAuthority(ctx, s.Profiles[profile], a)
	}
	p, o, s, err := f.incomingOffer(ctx, op)
	defer clearConnectionKeys(s)
	if err != nil {
		return nil, fileexchange.PeerLease{}, err
	}
	return f.authority(ctx, p, o)
}
func (f *fileTransfers) resolveOffer(ctx context.Context, b *files.FileOperationBinding) (string, state.FileOffer, error) {
	p, o, s, err := f.incomingOffer(ctx, b.GetOperationId())
	defer clearConnectionKeys(s)
	if err != nil || b.GetGrantId() != o.Grant || b.GetResourceId() != o.Resource || b.GetGrantRevision() != o.Revision {
		return "", state.FileOffer{}, fileexchange.ErrAccess
	}
	key, lease, err := f.authority(ctx, p, o)
	clear(key)
	if err != nil || fileexchange.VerifyChannel(ctx, lease, f.now()) != nil {
		return "", state.FileOffer{}, fileexchange.ErrAccess
	}
	return p.ID, o, nil
}
