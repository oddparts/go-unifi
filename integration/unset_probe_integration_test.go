//go:build integration

// integration/unset_probe_integration_test.go
package unifi_test

import (
	"context"
	"fmt"
	"maps"
	"slices"
	"testing"
	"time"

	"oddparts.dev/go-unifi/integration/livetest"
	"oddparts.dev/go-unifi/internal/behavior"
	"oddparts.dev/go-unifi/internal/probe"
	. "oddparts.dev/go-unifi/unifi"
	"oddparts.dev/unifi-containers/testkit"
)

// unsetNotMeasured lists the removable provider attributes this probe cannot
// answer for, with why.
var unsetNotMeasured = map[string]string{
	"unifi_device.port_override.*":            "needs an adopted switch",
	"unifi_setting.igmp_snooping":             "a whole settings section, not a key of a stored object",
	"unifi_port_profile.fec_mode":             "the controller discards it on write",
	"unifi_vpn_server.l2tp/openvpn/wireguard": "selects vpn_type; no key of its own",
}

// unsetObject is one kind of object and the attributes to take off it.
type unsetObject struct {
	// branch tells apart kinds of object that share a collection.
	branch     string
	collection string
	// resource is the write contract's name, for a release that stopped
	// serving it.
	resource string
	base     map[string]any
	cases    []unsetCase
	// singleton is a settings section, written in place.
	singleton string
}

type unsetCase struct {
	path string
	// with is the value at path and what the controller needs beside it.
	with map[string]any
	// needs names what may be missing on a controller with no devices; an
	// attribute it then refuses or drops is logged instead of failing.
	needs string
}

func unsetWith(path string, with map[string]any) unsetCase { return unsetCase{path: path, with: with} }

// unsetValue is a case that needs only its own value.
func unsetValue(path string, value any) unsetCase {
	return unsetWith(path, map[string]any{path: value})
}

func merged(m map[string]any, more ...map[string]any) map[string]any {
	out := maps.Clone(m)
	for _, extra := range more {
		maps.Copy(out, extra)
	}
	return out
}

// TestIntegrationUnsetSemantics measures whether a zero value, null or an
// omitted key takes each droppable attribute off a stored v1 object.
func TestIntegrationUnsetSemantics(t *testing.T) {
	// Record runs get one controller too, and a site per collection.
	t.Setenv(testkit.SharedEnv, "1")

	collections := []struct {
		name  string
		build func(context.Context, *testing.T, *livetest.Session, string) []unsetObject
	}{
		{"account", unsetAccounts},
		{"dhcpoption", unsetDHCPOptions},
		{"dpiapp", unsetDpiApps},
		{"dpigroup", unsetDpiGroups},
		{"dynamicdns", unsetDynamicDNS}, //nolint:misspell // the collection's name
		{"firewallrule", unsetFirewallRules},
		{"hotspotop", unsetHotspotOps},
		{"hotspotpackage", unsetHotspotPackages},
		{"networkconf", unsetNetworks},
		{"portconf", unsetPortProfiles},
		{"portforward", unsetPortForwards},
		{"radiusprofile", unsetRADIUSProfiles},
		{"routing", unsetRoutes},
		{"wlanconf", unsetWLANs},
		{"SettingMgmt", unsetMgmt},
	}
	for attr, why := range unsetNotMeasured {
		t.Logf("NOT MEASURED %s: %s", attr, why)
	}
	for _, col := range collections {
		t.Run(col.name, func(t *testing.T) {
			ctx, c, s := livetest.MutatingHarness(t, 30*time.Minute)
			root, captured, _ := behaviorGate(ctx, t, s, c.Site)
			artifact, _, err := behavior.Load(root)
			if err != nil {
				t.Fatalf("load %s: %v", behavior.Path, err)
			}

			byPath := map[string]map[string]behavior.EmptySemantics{}
			notServed := false
			for _, obj := range col.build(ctx, t, s, c.Site) {
				if why := artifact.Writes[obj.resource].NotServed; why != "" {
					t.Logf("NOT MEASURED %s: not served on this release: %s", col.name, why)
					notServed = true
					continue
				}
				for _, uc := range obj.cases {
					sem, ok := measureUnsetCase(ctx, t, s, c.Site, obj, uc)
					if !ok {
						continue
					}
					if byPath[uc.path] == nil {
						byPath[uc.path] = map[string]behavior.EmptySemantics{}
					}
					byPath[uc.path][obj.branch] = sem
					t.Logf("%-14s %-12s %-42s zero=%s null=%s omit=%s",
						col.name, obj.branch, uc.path, sem.Empty, sem.Null, sem.Omit)
				}
			}

			measured := map[string]behavior.EmptySemantics{}
			for path, branches := range byPath {
				measured[path] = probe.MergeUnset(branches)
			}
			for _, path := range slices.Sorted(maps.Keys(artifact.Unset[col.name])) {
				if _, ok := measured[path]; !ok && !notServed {
					t.Errorf("%s.%s: recorded in %s, but not measured by this run", col.name, path, behavior.Active())
				}
			}

			if behaviorWriteRequested() {
				if len(measured) == 0 {
					return
				}
				mergeBehaviorArtifact(t, root, captured, func(a *behavior.Artifact) {
					if a.Unset == nil {
						a.Unset = map[string]map[string]behavior.EmptySemantics{}
					}
					if a.Unset[col.name] == nil {
						a.Unset[col.name] = map[string]behavior.EmptySemantics{}
					}
					maps.Copy(a.Unset[col.name], measured)
				})
				return
			}
			for _, path := range slices.Sorted(maps.Keys(measured)) {
				got := measured[path]
				switch want, ok := artifact.Unset[col.name][path]; {
				case ok && !probe.SameUnset(want, got):
					t.Errorf("%s.%s: measured %+v, %s records %+v", col.name, path, got, behavior.Active(), want)
				case !ok && len(artifact.Unset) > 0:
					t.Errorf("UNPINNED %s.%s: measured %+v", col.name, path, got)
				}
			}
		})
	}
}

