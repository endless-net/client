package localapi

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"net"
	"time"

	api "github.com/endless-net/client/api/client/v0"
	peer "github.com/endless-net/client/api/remote/v1"
	"github.com/endless-net/client/internal/localipc"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/proto"
)

type assistanceWatch struct {
	profile string
	offers  chan assistanceOffer
}

type assistanceOffer struct {
	ctx      context.Context
	conn     net.Conn
	invite   *api.RemoteAssistanceInvitation
	pending  *api.PendingAssistance
	accepted chan bool
}

// OfferAssistance is called after mutual peer authentication and lease checks.
// Exactly one console stream can claim an invitation. No network listener.
func (c *Controller) OfferAssistance(ctx context.Context, profile string, l *wire.RemoteAccessLease) (net.Conn, <-chan bool, error) {
	if ctx.Err() != nil || l.GetTarget() == nil || l.Target.TargetPort != 0 || profile == "" {
		return nil, nil, remoteDenied()
	}
	pending, invite, err := api.NewPendingAssistance(&api.RemoteAssistanceInvitation{
		SessionId: l.GetChannel().GetSessionId(), OperatorUserId: l.OperatorUserId, SourceNodeId: l.SourceNodeId,
		Protocol: api.RemoteAccessProtocol(l.Target.Protocol), AccessUntil: proto.CloneOf(l.AccessUntil)}, c.config.Now())
	if err != nil {
		return nil, nil, remoteDenied()
	}
	c.remoteMu.Lock()
	defer c.remoteMu.Unlock()
	w := c.assistance
	if w == nil || w.profile != profile {
		return nil, nil, remoteDenied()
	}
	local, remote := net.Pipe()
	accepted := make(chan bool, 1)
	select {
	case w.offers <- assistanceOffer{ctx, local, invite, pending, accepted}:
		return remote, accepted, nil
	default:
		_ = local.Close()
		_ = remote.Close()
		return nil, nil, remoteDenied()
	}
}

type assistanceStream = grpc.BidiStreamingServer[api.WatchRemoteAssistanceRequest, api.WatchRemoteAssistanceResponse]

func (c *Controller) WatchRemoteAssistance(stream assistanceStream) error {
	ctx := stream.Context()
	os, err := localipc.Caller(ctx)
	if err != nil || !os.ActiveConsole() {
		return remoteDenied()
	}
	first, err := stream.Recv()
	if err != nil || !knownRemote(first) || !knownRemote(first.GetAttach()) {
		return remoteInput()
	}
	ref := first.GetAttach()
	owner := func() (string, error) {
		if !os.ActiveConsole() {
			return "", remoteDenied()
		}
		s, err := c.store.Load(ctx)
		defer clearProfileKeys(s)
		if err != nil {
			return "", remoteDenied()
		}
		p, session, err := c.remoteProfile(&s, os, ref)
		if err != nil {
			return "", err
		}
		return p.Secrets.RegistrationID + "\x00" + session.SessionID, nil
	}
	original, err := owner()
	if err != nil {
		return err
	}
	w := &assistanceWatch{ref.ProfileId, make(chan assistanceOffer)}
	c.remoteMu.Lock()
	if c.assistance != nil {
		c.remoteMu.Unlock()
		return remoteDenied()
	}
	c.assistance = w
	c.remoteMu.Unlock()
	defer func() { c.remoteMu.Lock(); c.assistance = nil; c.remoteMu.Unlock() }()
	current := func() bool { now, err := owner(); return err == nil && original == now }
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if !current() {
				return remoteDenied()
			}
		case offer := <-w.offers:
			defer close(offer.accepted)
			defer offer.conn.Close() //nolint:errcheck // Discard the stream after every decision.
			if !current() {
				return remoteDenied()
			}
			return serveAssistance(stream, offer, current, c.config.Now)
		}
	}
}

