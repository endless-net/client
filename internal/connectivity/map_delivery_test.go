package connectivity

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"strings"
	"testing"

	"github.com/endless-net/client/internal/testwire"
)

func TestMapDeliveryKeepsSignedSnapshotBound(t *testing.T) {
	for _, size := range []int{65535, 65536, 65537} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			f := newMapFixture(t)
			f.sign(t, nil, f.now)
			payload, err := json.Marshal(f.value)
			if err != nil {
				t.Fatal(err)
			}
			f.value.Network.Name = strings.Repeat("a", size-len(payload))
			raw := f.sign(t, nil, f.now)
			payload, err = json.Marshal(f.value)
			if err != nil || len(payload) != size {
				t.Fatal("fixture did not reach exact signed snapshot bound", len(payload), err)
			}
			if len(raw) <= f.config.MaxBytes {
				t.Fatal("fixture did not exercise the larger delivery envelope")
			}
			v, err := NewVerifier(f.profile, f.config)
			if err != nil {
				t.Fatal(err)
			}
			_, err = v.Verify(t.Context(), raw, nil)
			if size > f.config.MaxBytes {
				if !errors.Is(err, ErrMapEnvelope) {
					t.Fatal("oversize signed snapshot admitted", err)
				}
			} else if err != nil {
				t.Fatal("valid signed snapshot rejected", err)
			}
			transport := transportFixture(t, f, func(r *http.Request) (*http.Response, error) {
				request := watchRequest(t, r)
				opening := f.openingRecord(t, raw, request.Nonce)
				body := fixtureFrames(t, opening)
				return testwire.StreamResponse(r, io.NopCloser(bytes.NewReader(body))), nil
			})
			received := 0
			stop := errors.New("map admitted")
			err = transport.Stream(t.Context(), v, nil, func(context.Context, Map) error {
				received++
				return stop
			})
			if size > f.config.MaxBytes {
				if received != 0 || !errors.Is(err, ErrMapEnvelope) {
					t.Fatal("RPC bypassed signed snapshot bound", received, err)
				}
			} else if received != 1 || !errors.Is(err, stop) {
				t.Fatal("opening RPC rejected the valid larger envelope", received, err)
			}
		})
	}
}

func TestMapDeliveryRejectsInvalidSnapshotConfiguration(t *testing.T) {
	f := newMapFixture(t)
	for _, limit := range []int{0, -1, math.MaxInt} {
		config := f.config
		config.MaxBytes = limit
		if _, err := NewVerifier(f.profile, config); !errors.Is(err, ErrConfig) {
			t.Fatal("invalid/overflow map budget accepted", limit, err)
		}
	}
}
