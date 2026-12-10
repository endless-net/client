package localapi

import (
	"bytes"
	"testing"
	"time"

	clientv0 "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/localipc"
	"google.golang.org/protobuf/proto"
)

func TestExpiredLoginExplicitRetryPreservesIdentityAndOriginalReceipt(t *testing.T) {
	c, backend, runner, now := fixture(t)
	ctx := t.Context()
	caller := localipc.Principal{SID: "S-1-5-21-11"}
	first, err := c.begin(ctx, caller, request(1))
	if err != nil {
		t.Fatal(err)
	}
	before, err := c.store.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	original := before.Profiles[before.ActiveProfileID]
	*now = now.Add(11 * time.Minute)
	expired, err := c.get(ctx, caller, getRequest())
	if err != nil || expired.GetAttempt().GetPhase() != clientv0.EnrollmentPhase_ENROLLMENT_PHASE_EXPIRED {
		t.Fatal("login not conclusively expired", err)
	}
	next := request(expired.Attempt.Metadata.Revision)
	next.RequestId = "b6479406-2965-41df-8378-6c0a4ea9e12c"
	// Lose the local ACK after durable replacement. Reading must find the new
	// original UUID and no remote worker may run before successful persistence.
	wakes := runner.calls
	backend.lostACK = true
	if _, err = c.begin(ctx, caller, next); err == nil {
		t.Fatal("lost ACK hidden")
	}
	backend.lostACK = false
	after, err := c.store.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	p := after.Profiles[after.ActiveProfileID]
	if p.Attempt.RequestID != next.RequestId || runner.calls != wakes || len(p.FinishedLogins) != 1 ||
		!bytes.Equal(p.Keys.IdentityPrivate, original.Keys.IdentityPrivate) || !bytes.Equal(p.Keys.WireGuardPrivate, original.Keys.WireGuardPrivate) {
		t.Fatal("retry lost identity, receipt or persistence fence")
	}
	next.Mutation.ExpectedRevision = after.Revision
	second, err := c.begin(ctx, caller, next)
	if err != nil || second.GetAttempt().GetAttemptId() == first.Attempt.AttemptId {
		t.Fatal("new attempt not recovered", err)
	}
	wakes = runner.calls
	for _, selector := range []*clientv0.GetEnrollmentAttemptRequest{
		getRequest(), {Selector: &clientv0.GetEnrollmentAttemptRequest_AttemptId{AttemptId: first.Attempt.AttemptId}},
	} {
		old, lookupErr := c.get(ctx, caller, selector)
		if lookupErr != nil || old.GetAttempt().GetAttemptId() != first.Attempt.AttemptId || old.GetAttempt().GetPhase() != clientv0.EnrollmentPhase_ENROLLMENT_PHASE_EXPIRED {
			t.Fatal("old receipt changed", lookupErr)
		}
	}
	snapshot, _ := c.store.Load(ctx)
	oldRequest := request(snapshot.Revision)
	old, err := c.begin(ctx, caller, oldRequest)
	if err != nil || old.GetAttempt().GetAttemptId() != first.Attempt.AttemptId || runner.calls != wakes {
		t.Fatal("old replay restarted remote login", err)
	}
	changed := proto.Clone(oldRequest).(*clientv0.EnrollRequest)
	changed.Hostname = "different"
	if _, err = c.begin(ctx, caller, changed); err == nil {
		t.Fatal("old changed inputs accepted")
	}
}
