package state

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"os"
	"path/filepath"

	guuid "github.com/google/uuid"
	"golang.org/x/sys/unix"
)

const linuxIdentityFile = "installation"

// OpenLinux uses a service-owned directory prepared by systemd or the installer.
// Only explicit installation can create a missing installation identity.
func OpenLinux(ctx context.Context, directory string, initialize bool, maxPlain, maxCipher int64) (*Store, error) {
	if !filepath.IsAbs(directory) || filepath.Clean(directory) != directory || directory == "/" || os.Geteuid() != 0 {
		return nil, ErrCorrupt
	}
	backend := LinuxBackend{directory: directory}
	var store *Store
	err := backend.Exclusive(ctx, func(slot Slot) error {
		root := slot.(linuxSlot)
		identity, err := root.read(linuxIdentityFile, 48)
		if initialize && errors.Is(err, ErrMissing) {
			// A missing identity alongside state is corruption, not first install.
			if _, err := root.Read(maxCipher); !errors.Is(err, ErrMissing) {
				return ErrCorrupt
			}
			identity = make([]byte, 48)
			defer clear(identity)
			id, err := guuid.NewRandom()
			if err != nil {
				return err
			}
			copy(identity, id[:])
			if _, err := rand.Read(identity[16:]); err != nil {
				return err
			}
			if err := root.replace(linuxIdentityFile, identity); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		defer clear(identity)
		if len(identity) != 48 {
			return ErrCorrupt
		}
		id, err := guuid.FromBytes(identity[:16])
		if err != nil || id == guuid.Nil {
			return ErrCorrupt
		}
		block, err := aes.NewCipher(identity[16:])
		if err != nil {
			return err
		}
		aead, err := cipher.NewGCMWithRandomNonce(block)
		if err != nil {
			return err
		}
		store, err = New(backend, linuxProtector{aead: aead, id: id.String()}, id.String(), maxPlain, maxCipher)
		return err
	})
	return store, err
}

func openStateDirFD(directory string) (int, error) {
	return unix.Openat2(unix.AT_FDCWD, directory, &unix.OpenHow{
		Flags: unix.O_RDONLY | unix.O_DIRECTORY | unix.O_CLOEXEC, Resolve: unix.RESOLVE_NO_SYMLINKS,
	})
}
