package state

import (
	"context"
	"fmt"
)

var ErrUnsupportedFormat = fmt.Errorf("%w: unsupported private state format; new registration required", ErrCorrupt)

// CheckFormat is read-only. It neither creates state nor converts old data.
func (s *Store) CheckFormat(ctx context.Context) error {
	value, err := s.Load(ctx)
	for _, p := range value.Profiles {
		p.ClearPrivate()
	}
	return err
}
