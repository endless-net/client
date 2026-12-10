package state

import (
	"testing"
	"time"

	"github.com/endless-net/client/internal/enrollment"
)

func TestLoginRetryRejectsUnknownOrRegistrationEffects(t *testing.T) {
	base := Profile{Attempt: &enrollment.Attempt{Phase: enrollment.Expired}}
	if !base.CanRetryLogin() {
		t.Fatal("known expired login blocked")
	}
	for name, mutate := range map[string]func(*Profile){
		"pending":        func(p *Profile) { p.Attempt.Phase = enrollment.AwaitingLogin },
		"registered":     func(p *Profile) { p.Attempt.Phase = enrollment.Registered },
		"uncertain":      func(p *Profile) { p.Attempt.Uncertain = true },
		"inflight":       func(p *Profile) { p.RemoteInFlight = true },
		"target":         func(p *Profile) { p.Attempt.AccountID = "account" },
		"grant":          func(p *Profile) { p.Secrets.Access = "private" },
		"renewal":        func(p *Profile) { p.Secrets.Renewal = "private" },
		"registration":   func(p *Profile) { p.Secrets.RegistrationID = "request" },
		"approval":       func(p *Profile) { p.Attempt.BrowserApproval = true },
		"default-target": func(p *Profile) { p.DefaultTarget = &DefaultTargetProgress{} },
	} {
		t.Run(name, func(t *testing.T) {
			p := base
			a := *base.Attempt
			p.Attempt = &a
			mutate(&p)
			if p.CanRetryLogin() {
				t.Fatal("unsafe retry allowed")
			}
		})
	}
}

func TestFinishedLoginReceiptsCannotBeRemovedOrForged(t *testing.T) {
	a := enrollment.Attempt{Phase: enrollment.Expired, ObservedAt: time.Now()}
	before := Profile{Attempt: &a, FinishedLogins: map[string]FinishedLogin{"old": {Hostname: "original"}}}
	for _, after := range []Profile{{Attempt: &a}, {Attempt: &a, FinishedLogins: map[string]FinishedLogin{"old": {Hostname: "changed"}}}} {
		if _, err := loginRetryUpdate(before, after); err == nil {
			t.Fatal("receipt changed")
		}
	}
}
