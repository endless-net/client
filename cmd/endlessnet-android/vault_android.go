package main

import (
	"context"
	"crypto/cipher"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"

	"github.com/endless-net/client/internal/state"
)

type vault struct {
	dir, id string
	aead    cipher.AEAD
	mu      sync.Mutex
}

func (s *vault) Seal(b []byte) ([]byte, error) { return s.aead.Seal(nil, nil, b, []byte(s.id)), nil }
func (s *vault) Open(b []byte) ([]byte, error) { return s.aead.Open(nil, nil, b, []byte(s.id)) }
func (s *vault) Exclusive(ctx context.Context, f func(state.Slot) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return err
	}
	return f(s)
}
func (s *vault) Read(max int64) ([]byte, error) {
	f, e := os.Open(filepath.Join(s.dir, "profile"))
	if errors.Is(e, os.ErrNotExist) {
		return nil, state.ErrMissing
	}
	if e != nil {
		return nil, e
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, max+1))
	if int64(len(b)) > max {
		return nil, state.ErrCorrupt
	}
	return b, e
}
func (s *vault) Replace(b []byte) error {
	f, e := os.CreateTemp(s.dir, "profile-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	if e = os.Rename(f.Name(), filepath.Join(s.dir, "profile")); e != nil {
		return e
	}
	d, e := os.Open(s.dir)
	if e != nil {
		return e
	}
	defer d.Close()
	return d.Sync()
}
