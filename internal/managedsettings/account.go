package managedsettings

import coordinator "github.com/endless-net/coordinator/api/enrollment"

// A zero revision in a saved cursor represents a map without Account settings.
func LazyConnectionsDefault(settings *coordinator.MapClientSettings) bool {
	return settings == nil || settings.SourceRevision == 0 || settings.LazyConnectionsEnabled
}
