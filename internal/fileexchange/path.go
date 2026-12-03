package fileexchange

import (
	"strings"
	"unicode"
	"unicode/utf8"

	files "github.com/endless-net/client/api/client/files/v1"
	client "github.com/endless-net/client/api/client/v0"
)

func ValidName(name string) bool {
	if len(name) == 0 || len(name) > 255 || !utf8.ValidString(name) || strings.TrimRight(name, " .") != name || strings.ContainsAny(name, "\\/:*?\"<>|") || strings.ContainsFunc(name, unicode.IsControl) {
		return false
	}
	base, _, _ := strings.Cut(name, ".")
	switch base = strings.ToUpper(strings.TrimRight(base, " ")); base {
	case "CON", "PRN", "AUX", "NUL", "CONIN$", "CONOUT$":
		return false
	}
	for _, prefix := range []string{"COM", "LPT"} {
		if number, ok := strings.CutPrefix(base, prefix); ok && number != "" && strings.Contains("123456789¹²³", number) && utf8.RuneCountInString(number) == 1 {
			return false
		}
	}
	return true
}

// ValidateFolderPage is shared by the publishing and receiving Clients.
// Each entry is one child name. The opaque cursor must advance the page.
func ValidateFolderPage(p *files.BrowseFolderResponse, requested uint32, previous string) error {
	if requested == 0 {
		requested = 50
	}
	if p == nil || len(p.ProtoReflect().GetUnknown()) != 0 || requested > 100 || len(p.Entries) > int(requested) || len(p.NextPageToken) > 4096 ||
		p.NextPageToken != "" && p.NextPageToken == previous {
		return ErrProtocol
	}
	names := make(map[string]bool, len(p.Entries))
	for _, e := range p.Entries {
		if e == nil || len(e.ProtoReflect().GetUnknown()) != 0 || !ValidName(e.Name) || names[e.Name] {
			return ErrProtocol
		}
		names[e.Name] = true
	}
	return nil
}

// ValidDirectory accepts the root and portable relative directory names.
func ValidDirectory(path *client.SharedFolderPath) bool {
	_, err := relative(path, true)
	return err == nil
}

// The filesystem provider must also resolve the portable path beneath the
// selected root under the owner's OS credentials.
func relative(path *client.SharedFolderPath, allowRoot bool) (string, error) {
	if path == nil || len(path.ProtoReflect().GetUnknown()) != 0 || len(path.Components) > 256 {
		return "", ErrProtocol
	}
	if len(path.Components) == 0 {
		if allowRoot {
			return ".", nil
		}
		return "", ErrAccess
	}
	for _, name := range path.Components {
		if !ValidName(name) {
			return "", ErrAccess
		}
	}
	value := strings.Join(path.Components, "/")
	if len(value) > 4095 {
		return "", ErrProtocol
	}
	return value, nil
}

func ValidFilePath(path *client.SharedFolderPath) bool {
	_, e := relative(path, false)
	return e == nil
}
