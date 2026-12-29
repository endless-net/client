package dataplane

import "errors"

var (
	ErrAdapterLimit           = errors.New("interface inventory limit exceeded")
	ErrAdapterCleanupRequired = errors.New("tunnel adapter cleanup required")
	ErrPolicyCleanupRequired  = errors.New("native cleanup not confirmed")
	ErrAdapterUncertain       = errors.New("tunnel adapter outcome uncertain")
	ErrAdapterPermission      = errors.New("tunnel adapter permission denied")
	ErrAdapterConflict        = errors.New("tunnel adapter conflicts with existing interface")
	ErrAdapterOwnership       = errors.New("tunnel adapter ownership changed")
	ErrIPPermission           = errors.New("IP configuration permission denied")
	ErrIPConflict             = errors.New("IP configuration conflict")
	ErrIPOwnership            = errors.New("IP configuration ownership changed")
	ErrPolicyPermission       = errors.New("packet policy permission denied")
	ErrPolicyOwnership        = errors.New("packet policy ownership changed")
)
