package unifi

import (
	"encoding/json"
	"reflect"
	"testing"
)

// What a purpose puts on the wire -- which keys, which values, sparse and
// dense -- is pinned byte-for-byte by the corpus golden
// (TestNetworkEncodeCorpus, testdata/network_encode_corpus.txt), and the
// value each key is sourced from is pinned by TestNetworkEncoderValueFlow.
// The tests here pin the rules the encoder applies on top of the generated
// declaration: the outputs the golden records would still be reproducible
// from different inputs, so each rule keeps a test that states its inputs
// and the measurement behind it.

var networkPurposes = []string{
	PurposeCorporate,
	PurposeGuest,
	PurposeVLANOnly,
	PurposeWAN,
	PurposeSiteVPN,
	PurposeVPNClient,
	PurposeUserVPN,
}

// encodeCreate is what CreateNetwork sends for n.
func encodeCreate(n *Network) ([]byte, error) {
	body, err := n.createBody()
	if err != nil {
		return nil, err
	}
	return json.Marshal(body)
}

func TestCreateNetworkNeedsAKnownPurpose(t *testing.T) {
	for _, n := range []*Network{{Enabled: true}, {Purpose: new("wan ")}} {
		if _, err := encodeCreate(n); err == nil {
			t.Errorf("purpose %q was encoded", value(n.Purpose))
		}
	}
}

// The controller rejects a corporate create without a DHCP range, so one is
// derived from ip_subnet unless the caller gives it.
func TestMarshalNetworkDHCPRange(t *testing.T) {
	for _, purpose := range []string{PurposeCorporate, PurposeGuest} {
		t.Run(purpose, func(t *testing.T) {
			got := marshalKeys(t, &Network{Purpose: new(purpose), IPSubnet: strPtr("192.168.1.0/24")})
			if got["dhcpd_start"] != "192.168.1.6" || got["dhcpd_stop"] != "192.168.1.254" {
				t.Errorf("create range = %v-%v, want the derived 192.168.1.6-192.168.1.254",
					got["dhcpd_start"], got["dhcpd_stop"])
			}
			got = marshalKeys(t, &Network{
				Purpose:    new(purpose),
				IPSubnet:   strPtr("192.168.1.0/24"),
				DHCPDStart: strPtr("192.168.1.100"),
				DHCPDStop:  strPtr("192.168.1.200"),
			})
			if got["dhcpd_start"] != "192.168.1.100" || got["dhcpd_stop"] != "192.168.1.200" {
				t.Errorf("explicit range came out as %v-%v, want the caller's 192.168.1.100-192.168.1.200",
					got["dhcpd_start"], got["dhcpd_stop"])
			}
		})
	}
}

// TestMarshalNetworkVLANEnabledInference pins the vlan-only inference: a
// VLAN id with the flag left off is turned on, because the controller
// otherwise ignores the id, falls back to VLAN 1 and rejects the create with
// api.err.VlanUsed naming the Default network (measured on 10.4.57). The
// inference belongs to vlan-only alone; every other purpose passes the flag
// through as the caller set it.
func TestMarshalNetworkVLANEnabledInference(t *testing.T) {
	vlan := int64(7)
	zero := int64(0)

	cases := []struct {
		name string
		n    *Network
		want bool
	}{
		{"vlan-only id without flag", &Network{Purpose: new(PurposeVLANOnly), VLAN: &vlan}, true},
		{"vlan-only id with flag", &Network{Purpose: new(PurposeVLANOnly), VLAN: &vlan, VLANEnabled: new(true)}, true},
		{"vlan-only no id", &Network{Purpose: new(PurposeVLANOnly)}, false},
		{"vlan-only id zero", &Network{Purpose: new(PurposeVLANOnly), VLAN: &zero}, false},
		{"corporate id without flag", &Network{Purpose: new(PurposeCorporate), VLAN: &vlan}, false},
	}
	for _, tc := range cases {
		if got := marshalKeys(t, tc.n)["vlan_enabled"]; got != tc.want {
			t.Errorf("%s: vlan_enabled = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// TestMarshalNetworkWANIPv6Enabled pins the synthetic ipv6_enabled a WAN
// network sends: derived from wan_type_v6, true only for a real value. The
// key exists nowhere on the generated struct, so nothing but this derivation
// decides it -- and an unset or empty wan_type_v6 must not leave
// ipv6_enabled asserting IPv6 off a field that was not sent.
func TestMarshalNetworkWANIPv6Enabled(t *testing.T) {
	cases := []struct {
		name string
		v6   *string
		want bool
	}{
		{"unset", nil, false},
		{"empty", strPtr(""), false},
		{"disabled", strPtr("disabled"), false},
		{"dhcpv6", strPtr("dhcpv6"), true},
	}
	for _, tc := range cases {
		got := marshalKeys(t, &Network{Purpose: new(PurposeWAN), WANTypeV6: tc.v6})["ipv6_enabled"]
		if got != tc.want {
			t.Errorf("wan_type_v6 %s: ipv6_enabled = %v, want %v", tc.name, got, tc.want)
		}
	}
}

// The controller wants an array for these even when the caller left the slice
// nil: a site-to-site create without remote_vpn_subnets is refused outright
// (measured on 10.6.101).
func TestNetworkAlwaysArraysReachTheWire(t *testing.T) {
	lan := []string{"dhcp_relay_servers", "ip_aliases", "ipv6_aliases", "nat_outbound_ip_addresses"}
	for purpose, wires := range map[string][]string{
		PurposeCorporate: lan,
		PurposeGuest:     lan,
		PurposeWAN:       {"wan_dhcp_options", "wan_ip_aliases"},
		PurposeSiteVPN:   {"remote_site_subnets", "remote_vpn_subnets"},
	} {
		emitted := marshalKeys(t, &Network{Purpose: new(purpose)})
		for _, wire := range wires {
			if v, ok := emitted[wire].([]any); !ok || len(v) != 0 {
				t.Errorf("%s: %s = %v for a nil slice, want []", purpose, wire, emitted[wire])
			}
		}
	}
}

// Helper function to create string pointers.
func strPtr(s string) *string {
	return &s
}

// populateNonZero gives every field in v a value its encoder will not drop,
// so that marshalling the result shows which keys the encoder is capable of
// writing rather than which ones this particular value happens to carry.
//
// depth bounds the walk: the generated types nest, and a self-referential
// shape would otherwise not terminate.
func populateNonZero(v reflect.Value, depth int) {
	if depth <= 0 || !v.CanSet() {
		return
	}

	switch v.Kind() {
	case reflect.String:
		v.SetString("x")
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(1)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		v.SetUint(1)
	case reflect.Float32, reflect.Float64:
		v.SetFloat(1)
	case reflect.Pointer:
		v.Set(reflect.New(v.Type().Elem()))
		populateNonZero(v.Elem(), depth-1)
	case reflect.Slice:
		elem := reflect.New(v.Type().Elem()).Elem()
		populateNonZero(elem, depth-1)
		v.Set(reflect.Append(reflect.MakeSlice(v.Type(), 0, 1), elem))
	case reflect.Map:
		m := reflect.MakeMap(v.Type())
		key := reflect.New(v.Type().Key()).Elem()
		populateNonZero(key, depth-1)
		val := reflect.New(v.Type().Elem()).Elem()
		populateNonZero(val, depth-1)
		m.SetMapIndex(key, val)
		v.Set(m)
	case reflect.Struct:
		for i := range v.NumField() {
			populateNonZero(v.Field(i), depth-1)
		}
	}
}