// measureUnsetCase runs one attribute, creating a fresh object for each write
// so none is read against what the one before left behind.
func measureUnsetCase(
	ctx context.Context, t *testing.T, s *livetest.Session, site string, obj unsetObject, uc unsetCase,
) (behavior.EmptySemantics, bool) {
	t.Helper()
	seed := merged(obj.base, uc.with)
	open := func(doc map[string]any) (probe.Instance, error) {
		if obj.singleton != "" {
			return openSetting(ctx, s, site, obj.singleton, doc)
		}
		return openV1(ctx, s, "/api/s/"+site+"/rest/"+obj.collection, doc)
	}

	// The default is what the controller stores when never told. A create it
	// refuses has none; a settings section holds one before the first write.
	var bare map[string]any
	if obj.singleton != "" {
		bare = map[string]any{}
	} else {
		bare = probe.WithoutPath(seed, uc.path)
	}
	var def any
	hasDef := false
	in, err := open(bare)
	switch {
	case err == nil:
		def, hasDef = probe.ValueAt(in.Stored, uc.path)
		in.Close()
	case !probe.Unavailable(err):
		t.Errorf("%s (%s) %s: reading the default: %v", obj.collection, obj.branch, uc.path, err)
		return behavior.EmptySemantics{}, false
	}

	sem, err := probe.MeasureUnset(uc.path, def, hasDef, func() (probe.Instance, error) { return open(seed) })
	switch {
	case err == nil:
		return sem, true
	case uc.needs != "" && probe.Unavailable(err):
		t.Logf("NOT MEASURED %s %s: may need %s: %v", obj.collection, uc.path, uc.needs, err)
	default:
		t.Errorf("%s (%s) %s: not measured: %v", obj.collection, obj.branch, uc.path, err)
	}
	return behavior.EmptySemantics{}, false
}

func openV1(ctx context.Context, s *livetest.Session, path string, doc map[string]any) (probe.Instance, error) {
	body, status, err := s.PostJSON(ctx, path, doc)
	id := objectID(probe.FirstData(body))
	if err != nil || status/100 != 2 || id == "" {
		return probe.Instance{}, unsetError("create", status, v1ErrCode(body), err)
	}
	in := v1Instance(ctx, s, path+"/"+id, path+"/"+id)
	in.Close = func() { s.DeleteJSON(ctx, path+"/"+id) } //nolint:errcheck
	in.Stored, err = in.Read()
	if err != nil {
		in.Close()
	}
	return in, err
}

// openSetting writes doc into a settings section, which only ever exists once.
func openSetting(ctx context.Context, s *livetest.Session, site, key string, doc map[string]any) (probe.Instance, error) {
	in := v1Instance(ctx, s, "/api/s/"+site+"/get/setting/"+key, "/api/s/"+site+"/set/setting/"+key)
	in.Close = func() {}
	if len(doc) > 0 {
		if status, code, err := in.Put(doc); err != nil || status/100 != 2 {
			return in, unsetError("write", status, code, err)
		}
	}
	var err error
	in.Stored, err = in.Read()
	return in, err
}

