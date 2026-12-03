package app

import (
	"testing"
	"time"

	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/state"
	wire "github.com/endless-net/coordinator/api/publicquery/v1"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestGrantAcknowledgementWaitsForOldStreamAndPreservesOtherRecipient(t *testing.T) {
	for _, mode := range []string{"changed", "revoked", "expired"} {
		t.Run(mode, func(t *testing.T) {
			now := time.Now()
			f := &fileTransfers{maxActive: 4}
			offer := state.FileOffer{Operation: "first", Grant: "grant", Revision: 1}
			other := state.FileOffer{Operation: "second", Grant: "other", Revision: 1}
			f.setIncoming("p", control.FileWork{Transfers: map[string]state.FileOffer{"first": offer, "second": other}})
			cancelled := false
			leave, err := f.enter("first", func() { cancelled = true })
			if err != nil {
				t.Fatal(err)
			}
			g := &wire.FileGrant{GrantId: "grant", Revision: 1}
			switch mode {
			case "changed":
				g.Revision++
			case "revoked":
				g.RevokedAt = timestamppb.New(now)
			default:
				g.ExpiresAt = timestamppb.New(now)
			}
			if f.drainGrant("p", g, now) || !cancelled {
				t.Fatal("acknowledged before stream closed")
			}
			if _, e := f.enter("first", func() {}); e == nil {
				t.Fatal("old grant reopened")
			}
			closeOther, e := f.enter("second", func() {})
			if e != nil {
				t.Fatal("other recipient blocked", e)
			}
			defer closeOther()
			leave()
			if !f.drainGrant("p", g, now) {
				t.Fatal("closed stream prevented acknowledgement")
			}
		})
	}
}
