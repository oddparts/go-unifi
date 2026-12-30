package meta_test

import (
	"maps"
	"slices"
	"strings"
	"testing"

	"oddparts.dev/go-unifi/internal/behavior"
	"oddparts.dev/go-unifi/internal/fields"
	"oddparts.dev/go-unifi/meta"
)

const (
	floorRelease   = "10.6.109"
	currentRelease = "11.1.61"
)

// recorded is one release's measurements. meta keeps the parts a consumer acts
// on; the rest of what is pinned here is read from the artifact alone.
func recorded(t *testing.T, release string) behavior.Artifact {
	t.Helper()
	path := map[string]string{floorRelease: behavior.FloorPath, currentRelease: behavior.Path}[release]
	a, ok, err := behavior.LoadAt("..", path)
	if err != nil || !ok || a.ControllerVersion != release {
		t.Fatalf("%s: %s, %t, %v; want %s", path, a.ControllerVersion, ok, err, release)
	}
	return a
}

func field(t *testing.T, goType, wire string) meta.FieldMeta {
	t.Helper()
	fs, ok := meta.Lookup("unifi", goType)
	i := slices.IndexFunc(fs, func(f meta.FieldMeta) bool { return f.Wire == wire })
	if !ok || i < 0 {
		t.Fatalf("meta has no %s.%s", goType, wire)
	}
	return fs[i]
}

// rule is the pattern meta publishes for a field, "" when it has none.
func rule(t *testing.T, goType, wire string) string {
	t.Helper()
	c := field(t, goType, wire).Constraint
	if c == nil {
		return ""
	}
	return c.Pattern
}

// TestFirewallRuleIsAFloorResource pins the 10.6 answers that Network 11 does
// not share. 10.6.109 serves firewallrule and refuses a create without
// action, rule_index and ruleset; 11.1.61 acknowledges the same create and
// stores nothing.
func TestFirewallRuleIsAFloorResource(t *testing.T) {
	floor, current := recorded(t, floorRelease).Writes, recorded(t, currentRelease).Writes
	if got, want := floor["FirewallRule"].RequiredOnCreate, []string{"action", "rule_index", "ruleset"}; !slices.Equal(sorted(got), want) {
		t.Errorf("10.6.109 FirewallRule requires %v on create, want %v", got, want)
	}
	if floor["FirewallRule"].NotServed != "" {
		t.Error("10.6.109 is recorded as not serving FirewallRule")
	}
	if current["FirewallRule"].NotServed == "" || len(current["FirewallRule"].RequiredOnCreate) > 0 {
		t.Errorf("11.1.61 FirewallRule = %+v, want not served", current["FirewallRule"])
	}
	// Network 11 added name to several create contracts, and 10.6 does not
	// require it. PortProfile is where they agree again: 11.1.61 stores an
	// empty body and names it "Unnamed Port Profile", where 11.0.104
	// refused one with HTTP 500.
	for release, w := range map[string]map[string]behavior.WriteContract{floorRelease: floor, currentRelease: current} {
		if slices.Contains(w["PortProfile"].RequiredOnCreate, "name") {
			t.Errorf("%s PortProfile requires name", release)
		}
	}
	if !slices.Contains(current["Account"].RequiredOnCreate, "name") {
		t.Error("11.1.61 Account does not require name")
	}
}

func sorted(s []string) []string { return slices.Sorted(slices.Values(s)) }