func v1Instance(ctx context.Context, s *livetest.Session, get, put string) probe.Instance {
	return probe.Instance{
		Put: func(doc map[string]any) (int, string, error) {
			body, status, err := s.PutJSON(ctx, put, doc)
			if status/100 == 2 {
				return status, "", err
			}
			return status, probe.HideObfuscatedClasses(v1ErrCode(body)), err
		},
		Read: func() (map[string]any, error) {
			body, status, err := s.GetJSON(ctx, get)
			doc := probe.FirstData(body)
			if err != nil || status != 200 || doc == nil {
				return nil, fmt.Errorf("read answered HTTP %d %s (%v)", status, v1ErrCode(body), err)
			}
			return doc, nil
		},
	}
}

// unsetError tells a refused write from one that never got a proper answer.
func unsetError(what string, status int, code string, err error) error {
	if err == nil && status/100 != 2 {
		return fmt.Errorf("%s: %w", what, &probe.Refusal{Status: status, Code: code})
	}
	return fmt.Errorf("%s answered HTTP %d %s (%s)", what, status, code, fmt.Sprint(err))
}

// unsetSeed creates an object other cases point at, for the test's lifetime.
func unsetSeed(ctx context.Context, t *testing.T, s *livetest.Session, site, collection string, doc map[string]any) string {
	t.Helper()
	in, err := openV1(ctx, s, "/api/s/"+site+"/rest/"+collection, doc)
	if err != nil {
		t.Fatalf("seed %s: %v", collection, err)
	}
	t.Cleanup(in.Close)
	return objectID(in.Stored)
}

func unsetAccounts(ctx context.Context, t *testing.T, s *livetest.Session, site string) []unsetObject {
	network := clearingProbeAltNetwork(ctx, t, s, site)
	return []unsetObject{{
		collection: "account", resource: "Account",
		base: map[string]any{
			"name": "unset-account", "x_password": "probe-secret", "tunnel_type": 13, "tunnel_medium_type": 6,
		},
		cases: []unsetCase{
			unsetValue("networkconf_id", network),
			unsetValue("tunnel_config_type", "vpn"),
			unsetValue("vlan", 100),
		},
	}}
}

func unsetDHCPOptions(context.Context, *testing.T, *livetest.Session, string) []unsetObject {
	return []unsetObject{{
		collection: "dhcpoption", resource: "DHCPOption",
		base:  map[string]any{"name": "unset-opt", "code": 60, "type": "text", "signed": true},
		cases: []unsetCase{unsetValue("width", 16)},
	}}
}

func unsetDpiApps(context.Context, *testing.T, *livetest.Session, string) []unsetObject {
	apps, cats := map[string]any{"apps": []any{65536}}, map[string]any{"cats": []any{4}}
	return []unsetObject{{
		collection: "dpiapp", resource: "DpiApp",
		base: map[string]any{"name": "unset-dpiapp", "enabled": true},
		cases: []unsetCase{
			unsetWith("apps", merged(apps, cats)),
			unsetWith("cats", merged(cats, apps)),
			unsetWith("qos_rate_max_down", merged(apps, map[string]any{"qos_rate_max_down": 1000})),
			unsetWith("qos_rate_max_up", merged(apps, map[string]any{"qos_rate_max_up": 500})),
		},
	}}
}

func unsetDpiGroups(ctx context.Context, t *testing.T, s *livetest.Session, site string) []unsetObject {
	obj := unsetObject{
		collection: "dpigroup", resource: "DpiGroup",
		base: map[string]any{"name": "unset-dpigroup", "enabled": true},
	}
	body, status, err := s.PostJSON(ctx, "/api/s/"+site+"/rest/dpiapp",
		map[string]any{"name": "unset-group-app", "apps": []any{65536}})
	app := objectID(firstData(t, body))
	if err != nil || status != 200 || app == "" {
		// A release without DPI apps has no groups either; the write
		// contract says which, and the case fails if it does not.
		t.Logf("no DPI app to put in a group (HTTP %d, %s)", status, v1ErrCode(body))
	}
	obj.cases = []unsetCase{unsetValue("dpiapp_ids", []any{app})}
	return []unsetObject{obj}
}

