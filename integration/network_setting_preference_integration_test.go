//go:build integration

// integration/network_setting_preference_integration_test.go
package unifi_test

import (
	"testing"
	"time"

	"oddparts.dev/go-unifi/integration/livetest"
	. "oddparts.dev/go-unifi/unifi"
)

// TestIntegrationSettingPreferenceUnset checks that a caller who sets the
// advanced toggles and leaves SettingPreference nil gets them stored.
//
// The encoder used to send setting_preference "auto" in that case, which tells
// the controller to manage the advanced block itself. Measured on 10.4.57, six
// of eighteen advanced fields came back at the controller's choice rather than
// the caller's, silently: the three asserted here plus the dhcpd dns, ntp and
// time-offset toggles. Omitting the key instead makes the controller store
// "manual", inferred from the settings it was given, and keep all of them.
func TestIntegrationSettingPreferenceUnset(t *testing.T) {
	ctx, c, s := livetest.MutatingHarness(t, 10*time.Minute)

	vlan := int64(181)
	offset := int64(3600)
	n := &Network{
		Name:        strPtr("setting-preference-unset"),
		Purpose:     new(PurposeCorporate),
		Enabled:     true,
		IPSubnet:    strPtr("10.93.81.1/24"),
		VLAN:        &vlan,
		VLANEnabled: new(true),
		// SettingPreference deliberately left nil.
		DHCPDEnabled:           new(true),
		DHCPguardEnabled:       new(true),
		DHCPDIP1:               new("10.93.81.2"),
		IGMPSnooping:           new(true),
		UPnPLanEnabled:         new(true),
		DHCPDDNSEnabled:        new(true),
		DHCPDDNS1:              strPtr("10.93.81.53"),
		DHCPDNtpEnabled:        new(true),
		DHCPDNtp1:              strPtr("10.93.81.123"),
		DHCPDTimeOffsetEnabled: new(true),
		DHCPDTimeOffset:        &offset,
	}

	body, status, err := s.PostJSON(ctx, "/api/s/"+c.Site+"/rest/networkconf", n)
	mustTransport(t, err)
	if status != 200 {
		t.Fatalf("controller rejected the encoder output (HTTP %d): %v", status, body)
	}
	created := firstData(t, body)
	if id, _ := created["_id"].(string); id != "" {
		defer s.DeleteJSON(ctx, "/api/s/"+c.Site+"/rest/networkconf/"+id) //nolint:errcheck
	}

	if got := created["setting_preference"]; got != "manual" {
		t.Errorf("setting_preference = %v, want manual (inferred by the controller)", got)
	}
	for _, field := range []string{
		"dhcpguard_enabled",
		"igmp_snooping",
		"upnp_lan_enabled",
		"dhcpd_dns_enabled",
		"dhcpd_ntp_enabled",
		"dhcpd_time_offset_enabled",
	} {
		if created[field] != true {
			t.Errorf("%s = %v, want true (caller set it; the controller discarded it)", field, created[field])
		}
	}
}
