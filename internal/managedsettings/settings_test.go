package managedsettings

import (
	"errors"
	"testing"
)

func TestResolveThenRemove(t *testing.T) {
	local := Values{AllowInbound: false}
	policy := &Assignment{ID: "fleet", Revision: 4, Fields: Values{AllowInbound: true}}
	account := map[Key]AccountValue{AllowInbound: {PolicyID: "security", Value: false}}
	if got := Resolve(AllowInbound, local, policy, account); got != (Decision{false, Account, true, true}) {
		t.Fatalf("account denial: %+v", got)
	}
	if got := Resolve(AllowInbound, local, policy, nil); got != (Decision{true, Device, true, false}) {
		t.Fatalf("device lock: %+v", got)
	}
	policy.Fields[AllowInbound] = false
	account[AllowInbound] = AccountValue{PolicyID: "security", Value: true}
	if got := Resolve(AllowInbound, local, policy, account); got != (Decision{false, Device, true, true}) {
		t.Fatalf("device denial: %+v", got)
	}
	if got := Resolve(AllowInbound, local, nil, nil); got != (Decision{false, User, false, false}) {
		t.Fatalf("restored user selection: %+v", got)
	}
	if got := Resolve(AcceptDNS, local, nil, nil); got != (Decision{true, Default, false, false}) {
		t.Fatalf("unset user selection: %+v", got)
	}
}

func TestPolicySnapshot(t *testing.T) {
	const valid = `{"policy_id":"fleet","revision":2,"fields":{"allow_inbound":false}}`
	policy, err := Parse([]byte(valid), true)
	if err != nil || policy.ID != "fleet" || policy.Revision != 2 || len(policy.Fields) != 1 || policy.Fields[AllowInbound] {
		t.Fatalf("parse: %+v, %v", policy, err)
	}
	for _, malformed := range []string{
		`{"policy_id":"fleet","revision":2}`,
		`{"policy_id":"fleet","revision":2,"fields":null}`,
		`{"policy_id":"fleet","revision":2,"fields":{"allow_inbound":null}}`,
		`{"policy_id":"fleet","revision":2,"fields":{"allow_inbound":false,"allow_inbound":true}}`,
		`{"policy_id":"fleet","revision":2,"fields":{},"revision":3}`,
		valid + "{}",
	} {
		if _, err := Parse([]byte(malformed), false); !errors.Is(err, ErrInvalid) {
			t.Fatalf("accepted malformed assignment: %v", err)
		}
	}
	if _, err := Parse([]byte(`{"policy_id":"fleet","revision":2,"fields":{"accept_dns":true}}`), true); !errors.Is(err, ErrUnsupported) {
		t.Fatalf("mobile unsupported key: %v", err)
	}
}