// TestPublishedBranchRequirementsArePerRelease pins the purpose-conditional
// requirements a consumer reads at runtime. Network 11 refuses a WAN create
// without wan_load_balance_type (api.err.WanLoadBalanceTypeMissing), and
// 10.6.109 accepts one with nothing beyond the purpose; one struct tag cannot
// say "on 11 only", so the rule lives here.
func TestPublishedBranchRequirementsArePerRelease(t *testing.T) {
	const wan = "purpose=wan"
	floor := recorded(t, floorRelease).Writes["Network"].RequiredOnCreateWhen
	current := recorded(t, currentRelease).Writes["Network"].RequiredOnCreateWhen
	if got, ok := floor[wan]; !ok || len(got) != 0 {
		t.Errorf("10.6.109 %s requires %v (recorded: %v); want a measured empty set", wan, got, ok)
	}
	if got := current[wan]; !slices.Equal(got, []string{"wan_load_balance_type"}) {
		t.Errorf("11.1.61 %s requires %v, want [wan_load_balance_type]", wan, got)
	}
	// Measured on both releases. The sweep's minimal body omits
	// ipsec_interface, and without it 10.6.109 also refuses a dynamic-routing
	// create that names no local address; with the interface set, only
	// 11.1.61 does.
	const dynamic = "ipsec_dynamic_routing=true,purpose=site-vpn,vpn_type=ipsec-vpn"
	for _, r := range []string{floorRelease, currentRelease} {
		if !slices.Contains(recorded(t, r).Writes["Network"].RequiredOnCreateWhen[dynamic], "ipsec_local_ip") {
			t.Errorf("%s %s does not require ipsec_local_ip", r, dynamic)
		}
	}

	const sitevpn = "purpose=site-vpn,vpn_type=ipsec-vpn"
	for _, r := range []string{floorRelease, currentRelease} {
		if !slices.Contains(recorded(t, r).Writes["Network"].RequiredOnCreateWhen[sitevpn], "ipsec_peer_ip") {
			t.Errorf("%s %s does not require ipsec_peer_ip", r, sitevpn)
		}
	}
}

// TestPublishedIgmpQuerierRule pins the IGMP snooping querier facts, recorded
// on CI. Both releases start a site at PRIMARY_AND_FAILOVER with no querier
// named. Network 11 refuses an enabling write that leaves the mode there
// without a primary querier; 10.6.109 does not, and its empty list is a
// measurement, not a gap.
func TestPublishedIgmpQuerierRule(t *testing.T) {
	const branch = "enabled=true,querier_mode=PRIMARY_AND_FAILOVER"
	for _, tc := range []struct {
		release string
		want    []string
	}{
		{floorRelease, []string{}},
		{currentRelease, []string{"primary_querier"}},
	} {
		w := recorded(t, tc.release).Writes["SettingIgmpSnooping"]
		got, ok := w.RequiredOnUpdateWhen[branch]
		if !ok || !slices.Equal(got, tc.want) {
			t.Errorf("%s %s requires %v (recorded: %v), want %v", tc.release, branch, got, ok, tc.want)
		}
		d := w.FactoryDefaults
		if d["querier_mode"] != "PRIMARY_AND_FAILOVER" || d["primary_querier"] != "" || d["failover_querier"] != "" {
			t.Errorf("%s IGMP defaults = %v", tc.release, d)
		}
	}
}

// TestPublishedNatRuleIndexRange pins the NAT rule_index facts, recorded on
// CI on every lane: 0 to 2147483647, the controller's int range, and never
// assigned when a create omits it, so a consumer has to allocate a free index
// itself.
func TestPublishedNatRuleIndexRange(t *testing.T) {
	for _, r := range []string{floorRelease, currentRelease} {
		w := recorded(t, r).Writes["Nat"]
		if got := w.Ranges["rule_index"]; got != (behavior.IntRange{Min: 0, Max: 2147483647}) {
			t.Errorf("%s Nat.rule_index range = %+v, want 0..2147483647", r, got)
		}
		if !slices.Contains(w.NeverAssigned, "rule_index") {
			t.Errorf("%s does not publish Nat.rule_index as never assigned", r)
		}
	}
}

// TestPublishedBGPCapabilityGate pins the bgp/config gate, recorded
// 2026-12-05 on both releases: every create is refused with
// api.err.BgpUnsupportedDevice until an adopted gateway has stored udapi_caps
// with bit 22 set, and the same create is then stored. A consumer reads this
// to tell "adopt a capable gateway first" apart from a bad payload.
func TestPublishedBGPCapabilityGate(t *testing.T) {
	for _, r := range []string{floorRelease, currentRelease} {
		got := recorded(t, r).Writes["BGPConfig"].RequiresDeviceCapability
		if !strings.Contains(got, "udapi_caps bit 22") {
			t.Errorf("%s BGPConfig requires capability %q, want udapi_caps bit 22", r, got)
		}
	}
}

