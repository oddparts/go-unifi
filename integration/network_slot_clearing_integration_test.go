//go:build integration

package unifi_test

import (
	"testing"
	"time"

	"oddparts.dev/go-unifi/integration/livetest"
	. "oddparts.dev/go-unifi/unifi"
)

// TestIntegrationDHCPSlotsClearWithAnEmptyString pins how a DHCP slot is
// cleared, through the public client.
//
// Two facts:
//
//   - omitting a slot leaves the stored value alone, so omission is not a
//     way to clear one
//   - sending "" clears it
//
// Which is why a create sends "" for these eight fields: a caller emptying a
// DHCP DNS, NTP or WINS list has no other way to say so.
//
// The first fact was once thought peculiar to these eight, and this test was
// written to guard the peculiarity. It is not peculiar. Every field on every
// collection TestIntegrationClearingSemantics sweeps preserves on omission;
// these were simply the ones measured with an instrument that could see it.
// What still singles them out is the second fact -- most fields reject ""
// rather than clearing on it.
func TestIntegrationDHCPSlotsClearWithAnEmptyString(t *testing.T) {
	ctx, c, s := livetest.MutatingHarness(t, 15*time.Minute)
	client := harnessClient(ctx, t, c)

	body, status, err := s.PostJSON(ctx, "/api/s/"+c.Site+"/rest/networkconf", map[string]any{
		"name": "slot-clear", "purpose": PurposeCorporate, "enabled": true,
		"ip_subnet": "10.95.1.1/24", "vlan_enabled": true, "vlan": 951,
		"setting_preference": "manual", "networkgroup": "LAN",
		"dhcpd_enabled": true, "dhcpd_start": "10.95.1.6", "dhcpd_stop": "10.95.1.254",
		"dhcpd_dns_enabled": true, "dhcpd_wins_enabled": true,
		"dhcpd_dns_1": "1.1.1.1", "dhcpd_dns_2": "1.0.0.1",
		"dhcpd_dns_3": "9.9.9.9", "dhcpd_dns_4": "8.8.8.8",
		"dhcpd_wins_1": "10.95.1.4",
	})
	if err != nil || status != 200 {
		t.Fatalf("seed rejected (HTTP %d): %v %v", status, body, err)
	}
	id, _ := firstData(t, body)["_id"].(string)
	defer s.DeleteJSON(ctx, "/api/s/"+c.Site+"/rest/networkconf/"+id) //nolint:errcheck

	read := func() *Network {
		n, err := client.GetNetwork(ctx, c.Site, id)
		if err != nil {
			t.Fatalf("read network: %v", err)
		}
		return n
	}
	patch := func(p *LANPatch) error {
		_, err := client.PatchNetworkLAN(ctx, c.Site, id, p)
		return err
	}
	deref := func(p *string) string {
		if p == nil {
			return "<nil>"
		}
		return *p
	}

	if got := deref(read().DHCPDDNS2); got != "1.0.0.1" {
		t.Fatalf("seed did not store dhcpd_dns_2: %q", got)
	}

	if err := patch(&LANPatch{DHCPDDNS1: Set("1.1.1.1")}); err != nil {
		t.Fatalf("patch leaving a slot unset: %v", err)
	}
	if got := deref(read().DHCPDDNS2); got != "1.0.0.1" {
		t.Errorf("an unset slot changed the stored value to %q", got)
	}

	// An explicit empty clears it, and leaves its neighbours alone.
	if err := patch(&LANPatch{DHCPDDNS2: Set("")}); err != nil {
		t.Fatalf("patch with an explicit empty slot: %v", err)
	}
	after := read()
	if got := deref(after.DHCPDDNS2); got != "" && got != "<nil>" {
		t.Errorf("dhcpd_dns_2 is %q after an explicit empty; it should be cleared.\n\n"+
			"This is the one way a caller can empty a DHCP slot -- omitting the field "+
			"preserves it.", got)
	}
	if got := deref(after.DHCPDDNS1); got != "1.1.1.1" {
		t.Errorf("clearing dhcpd_dns_2 also changed dhcpd_dns_1 to %q", got)
	}
	if got := deref(after.DHCPDDNS3); got != "9.9.9.9" {
		t.Errorf("clearing dhcpd_dns_2 also changed dhcpd_dns_3 to %q", got)
	}

	// dhcpd_ntp_1 is the one slot the controller refuses to empty while its
	// feature toggle is on. Recorded rather than worked around: a caller
	// clearing it turns dhcpd_ntp_enabled off in the same write.
	if err := patch(&LANPatch{DHCPDNtp1: Set("10.95.1.9"), DHCPDNtpEnabled: Set(true)}); err != nil {
		t.Fatalf("seeding dhcpd_ntp_1: %v", err)
	}
	if err := patch(&LANPatch{DHCPDNtp1: Set(""), DHCPDNtpEnabled: Set(true)}); err == nil {
		t.Log("note: this controller now accepts an empty dhcpd_ntp_1 with NTP enabled; " +
			"the pairing constraint recorded here has gone")
	}
	if err := patch(&LANPatch{DHCPDNtp1: Set(""), DHCPDNtpEnabled: Set(false)}); err != nil {
		t.Errorf("clearing dhcpd_ntp_1 alongside dhcpd_ntp_enabled=false was refused: %v", err)
	}
	if got := deref(read().DHCPDNtp1); got != "" && got != "<nil>" {
		t.Errorf("dhcpd_ntp_1 is %q after being cleared with NTP disabled", got)
	}
}
