package managedsettings

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
)

var ErrUnsupportedProfile = errors.New("unsupported Android profile")

func ReadAndroidApp(dir string) (*Assignment, error) {
	f, err := os.Open(filepath.Join(dir, "managed-settings.json"))
	if err != nil {
		return nil, ErrPending
	}
	defer func() { _ = f.Close() }()
	const maxEnvelope = 100 << 10
	data, err := io.ReadAll(io.LimitReader(f, maxEnvelope+1))
	if err != nil || len(data) > maxEnvelope {
		return nil, ErrInvalid
	}
	var envelope struct {
		State    string
		Settings *string
	}
	if json.Unmarshal(data, &envelope) != nil {
		return nil, ErrInvalid
	}
	switch envelope.State {
	case "unsupported":
		return nil, ErrUnsupportedProfile
	case "pending":
		return nil, ErrPending
	case "managed":
		if envelope.Settings == nil {
			return nil, nil
		}
		return Parse([]byte(*envelope.Settings), true)
	default:
		return nil, ErrInvalid
	}
}
