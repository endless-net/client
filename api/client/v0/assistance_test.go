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
	lease := &api.RemoteAssistanceInvitation{SessionId: "session", SourceNodeId: "source", OperatorUserId: "user", Protocol: api.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_VNC_VIEW, AccessUntil: timestamppb.New(now.Add(time.Minute))}
	p, i, err := api.NewPendingAssistance(lease, now)
	if err != nil {
		t.Fatal(err)
	}
	d := &api.RemoteAssistanceDecision{SessionId: i.SessionId, Challenge: i.Challenge, AcceptedProtocol: i.Protocol}
	results := make(chan bool, 2)
	for range 2 {
		go func() { results <- p.Consume(d, now) }()
	}
	first, second := <-results, <-results
	if first == second {
		t.Fatal("expected exactly one successful answer")
	}
	p, other, err := api.NewPendingAssistance(lease, now)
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

func TestAssistanceDecision(t *testing.T) {
	now := time.Unix(1800000000, 0)
	i := &api.RemoteAssistanceInvitation{SessionId: "session", SourceNodeId: "source", OperatorUserId: "user", Protocol: api.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_VNC_VIEW, Challenge: bytes.Repeat([]byte{1}, 32), AccessUntil: timestamppb.New(now.Add(time.Second))}
	d := &api.RemoteAssistanceDecision{SessionId: i.SessionId, Challenge: bytes.Clone(i.Challenge), AcceptedProtocol: i.Protocol}
	if !i.Accepts(d, now) || i.Accepts(nil, now) || i.Accepts(d, i.AccessUntil.AsTime()) {
		t.Fatal("invalid decision boundary")
	}
	d.AcceptedProtocol = api.RemoteAccessProtocol_REMOTE_ACCESS_PROTOCOL_VNC_CONTROL
	if i.Accepts(d, now) {
		t.Fatal("control escalation")
	}
	i.Protocol = d.AcceptedProtocol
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
