package app

import (
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	contract "github.com/endless-net/coordinator/api/enrollment"
)

// A complete enumeration proves absence. An unreadable process leaves only
// the paths it might represent unknown. Positive observations still stand.
func measureProcesses(plan *contract.ProcessProbePlan, scan func(func(name, path string) bool) bool) map[string]bool {
	if plan == nil || plan.Platform != runtime.GOOS || !plan.Valid(true) {
		return nil
	}
	equal := func(a, b string) bool { return a == b }
	if runtime.GOOS == "windows" {
		equal = strings.EqualFold
	}
	found := map[string]bool{}
	unknown := map[string]bool{}
	// Stop once every requested path has positive evidence. An absent
	// path still requires a complete scan.
	complete := scan(func(name, path string) bool {
		if runtime.GOOS != "windows" && path != "" {
			if _, ok := slices.BinarySearch(plan.ExecutablePaths, path); ok {
				found[path] = true
			}
			return len(found) < len(plan.ExecutablePaths)
		}
		for _, want := range plan.ExecutablePaths {
			if path != "" {
				if equal(path, want) {
					found[want] = true
				}
				continue
			}
			if name == "" || equal(name, filepath.Base(want)) {
				unknown[want] = true
			}
		}
		return len(found) < len(plan.ExecutablePaths)
	})
	if complete {
		for _, want := range plan.ExecutablePaths {
			if !found[want] && !unknown[want] {
				found[want] = false
			}
		}
	}
	return found
}
