//go:build integration

// integration/network_dhcpguard_integration_test.go
package unifi_test

import (
	"fmt"
	"testing"
	"time"

	"oddparts.dev/go-unifi/integration/livetest"
	. "oddparts.dev/go-unifi/unifi"
)

// TestIntegrationDHCPGuard creates a DHCP Guard-enabled network and patches it.
//
// The controller requires a non-empty dhcpd_ip_1 whenever the guard is on
// (api.err.MissingIPAddress), and an encoder once dropped the trusted-server
// slots. Only the controller enforces the pairing.
func TestIntegrationDHCPGuard(t *testing.T) {
	ctx, c, s := livetest.MutatingHarness(t, 10*time.Minute)
	client := harnessClient(ctx, t, c)

	for i, purpose := range []string{PurposeCorporate, PurposeGuest} {
		t.Run(purpose, func(t *testing.T) {
			octet := 90 + i
			vlan := int64(190 + i)
			trusted := fmt.Sprintf("10.98.%d.2", octet)

			n := LANCreate{
				Name:             strPtr(fmt.Sprintf("dhcpguard-%s", purpose)),
				Purpose:          purpose,
				Enabled:          true,
				IPSubnet:         strPtr(fmt.Sprintf("10.98.%d.1/24", octet)),
				VLAN:             &vlan,
				VLANEnabled:      true,
				DHCPDEnabled:     true,
				DHCPguardEnabled: true,
				DHCPDIP1:         trusted,
				DHCPDMAC1:        "00:11:22:33:44:55",
			}

			body, status, err := s.PostJSON(ctx, "/api/s/"+c.Site+"/rest/networkconf", n)
			mustTransport(t, err)
			if status != 200 {
				t.Fatalf("controller rejected the encoder's guarded %s network (HTTP %d): %v", purpose, status, body)
			}

			created := firstData(t, body)
			id, _ := created["_id"].(string)
			if id == "" {
				t.Fatalf("no _id in create response: %v", created)
			}
			defer s.DeleteJSON(ctx, "/api/s/"+c.Site+"/rest/networkconf/"+id) //nolint:errcheck

			if created["dhcpguard_enabled"] != true {
				t.Errorf("dhcpguard_enabled = %v, want true", created["dhcpguard_enabled"])
			}
			if created["dhcpd_ip_1"] != trusted {
				t.Errorf("dhcpd_ip_1 = %v, want %q", created["dhcpd_ip_1"], trusted)
			}
			if created["dhcpd_mac_1"] != "00:11:22:33:44:55" {
				t.Errorf("dhcpd_mac_1 = %v, want 00:11:22:33:44:55", created["dhcpd_mac_1"])
			}

			patch := &LANPatch{Name: Set(*n.Name + "-renamed"), DHCPguardEnabled: Set(true), DHCPDIP1: Set(trusted)}
			if _, err := client.PatchNetworkLAN(ctx, c.Site, id, patch); err != nil {
				t.Fatalf("patching a guarded %s network: %v", purpose, err)
			}

			fresh, status, err := s.GetJSON(ctx, "/api/s/"+c.Site+"/rest/networkconf/"+id)
			if err != nil || status != 200 {
				t.Fatalf("re-read after the patch (HTTP %d): %v", status, err)
			}
			after := firstData(t, fresh)
			if after["dhcpd_ip_1"] != trusted {
				t.Errorf("dhcpd_ip_1 after the patch = %v, want %q", after["dhcpd_ip_1"], trusted)
			}
			if after["dhcpguard_enabled"] != true {
				t.Errorf("dhcpguard_enabled after the patch = %v, want true", after["dhcpguard_enabled"])
			}
		})
	}
}