func unsetDynamicDNS(context.Context, *testing.T, *livetest.Session, string) []unsetObject {
	login := map[string]any{"login": "probe-login"}
	password := map[string]any{"x_password": "probe-secret"}
	return []unsetObject{{
		collection: "dynamicdns", resource: "DynamicDNS", //nolint:misspell // the collection's name
		base: map[string]any{"interface": "wan", "service": "dyndns", "host_name": "unset.dyndns.org"},
		cases: []unsetCase{
			unsetWith("login", merged(login, password)),
			unsetWith("x_password", merged(password, login)),
			unsetWith("server", merged(login, password, map[string]any{"server": "members.dyndns.org"})),
		},
	}}
}

func unsetFirewallRules(ctx context.Context, t *testing.T, s *livetest.Session, site string) []unsetObject {
	group := func(name, kind string, member string) string {
		return unsetSeed(ctx, t, s, site, "firewallgroup",
			map[string]any{"name": name, "group_type": kind, "group_members": []string{member}})
	}
	address := group("unset-addresses", "address-group", "192.0.2.0/24")
	network := defaultLANNetworkID(ctx, t, s, site)
	rule := func(ruleset string, index int) map[string]any {
		return map[string]any{
			"name": "unset-rule", "ruleset": ruleset, "rule_index": index, "action": "accept", "enabled": true,
			"setting_preference": "manual",
		}
	}
	tcp := map[string]any{"protocol": "tcp"}
	tcp6 := map[string]any{"protocol": "tcp", "protocol_v6": "tcp"}
	return []unsetObject{
		{
			branch: "ipv4", collection: "firewallrule", resource: "FirewallRule",
			base: rule("LAN_IN", 2010),
			cases: []unsetCase{
				unsetValue("src_address", "192.0.2.0/24"),
				unsetValue("dst_address", "203.0.113.0/24"),
				unsetWith("src_port", merged(tcp, map[string]any{"src_port": "8080"})),
				unsetWith("dst_port", merged(tcp, map[string]any{"dst_port": "8443"})),
				unsetValue("src_mac_address", "00:11:22:33:44:55"),
				unsetValue("src_firewallgroup_ids", []any{address}),
				unsetValue("dst_firewallgroup_ids", []any{address}),
				unsetWith("src_networkconf_id", map[string]any{"src_networkconf_id": network, "src_networkconf_type": "NETv4"}),
				unsetWith("dst_networkconf_id", map[string]any{"dst_networkconf_id": network, "dst_networkconf_type": "NETv4"}),
				unsetValue("ipsec", "match-ipsec"),
				unsetValue("protocol", "udp"),
				unsetWith("icmp_typename", map[string]any{"protocol": "icmp", "icmp_typename": "echo-request"}),
			},
		},
		{
			branch: "ipv6", collection: "firewallrule", resource: "FirewallRule",
			base: rule("LANv6_IN", 2020),
			cases: []unsetCase{
				unsetValue("src_address_ipv6", "2001:db8:1::/64"),
				unsetValue("dst_address_ipv6", "2001:db8:2::/64"),
				unsetValue("protocol_v6", "udp"),
				unsetWith("icmpv6_typename", map[string]any{"protocol_v6": "icmpv6", "icmpv6_typename": "echo-request"}),
				unsetWith("src_port", merged(tcp6, map[string]any{"src_port": "8080"})),
				unsetWith("dst_port", merged(tcp6, map[string]any{"dst_port": "8443"})),
			},
		},
	}
}

func unsetHotspotOps(context.Context, *testing.T, *livetest.Session, string) []unsetObject {
	return []unsetObject{{
		collection: "hotspotop", resource: "HotspotOp",
		base:  map[string]any{"name": "unset-operator", "x_password": "probe-secret-1"},
		cases: []unsetCase{unsetValue("note", "unset probe")},
	}}
}

func unsetHotspotPackages(context.Context, *testing.T, *livetest.Session, string) []unsetObject {
	limit := func(key string, v int) unsetCase {
		return unsetWith(key, map[string]any{key: v, "limit_overwrite": true})
	}
	paid := func(key string, v any) unsetCase {
		return unsetCase{path: key, with: map[string]any{key: v}, needs: "a payment gateway"}
	}
	return []unsetObject{
		{
			branch: "trial", collection: "hotspotpackage", resource: "HotspotPackage",
			base: map[string]any{"name": "unset-trial", "trial_duration_minutes": 60},
			cases: []unsetCase{
				unsetValue("trial_reset", 24), unsetValue("index", 90),
				limit("limit_down", 2048), limit("limit_up", 1024), limit("limit_quota", 500),
			},
		},
		{
			branch: "paid", collection: "hotspotpackage", resource: "HotspotPackage",
			base: map[string]any{"name": "unset-paid", "amount": 5, "currency": "USD", "hours": 24},
			cases: []unsetCase{
				paid("amount", 7), paid("currency", "EUR"), paid("hours", 48), paid("charged_as", "hour"),
			},
		},
	}
}

