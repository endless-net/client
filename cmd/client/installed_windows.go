//go:build windows

package main

import (
	"encoding/json"
	"errors"
	"io"
	"net/netip"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/endless-net/client/internal/clientapp"
	"github.com/endless-net/client/internal/dataplane"
	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
	"golang.zx2c4.com/wireguard/windows/tunnel/winipcfg"
)

// Initialization and service startup share the same machine identity and configuration.
func installedEnvironment() (map[string]string, error) {
	user, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil || user.User.Sid.String() != "S-1-5-18" {
		return nil, clientapp.ErrConfig
	}
	var token windows.Token
	if err := windows.OpenThreadToken(windows.CurrentThread(), windows.TOKEN_QUERY, true, &token); err == nil {
		_ = token.Close()
		return nil, clientapp.ErrConfig
	} else if !errors.Is(err, windows.ERROR_NO_TOKEN) {
		return nil, clientapp.ErrConfig
	}
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\EndlessNet\Client`, registry.QUERY_VALUE|registry.WOW64_64KEY)
	if err != nil {
		return nil, err
	}
	defer key.Close()
	id, _, err := key.GetStringValue("InstallationId")
	if err != nil {
		return nil, err
	}
	owner, _, err := key.GetStringValue("OwnerSid")
	if err != nil {
		return nil, err
	}
	common, err := windows.KnownFolderPath(windows.FOLDERID_ProgramData, 0)
	if err != nil {
		return nil, err
	}
	directory := filepath.Join(common, "EndlessNet", "Client")
	return loadInstalledSettings(directory, id, owner, localIPv4)
}

func loadInstalledSettings(directory, id, owner string, address func() (netip.Addr, error)) (map[string]string, error) {
	settings, err := readOverrides(filepath.Join(directory, "config.json"))
	if err != nil {
		return nil, err
	}
	profile, err := installedProfile(filepath.Join(directory, "launch-policy.json"))
	if err != nil {
		return nil, err
	}
	return installedSettings(settings, directory, id, owner, profile.Origin, address)
}

type publicProfile struct {
	Origin string `json:"control_origin"`
}

func installedProfile(path string) (publicProfile, error) {
	var p publicProfile
	err := readInstalledJSON(path, &p)
	if errors.Is(err, os.ErrNotExist) {
		return publicProfile{Origin: "https://api.endlessnet.ru"}, nil
	}
	if err != nil || p.Origin == "" {
		return publicProfile{}, clientapp.ErrConfig
	}
	return p, nil
}

func readInstalledJSON(path string, target any) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	const limit = 65536
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil || len(data) > limit || json.Unmarshal(data, target) != nil {
		return clientapp.ErrConfig
	}
	return nil
}

func readOverrides(path string) (map[string]string, error) {
	settings := make(map[string]string)
	err := readInstalledJSON(path, &settings)
	if errors.Is(err, os.ErrNotExist) {
		return settings, nil
	}
	if err != nil || settings == nil {
		return nil, clientapp.ErrConfig
	}
	for name, value := range settings {
		if !strings.HasPrefix(name, "ENDLESSNET_CLIENT_") || name != strings.ToUpper(name) || strings.ContainsAny(name, " =\r\n\x00") || value == "" {
			return nil, clientapp.ErrConfig
		}
	}
	return settings, nil
}

func installedSettings(settings map[string]string, directory, id, owner, origin string, address func() (netip.Addr, error)) (map[string]string, error) {
	const prefix = "ENDLESSNET_CLIENT_"
	setDefault := func(key, value string) {
		if _, present := settings[prefix+key]; !present {
			settings[prefix+key] = value
		}
	}
	setDefault("INSTALLATION_ID", id)
	setDefault("ALLOWED_SIDS", owner)
	setDefault("SERVICE_SID", "S-1-5-18")
	if settings[prefix+"SERVICE_SID"] != "S-1-5-18" {
		return nil, clientapp.ErrConfig
	}
	setDefault("STATE_DIRECTORY", filepath.Join(directory, "state"))
	setDefault("RUNTIME_INSTANCE_FILE", filepath.Join(directory, "runtime-instance"))
	setDefault("CONTROL_ORIGIN", origin)
	origin = settings[prefix+"CONTROL_ORIGIN"]
	approval := origin + "/"
	if origin == "https://api.endlessnet.ru" {
		approval = "https://admin.endlessnet.ru/"
	}
	setDefault("APPROVAL_BASE", approval)
	if _, present := settings[prefix+"CONNECTION_ENDPOINT"]; !present {
		setDefault("CONNECTION_LISTEN_PORT", "51820")
		port, err := strconv.ParseUint(settings[prefix+"CONNECTION_LISTEN_PORT"], 10, 16)
		if err != nil || port == 0 {
			return nil, clientapp.ErrConfig
		}
		ip, err := address()
		if err != nil {
			return nil, err
		}
		settings[prefix+"CONNECTION_ENDPOINT"] = netip.AddrPortFrom(ip, uint16(port)).String()
	}
	return settings, nil
}

func localIPv4() (netip.Addr, error) {
	interfaces, err := dataplane.LANIPv4Interfaces()
	if err != nil {
		return netip.Addr{}, err
	}
	routes, err := winipcfg.GetIPForwardTable2(windows.AF_INET)
	if err != nil {
		return netip.Addr{}, err
	}
	preferred := make(map[uint32]bool)
	for _, r := range routes {
		if !r.Loopback && r.DestinationPrefix.Prefix().Bits() == 0 {
			preferred[r.InterfaceIndex] = true
		}
	}
	var best netip.Addr
	var bestPreferred bool
	for ip, index := range interfaces {
		p := preferred[index]
		if !best.IsValid() || p && !bestPreferred || p == bestPreferred && ip.Less(best) {
			best, bestPreferred = ip, p
		}
	}
	if !best.IsValid() {
		return best, clientapp.ErrConfig
	}
	return best, nil
}
