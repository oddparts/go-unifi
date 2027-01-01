package behavior

import (
	"path/filepath"
	"slices"
	"testing"
)

// The branches each networkconf applicability probe owns, as the probes in
// integration/network_applicability_integration_test.go split them.
var networkProbeBranches = map[string][]string{
	"WireGuardClient": {
		"purpose=vpn-client,vpn_type=wireguard-client,wireguard_client_mode=file",
		"purpose=vpn-client,vpn_type=wireguard-client,wireguard_client_mode=manual",
	},
	"WireGuardServer": {"purpose=remote-user-vpn,vpn_type=wireguard-server"},
	"LAN":             {"purpose=corporate", "purpose=guest"},
	"VLANOnlyAndWAN":  {"purpose=vlan-only", "purpose=wan"},
	"SiteVPN": {
		"ipsec_dynamic_routing=true,purpose=site-vpn,vpn_type=ipsec-vpn",
		"purpose=site-vpn,vpn_type=ipsec-vpn",
	},
	"OpenVPN": {"purpose=remote-user-vpn,vpn_type=openvpn-server"},
}

// recordedNetwork loads both recorded artifacts' networkconf contracts.
func recordedNetwork(t *testing.T) map[string]WriteContract {
	t.Helper()
	root := filepath.Join("..", "..")
	out := map[string]WriteContract{}
	for _, rel := range []string{Path, FloorPath} {
		a, ok, err := LoadAt(root, rel)
		if err != nil {
			t.Fatal(err)
		}
		if !ok {
			t.Fatalf("%s is missing", rel)
		}
		w, ok := a.Writes["Network"]
		if !ok || len(w.Branches) == 0 {
			t.Fatalf("%s records no networkconf applicability sweep", rel)
		}
		out[a.ControllerVersion] = w
	}
	return out
}

// TestRecordedNetworkAppliesWhen checks the recorded applies_when and probe
// branch coverage on each release.
func TestRecordedNetworkAppliesWhen(t *testing.T) {
	manual := "purpose=vpn-client,vpn_type=wireguard-client,wireguard_client_mode=manual"
	file := "purpose=vpn-client,vpn_type=wireguard-client,wireguard_client_mode=file"
	for version, w := range recordedNetwork(t) {
		for _, f := range []string{
			"wireguard_client_peer_ip", "wireguard_client_peer_port",
			"wireguard_client_peer_public_key", "x_wireguard_private_key",
		} {
			if got := w.AppliesWhen[f]; !slices.Contains(got, manual) || !slices.Contains(got, file) {
				t.Errorf("%s: applies_when %s = %q, want both WireGuard client branches", version, f, got)
			}
		}
		if got := w.AppliesWhen["dhcpd_dns_1"]; !slices.Contains(got, "purpose=corporate") {
			t.Errorf("%s: dhcpd_dns_1 applies_when = %q, want corporate listed", version, got)
		}
		var owned []string
		for _, branches := range networkProbeBranches {
			owned = append(owned, branches...)
		}
		slices.Sort(owned)
		if !slices.Equal(owned, w.Branches) {
			t.Errorf("%s: the probes own %q, the artifact lists %q", version, owned, w.Branches)
		}
	}
}