func unsetNetworks(ctx context.Context, t *testing.T, s *livetest.Session, site string) []unsetObject {
	setSiteRadiusEnabled(ctx, t, s, site, true)
	radius := builtinRadiusProfileID(ctx, t, s, site)

	lan := map[string]any{
		"name": "unset-lan", "purpose": PurposeCorporate, "enabled": true, "networkgroup": "LAN",
		"setting_preference": "manual", "vlan_enabled": true, "vlan": 610, "ip_subnet": "10.61.0.1/24",
		"dhcpd_enabled": true, "dhcpd_start": "10.61.0.6", "dhcpd_stop": "10.61.0.254",
	}
	// numbered takes key n of a run after seeding the ones before it.
	numbered := func(prefix string, values []string, flag map[string]any) []unsetCase {
		var cases []unsetCase
		seed := merged(flag)
		for i, v := range values {
			key := fmt.Sprintf("%s%d", prefix, i+1)
			seed = merged(seed, map[string]any{key: v})
			cases = append(cases, unsetWith(key, seed))
		}
		return cases
	}
	v4 := []string{"10.61.0.11", "10.61.0.12", "10.61.0.13", "10.61.0.14"}
	v6 := map[string]any{
		"ipv6_interface_type": "static", "ipv6_subnet": "fd00:61::1/64", "ipv6_setting_preference": "manual",
		"dhcpdv6_enabled": true, "dhcpdv6_dns_auto": false, "dhcpdv6_start": "::2", "dhcpdv6_stop": "::7d1",
	}
	on := func(flag, key string, v any) unsetCase { return unsetWith(key, map[string]any{flag: true, key: v}) }

	nat := func(path, mode string, element map[string]any) unsetCase {
		return unsetCase{path: "nat_outbound_ip_addresses" + path, needs: "a gateway with a WAN", with: map[string]any{
			"nat_outbound_ip_addresses": []any{merged(element, map[string]any{"mode": mode, "wan_network_group": "WAN"})},
		}}
	}
	address := map[string]any{"ip_address": "203.0.113.10"}

	lanCases := slices.Concat(
		[]unsetCase{
			nat("", "ip_address", address),
			nat(".ip_address", "ip_address", address),
			nat(".mode", "ip_address", address),
			nat(".wan_network_group", "ip_address", address),
			nat(".ip_address_pool", "ip_address_pool", map[string]any{"ip_address_pool": []any{"203.0.113.10"}}),
			unsetValue("ip_subnet", "10.61.0.1/24"),
			unsetValue("vlan", 610),
			unsetValue("vlan_enabled", true),
			unsetWith("dhcp_relay_servers", map[string]any{
				"dhcpd_enabled": false, "dhcp_relay_enabled": true, "dhcp_relay_servers": []any{"10.61.0.5"},
			}),
			unsetValue("dhcpd_tftp_server", "10.61.0.9"),
			unsetValue("dhcpd_unifi_controller", "10.61.0.8"),
			unsetValue("dhcpd_wpad_url", "http://example.com/wpad.dat"),
			on("dhcpd_wins_enabled", "dhcpd_wins_1", "10.61.0.21"),
			unsetWith("dhcpd_wins_2", map[string]any{
				"dhcpd_wins_enabled": true, "dhcpd_wins_1": "10.61.0.21", "dhcpd_wins_2": "10.61.0.22",
			}),
			unsetWith("dhcpd_wins_enabled", map[string]any{"dhcpd_wins_enabled": true, "dhcpd_wins_1": "10.61.0.21"}),
			unsetWith("dhcpdv6_leasetime", merged(v6, map[string]any{"dhcpdv6_leasetime": 3600})),
			{
				path: "ipv6_pd_interface", needs: "a gateway with a delegating WAN",
				with: map[string]any{
					"ipv6_interface_type": "pd", "ipv6_pd_interface": "wan", "ipv6_pd_start": "::2", "ipv6_pd_stop": "::7d1",
				},
			},
		},
		numbered("dhcpd_ip_", v4[:3], map[string]any{"dhcpguard_enabled": true}),
		numbered("dhcpd_dns_", v4, map[string]any{"dhcpd_dns_enabled": true}),
		numbered("dhcpd_ntp_", v4[:2], map[string]any{"dhcpd_ntp_enabled": true}),
		numbered("dhcpdv6_dns_", []string{"2001:db8::1", "2001:db8::2", "2001:db8::3", "2001:db8::4"}, v6),
	)

	wan := map[string]any{
		"name": "unset-wan", "purpose": PurposeWAN, "enabled": true, "wan_networkgroup": "WAN2",
		"wan_type": "static", "wan_ip": "203.0.113.10", "wan_netmask": "255.255.255.0",
		"wan_gateway": "203.0.113.1", "wan_type_v6": "disabled", "wan_dns_preference": "manual",
		"wan_dns1": "203.0.113.53", "wan_load_balance_type": "failover-only", "wan_failover_priority": 2,
	}
	ipv6 := map[string]any{"wan_type_v6": "dhcpv6", "wan_ipv6_dns_preference": "manual"}
	option := func(number int) []any { return []any{map[string]any{"optionNumber": number, "value": "probe"}} }
	wanCases := []unsetCase{
		unsetValue("wan_dns1", "203.0.113.54"),
		unsetWith("wan_dns2", map[string]any{"wan_dns2": "203.0.113.55"}),
		unsetWith("wan_ipv6_dns1", merged(ipv6, map[string]any{"wan_ipv6_dns1": "2001:db8::53"})),
		unsetWith("wan_ipv6_dns2", merged(ipv6, map[string]any{
			"wan_ipv6_dns1": "2001:db8::53", "wan_ipv6_dns2": "2001:db8::54",
		})),
		unsetValue("wan_ip_aliases", []any{"203.0.113.11/24"}),
		unsetWith("wan_dhcp_options", map[string]any{"wan_type": "dhcp", "wan_dhcp_options": option(60)}),
		unsetWith("wan_dhcpv6_options", merged(ipv6, map[string]any{"wan_dhcpv6_options": option(15)})),
		on("wan_smartq_enabled", "wan_smartq_down_rate", 100000),
		on("wan_smartq_enabled", "wan_smartq_up_rate", 10000),
		{path: "upnp_wan_interface", needs: "a gateway", with: map[string]any{
			"upnp_enabled": true, "upnp_wan_interface": "WAN2",
		}},
	}

	siteVPN := map[string]any{
		"name": "unset-ipsec", "purpose": PurposeSiteVPN, "enabled": true, "vpn_type": "ipsec-vpn",
		"ipsec_interface": "wan", "ipsec_peer_ip": "203.0.113.9", "ipsec_key_exchange": "ikev2",
		"remote_vpn_subnets": []any{"192.0.2.0/24"},
	}

	peerKey := "yAnz5TF+lXXJte14tji3zlMNq+hd2rYUIgJBgB3fBmk="
	privateKey := randomWireGuardKey(t)
	client := map[string]any{
		"name": "unset-wg-client", "purpose": PurposeVPNClient, "enabled": true, "vpn_type": "wireguard-client",
		"wireguard_client_mode": "manual", "ip_subnet": "10.198.0.1/24", "vpn_client_pull_dns": false,
		"wireguard_client_peer_ip": "203.0.113.20", "wireguard_client_peer_port": 51820,
		"wireguard_client_peer_public_key": peerKey, "x_wireguard_private_key": privateKey,
		"dhcpd_dns_enabled": true, "dhcpd_dns_1": "1.1.1.1",
	}
	var clientCases []unsetCase
	for _, key := range []string{
		"wireguard_client_mode", "wireguard_client_peer_ip", "wireguard_client_peer_port",
		"wireguard_client_peer_public_key", "x_wireguard_private_key", "dhcpd_dns_1",
	} {
		clientCases = append(clientCases, unsetValue(key, client[key]))
	}
	clientCases = append(clientCases,
		unsetWith("dhcpd_dns_2", map[string]any{"dhcpd_dns_2": "1.0.0.1"}),
		unsetWith("wireguard_client_preshared_key", map[string]any{
			"wireguard_client_preshared_key_enabled": true, "wireguard_client_preshared_key": randomWireGuardKey(t),
		}),
	)

	config := "[Interface]\nPrivateKey = " + privateKey + "\nAddress = 10.198.1.2/32\n\n" +
		"[Peer]\nPublicKey = " + peerKey + "\nEndpoint = 203.0.113.21:51820\nAllowedIPs = 0.0.0.0/0\n"
	file := map[string]any{
		"name": "unset-wg-file", "purpose": PurposeVPNClient, "enabled": true, "vpn_type": "wireguard-client",
		"wireguard_client_mode": "file", "wireguard_client_configuration_file": config,
		"wireguard_client_configuration_filename": "probe.conf",
	}
	var fileCases []unsetCase
	for _, key := range []string{"wireguard_client_configuration_file", "wireguard_client_configuration_filename"} {
		fileCases = append(fileCases, unsetCase{path: key, with: file, needs: "an upload instead of a write"})
	}

	server := map[string]any{
		"name": "unset-openvpn", "purpose": PurposeUserVPN, "enabled": true, "vpn_type": "openvpn-server",
		"openvpn_mode": "server", "openvpn_encryption_cipher": "AES_256_CBC", "ip_subnet": "10.199.0.1/24",
		"local_port": 1195, "radiusprofile_id": radius,
	}
	serverCases := slices.Concat(
		[]unsetCase{unsetValue("radiusprofile_id", radius)},
		numbered("dhcpd_dns_", v4, map[string]any{"dhcpd_dns_enabled": true}),
	)

	net := func(branch string, base map[string]any, cases []unsetCase) unsetObject {
		return unsetObject{branch: branch, collection: "networkconf", resource: "Network", base: base, cases: cases}
	}
	return []unsetObject{
		net("corporate", lan, lanCases),
		net("wan", wan, wanCases),
		net("site-vpn", siteVPN, []unsetCase{unsetValue("x_ipsec_pre_shared_key", "s3cret-psk")}),
		net("vpn-client", client, clientCases),
		net("vpn-client-file", file, fileCases),
		net("vpn-server", server, serverCases),
	}
}

