package remotechannel

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"

	"github.com/endless-net/client/internal/connectivity"
	limits "github.com/endless-net/coordinator/api/remoteaccess"
)

// The widget never receives the Coordinator nonce. Only a matching reply to a
// later widget probe releases it to a device check. The clock is sampled before
// the call which obtained the nonce, not when the widget eventually replies.
type presence struct {
	nonce, probe      []byte
	issued, witnessed window
	answered          bool
}

func freshNonce(n []byte) bool {
	var zero [sha256.Size]byte
	return len(n) == len(zero) && !bytes.Equal(n, zero[:])
}

func (p *presence) rotate(nonce []byte, start connectivity.ClockSample) error {
	if !freshNonce(nonce) || bytes.Equal(nonce, p.nonce) {
		return errChannel
	}
	probe := make([]byte, 32)
	if _, err := rand.Read(probe); err != nil {
		return errChannel
	}
	p.nonce, p.probe, p.answered = bytes.Clone(nonce), probe, false
	p.issued = window{start: start, lifetime: limits.PresenceLifetime}
	return nil
}

func (p *presence) reply(probe []byte, now connectivity.ClockSample) bool {
	if p.answered || p.issued.remaining(now) <= 0 || !freshNonce(probe) || !bytes.Equal(p.probe, probe) {
		return false
	}
	p.answered = true
	return true
}

func (p *presence) echo() []byte {
	if !p.answered {
		return nil
	}
	return bytes.Clone(p.nonce)
}

func (p *presence) checked(sent, next []byte, start, now connectivity.ClockSample) (bool, error) {
	if len(sent) == 0 {
		if !bytes.Equal(next, p.nonce) {
			return false, errChannel
		}
		return false, nil
	}
	if !p.answered || !bytes.Equal(sent, p.nonce) || p.issued.remaining(now) <= 0 {
		return false, errChannel
	}
	p.witnessed = p.issued
	if err := p.rotate(next, start); err != nil {
		return false, err
	}
	return true, nil
}
