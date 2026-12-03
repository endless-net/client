package managedsettings

import coordinator "github.com/endless-net/coordinator/api/enrollment"

// A zero revision in a saved cursor represents a map without Account settings.
func LazyConnectionsDefault(settings *coordinator.MapClientSettings) bool {
	return settings == nil || settings.SourceRevision == 0 || settings.LazyConnectionsEnabled
}

// AccountSettings extracts only the mandatory account inputs implemented by
// this consumer. Its caller must first verify the map signature and binding.
func AccountSettings(policy *coordinator.ClientPolicy, mobile bool) (map[Key]AccountValue, error) {
	if policy == nil {
		// A verified empty policy releases previous account locks. A missing session returns nil.
		return map[Key]AccountValue{}, nil
	}
	if len(policy.Resources) != 0 || len(policy.ExitNodes) != 0 || len(policy.Settings) > 3 {
		return nil, ErrUnsupported
	}
	values := make(map[Key]AccountValue, len(policy.Settings))
	seen := map[Key]bool{}
	for _, item := range policy.Settings {
		key := Key(item.Key)
		if !key.Supported(false) {
			return nil, ErrUnsupported
		}
		if seen[key] || item.Source != "account_policy" || !item.Locked ||
			item.BooleanValue == nil || item.LifecycleValue != nil || !policyID.MatchString(item.PolicyID) {
			return nil, ErrInvalid
		}
		seen[key] = true
		if !key.Supported(mobile) {
			continue
		}
		values[key] = AccountValue{PolicyID: item.PolicyID, Value: *item.BooleanValue}
	}
	return values, nil
}
