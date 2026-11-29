package dataplane

import (
	"testing"

	"github.com/endless-net/client/api/transport"
	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

func TestSignedPlanAllowsOneEndpointForTwoProfiles(t *testing.T) {
	f := newCandidateFixture(t)
	before := f.verified.Cursor()
	plan := f.snapshot.Peers[0].Transport
	second := plan.Profiles[0]
	second.Profile.ID = "second-profile"
	digest, err := transport.ProfileDigest(second.Profile)
	if err != nil {
		t.Fatal(err)
	}
	second.Digest = digest
	plan.Profiles = append(plan.Profiles, second)
	for _, ad := range []*coordinator.TransportAdvertisement{f.snapshot.Node.Transport, &plan.PeerAdvertisement} {
		ep := ad.Endpoints[0]
		ep.ProfileID, ep.ProfileDigest = second.Profile.ID, second.Digest
		ad.Endpoints = append(ad.Endpoints, ep)
	}
	f.snapshot.Network.Revision++
	f.snapshot.Revision.Network++
	f.refresh(t, &before)
	for _, offer := range plan.Profiles {
		channel, err := newCandidateAssignment(f.verified, f.lease, "peer", offer.Profile.ID, f.clock.sample.Wall)
		if err != nil {
			t.Fatal(err)
		}
		if channel.localEndpoint != second.LocalEndpoints[0] || channel.peerEndpoint != second.PeerEndpoints[0] || channel.offer.Digest != offer.Digest {
			t.Fatal("shared endpoint lost its signed profile binding")
		}
	}
}