// TestPublishedLocalePlatformRule pins SettingLocale as a platform rule, not
// a release one (measured 2026-12-05). Inside UniFi OS the console owns the
// timezone and refuses the write on 10.6.109 and 11.1.61 alike; the
// standalone 10.6.109 controller accepts it. Network 11 has no standalone
// build, so its release publishes only the UniFi OS answer.
func TestPublishedLocalePlatformRule(t *testing.T) {
	const refused = "400 api.err.NoEdit"
	floor := recorded(t, floorRelease).Writes["SettingLocale"].RefusedOnPlatform
	if floor["unifi-os"] != refused || floor["standalone"] != "accepted" {
		t.Errorf("10.6.109 SettingLocale by platform = %v, want unifi-os %q and standalone accepted", floor, refused)
	}
	current := recorded(t, currentRelease).Writes["SettingLocale"].RefusedOnPlatform
	if current["unifi-os"] != refused {
		t.Errorf("11.1.61 SettingLocale on unifi-os = %q, want %q", current["unifi-os"], refused)
	}
	if v, ok := current["standalone"]; ok {
		t.Errorf("11.1.61 publishes a standalone SettingLocale answer (%q) no standalone build could measure", v)
	}
}

// TestPublishedDynamicRoutingLocalIPVerdicts pins which local addresses a
// dynamic-routing site VPN may name (measured 2026-12-05 on every lane). Any
// address the site owns is stored, whichever interface the tunnel names: its
// static WAN, a second WAN's address and a LAN gateway. "any" and an address
// the site does not own are refused on both releases. Omitting the address is
// where they part: 10.6.109 stores it, Network 11 refuses it.
func TestPublishedDynamicRoutingLocalIPVerdicts(t *testing.T) {
	const branch = "ipsec_dynamic_routing=true,purpose=site-vpn,vpn_type=ipsec-vpn"
	for _, tc := range []struct {
		release, omitted string
	}{
		{floorRelease, "stored"},
		{currentRelease, "400 api.err.IpsecDynamicRoutingRequiresLocalIPAddress"},
	} {
		got := recorded(t, tc.release).Writes["Network"].SourceVerdictsWhen[branch]["ipsec_local_ip"]
		want := map[string]string{
			"static WAN address":                      "stored",
			"static WAN address on its own interface": "stored",
			"another WAN's address":                   "stored",
			"LAN gateway address":                     "stored",
			"any":                                     "400 api.err.IpsecDynamicRoutingRequiresLocalIPAddress",
			"unowned address":                         "400 api.err.UnrecognizedLocalIp",
			"omitted":                                 tc.omitted,
		}
		if !maps.Equal(got, want) {
			t.Errorf("%s ipsec_local_ip verdicts = %v, want %v", tc.release, got, want)
		}
	}
}

// TestPublishedDeclaredBranchesArePerRelease pins the class-declared
// branches to each release's own classes: 11.1.61's ClientInfo declares a
// Matter/Thread subtype 10.6.109's does not, and a consumer of the floor
// must not be told such clients exist there.
func TestPublishedDeclaredBranchesArePerRelease(t *testing.T) {
	names := func(goType string, set func(meta.ResourceMeta) meta.BranchSet) []string {
		var out []string
		r := meta.Resources[slices.IndexFunc(meta.Resources, func(r meta.ResourceMeta) bool { return r.GoType == goType })]
		for i, b := range r.Branches {
			if set(r)&(1<<i) != 0 {
				out = append(out, b)
			}
		}
		return sorted(out)
	}
	clients := func(release string) []string {
		return names("ClientInfo", func(r meta.ResourceMeta) meta.BranchSet {
			i := slices.IndexFunc(r.Measured, func(m meta.ResourceMeasured) bool { return m.Releases.Has(release) })
			return r.Measured[i].Branches
		})
	}
	if got, want := clients(floorRelease), []string{"type=VPN", "type=WIRED", "type=WIRELESS"}; !slices.Equal(got, want) {
		t.Errorf("10.6.109 ClientInfo branches = %v, want %v", got, want)
	}
	if got := clients(currentRelease); !slices.Contains(got, "type=MATTER_THREAD") {
		t.Errorf("11.1.61 ClientInfo branches = %v, want type=MATTER_THREAD among them", got)
	}
	ips := names("FirewallPolicy", func(meta.ResourceMeta) meta.BranchSet {
		fs, _ := meta.Lookup("unifi", "FirewallPolicyDestination")
		f := fs[slices.IndexFunc(fs, func(f meta.FieldMeta) bool { return f.Wire == "ips" })]
		return f.Measured[slices.IndexFunc(f.Measured, func(m meta.Measured) bool { return m.Releases.Has(currentRelease) })].DeclaredOn
	})
	if !slices.Equal(ips, []string{"destination.matching_target=IP"}) {
		t.Errorf("11.1.61 FirewallPolicy destination.ips applies when %v", ips)
	}
	// Nobody wrote QOSRule's fields branch by branch.
	fs, _ := meta.Lookup("unifi", "QOSRuleDestination")
	for _, m := range fs[slices.IndexFunc(fs, func(f meta.FieldMeta) bool { return f.Wire == "app_ids" })].Measured {
		if m.Swept || m.StoredOn != 0 || m.DeclaredOn == 0 {
			t.Errorf("QOSRule destination.app_ids: swept=%t stored on %#x, declared on %#x", m.Swept, m.StoredOn, m.DeclaredOn)
		}
	}
}