func unsetPortProfiles(ctx context.Context, t *testing.T, s *livetest.Session, site string) []unsetObject {
	network := clearingProbeAltNetwork(ctx, t, s, site)
	storm := func(kind, traffic string, v int) unsetCase {
		suffix := map[string]string{"level": "_level", "rate": "_rate"}[kind]
		key := "stormctrl_" + traffic + suffix
		return unsetWith(key, map[string]any{
			"stormctrl_type": kind, "stormctrl_" + traffic + "_enabled": true, key: v,
		})
	}
	cases := []unsetCase{
		unsetWith("egress_rate_limit_kbps", map[string]any{
			"egress_rate_limit_kbps_enabled": true, "egress_rate_limit_kbps": 1000,
		}),
		unsetWith("lldpmed_notify_enabled", map[string]any{"lldpmed_enabled": true, "lldpmed_notify_enabled": true}),
		{path: "multicast_router_networkconf_ids", needs: "a switch that routes multicast", with: map[string]any{
			"forward": "customize", "multicast_router_networkconf_ids": []any{network},
		}},
		unsetValue("name", "unset-port"),
		unsetValue("poe_mode", "off"),
		unsetWith("port_security_mac_address", map[string]any{
			"port_security_enabled": true, "port_security_mac_address": []any{"00:11:22:33:44:55"},
		}),
		unsetWith("speed", map[string]any{"autoneg": false, "full_duplex": true, "speed": 100}),
		unsetValue("stormctrl_type", "rate"),
		unsetWith("voice_networkconf_id", map[string]any{"forward": "customize", "voice_networkconf_id": network}),
	}
	for i, v := range []int{10, 20, 30, 40} {
		cases = append(cases, unsetValue(fmt.Sprintf("priority_queue%d_level", i+1), v))
	}
	for _, traffic := range []string{"bcast", "mcast", "ucast"} {
		cases = append(cases, storm("level", traffic, 50), storm("rate", traffic, 500))
	}
	return []unsetObject{{
		collection: "portconf", resource: "PortProfile",
		base:  map[string]any{"name": "unset-port", "setting_preference": "manual"},
		cases: cases,
	}}
}

