package app

import (
	"context"
	"net/http"
	"time"

	"github.com/endless-net/client/internal/connectivity"
	"github.com/endless-net/client/internal/control"
	"github.com/endless-net/client/internal/fileexchange"
	"github.com/endless-net/client/internal/localapi"
	"github.com/endless-net/client/internal/state"
	"golang.org/x/sync/errgroup"
)

// AndroidFiles uses the same grant, receipt and peer-channel checks as desktop.
func AndroidFiles(config *localapi.Config, store *state.Store, h *http.Client, boot *control.Bootstrap, view connectivity.ObservationSource, base string) (func(context.Context) error, error) {
	grants, err := control.NewFileGrants(h, boot, 65536, time.Now)
	if err != nil {
		return nil, err
	}
	selected := fileexchange.AndroidSelections{Base: base}
	receipts := newFileReceipts(store, grants, time.Second)
	sources := fileexchange.NewSources(linuxMaxConnections, selected.Source)
	transfers := newFileTransfers(store, grants, view, sources, selected.Destination, selected.Recover, time.Second, 2, linuxMaxConnections, receipts.notify)
	transfers.openLoggedInDirectory = selected.Restore
	config.FileGrants = grants
	config.BrowseFolder = transfers.browseFolder
	config.StartSharedFile = transfers.startShared
	config.NotifyFileReceipt = receipts.notify
	config.FileSource = sources.Bind
	config.FileDestination = transfers.destinations.Bind
	config.OpenSharedRoot = selected.Folder
	config.PublishSharedRoot = transfers.publishDirectory
	config.RestoreSharedRoot = transfers.restoreDirectory
	config.FilePeerAvailable = transfers.peerAvailable
	config.NotifyFileSend = transfers.notify
	return func(ctx context.Context) error {
		g, run := errgroup.WithContext(ctx)
		g.Go(func() error { return receipts.run(run) })
		g.Go(func() error { return transfers.Run(run) })
		return g.Wait()
	}, nil
}
