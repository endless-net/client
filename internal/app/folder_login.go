package app

import (
	"context"
	"time"

	"github.com/endless-net/client/internal/diagnostics"

	"github.com/endless-net/client/internal/fileexchange"
	"github.com/endless-net/client/internal/state"
)

// OS login and filesystem calls run outside the transfer and revocation poll.
// One pass visits every saved root, including those after an unavailable one.
func (f *fileTransfers) scheduleDirectoryRestore(ctx context.Context, p state.Profile) {
	if len(p.SharedRoots) == 0 || f.openLoggedInDirectory == nil {
		return
	}
	f.mu.Lock()
	if f.restoringDirectories || f.now().Before(f.nextDirectoryAttempt) {
		f.mu.Unlock()
		return
	}
	f.restoringDirectories = true
	f.mu.Unlock()
	profileID := p.ID
	f.jobs.Go(func() {
		defer func() {
			f.mu.Lock()
			f.restoringDirectories = false
			f.nextDirectoryAttempt = f.now().Add(max(5*time.Second, f.retry))
			f.mu.Unlock()
		}()
		// The foreground poll clears its snapshot's credentials on return.
		s, err := f.store.Load(ctx)
		defer clearConnectionKeys(s)
		if err == nil && s.ActiveProfileID == profileID {
			f.restoreSavedDirectories(ctx, s.Profiles[s.ActiveProfileID])
		}
	})
}

func (f *fileTransfers) restoreSavedDirectories(ctx context.Context, p state.Profile) {
	for resource, root := range p.SharedRoots {
		if ctx.Err() != nil {
			return
		}
		k := directoryKey{profile: p.ID, resource: resource, root: root}
		f.mu.Lock()
		dir := f.directories[k]
		if dir != nil && dir.Alive != nil && !dir.Alive() {
			delete(f.directories, k)
		} else {
			dir = nil
		}
		f.mu.Unlock()
		if dir != nil {
			dir.Close()
		}
		attempt, cancel := context.WithTimeout(ctx, 5*time.Second)
		restoreErr := f.restoreDirectory(attempt, p, resource, func() (*fileexchange.Directory, error) {
			return f.openLoggedInDirectory(attempt, root)
		})
		diagnostics.Report(ctx, "file.folder.restore", restoreErr)
		cancel()
	}
}
