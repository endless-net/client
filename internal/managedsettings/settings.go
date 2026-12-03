// Package managedsettings resolves OS policy, account policy and local preferences.
package managedsettings

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"regexp"
)

type Key string

const (
	AllowInbound    Key = "allow_inbound"
	AcceptDNS       Key = "accept_dns"
	AcceptRoutes    Key = "accept_routes"
	LazyConnections Key = "lazy_connections"
)

type Values map[Key]bool

func (v Values) valid(local bool) bool {
	for key := range v {
		if !key.Supported(false) && (!local || key != LazyConnections) {
			return false
		}
	}
	return true
}

func (v Values) ValidPreferences() bool { return v.valid(true) }

func (k Key) Supported(mobile bool) bool {
	return k == AllowInbound || !mobile && (k == AcceptDNS || k == AcceptRoutes)
}

type Assignment struct {
	ID       string `json:"policy_id"`
	Revision uint64 `json:"revision"`
	Fields   Values `json:"fields"`
}

func (a *Assignment) valid() bool {
	return a == nil || policyID.MatchString(a.ID) && a.Revision > 0 && a.Fields != nil && a.Fields.valid(false)
}

type AccountValue struct {
	PolicyID string
	Value    bool
}

// Restrictions are additional local denials on a verified map.
type Restrictions struct{ BlockInbound, DeclineDNS, DeclineRoutes bool }

func Restricted(local Values, device *Assignment, account map[Key]AccountValue) Restrictions {
	return Restrictions{
		BlockInbound:  !Resolve(AllowInbound, local, device, account).Value,
		DeclineDNS:    !Resolve(AcceptDNS, local, device, account).Value,
		DeclineRoutes: !Resolve(AcceptRoutes, local, device, account).Value,
	}
}

type Source string

const (
	Default Source = "default"
	User    Source = "user"
	Device  Source = "device_policy"
	Account Source = "account_policy"
)

type Decision struct {
	Value    bool
	Source   Source
	Locked   bool
	Conflict bool
}

// Resolve is applied independently to each supported boolean field.
func Resolve(key Key, local Values, policy *Assignment, account map[Key]AccountValue) Decision {
	var deviceValue, managed bool
	if policy != nil {
		deviceValue, managed = policy.Fields[key]
	}
	server, accountManaged := account[key]
	if managed {
		if accountManaged && deviceValue && !server.Value {
			return Decision{Value: false, Source: Account, Locked: true, Conflict: true}
		}
		return Decision{Value: deviceValue, Source: Device, Locked: true, Conflict: accountManaged && server.Value != deviceValue}
	}
	if accountManaged {
		return Decision{Value: server.Value, Source: Account, Locked: true}
	}
	if value, present := local[key]; present {
		return Decision{Value: value, Source: User}
	}
	return Decision{Value: true, Source: Default}
}

const maxPolicyBytes = 16 * 1024

var (
	ErrInvalid     = errors.New("invalid device policy")
	ErrUnsupported = errors.New("unsupported device policy field")
	policyID       = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._:-]{0,127}$`)
)

// Parse accepts a single, bounded, complete policy. JSON null and duplicate
// keys are errors, including a duplicate expressed with JSON string escapes.
func Parse(data []byte, mobile bool) (*Assignment, error) {
	if len(data) == 0 || len(data) > maxPolicyBytes {
		return nil, ErrInvalid
	}
	in := json.NewDecoder(bytes.NewReader(data))
	var result Assignment
	err := readObject(in, func(key string) error {
		switch key {
		case "policy_id":
			return in.Decode(&result.ID)
		case "revision":
			return in.Decode(&result.Revision)
		case "fields":
			result.Fields = Values{}
			return readObject(in, func(name string) error {
				field := Key(name)
				if !field.Supported(mobile) {
					return ErrUnsupported
				}
				token, err := in.Token()
				value, ok := token.(bool)
				if err != nil || !ok {
					return ErrInvalid
				}
				result.Fields[field] = value
				return nil
			})
		default:
			return ErrInvalid
		}
	})
	if errors.Is(err, ErrUnsupported) {
		return nil, err
	}
	if err != nil || !policyID.MatchString(result.ID) || result.Revision == 0 || result.Fields == nil {
		return nil, ErrInvalid
	}
	if _, err := in.Token(); err != io.EOF {
		return nil, ErrInvalid
	}
	return &result, nil
}

func readObject(in *json.Decoder, field func(string) error) error {
	token, err := in.Token()
	if err != nil || token != json.Delim('{') {
		return ErrInvalid
	}
	seen := map[string]bool{}
	for in.More() {
		token, err := in.Token()
		key, ok := token.(string)
		if err != nil || !ok || seen[key] {
			return ErrInvalid
		}
		seen[key] = true
		if err := field(key); err != nil {
			return err
		}
	}
	token, err = in.Token()
	if err != nil || token != json.Delim('}') {
		return ErrInvalid
	}
	return nil
}
