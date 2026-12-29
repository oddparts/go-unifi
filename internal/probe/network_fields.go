package probe

import (
	"reflect"
	"strings"
)

// The network encoder's field tables, shared by unifi's unit tests and the
// live probes. The purposes are unifi's PurposeCorporate and PurposeWAN,
// spelled out because unifi's tests import this package.
const (
	purposeCorporate = "corporate"
	purposeWAN       = "wan"
)

// NetworkEncoderPresenceAllowlistTODOs lists generated wire names that were
// probed against a live simulation-mode controller (TestIntegrationNetworkFieldProbe,
// see integration/network_field_probe_integration_test.go) and did NOT come back
// PERSISTED. Every PERSISTED field from the same probe run is wired into the
// matching purpose marshal struct in network_encode.go and removed from this
// slice (the coverage test now requires the encoder to emit it, which is
// self-verifying). What remains here is STRIPPED (controller silently drops
// the field) or REJECTED (controller rejects the create/update), each with
// the measured outcome recorded below. Each entry still has a matching
// FieldCandidate in NetworkFieldCandidates (below);
// TestFieldCandidatesCoverAllTODOs keeps the two lists in lockstep.
var NetworkEncoderPresenceAllowlistTODOs = []string{
	// probe 2026-07 (sim controller): STRIPPED. Create succeeds but the field
	// is absent on read-back even with a real referenced networkconf id and
	// igmp_snooping enabled (re-probed 2026-07-21, three prereq combinations) --
	// the simulation controller does not persist it. Real gateway hardware,
	// which actually forwards multicast, might.
	"igmp_proxy_downstream_networkconf_ids",

	// probe 2026-11 (11.0.104 seeded UniFi OS, no gateway): REJECTED with
	// api.err.WifiTetheringNotSupported. 10.6.101's simulator accepted the
	// create and stored none of them. Both are verdicts about a controller
	// with no WiFi-capable gateway; real hardware may take them.
	"is_wifi_tethering",
	"uplink_band",
	"uplink_identity",
	"uplink_security",
	"uplink_ssid",
	"x_uplink_password",

	// Added by the 11.0.104 capture: the IPv4-over-IPv6 (IPIP) WAN. probe
	// 2026-11 (11.0.104 seeded UniFi OS, no gateway): REJECTED with
	// api.err.IpipNotSupportedByGateway, so only a gateway that supports the
	// tunnel can say whether the fields persist.
	"wan_ipip_ipv6_gateway",
	"wan_ipip_ipv6_identifier",
	"wan_ipip_username",
	"x_wan_ipip_password",

	// Added by the 11.1.61 capture. The applicability sweep (2026-12-16,
	// 11.1.61 seeded UniFi OS, no gateway) sent placeholder values. Only a
	// WAN checks the two network references, refusing a made-up id with
	// api.err.WanTaggedNetworkNotFound and api.err.NetworkNotFound; every
	// other purpose stores tagged_networkconf_ids unchecked and strips
	// wan_vlan_networkconf_id. A LAN refuses a MAC that names no LTE device
	// with api.err.Lte.InvalidLanEnabledDevices, and the harness has none.
	// Each candidate names a real network, so the field probe can settle
	// the two WAN fields; lte_lan_enabled_devices needs an LTE backup
	// device to measure.
	"lte_lan_enabled_devices",
	"tagged_networkconf_ids",
	"wan_vlan_networkconf_id",
}

// NetworkEncoderAllowlist contains generated wire names that are intentionally
// not emitted by Network.MarshalJSON for any purpose: permanent entries
// justified below, plus every wire name in
// NetworkEncoderPresenceAllowlistTODOs (fields that look like genuine encoder
// gaps, tracked there instead so they get classified against a live
// controller rather than silently allowlisted forever).
var NetworkEncoderAllowlist = buildNetworkEncoderAllowlist()