// TestPublishedV2EnumVocabularies pins enum spellings measured 2026-12-05 on
// both releases, each a field a consumer validates before a write. DNS
// records take all seven record types and NAT all three types as spelled.
// Firewall policy schedule days are lowercase on the wire: "MON" is stored
// but reads back as "mon", so only the lowercase spellings are published as
// the validator. Traffic route ip_version takes only "v4" and "v6".
func TestPublishedV2EnumVocabularies(t *testing.T) {
	for _, r := range []string{floorRelease, currentRelease} {
		writes := recorded(t, r).Writes
		for _, tc := range []struct {
			resource, path string
			roundTrip      []string
		}{
			{"DNSRecord", "record_type", []string{"A", "AAAA", "CNAME", "MX", "NS", "SRV", "TXT"}},
			{"Nat", "type", []string{"DNAT", "MASQUERADE", "SNAT"}},
			{"FirewallPolicy", "action", []string{"ALLOW", "BLOCK", "REJECT"}},
			{"TrafficRoute", "ip_addresses[].ip_version", []string{"v4", "v6"}},
		} {
			v := writes[tc.resource].Enums[tc.path]
			for _, s := range tc.roundTrip {
				if v.Accepted[s] != s {
					t.Errorf("%s %s.%s: %q reads back as %q, want it to round-trip", r, tc.resource, tc.path, s, v.Accepted[s])
				}
			}
			if len(v.Unmeasured) > 0 {
				t.Errorf("%s %s.%s leaves %v unmeasured", r, tc.resource, tc.path, v.Unmeasured)
			}
		}
		days := writes["FirewallPolicy"].Enums["schedule.repeat_on_days"]
		if days.Accepted["MON"] != "mon" || days.Accepted["mon"] != "mon" {
			t.Errorf("%s schedule.repeat_on_days MON -> %q, mon -> %q, want both read back as mon", r, days.Accepted["MON"], days.Accepted["mon"])
		}
		if !slices.Contains(writes["TrafficRoute"].Enums["ip_addresses[].ip_version"].Refused, "V4") {
			t.Errorf("%s TrafficRoute ip_version does not publish V4 as refused", r)
		}
	}
	if got := rule(t, "FirewallPolicySchedule", "repeat_on_days"); got != "fri|mon|sat|sun|thu|tue|wed" {
		t.Errorf("FirewallPolicySchedule.repeat_on_days validator = %q", got)
	}
	if got := rule(t, "DNSRecord", "record_type"); got != "A|AAAA|CNAME|MX|NS|SRV|TXT" {
		t.Errorf("DNSRecord.record_type validator = %q", got)
	}
}

