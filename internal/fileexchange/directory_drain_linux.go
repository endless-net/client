package fileexchange

import "sync"

// The selecting user process can finish a filesystem call after its service
// socket loses a reply. The barrier waits for that call or cancels a pending
// commit before the owner acknowledges the restriction.
type linuxWriteGate struct {
	mu      sync.Mutex
	stopped bool
}

func (g *linuxWriteGate) apply(fn func() error) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.stopped {
		return ErrAccess
	}
	return fn()
}
func (g *linuxWriteGate) stop() { g.mu.Lock(); g.stopped = true; g.mu.Unlock() }

type linuxFolderWrites struct {
	mu     sync.Mutex
	active map[string]*linuxWriteGate
}

func (w *linuxFolderWrites) add(id string) (*linuxWriteGate, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.active[id] != nil {
		return nil, false
	}
	if w.active == nil {
		w.active = map[string]*linuxWriteGate{}
	}
	g := new(linuxWriteGate)
	w.active[id] = g
	return g, true
}
func (w *linuxFolderWrites) remove(id string, g *linuxWriteGate) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.active[id] == g {
		delete(w.active, id)
	}
}
func (w *linuxFolderWrites) drain(id string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if id != "" {
		if g := w.active[id]; g != nil {
			g.stop()
		}
		return
	}
	for _, g := range w.active {
		g.stop()
	}
}