func serveAssistance(stream assistanceStream, o assistanceOffer, current func() bool, now func() time.Time) error {
	ctx, cancel := context.WithTimeout(stream.Context(), o.invite.AccessUntil.AsTime().Sub(now()))
	unblock := context.AfterFunc(ctx, func() { _ = o.conn.Close() })
	defer unblock()
	defer cancel()
	stop := context.AfterFunc(o.ctx, cancel)
	defer stop()
	if o.ctx.Err() != nil || !now().Before(o.invite.AccessUntil.AsTime()) {
		return remoteDenied()
	}
	incoming := make(chan *api.WatchRemoteAssistanceRequest)
	outgoing := make(chan *api.WatchRemoteAssistanceResponse)
	go func() {
		defer cancel()
		for {
			msg, err := stream.Recv()
			if err != nil || !knownRemote(msg) || msg.GetStop() {
				return
			}
			select {
			case incoming <- msg:
			case <-ctx.Done():
				return
			}
		}
	}()
	go func() {
		defer cancel()
		for {
			select {
			case <-ctx.Done():
				return
			case msg := <-outgoing:
				if ctx.Err() != nil || stream.Send(msg) != nil {
					return
				}
			}
		}
	}()
	deadline := time.NewTimer(o.invite.AccessUntil.AsTime().Sub(now()))
	defer deadline.Stop()
	send := func(msg *api.WatchRemoteAssistanceResponse) bool {
		select {
		case <-ctx.Done():
			return false
		case <-deadline.C:
			cancel()
			return false
		case outgoing <- msg:
			return true
		case <-time.After(3 * time.Second):
			return false
		}
	}
	if !send(&api.WatchRemoteAssistanceResponse{Frame: &api.WatchRemoteAssistanceResponse_Invitation{Invitation: o.invite}}) {
		return remoteDenied()
	}
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	var probe []byte
	var active bool
	data := make(chan []byte)
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-deadline.C:
			return remoteDenied()
		case <-ticker.C:
			if probe != nil || !current() {
				return remoteDenied()
			}
			probe = make([]byte, 32)
			if _, err := rand.Read(probe); err != nil {
				return err
			}
			if !send(&api.WatchRemoteAssistanceResponse{Frame: &api.WatchRemoteAssistanceResponse_PresenceProbe{PresenceProbe: probe}}) {
				return remoteDenied()
			}
		case msg := <-incoming:
			if o.ctx.Err() != nil || !now().Before(o.invite.AccessUntil.AsTime()) {
				return remoteDenied()
			}
			switch f := msg.Frame.(type) {
			case *api.WatchRemoteAssistanceRequest_Decision:
				if active || !o.pending.Consume(f.Decision, now()) || !current() {
					return remoteDenied()
				}
				active = true
				o.accepted <- true
				if !send(&api.WatchRemoteAssistanceResponse{Frame: &api.WatchRemoteAssistanceResponse_Active{Active: true}}) {
					return remoteDenied()
				}
				go func() {
					defer cancel()
					for {
						buf := make([]byte, peer.MaxDataBytes)
						n, err := o.conn.Read(buf)
						if err != nil || n == 0 {
							return
						}
						select {
						case data <- buf[:n]:
						case <-ctx.Done():
							return
						}
					}
				}()
			case *api.WatchRemoteAssistanceRequest_PresenceReply:
				if probe == nil || subtle.ConstantTimeCompare(probe, f.PresenceReply) != 1 {
					return remoteDenied()
				}
				probe = nil
			case *api.WatchRemoteAssistanceRequest_Data:
				if !active || !peer.ValidData(f.Data) {
					return remoteDenied()
				}
				if err := o.conn.SetWriteDeadline(time.Now().Add(2 * time.Second)); err != nil {
					return err
				}
				if _, err := o.conn.Write(f.Data); err != nil {
					return err
				}
			default:
				return remoteDenied()
			}
		case b := <-data:
			if !active || o.ctx.Err() != nil || !now().Before(o.invite.AccessUntil.AsTime()) || !send(&api.WatchRemoteAssistanceResponse{Frame: &api.WatchRemoteAssistanceResponse_Data{Data: b}}) {
				return remoteDenied()
			}
		}
	}
}
