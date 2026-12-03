package state

import (
	"context"
	"os"
)

// NewFileStage opens a service-private, delete-on-close file. The kernel owns
// cleanup on process termination, including termination during the first write.
// Its handle is never exposed over the local API.
func (s *Store) NewFileStage(ctx context.Context) (*os.File, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	b, ok := s.backend.(interface{ newFileStage() (*os.File, error) })
	if !ok {
		return nil, ErrCorrupt
	}
	return b.newFileStage()
}