func buildNetworkEncoderAllowlist() map[string]bool {
	allowlist := map[string]bool{
		// Controller-computed / read-only status fields. Reported by the
		// controller, not settable through create/update payloads.
		"gateway_device":       true, // MAC of the gateway device serving the network, assigned by the controller
		"is_nat":               true, // NAT status computed by the controller
		"wireguard_public_key": true, // derived by the controller from x_wireguard_private_key
		"wan_sla":              true, // WAN SLA/monitoring data reported by the controller

		// Legacy IKE phase-1 field aliases. marshalSiteVPN sends phase-1
		// parameters under the legacy names ipsec_encryption / ipsec_hash /
		// ipsec_dh_group instead of these newer ipsec_ike_* spellings.
		"ipsec_ike_dh_group":   true,
		"ipsec_ike_encryption": true,
		"ipsec_ike_hash":       true,

		// Legacy PPTP VPN client. Deprecated by UniFi and not a vpn_type the
		// encoder's vpn-client marshaler (WireGuard only) supports.
		"pptpc_require_mppe":   true,
		"pptpc_route_distance": true,
		"pptpc_server_ip":      true,
		"pptpc_username":       true,
		"x_pptpc_password":     true,

		// Site-to-site / client OpenVPN tunnels. The encoder only manages IPsec
		// site-vpn and WireGuard vpn-client networks; OpenVPN tunnel flavors of
		// vpn_type are not supported, so their config fields are never sent.
		"openvpn_configuration":          true,
		"openvpn_configuration_filename": true,
		"openvpn_local_address":          true,
		"openvpn_local_port":             true,
		"openvpn_remote_address":         true,
		"openvpn_remote_host":            true,
		"openvpn_remote_port":            true,
		"openvpn_username":               true,
		"x_openvpn_password":             true,
		"x_openvpn_shared_secret_key":    true,

		// UniFi Identity (UID) Enterprise VPN. Requires a UID workspace and is
		// provisioned by the controller/UID service, not by this client.
		"uid_policy_enabled":                          true,
		"uid_policy_name":                             true,
		"uid_public_gateway_port":                     true,
		"uid_traffic_rules_allowed_ips_and_hostnames": true,
		"uid_traffic_rules_enabled":                   true,
		"uid_vpn_custom_routing":                      true,
		"uid_vpn_default_dns_suffix":                  true,
		"uid_vpn_masquerade_enabled":                  true,
		"uid_vpn_max_connection_time_seconds":         true,
		"uid_vpn_sync_public_ip":                      true,
		"uid_vpn_type":                                true,
		"uid_workspace_url":                           true,

		// SD-WAN / Site Magic tunnels. These networks are created and managed by
		// the controller's SD-WAN orchestration, not through this encoder.
		"remote_site_id":       true,
		"sdwan_remote_site_id": true,

		// VRRP / shadow-mode gateway HA. Managed by the controller when a
		// secondary gateway is adopted.
		"vrrp_ip_subnet_gw1": true,
		"vrrp_ip_subnet_gw2": true,
		"vrrp_vrid":          true,

		// Legacy per-network DPI restriction assignment; DPI is managed through
		// the dedicated DPI app/group endpoints.
		"dpi_enabled": true,
		"dpigroup_id": true,

		// Third/fourth WAN DNS slots; the controller UI exposes only two and the
		// encoder sends wan_dns1/wan_dns2.
		"wan_dns3": true,
		"wan_dns4": true,

		// Legacy classic-UI flag advertising a LAN over auto site-to-site VPN;
		// superseded by explicit site-vpn networks.
		"exposed_to_site_vpn": true,

		// Legacy/rarely used settings not exposed in current controller UIs.
		"priority":     true, // legacy network priority (1-4)
		"usergroup_id": true, // legacy user-group assignment (a WLAN-era concept)
	}
	for _, w := range NetworkEncoderPresenceAllowlistTODOs {
		allowlist[w] = true
	}
	return allowlist
}

