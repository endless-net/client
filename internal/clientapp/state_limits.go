package clientapp

import (
	"errors"
	"math"
	"strconv"

	"github.com/endless-net/client/internal/state"
)

type stateLimits struct {
	plain, cipher int64
}

func readStateLimits(lookup func(string) (string, bool)) (stateLimits, error) {
	limits := stateLimits{plain: state.MaxPlainBytes, cipher: state.MaxCipherBytes}
	for key, target := range map[string]*int64{
		"ENDLESSNET_CLIENT_MAX_STATE_PLAIN_BYTES":  &limits.plain,
		"ENDLESSNET_CLIENT_MAX_STATE_CIPHER_BYTES": &limits.cipher,
	} {
		if raw, present := lookup(key); present {
			value, err := strconv.ParseInt(raw, 10, 64)
			if err != nil {
				return stateLimits{}, errors.New("invalid client state limit: " + key)
			}
			*target = value
		}
	}
	if limits.plain <= 0 || limits.cipher <= limits.plain || limits.cipher >= math.MaxInt {
		return stateLimits{}, errors.New("invalid client state size limits")
	}
	return limits, nil
}
