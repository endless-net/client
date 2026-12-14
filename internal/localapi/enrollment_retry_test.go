package localapi

import (
	"bytes"
	"strings"
	"testing"
	"time"

	clientv0 "github.com/endless-net/client/api/client/v0"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/enrollment"
	"github.com/endless-net/client/internal/localipc"
	"github.com/endless-net/client/internal/state"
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

func TestResolverFailureCanRestartOnlyBeforeRegistration(t *testing.T) {
	c, _, _, now := fixture(t)
	ctx := t.Context()
	caller := localipc.Principal{SID: "S-1-5-21-11"}
	first, err := c.begin(ctx, caller, request(1))
	if err != nil {
		t.Fatal(err)
	}
	err = c.store.Update(ctx, first.Attempt.Metadata.Revision, func(s *state.State) error {
		p := s.Profiles[s.ActiveProfileID]
		a, err := p.Attempt.LoginSucceeded(*now)
		if err != nil {
			return err
		}
		p.Attempt = &a
		p.Secrets.Access = strings.Repeat("a", 43)
		p.Secrets.SessionExpiresAt = now.Add(time.Hour)
		raw, err := control.PrepareDefaultTarget(p)
		if err != nil {
			return err
		}
		p.DefaultTarget = &state.DefaultTargetProgress{Request: string(raw), BlockedReason: "client.default_target.invalid_response"}
		p.RemoteInFlight, p.InFlightAt = true, *now
		a, err = a.MarkUncertain(*now)
		s.Profiles[s.ActiveProfileID] = p
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	pending, err := c.getCurrent(ctx, caller, getRequest())
	if err != nil || pending.Attempt.GetCertainty() != clientv0.EnrollmentCertainty_ENROLLMENT_CERTAINTY_UNCERTAIN || pending.Attempt.GetRestriction().GetReasonKey() != "client.default_target.invalid_response" {
		t.Fatal("missing resolver diagnostic", err, pending.GetAttempt().GetPhase(), pending.GetAttempt().GetCertainty(), pending.GetAttempt().GetRestriction().GetReasonKey())
	}
	*now = now.Add(enrollment.RecoveryTTL)
	expired, err := c.get(ctx, caller, getRequest())
	if err != nil || expired.Attempt.GetPhase() != clientv0.EnrollmentPhase_ENROLLMENT_PHASE_EXPIRED || expired.Attempt.GetCertainty() != clientv0.EnrollmentCertainty_ENROLLMENT_CERTAINTY_KNOWN {
		t.Fatal("resolver never released attempt", err)
	}
	snapshot, err := c.store.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	p := snapshot.Profiles[snapshot.ActiveProfileID]
	p.Secrets.RegistrationID = first.Attempt.RequestId
	if p.CanRetryLogin() {
		t.Fatal("possible registration allowed retry")
	}
	next := request(expired.Attempt.Metadata.Revision)
	next.RequestId = "b6479406-2965-41df-8378-6c0a4ea9e12c"
	if _, err = c.begin(ctx, caller, next); err != nil {
		t.Fatal(err)
	}
	snapshot, err = c.store.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	updated := snapshot.Profiles[snapshot.ActiveProfileID]
	if updated.DefaultTarget != nil || updated.Secrets.Access != "" || updated.Attempt.RequestID != next.RequestId || updated.FinishedLogins[first.Attempt.RequestId].Attempt.Phase != enrollment.Expired || !bytes.Equal(updated.Keys.IdentityPrivate, p.Keys.IdentityPrivate) {
		t.Fatal("unsafe login replacement")
	}
}

func TestSessionQuotaDenialRetry(t *testing.T) {
	c, _, _, now := fixture(t)
	ctx := t.Context()
	owner := localipc.Principal{SID: "S-1-5-21-11"}
	first, err := c.begin(ctx, owner, request(1))
	if err != nil {
		t.Fatal(err)
	}
	err = c.store.Update(ctx, first.Attempt.Metadata.Revision, func(s *state.State) error {
		p := s.Profiles[s.ActiveProfileID]
		a, err := p.Attempt.LoginSucceeded(*now)
		if err != nil {
			return err
		}
		a, err = a.Select("account", "network", *now)
		if err != nil {
			return err
		}
		a, err = a.Reject(*now)
		if err != nil {
			return err
		}
		p.Attempt = &a
		p.Secrets.RegistrationID = a.RequestID
		p.Secrets.Access = strings.Repeat("a", 43)
		p.Registration.BlockedReason = state.QuotaDeniedReason
		s.Profiles[s.ActiveProfileID] = p
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	denied, err := c.get(ctx, owner, getRequest())
	if err != nil || denied.GetAttempt().GetRestriction().GetReasonKey() != state.QuotaDeniedReason {
		t.Fatal("missing quota denial", err)
	}
	next := request(denied.Attempt.Metadata.Revision)
	next.RequestId = "b6479406-2965-41df-8378-6c0a4ea9e12c"
	fresh, err := c.begin(ctx, owner, next)
	if err != nil || fresh.GetAttempt().GetPhase() != clientv0.EnrollmentPhase_ENROLLMENT_PHASE_AWAITING_LOGIN || fresh.Attempt.GetRestriction().GetReasonKey() != first.Attempt.GetRestriction().GetReasonKey() || fresh.Attempt.AttemptId == first.Attempt.AttemptId {
		t.Fatal("retry failed", err, fresh.GetAttempt().GetPhase(), fresh.GetAttempt().GetRestriction().GetReasonKey())
	}
	snapshot, err := c.store.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	p := snapshot.Profiles[snapshot.ActiveProfileID]
	if p.Secrets.Access != "" || p.Secrets.RegistrationID != "" || p.Registration != (state.RegistrationProgress{}) || p.Attempt.DeviceKeyHash != p.FinishedLogins[first.Attempt.RequestId].Attempt.DeviceKeyHash {
		t.Fatal("retry retained credentials or replaced device identity")
	}
	old, err := c.get(ctx, owner, getRequest())
	if err != nil || old.GetAttempt().GetRestriction().GetReasonKey() != state.QuotaDeniedReason || old.Attempt.AttemptId != first.Attempt.AttemptId {
		t.Fatal("lost original refusal", err)
	}
}

func TestConfirmedLoginCancellationAllowsExplicitRetry(t *testing.T) {
	c, _, _, _ := fixture(t)
	ctx := t.Context()
	owner := localipc.Principal{SID: "S-1-5-21-11"}
	first, err := c.begin(ctx, owner, request(1))
	if err != nil {
		t.Fatal(err)
	}
	cancelled, err := c.cancelAttempt(ctx, owner, &clientv0.CancelEnrollmentAttemptRequest{Mutation: &clientv0.MutationContext{ExpectedInstanceId: runtimeID, ExpectedRevision: first.Attempt.Metadata.Revision}, AttemptId: first.Attempt.AttemptId})
	if err != nil || cancelled.GetAttempt().GetRestriction().GetReasonKey() != "client.enrollment.login_retry_available" {
		t.Fatal("retry not offered", err)
	}
	next := request(cancelled.Attempt.Metadata.Revision)
	next.RequestId = "b6479406-2965-41df-8378-6c0a4ea9e12c"
	if _, err = c.begin(ctx, owner, next); err != nil {
		t.Fatal(err)
	}
	old, err := c.get(ctx, owner, getRequest())
	if err != nil || old.Attempt.Phase != clientv0.EnrollmentPhase_ENROLLMENT_PHASE_CANCELLED || old.Attempt.AttemptId != first.Attempt.AttemptId {
		t.Fatal("cancellation lost", err)
	}
}
