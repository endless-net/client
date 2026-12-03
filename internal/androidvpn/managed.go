package androidvpn

import (
	"context"
	"sync"
	"sync/atomic"

	"github.com/endless-net/client/internal/connectivity"
	ms "github.com/endless-net/client/internal/managedsettings"
)

// InboundPolicy belongs to a single app process in one Android user. The
// local gate survives native tunnel replacement. Each verified map also
// keeps its own account denial at the packet boundary.
type InboundPolicy struct {
	mu      sync.Mutex
	filter  *DatagramFilter
	account map[ms.Key]ms.AccountValue
	blocked atomic.Bool
}

func (p *InboundPolicy) Restore(ctx context.Context, local ms.Values, receipt *ms.Receipt) error {
	var active *ms.Assignment
	if receipt != nil {
		active = receipt.Active
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	p.blocked.Store(!ms.Resolve(ms.AllowInbound, local, active, nil).Value)
	return nil
}

func (p *InboundPolicy) Attach(filter *DatagramFilter, value connectivity.Map) error {
	if p == nil {
		return nil
	}
	account, err := value.AccountSettings(true)
	if err != nil {
		return err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	filter.managed = p
	if required, ok := account[ms.AllowInbound]; ok {
		filter.accountBlocksInbound = !required.Value
	}
	p.account, p.filter = account, filter
	return nil
}

func (p *InboundPolicy) Detach(filter *DatagramFilter) {
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.filter == filter {
		p.filter = nil
		p.account = nil
	}
}

func (p *InboundPolicy) WithSession(ctx context.Context, _ string, visit func(map[ms.Key]ms.AccountValue, func(ms.Values, *ms.Assignment) error) error) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	before := p.blocked.Load()
	err := visit(p.account, func(local ms.Values, device *ms.Assignment) error {
		blocked := !ms.Resolve(ms.AllowInbound, local, device, nil).Value
		if p.filter == nil {
			p.blocked.Store(before || blocked)
			return ms.ErrNoSession
		}
		p.blocked.Store(blocked)
		return nil
	})
	if err != nil && before {
		p.blocked.Store(true)
	}
	return err
}