// TestPublishedOSPFAuthenticationIsOpen pins the OSPF interface
// authentication_type as unpublished. Measured 2026-12-05 on both releases,
// off is stored and the uppercase constants are refused, but md5 and
// plain_text need an authentication key the probe does not send, so whether
// they are taken is unknown. A validator of "off" alone would reject them.
func TestPublishedOSPFAuthenticationIsOpen(t *testing.T) {
	for _, r := range []string{floorRelease, currentRelease} {
		v := recorded(t, r).Writes["OSPFRouter"].Enums["interfaces[].authentication_type"]
		if v.Accepted["off"] != "off" {
			t.Errorf("%s OSPF authentication_type off reads back as %q", r, v.Accepted["off"])
		}
	}
	if got := rule(t, "OSPFRouterInterfaces", "authentication_type"); got != "" {
		t.Errorf("OSPFRouterInterfaces.authentication_type has validator %q", got)
	}
}

// TestPublishedNatProtocolIsAnOpenSet pins the NAT protocol verdicts,
// measured 2026-12-05 on both releases. Every protocol name the firewall
// declares is stored, the IPv6-only ones under IPV6, and so is every bare
// number tried, 256 included. A list could not describe that, so the facts
// are value verdicts and no validator is published.
func TestPublishedNatProtocolIsAnOpenSet(t *testing.T) {
	for _, r := range []string{floorRelease, currentRelease} {
		w := recorded(t, r).Writes["Nat"]
		got := w.ValueVerdicts["protocol"]
		for _, p := range []string{"all", "tcp", "udp", "tcp_udp", "icmp", "icmpv6", "gre", "0", "6", "17", "255", "256"} {
			if got[p] != "stored" {
				t.Errorf("%s Nat protocol %q = %q, want stored", r, p, got[p])
			}
		}
		if _, ok := w.Enums["protocol"]; ok {
			t.Errorf("%s publishes Nat protocol as a closed vocabulary", r)
		}
	}
	if got := rule(t, "Nat", "protocol"); got != "" {
		t.Errorf("Nat.protocol has validator %q", got)
	}
}

// TestPublishedWireGuardPresharedKey pins the WireGuard peer preshared_key
// facts, measured 2026-12-05 on both releases. Every key shape tried is
// stored, the controller does not check it is 32 bytes of base64, and an
// empty key reads back as no key. A read leaves the key out while none is
// set. On 11.1.61 an empty, omitted or null key clears a set one; the
// clearing table is the captured release's.
func TestPublishedWireGuardPresharedKey(t *testing.T) {
	for _, r := range []string{floorRelease, currentRelease} {
		w := recorded(t, r).Writes["WireGuardPeer"]
		got := w.ValueVerdicts["preshared_key"]
		for _, shape := range []string{"32-byte base64", "16-byte base64", "48-byte base64", "32-byte base64url", "44 characters, not base64"} {
			if got[shape] != "stored" {
				t.Errorf("%s preshared_key %s = %q, want stored", r, shape, got[shape])
			}
		}
		if got["empty string"] != "stored, read back as key absent" {
			t.Errorf("%s preshared_key empty string = %q", r, got["empty string"])
		}
		if !slices.Equal(w.AbsentWhenUnset, []string{"preshared_key"}) {
			t.Errorf("%s WireGuardPeer absent when unset = %v", r, w.AbsentWhenUnset)
		}
	}

	want := behavior.EmptySemantics{Empty: "EMPTY-CLEARS", Omit: "OMIT-CLEARS", Null: "NULL-CLEARS"}
	if got := recorded(t, currentRelease).Empty["WireGuardPeer"]["preshared_key"]; got != want {
		t.Errorf("11.1.61 WireGuardPeer preshared_key clearing = %v, want %v", got, want)
	}
}