// FieldCandidate is one encoder-allowlist wire field to verify against a
// live controller: create a network of Purpose with Value (plus Prereq
// siblings), read back, and see whether the controller kept it.
type FieldCandidate struct {
	Wire    string
	Purpose string
	Value   any
	Prereq  map[string]any
}

// MergePrereq layers extra on top of a copy of base so each site-vpn
// candidate can add its own gating field without repeating the base config
// or mutating the shared map.
func MergePrereq(base map[string]any, extra map[string]any) map[string]any {
	m := make(map[string]any, len(base)+len(extra))
	for k, v := range base {
		m[k] = v
	}
	for k, v := range extra {
		m[k] = v
	}
	return m
}

// NetworkFieldCandidates lists every NetworkEncoderAllowlist entry in
// unifi/network_encode_coverage_test.go that is still a TODO after the probe sweep's wiring
// pass -- one FieldCandidate per wire name that came back STRIPPED or
// REJECTED from the live probe (see unifi/network_encode_coverage_test.go for the
// measured outcome of each). Values follow the generated struct's type and
// validation comment for each wire name (see network.generated.go); Prereq
// carries the sibling fields (mode selectors, enable flags) the controller
// needs before it will accept the candidate value at all.
//
// This table originally held 39 entries (one per allowlisted wire name at
// the start of the sweep). 35 came back PERSISTED -- some only after their
// Prereq was enriched with a sibling the controller required first (a
// local_port, an L2TP PSK, both PPPoE credentials, a real radiusprofile_id,
// or a fuller site-vpn base config; see the corresponding git history for
// the before/after) -- and were wired into network_encode.go and removed
// from both this table and NetworkEncoderPresenceAllowlistTODOs.
//
// Of the 4 left, the 3 route-based site-vpn fields came back PERSISTED in
// 2026-08 once the probe seeded a static WAN for their ipsec_local_ip. They
// stay here until the encoder emits them; the table is then their regression
// cover, since a controller that stops persisting one logs STRIPPED.
var NetworkFieldCandidates = []FieldCandidate{
	// igmp_proxy_downstream_networkconf_ids: shape of a referenced networkconf
	// id; a real id must be substituted to test acceptance live.
	{
		Wire:    "igmp_proxy_downstream_networkconf_ids",
		Purpose: purposeCorporate,
		Value:   []string{"000000000000000000000000"},
		Prereq:  nil,
	},

	// Added by the 10.6.101 regeneration. Purposes below are where each
	// field's neighbours already live, which is a starting point for the
	// probe, not a claim: the verdict the probe measures is what decides
	// whether the encoder emits it.

	// WiFi uplink ("WiFi tethering") WAN: a WAN whose upstream is a wireless
	// network rather than a wired port. The six fields describe that radio
	// link, so they are probed together on one WAN and gated by the flag
	// that turns the mode on.
	{Wire: "is_wifi_tethering", Purpose: purposeWAN, Value: true, Prereq: wifiUplinkWANPrereq(nil)},
	{
		Wire:    "uplink_ssid",
		Purpose: purposeWAN,
		Value:   "probe-uplink",
		Prereq:  wifiUplinkWANPrereq(nil),
	},
	{
		Wire:    "uplink_band",
		Purpose: purposeWAN,
		Value:   "ng",
		Prereq:  wifiUplinkWANPrereq(map[string]any{"uplink_ssid": "probe-uplink"}),
	},
	{
		Wire:    "uplink_security",
		Purpose: purposeWAN,
		Value:   "WPA2-Personal",
		Prereq:  wifiUplinkWANPrereq(map[string]any{"uplink_ssid": "probe-uplink"}),
	},
	{
		Wire:    "x_uplink_password",
		Purpose: purposeWAN,
		Value:   "probe-uplink-pass",
		Prereq: wifiUplinkWANPrereq(
			map[string]any{"uplink_ssid": "probe-uplink", "uplink_security": "WPA2-Personal"},
		),
	},
	{
		Wire:    "uplink_identity",
		Purpose: purposeWAN,
		Value:   "probe-identity",
		Prereq: wifiUplinkWANPrereq(
			map[string]any{"uplink_ssid": "probe-uplink", "uplink_security": "WPA2-Enterprise"},
		),
	},

	// IPv4-over-IPv6 (IPIP) WANs, new in 11.0.104: the tunnel Japanese ISPs
	// offer alongside MAP-E and DS-Lite. Each field is probed on an "ipip,ntt"
	// WAN, the type that carries it.
	{Wire: "wan_ipip_ipv6_gateway", Purpose: purposeWAN, Value: "2001:db8::1", Prereq: probeIPIPWAN},
	{Wire: "wan_ipip_ipv6_identifier", Purpose: purposeWAN, Value: "::1:2:3:4", Prereq: probeIPIPWAN},
	{Wire: "wan_ipip_username", Purpose: purposeWAN, Value: "probe-user", Prereq: probeIPIPWAN},
	{Wire: "x_wan_ipip_password", Purpose: purposeWAN, Value: "probe-pass", Prereq: probeIPIPWAN},

	// New in 11.1.61. The two network references are checked only on a
	// WAN, so that is where each is probed, naming the default LAN.
	{Wire: "tagged_networkconf_ids", Purpose: purposeWAN, Value: []string{"@defaultnetwork"}, Prereq: probeWANBase},
	{Wire: "wan_vlan_networkconf_id", Purpose: purposeWAN, Value: "@defaultnetwork", Prereq: probeWANBase},
	{Wire: "lte_lan_enabled_devices", Purpose: purposeCorporate, Value: []string{"02:00:00:00:00:01"}},
}