func unsetPortForwards(ctx context.Context, t *testing.T, s *livetest.Session, site string) []unsetObject {
	group := unsetSeed(ctx, t, s, site, "firewallgroup", map[string]any{
		"name": "unset-forward-src", "group_type": "address-group", "group_members": []string{"192.0.2.0/24"},
	})
	destinations := []any{map[string]any{"destination_ip": "203.0.113.5", "interface": "wan2"}}
	list := map[string]any{"pfwd_interface": "both", "destination_ips": destinations}
	return []unsetObject{{
		collection: "portforward", resource: "PortForward",
		base: map[string]any{
			"name": "unset-forward", "enabled": true, "dst_port": "7001", "fwd": "192.168.1.51", "fwd_port": "81",
			"proto": "tcp", "src": "any",
		},
		cases: []unsetCase{
			unsetValue("name", "unset-forward"),
			unsetValue("fwd", "192.168.1.51"),
			unsetValue("fwd_port", "81"),
			unsetValue("pfwd_interface", "both"),
			unsetValue("destination_ip", "203.0.113.5"),
			unsetValue("dst_port", "7001"),
			unsetWith("destination_ips", list),
			unsetWith("destination_ips.destination_ip", list),
			unsetWith("destination_ips.interface", list),
			unsetWith("src_firewall_group_id", map[string]any{
				"src_limiting_enabled": true, "src_limiting_type": "firewall_group", "src_firewall_group_id": group,
			}),
		},
	}}
}

