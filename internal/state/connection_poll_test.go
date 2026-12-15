package state

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"
)

type unavailableProtector struct{ Protector }

func (unavailableProtector) Open([]byte) ([]byte, error) { return nil, ErrCorrupt }

func TestPollConnectionChecksCurrentContentsAndProtection(t *testing.T) {
	s, b, now := registeredStateFixture(t)
	ctx := t.Context()
	if err := connectionChange(s, func(c *ConnectionState) {
		if _, err := c.AcceptIntent(IntentConnected, now); err != nil {
			t.Fatal(err)
		}
	}); err != nil {
		t.Fatal(err)
	}
	first, err := s.PollConnection(ctx)
	if err != nil || first.Generation != 1 || !first.Registered || first.Profile != profileID || first.Intent != IntentConnected || !first.AcceptedAt.Equal(now) {
		t.Fatal("missing connection", err)
	}
	cached := s.poll
	next, err := s.PollConnection(ctx)
	if err != nil || first != next || cached == nil || s.poll != cached {
		t.Fatal("unchanged projection not reused", err)
	}
	assertClosed := func(ctx context.Context) {
		t.Helper()
		if got, err := s.PollConnection(ctx); err == nil || got != (ConnectionPoll{}) {
			t.Fatal("returned stale scheduling data")
		}
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	assertClosed(cancelled)
	protector := s.protector
	s.protector = unavailableProtector{protector}
	assertClosed(ctx)
	s.protector = protector
	sealed := bytes.Clone(b.data)
	b.data[0] ^= 1
	assertClosed(ctx)
	b.data = nil
	assertClosed(ctx)
	b.data = sealed
	// A different authenticated record with the same revision must not hit.
	current, err := s.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	current.Profiles[profileID].Connection.Generation = 0
	raw, err := json.Marshal(current)
	if err != nil {
		t.Fatal(err)
	}
	b.data, err = protector.Seal(raw)
	if err != nil {
		t.Fatal(err)
	}
	assertClosed(ctx)
	b.data = sealed
	if err := connectionChange(s, func(c *ConnectionState) {
		if _, err := c.AcceptIntent(IntentDisconnected, now.Add(time.Second)); err != nil {
			t.Fatal(err)
		}
	}); err != nil {
		t.Fatal(err)
	}
	after, err := s.PollConnection(ctx)
	if err != nil || after.Generation != 2 || after.Intent != IntentDisconnected {
		t.Fatal("missed disconnect", err)
	}
}

func TestDecodeStateStrictFormat(t *testing.T) {
	s, _ := fixture(t)
	for _, tc := range []struct {
		data string
		want error
	}{
		{`{"Version":13,"retired":1}`, ErrUnsupportedFormat},
		{`{"Version":14,"unexpected":1}`, ErrCorrupt},
		{`{"Version":14} {}`, ErrCorrupt},
		{`{"Version":13} {}`, ErrCorrupt},
	} {
		if _, err := s.decodeState([]byte(tc.data)); !errors.Is(err, tc.want) || errors.Is(err, ErrUnsupportedFormat) != (tc.want == ErrUnsupportedFormat) {
			t.Errorf("%s: %v", tc.data, err)
		}
	}
}
