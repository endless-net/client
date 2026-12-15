package state

import (
	"crypto/sha256"
	"crypto/subtle"
	"time"

	api "github.com/endless-net/client/api/client/v0"
	limits "github.com/endless-net/coordinator/api/remoteaccess"
)

// RemoteView is a protected receipt written before a remote side effect. It
// contains no credentials, content or raw widget secret. Runtime binds the
// attempt to this service lifetime even if the old widget still has its ID.
type RemoteView struct {
	Runtime, User, Session, Registration, Source, Account, Network, Target string
	SecretHash                                                             [sha256.Size]byte
	Protocol                                                               api.RemoteAccessProtocol
	Port                                                                   uint32
	PreparedAt, RequestedUntil                                             time.Time
}

func (v RemoteView) Matches(secret []byte) bool {
	digest := sha256.Sum256(secret)
	return len(secret) == sha256.Size && subtle.ConstantTimeCompare(digest[:], v.SecretHash[:]) == 1
}

func (v RemoteView) RetainUntil() time.Time {
	return v.PreparedAt.Add(limits.StepUpLifetime + limits.SessionLifetime)
}

func OwnerRemoteEndpoint(protocol api.RemoteAccessProtocol, port uint32) bool {
	switch protocol {
	case api.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_SSH:
		return port == 22
	case api.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_RDP:
		return port == 3389
	case api.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_VNC_VIEW, api.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_VNC_CONTROL:
		return port == 0
	default:
		return false
	}
}

// ValidRemoteEndpoint prevents assistance from dialing a TCP service.
func ValidRemoteEndpoint(protocol api.RemoteAccessProtocol, port uint32) bool {
	switch protocol {
	case api.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_SSH, api.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_RDP:
		return port > 0 && port <= 65535
	case api.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_VNC_VIEW, api.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_VNC_CONTROL:
		return port == 0
	default:
		return false
	}
}

func (v RemoteView) valid() bool {
	return validID(v.Runtime) && v.User != "" && v.Session != "" && v.Registration != "" && v.Source != "" &&
		v.Account != "" && v.Network != "" && v.Target != "" && v.Target != v.Source && v.SecretHash != ([32]byte{}) &&
		ValidRemoteEndpoint(v.Protocol, v.Port) && !v.PreparedAt.IsZero() && (v.RequestedUntil.IsZero() || v.PreparedAt.Before(v.RequestedUntil))
}

func validRemoteViews(p Profile) bool {
	for id, v := range p.RemoteViews {
		if !validID(id) || !v.valid() {
			return false
		}
	}
	return true
}