func unsetRADIUSProfiles(context.Context, *testing.T, *livetest.Session, string) []unsetObject {
	server := func(ip string, port int) []any {
		return []any{map[string]any{"ip": ip, "x_secret": "probe-secret", "port": port}}
	}
	auth, acct := server("192.0.2.10", 1812), server("192.0.2.11", 1813)
	return []unsetObject{{
		collection: "radiusprofile", resource: "RADIUSProfile",
		base: map[string]any{"name": "unset-radius"},
		cases: []unsetCase{
			unsetWith("auth_servers.ip", map[string]any{"auth_servers": auth}),
			unsetWith("acct_servers.ip", map[string]any{"auth_servers": auth, "acct_servers": acct}),
		},
	}}
}

func unsetRoutes(context.Context, *testing.T, *livetest.Session, string) []unsetObject {
	nexthop := map[string]any{"static-route_type": "nexthop-route", "static-route_nexthop": "192.0.2.1"}
	return []unsetObject{{
		collection: "routing", resource: "Routing",
		base: map[string]any{
			"name": "unset-route", "enabled": true, "type": "static-route", "static-route_network": "203.0.113.0/24",
		},
		cases: []unsetCase{
			unsetWith("static-route_nexthop", nexthop),
			unsetWith("static-route_interface", map[string]any{
				"static-route_type": "interface-route", "static-route_interface": "WAN1",
			}),
			{path: "gateway_device", needs: "an adopted switch or gateway", with: merged(nexthop, map[string]any{
				"gateway_type": "switch", "gateway_device": "02:00:00:aa:bb:cc",
			})},
		},
	}}
}

func unsetWLANs(ctx context.Context, t *testing.T, s *livetest.Session, site string) []unsetObject {
	network := defaultLANNetworkID(ctx, t, s, site)
	base := map[string]any{
		"name": "unset-wlan", "enabled": true, "security": "wpapsk", "wpa_mode": "wpa2", "wpa_enc": "ccmp",
		"x_passphrase": "probe-passphrase", "usergroup_id": firstObjectID(ctx, t, s, site, "usergroup"),
		"ap_group_ids": []any{requiredAPGroupID(ctx, t, s, site)},
	}
	ppsk := map[string]any{
		"private_preshared_keys_enabled": true,
		"private_preshared_keys": []any{
			map[string]any{"networkconf_id": network, "password": "probe-private-key"},
		},
	}
	return []unsetObject{{
		collection: "wlanconf", resource: "WLAN", base: base,
		cases: []unsetCase{
			unsetWith("mac_filter_list", map[string]any{
				"mac_filter_enabled": true, "mac_filter_policy": "allow",
				"mac_filter_list": []any{"00:11:22:33:44:55"},
			}),
			unsetValue("x_passphrase", "probe-passphrase"),
			unsetWith("private_preshared_keys", ppsk),
			unsetWith("schedule_with_duration.name", map[string]any{
				"schedule_enabled": true,
				"schedule_with_duration": []any{map[string]any{
					"name": "probe", "start_days_of_week": []any{"mon"},
					"start_hour": 9, "start_minute": 0, "duration_minutes": 60,
				}},
			}),
			{path: "vlan", needs: "a release before networkconf_id replaced it", with: map[string]any{"vlan_enabled": true, "vlan": 42}},
		},
	}}
}

func unsetMgmt(context.Context, *testing.T, *livetest.Session, string) []unsetObject {
	return []unsetObject{{
		collection: "mgmt", resource: "SettingMgmt", singleton: "mgmt",
		base:  map[string]any{"key": "mgmt", "x_ssh_enabled": true, "x_ssh_username": "probe"},
		cases: []unsetCase{unsetValue("x_ssh_password", "probe-password-1")},
	}}
}
