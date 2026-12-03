package managedsettings

import (
	"testing"

	coordinator "github.com/endless-net/coordinator/api/enrollment"
)

func TestAccountPolicySourceBoundary(t *testing.T) {
	setting := coordinator.ManagedClientSetting{Key: "allow_inbound", Source: "account_policy", PolicyID: "org", Locked: true, BooleanValue: new(bool)}
	policy := &coordinator.ClientPolicy{Settings: []coordinator.ManagedClientSetting{setting}}
	got, err := AccountSettings(policy, false)
	if err != nil || got[AllowInbound] != (AccountValue{"org", false}) {
		t.Fatalf("account setting: %+v %v", got, err)
	}
	policy.Settings = append(policy.Settings, setting)
	if _, err := AccountSettings(policy, false); err == nil {
		t.Fatal("duplicate input accepted")
	}
	policy.Settings = policy.Settings[:1]
	policy.Settings[0].Source = "device_policy"
	if _, err := AccountSettings(policy, false); err == nil {
		t.Fatal("network map impersonated the device administrator")
	}
}

func TestWorkProfileValidatesDesktopKeysAndKeepsInbound(t *testing.T) {
	locked := coordinator.ManagedClientSetting{Key: "allow_inbound", Source: "account_policy", PolicyID: "org", Locked: true, BooleanValue: new(bool)}
	dns := locked
	dns.Key = "accept_dns"
	p := &coordinator.ClientPolicy{Settings: []coordinator.ManagedClientSetting{dns, locked}}
	values, err := AccountSettings(p, true)
	if err != nil || len(values) != 1 || values[AllowInbound].PolicyID != "org" {
		t.Fatal(values, err)
	}
	p.Settings[0].BooleanValue = nil
	if _, err := AccountSettings(p, true); err == nil {
		t.Fatal("malformed desktop field accepted")
	}
}
