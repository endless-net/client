package state

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"errors"
	"os"
	"os/exec"
	"path/filepath"

	guuid "github.com/google/uuid"
	"golang.org/x/sys/unix"
)

const DarwinStateDirectory = "/private/var/db/endlessnet-client"

func openStateDirFD(directory string) (int, error) {
	return unix.Open(directory, unix.O_RDONLY|unix.O_DIRECTORY|unix.O_CLOEXEC|unix.O_NOFOLLOW_ANY, 0)
}

// The sealed store and the installation ID live on disk. Only the root-only
// Keychain helper may create/recover the per-installation wrapping key.
func OpenDarwin(ctx context.Context, initialize bool, plain, sealed int64) (*Store, error) {
	if os.Geteuid() != 0 {
		return nil, ErrCorrupt
	}
	backend := LinuxBackend{directory: DarwinStateDirectory}
	var result *Store
	err := backend.Exclusive(ctx, func(slot Slot) error {
		root := slot.(linuxSlot)
		raw, err := root.read("installation", 16)
		if initialize && errors.Is(err, ErrMissing) {
			if _, err := root.Read(sealed); !errors.Is(err, ErrMissing) {
				return ErrCorrupt
			}
			id, err := guuid.NewRandom()
			if err != nil {
				return err
			}
			raw = id[:]
			if err = root.replace("installation", raw); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
		id, err := guuid.FromBytes(raw)
		if err != nil || id == guuid.Nil {
			return ErrCorrupt
		}
		action := "read"
		if initialize {
			if _, err := root.Read(sealed); errors.Is(err, ErrMissing) {
				action = "create"
			} else if err != nil {
				return err
			}
		}
		cmd := exec.CommandContext(ctx, filepath.Join(DarwinStateDirectory, "keychain"), action, id.String())
		cmd.Env = []string{"PATH=/usr/bin:/bin"}
		key, err := cmd.Output()
		defer clear(key)
		if err != nil || len(key) != 32 {
			return errors.New("system keychain unavailable")
		}
		block, err := aes.NewCipher(key)
		if err != nil {
			return err
		}
		protector, err := cipher.NewGCMWithRandomNonce(block)
		if err != nil {
			return err
		}
		result, err = New(backend, linuxProtector{aead: protector, id: id.String()}, id.String(), plain, sealed)
		return err
	})
	return result, err
}
