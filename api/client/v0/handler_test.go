package clientv0_test

import (
	"bytes"
	"testing"
	"time"

	api "github.com/endless-net/client/api/client/v0"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestSingleUseConsent(t *testing.T) {
	now := time.Unix(1800000000, 0)
	lease := &api.HandlerOffer{HandlerId: "handler", SourceRegistrationId: "source-reg", Resource: &api.ResourceRef{AccountId: "account", NetworkId: "net", TargetNodeId: "target", TargetRegistrationId: "target-reg", ResourceId: "resource", Revision: 1}, SessionId: "session", SourceNodeId: "source", OperatorUserId: "user", ActionId: "view", AccessUntil: timestamppb.New(now.Add(time.Minute))}
	p, i, err := api.NewPendingOffer(lease, now)
	if err != nil {
		t.Fatal(err)
	}
	d := &api.HandlerDecision{SessionId: i.SessionId, Challenge: i.Challenge, AcceptedActionId: i.ActionId}
	results := make(chan bool, 2)
	for range 2 {
		go func() { results <- p.Consume(d, now) }()
	}
	first, second := <-results, <-results
	if first == second {
		t.Fatal("expected exactly one successful answer")
	}
	p, other, err := api.NewPendingOffer(lease, now)
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Equal(i.Challenge, other.Challenge) || p.Consume(d, now) {
		t.Fatal("replayed invitation")
	}
	d.Challenge = other.Challenge
	if p.Consume(d, now) {
		t.Fatal("denial reopened")
	}
}

func TestHandlerDecision(t *testing.T) {
	now := time.Unix(1800000000, 0)
	i := &api.HandlerOffer{HandlerId: "handler", SourceRegistrationId: "source-reg", Resource: &api.ResourceRef{AccountId: "account", NetworkId: "net", TargetNodeId: "target", TargetRegistrationId: "target-reg", ResourceId: "resource", Revision: 1}, SessionId: "session", SourceNodeId: "source", OperatorUserId: "user", ActionId: "view", Challenge: bytes.Repeat([]byte{1}, 32), AccessUntil: timestamppb.New(now.Add(time.Second))}
	d := &api.HandlerDecision{SessionId: i.SessionId, Challenge: bytes.Clone(i.Challenge), AcceptedActionId: i.ActionId}
	if !i.Accepts(d, now) || i.Accepts(nil, now) || i.Accepts(d, i.AccessUntil.AsTime()) {
		t.Fatal("invalid decision boundary")
	}
	d.AcceptedActionId = "control"
	if i.Accepts(d, now) {
		t.Fatal("control escalation")
	}
	i.ActionId = d.AcceptedActionId
	if !i.Accepts(d, now) {
		t.Fatal("control rejected")
	}
	d.Challenge[0]++
	if i.Accepts(d, now) {
		t.Fatal("stale challenge")
	}
	d.Challenge = i.Challenge
	d.SessionId = "another"
	if i.Accepts(d, now) {
		t.Fatal("wrong session")
	}
}

func TestHandlerRejectsIncompleteOffers(t *testing.T) {
	now := time.Unix(1800000000, 0)
	offer := &api.HandlerOffer{SessionId: "session", HandlerId: "agent", ActionId: "act", OperatorUserId: "user", SourceNodeId: "source", SourceRegistrationId: "reg", AccessUntil: timestamppb.New(now.Add(time.Minute))}
	if _, _, err := api.NewPendingOffer(offer, now); err == nil {
		t.Fatal("missing destination")
	}
	offer.Resource = &api.ResourceRef{AccountId: "account", NetworkId: "net", TargetNodeId: "target", TargetRegistrationId: "target-reg", ResourceId: "resource", Revision: 1}
	p, i, err := api.NewPendingOffer(offer, now)
	if err != nil {
		t.Fatal(err)
	}
	d := &api.HandlerDecision{SessionId: i.SessionId, Challenge: i.Challenge, AcceptedActionId: i.ActionId}
	if p.Consume(nil, now) || p.Consume(d, now) {
		t.Fatal("withdrawn offer reused")
	}
	p, i, err = api.NewPendingOffer(offer, now)
	if err != nil {
		t.Fatal(err)
	}
	d.Challenge = i.Challenge
	d.AcceptedActionId = "different"
	if p.Consume(d, now) {
		t.Fatal("substituted action")
	}
	d.AcceptedActionId = i.ActionId
	if p.Consume(d, now) {
		t.Fatal("refusal did not consume offer")
	}
}
