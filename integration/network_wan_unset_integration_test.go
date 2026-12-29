//go:build integration

// integration/network_wan_unset_integration_test.go
package unifi_test

import (
	"testing"
	"time"

	"oddparts.dev/go-unifi/integration/livetest"
	. "oddparts.dev/go-unifi/unifi"
)

// TestIntegrationWANEncoderUnset verifies a live controller accepts a plain
// DHCP WAN from WANCreate, which sends a batch of WAN fields it was never given
// (wan_username, x_wan_password, wan_ipv6, wan_gateway_v6, wan_ip_aliases, ...)
// present but empty. A rejection here would mean one of them should be left out
// instead.
func TestIntegrationWANEncoderUnset(t *testing.T) {
	ctx, c, s := livetest.MutatingHarness(t, 10*time.Minute)

	// A plain DHCP WAN with no static/PPPoE/DS-Lite settings: every
	// credential and address field is left at its zero value and serialized
	// as an empty string.
	n := WANCreate{
		Name:            strPtr("wan-encoder-unset-probe"),
		Enabled:         true,
		WANType:         strPtr("dhcp"),
		WANTypeV6:       strPtr("disabled"),
		WANNetworkGroup: strPtr("WAN2"),
		// Required on create from 11.0.104; set here so the test still
		// measures what the encoder does with everything it leaves unset.
		WANLoadBalanceType: strPtr("failover-only"),
	}

	body, status, err := s.PostJSON(ctx, "/api/s/"+c.Site+"/rest/networkconf", n)
	mustTransport(t, err)
	if status != 200 {
		t.Fatalf("controller rejected the encoder's plain DHCP WAN output (HTTP %d): %v", status, body)
	}

	created := firstData(t, body)
	if id, _ := created["_id"].(string); id != "" {
		defer s.DeleteJSON(ctx, "/api/s/"+c.Site+"/rest/networkconf/"+id) //nolint:errcheck
	}
	if created["wan_type"] != "dhcp" {
		t.Errorf("wan_type = %v, want dhcp", created["wan_type"])
	}
	if created["purpose"] != PurposeWAN {
		t.Errorf("purpose = %v, want %s", created["purpose"], PurposeWAN)
	}
}