// TestPublishedWireGuardClientApplicability pins what the applicability
// sweeps measured 2026-12-05 on the WireGuard client branches, which
// 11.0.104 had no measurement of before. A manual-mode client refuses
// wireguard_client_preshared_key_enabled without a key on both releases.
// The controller fills in the routing table and the WireGuard id on its own,
// a file-mode client also gets an ip_subnet, and Network 11 also assigns a
// firewall zone. A file-mode client validates the peer port.
func TestPublishedWireGuardClientApplicability(t *testing.T) {
	const (
		manual = "purpose=vpn-client,vpn_type=wireguard-client,wireguard_client_mode=manual"
		file   = "purpose=vpn-client,vpn_type=wireguard-client,wireguard_client_mode=file"
	)
	for _, tc := range []struct {
		release              string
		manualFill, fileFill []string
	}{
		{floorRelease, []string{"routing_table_id", "wireguard_id"}, []string{"ip_subnet", "routing_table_id", "wireguard_id"}},
		{currentRelease, []string{"firewall_zone_id", "routing_table_id", "wireguard_id"}, []string{"firewall_zone_id", "ip_subnet", "routing_table_id", "wireguard_id"}},
	} {
		w := recorded(t, tc.release).Writes["Network"]
		for _, k := range []string{manual, file} {
			if !slices.Contains(w.Branches, k) {
				t.Errorf("%s Network branches lack %s", tc.release, k)
			}
		}
		if got := w.ControllerPopulates[manual]; !slices.Equal(got, tc.manualFill) {
			t.Errorf("%s %s controller populates %v, want %v", tc.release, manual, got, tc.manualFill)
		}
		if got := w.ControllerPopulates[file]; !slices.Equal(got, tc.fileFill) {
			t.Errorf("%s %s controller populates %v, want %v", tc.release, file, got, tc.fileFill)
		}
		outcomes := w.FieldOutcomes
		if got, want := outcomes[manual]["wireguard_client_preshared_key_enabled"], "refused 400 api.err.WireguardInvalidKey (sent true)"; got != want {
			t.Errorf("%s %s preshared_key_enabled = %q, want %q", tc.release, manual, got, want)
		}
		if got := outcomes[file]["wireguard_client_peer_port invalid"]; got != "refused 400 api.err.InvalidValue (sent -1)" {
			t.Errorf("%s %s peer_port invalid = %q", tc.release, file, got)
		}
		if !slices.Contains(w.ValidatedOn["wireguard_client_peer_port"], file) {
			t.Errorf("%s does not publish wireguard_client_peer_port as validated on %s", tc.release, file)
		}
		if !slices.Contains(w.SecretInClear, "x_wireguard_private_key") {
			t.Errorf("%s does not publish x_wireguard_private_key as returned in the clear", tc.release)
		}
	}
}

// TestPublishedGlobalConfigNetworkSideEffects pins what the mirrors probe
// measured 2026-12-17 on both releases, writing every value of each field.
// No scope field of the global network configuration is one stored value
// with another field, but two change other endpoints one way:
// mdns_enabled_for rewrites the mDNS setting and the LAN network, and
// default_security_posture rewrites the global_network setting. v1 refuses
// even an unchanged rewrite of that one, so the setting cannot write it,
// while the mDNS setting stores its own fields.
func TestPublishedGlobalConfigNetworkSideEffects(t *testing.T) {
	for _, r := range []string{floorRelease, currentRelease} {
		w := recorded(t, r).Writes
		for field, mirror := range w["GlobalConfigNetwork"].Mirrors {
			if mirror != "none" {
				t.Errorf("%s GlobalConfigNetwork.%s mirrors %s", r, field, mirror)
			}
		}
		effects := w["GlobalConfigNetwork"].SideEffects
		if got, want := effects["mdns_enabled_for"], "Network.mdns_enabled,Network.setting_preference,SettingMdns.enabled_for,SettingMdns.enabled_for_network_ids"; got != want {
			t.Errorf("%s mdns_enabled_for side effects = %q, want %q", r, got, want)
		}
		if got, want := effects["default_security_posture"], "SettingGlobalNetwork.default_security_posture"; got != want {
			t.Errorf("%s default_security_posture side effects = %q, want %q", r, got, want)
		}
		if got, want := w["SettingGlobalNetwork"].StoredWhenWritten["default_security_posture"], `refused 400 api.err.Invalid (sent "ALLOW_ALL", the value global_network holds, unchanged)`; got != want {
			t.Errorf("%s v1 default_security_posture rewrite = %q, want %q", r, got, want)
		}
		for _, k := range []string{"enabled_for", "enabled_for_network_ids"} {
			if got := w["SettingMdns"].StoredWhenWritten[k]; !strings.HasPrefix(got, "stored (") {
				t.Errorf("%s v1 mdns %s rewrite = %q, want stored", r, k, got)
			}
		}
	}
}