// probeWANBase is a WAN the controller accepts: a DHCP upstream in a slot
// the probe's own seeded static WAN does not hold. Each candidate network is
// deleted when its subtest ends, so one slot serves them all.
var probeWANBase = map[string]any{
	"wan_networkgroup":      "WAN4",
	"wan_type":              "dhcp",
	"wan_type_v6":           "disabled",
	"wan_load_balance_type": "failover-only",
	"report_wan_event":      false,
}

// probeIPIPWAN is probeWANBase as an IPv4-over-IPv6 tunnel WAN.
var probeIPIPWAN = MergePrereq(probeWANBase, map[string]any{"wan_type": "ipip,ntt"})

// wifiUplinkWANPrereq is probeWANBase with WiFi tethering turned on, plus
// whichever sibling fields the candidate under test needs to be meaningful.
// is_wifi_tethering is itself a candidate, so it appears here as a prereq
// for the others and as the value under test for itself -- the probe
// overwrites the key it is measuring.
func wifiUplinkWANPrereq(extra map[string]any) map[string]any {
	return MergePrereq(MergePrereq(probeWANBase, map[string]any{"is_wifi_tethering": true}), extra)
}

// WireNames returns the JSON wire names typ's exported fields declare, with tag
// options stripped and untagged and "-" fields left out.
func WireNames(typ reflect.Type) []string {
	names := make([]string, 0, typ.NumField())
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if field.PkgPath != "" { // unexported
			continue
		}
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name == "" || name == "-" {
			continue
		}
		names = append(names, name)
	}
	return names
}

// IsZeroJSON reports whether v is the JSON rendering of a Go zero value:
// null, false, "", 0, an empty array or an empty object. Emitting one of
// these for a field the caller never set is fine -- it says nothing the zero
// value did not already say. Emitting anything else is the encoder inventing.
func IsZeroJSON(v any) bool {
	switch t := v.(type) {
	case nil:
		return true
	case bool:
		return !t
	case string:
		return t == ""
	case float64:
		return t == 0
	case []any:
		return len(t) == 0
	case map[string]any:
		return len(t) == 0
	}
	return false
}
