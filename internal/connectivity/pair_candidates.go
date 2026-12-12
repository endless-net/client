package connectivity

import (
	"context"
	"crypto/mldsa"
	"encoding/base64"
	"maps"
	"reflect"
	"slices"
	"time"

	"github.com/endless-net/client/internal/control"
	api "github.com/endless-net/coordinator/api/enrollment"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	signing "github.com/endless-net/signing/api/contract"
)

type candidatePlan struct {
	sequence uint64
	plan     *api.PeerTransportPlan
}

// PairCandidatesExpired is a verified update whose original signed plan no
// longer authorizes a path. Only a fresh full map can replace its authority.
type PairCandidatesExpired struct {
	ExpiresAt, LocalTime, ServerTimeUpper time.Time
}

func (*PairCandidatesExpired) Error() string { return "signed pair candidate plan expired" }
func (*PairCandidatesExpired) Unwrap() error { return ErrResync }

func (m Map) CandidateSerial() uint64 { return m.candidateSerial }

func (m Map) SameCandidates(other Map) bool {
	return m.candidateSerial == other.candidateSerial && m.candidateNonce == other.candidateNonce
}

func (m Map) SamePeerCandidates(other Map, peer string) bool {
	return m.candidates[peer].plan == other.candidates[peer].plan
}

// TransportSnapshot substitutes only independently verified pair plans. All
// authorization consumers continue to read the original signed snapshot.
func (m Map) TransportSnapshot() (api.NetworkMapSnapshot, error) {
	if len(m.candidates) != 0 {
		m.snapshot.Peers = slices.Clone(m.snapshot.Peers)
		for i := range m.snapshot.Peers {
			if p, ok := m.candidates[m.snapshot.Peers[i].ID]; ok {
				m.snapshot.Peers[i].Transport = p.plan
			}
		}
	}
	return m.Snapshot()
}

// LocalCandidateNode reconstructs only the endpoints in this signed pair
// plan. An address learned for one peer cannot change another peer's plan.
func (m Map) LocalCandidateNode(n api.Node, peer string) api.Node {
	p, ok := m.candidates[peer]
	if !ok || n.Transport == nil {
		return n
	}
	return nodeForPair(n, p.plan)
}

func nodeForPair(n api.Node, p *api.PeerTransportPlan) api.Node {
	ad := *n.Transport
	ad.Endpoints = []api.TransportEndpoint{}
	for _, offer := range p.Profiles {
		for _, address := range offer.LocalEndpoints {
			ad.Endpoints = append(ad.Endpoints, api.TransportEndpoint{ProfileID: offer.Profile.ID, ProfileDigest: offer.Digest, Endpoint: address})
		}
	}
	n.Transport = &ad
	return n
}

func sameCandidateBasis(a, b api.PeerTransportPlan) bool {
	a.PeerAdvertisement.Endpoints, b.PeerAdvertisement.Endpoints = nil, nil
	a.Profiles, b.Profiles = slices.Clone(a.Profiles), slices.Clone(b.Profiles)
	for _, offers := range [][]api.TransportProfileOffer{a.Profiles, b.Profiles} {
		for i := range offers {
			offers[i].LocalEndpoints, offers[i].PeerEndpoints = nil, nil
		}
	}
	return reflect.DeepEqual(a, b)
}

func (v *Verifier) pairUpdate(ctx context.Context, base Map, frame *wire.SignedPairCandidates, nonce string) (Map, error) {
	var empty Map
	s := base.snapshot
	if s.MapSignature == nil || base.Denied() || s.Node.Transport == nil {
		return empty, ErrMapEvent
	}
	trust, err := v.currentTrust(ctx)
	if err != nil {
		return empty, err
	}
	now, err := v.config.Clock.Sample()
	if err != nil {
		return empty, ErrClock
	}
	upper, err := base.timeProof.upper(now)
	if err != nil {
		return empty, err
	}
	key, err := signing.ResolveBootstrapKey(trust.TrustBundle, s.MapSignature.KeyID, now.Wall)
	if err != nil || !keyCurrentAt(key, upper) || trust.announcement.Validate(upper) != nil ||
		trust.rootVerified && !trust.announcement.VerifiedAt(upper) {
		return empty, ErrTrust
	}
	public, err := base64.RawURLEncoding.Strict().DecodeString(key.PublicKey)
	if err != nil {
		return empty, ErrTrust
	}
	publicKey, err := mldsa.NewPublicKey(mldsa.MLDSA65(), public)
	if err != nil {
		return empty, ErrTrust
	}
	update, err := api.VerifyPairCandidatesEnvelope(frame, publicKey, s.MapSignature.PayloadHash, nonce)
	if err != nil {
		return empty, ErrMapEnvelope
	}
	p, err := control.PairPlan(update.Plan)
	if err != nil || p == nil {
		return empty, ErrMapEvent
	}
	for _, peer := range s.Peers {
		if peer.ID != p.PeerNodeID {
			continue
		}
		if peer.Transport == nil || !sameCandidateBasis(*peer.Transport, *p) ||
			api.ValidatePeerTransportPlan(*p, s.Network, nodeForPair(s.Node, p), peer, s.Revision, s.MapSignature.IssuedAt) != nil {
			return empty, ErrMapEvent
		}
		if update.Sequence <= base.candidates[peer.ID].sequence {
			return base, ErrReplay
		}
		if !upper.Before(p.ExpiresAt) || !now.Wall.Before(p.ExpiresAt) {
			return empty, &PairCandidatesExpired{ExpiresAt: p.ExpiresAt, LocalTime: now.Wall, ServerTimeUpper: upper}
		}
		next := maps.Clone(base.candidates)
		if next == nil {
			next = make(map[string]candidatePlan)
		}
		next[peer.ID] = candidatePlan{sequence: update.Sequence, plan: p}
		base.candidates, base.candidateSerial, base.candidateNonce = next, base.candidateSerial+1, nonce
		return base, nil
	}
	return empty, ErrMapEvent
}