// TestPublishedOwnershipIsPerRelease pins the one mode the releases disagree
// on: on 10.6.109's standalone controller auto owns all three data-retention
// windows, while 11.1.61, measured inside UniFi OS because it has no
// standalone build, leaves auto only the "others" window. The console pins the
// other two, so inside UniFi OS 10.6.109 answers the same.
func TestPublishedOwnershipIsPerRelease(t *testing.T) {
	fs, _ := meta.Lookup("unifi/settings", "SuperMgmt")
	mode := fs[slices.IndexFunc(fs, func(f meta.FieldMeta) bool { return f.Wire == "data_retention_setting_preference" })]
	others := []string{"data_retention_time_in_hours_for_others"}
	for i, want := range []struct {
		release, on string
		owns        int
	}{{floorRelease, "standalone", 3}, {currentRelease, "unifi-os", 1}} {
		if meta.ReleaseNames[i] != want.release || meta.OwnershipMeasuredOn[i] != want.on {
			t.Errorf("ownership %d is %s's on %s, want %s on %s", i, meta.ReleaseNames[i], meta.OwnershipMeasuredOn[i], want.release, want.on)
		}
		m := mode.Measured[slices.IndexFunc(mode.Measured, func(m meta.Measured) bool { return m.Releases.Has(want.release) })]
		if len(m.Owns) != want.owns {
			t.Errorf("%s: auto owns %v, want %d field(s)", want.release, m.Owns, want.owns)
		}
		console := slices.DeleteFunc(slices.Clone(m.Owns), func(w string) bool { return slices.Contains(m.UOSExcludes, w) })
		if !slices.Equal(console, others) {
			t.Errorf("%s inside UniFi OS owns %v, want %v", want.release, console, others)
		}
	}
}

func TestOwnershipHoldsTogether(t *testing.T) {
	releases, err := fields.LoadReleasePreferences()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range releases {
		// UniFi OS changes behaviour on its own schedule, so each answer names
		// the console it came from.
		if r.UOSVersion+r.UOSExcludesUOSVersion != "6.0.24" {
			t.Errorf("%s ownership names UniFi OS %q, exclusions %q", r.Release, r.UOSVersion, r.UOSExcludesUOSVersion)
		}
		for resource, byMode := range r.Tables {
			for mode, p := range byMode {
				for _, wire := range p.UOSExcludes {
					if !slices.Contains(p.Owns, wire) {
						t.Errorf("%s: %s.%s excludes %q on UniFi OS but does not own it anywhere", r.Release, resource, mode, wire)
					}
				}
				// An older hand-written table, measured on 10.4.57, listed it.
				if resource == "PortProfile" && slices.Contains(p.Owns, "autoneg") {
					t.Errorf("%s: PortProfile.%s owns autoneg", r.Release, mode)
				}
			}
		}
	}
}

// These two hold a key under a name that does not say so.
func TestPublishedSecretsWithPlainNames(t *testing.T) {
	for goType, wire := range map[string]string{"WLAN": "x_wep", "Network": "wireguard_client_configuration_file"} {
		if !field(t, goType, wire).Sensitive {
			t.Errorf("%s.%s is not marked sensitive", goType, wire)
		}
	}
}

// Both are numbers. The account took "" and the network took 0.
func TestClearStrategyTellsEmptyFromZero(t *testing.T) {
	for _, tc := range []struct {
		goType, wire string
		want         meta.ClearStrategy
	}{
		{"Account", "tunnel_medium_type", meta.ClearWithEmpty},
		{"DNSRecord", "ttl", meta.ClearWithEmpty},
		{"Network", "wan_smartq_down_rate", meta.ClearWithZero},
	} {
		fs, _ := meta.Lookup("unifi", tc.goType)
		if got := fs[slices.IndexFunc(fs, func(f meta.FieldMeta) bool { return f.Wire == tc.wire })].ClearStrategy; got != tc.want {
			t.Errorf("%s.%s: strategy %d, want %d", tc.goType, tc.wire, got, tc.want)
		}
	}
}
