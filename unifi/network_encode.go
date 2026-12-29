package unifi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/netip"
	"reflect"
	"slices"
	"strings"
	"sync"
)

const (
	PurposeCorporate = "corporate"
	PurposeGuest     = "guest"
	PurposeVLANOnly  = "vlan-only"
	PurposeWAN       = "wan"
	PurposeSiteVPN   = "site-vpn"
	PurposeVPNClient = "vpn-client"
	PurposeUserVPN   = "remote-user-vpn"
)

// WANNetworkGroupDefault is the wan_networkgroup value that identifies a
// site's single default (primary) WAN network, as opposed to a secondary
// uplink in "WAN2".."WAN9" or the cellular failover slot "WAN_LTE_FAILOVER"
// (wan_networkgroup's own pattern: WAN[2-9]?|WAN_LTE_FAILOVER).
//
// This is not a naming convention a caller could pick differently -- it is
// the controller's own bookkeeping. Measured on 10.6.101: a WAN network
// created with wan_networkgroup omitted from the request comes back with
// wan_networkgroup and attr_hidden_id both stored as "WAN", and a second WAN
// create that explicitly names wan_networkgroup "WAN" is then refused
// (api.err.WanConfigurationForNetworkGroupAlreadyExists) -- the omitted key
// and the literal string collide, so the server treats them as the same
// slot. See TestIntegrationDefaultWANNetworkIdentity.
const WANNetworkGroupDefault = "WAN"

// MarshalJSON writes only the fields relevant to the network's Purpose.
//
// Which fields a purpose sends is the per-purpose lists in
// overrides/fields.toml: hand-kept data, because the controller's own
// definitions carry no per-purpose applicability, so every entry is a
// measurement by usage or by probe. HOW a listed field is sent is not
// hand-kept: the emission rule is derived from the generated struct's own
// declaration (type and omitempty), plus the measured exception tables and
// the per-purpose derivations below. A field added by regeneration therefore
// needs exactly one decision -- which purposes send it -- and its wire
// behaviour follows the schema.
func (n *Network) MarshalJSON() ([]byte, error) {
	purpose := value(n.Purpose)
	fields := networkPurposeFields[purpose]
	if fields == nil {
		if purpose != "" {
			// A non-empty value naming no known purpose is a caller (or a
			// generator) error, not something measured: falling back here
			// too would silently encode a typo'd "wan " as if it were a
			// corporate network, which is worse than refusing it. Only the
			// empty Purpose is measured behaviour -- see
			// networkFallbackFields -- so that is the only value this
			// bypasses the error for.
			return nil, fmt.Errorf("unknown network purpose: %s", purpose)
		}
		fields = networkFallbackFields
	}
	overrides := n.networkPurposeOverrides()
	byWire := networkFieldByWire()
	v := reflect.ValueOf(n).Elem()

	var buf bytes.Buffer
	buf.WriteByte('{')
	for _, wire := range fields {
		var value any
		var emit bool
		if override, ok := overrides[wire]; ok {
			value, emit = override()
		} else {
			field, ok := byWire[wire]
			if !ok {
				return nil, fmt.Errorf("network purpose %s lists field %q, which is not on the generated Network struct", purpose, wire)
			}
			value, emit = networkFieldValue(wire, v.FieldByIndex(field.index), field.omitEmpty)
		}
		if !emit {
			continue
		}
		raw, err := json.Marshal(value)
		if err != nil {
			return nil, fmt.Errorf("marshal network field %s: %w", wire, err)
		}
		if buf.Len() > 1 {
			buf.WriteByte(',')
		}
		buf.WriteByte('"')
		buf.WriteString(wire)
		buf.WriteString(`":`)
		buf.Write(raw)
	}
	buf.WriteByte('}')
	return buf.Bytes(), nil
}

// networkFallbackFields is what MarshalJSON sends for a Network whose
// Purpose is unset. Measured on 10.6.101: a create that names no "purpose" key
// at all answers 200, and both the create response and a subsequent GET
// come back with no "purpose" key either -- there is nothing to dispatch on,
// and by the time this runs the decoded Network has already lost whatever
// the controller's own internal state for that object is. Erroring here, as
// this used to do unconditionally, means the SDK can read such a network and
// never write it back: GetNetwork succeeds and CreateNetwork's own return
// value cannot round-trip through UpdateNetwork.
//
// This does not extend to some OTHER value naming no known purpose: that is
// a typo or a controller generation ahead of this package, not a measured
// shape, and MarshalJSON still refuses it.
//
// The corporate list, minus "purpose" itself, is the least-lossy fallback
// the measurement supports: corporate is the superset every simple purpose's
// list is built from, its per-purpose overrides key off n.Purpose and so
// never fire for a value that matches none of them (no invented DHCP range,
// no derived vlan_enabled), and "purpose" is dropped rather than sent as ""
// because omitting it is the one shape actually observed on the wire --
// sending an explicit empty purpose was never measured to do anything a
// caller would want. Writing this fallback shape back onto the exact object
// it was measured against was PUT and re-GET clean: every field the object
// held survived, and no new field appeared.
//
// This is a landing pad for an object the SDK cannot otherwise name, not a
// purpose of its own: NetworkEncodedFields already documented this same
// corporate fallback for computing a mask's legal field names, so a masked
// write against such a network now agrees with what a full write sends.
var networkFallbackFields = withoutNetworkFields(networkPurposeFields[PurposeCorporate], "purpose")

// withoutNetworkFields returns fields with the named entries removed,
// preserving order.
func withoutNetworkFields(fields []string, drop ...string) []string {
	out := make([]string, 0, len(fields))
	for _, f := range fields {
		if !slices.Contains(drop, f) {
			out = append(out, f)
		}
	}
	return out
}

// networkPurposeOverrides returns the fields whose value this purpose
// derives instead of copying from the struct. Everything here is behaviour
// with a measurement behind it; enumeration stays in the field lists.
func (n *Network) networkPurposeOverrides() map[string]func() (any, bool) {
	switch value(n.Purpose) {
	case PurposeCorporate, PurposeGuest:
		// Derive DHCP range defaults from ip_subnet only for a create,
		// which is the only write without an _id yet. The controller
		// rejects a corporate create without a range, so inventing one
		// there is load-bearing. On an update the same derivation put a
		// range the caller never set and the controller never stored on
		// the wire -- under a masked update it replaced the caller's value
		// for a named dhcpd_start/stop, and a masked write must carry
		// exactly what the mask names.
		var defaultStart, defaultEnd string
		if n.ID == "" && n.IPSubnet != nil {
			var err error
			defaultStart, defaultEnd, err = dhcpRange(*n.IPSubnet)
			if err != nil {
				log.Default().Printf("error calculating DHCP range: %s", err)
			}
		}
		rangeBound := func(caller *string, derived string) func() (any, bool) {
			return func() (any, bool) {
				value := derived
				if caller != nil && *caller != "" {
					value = *caller
				}
				return value, value != ""
			}
		}
		return map[string]func() (any, bool){
			"dhcpd_start": rangeBound(n.DHCPDStart, defaultStart),
			"dhcpd_stop":  rangeBound(n.DHCPDStop, defaultEnd),
			// A network stored without the key has access, so an update must
			// not turn the missing value into false.
			"internet_access_enabled": func() (any, bool) {
				return value(n.InternetAccessEnabled), n.InternetAccessEnabled != nil || n.ID == ""
			},
		}
	case PurposeVLANOnly:
		return map[string]func() (any, bool){
			// A VLAN id with vlan_enabled false is not a usable config: the
			// controller ignores the id, falls back to VLAN 1, and rejects
			// the create with api.err.VlanUsed naming the Default network --
			// measured on 10.4.57. Turning the flag on with the id is what
			// the caller meant.
			"vlan_enabled": func() (any, bool) {
				return value(n.VLANEnabled) || (n.VLAN != nil && *n.VLAN > 0), true
			},
			// Measured on 10.4.57: a corporate or guest network created
			// without networkgroup comes back with "LAN" anyway, so the
			// default was dropped there. A vlan-only network created
			// without it comes back with no networkgroup at all, so
			// dropping it here would change what is stored rather than
			// restate it.
			"networkgroup": func() (any, bool) {
				if n.NetworkGroup != nil && *n.NetworkGroup != "" {
					return *n.NetworkGroup, true
				}
				return "LAN", true
			},
		}
	case PurposeWAN:
		return map[string]func() (any, bool){
			// ipv6_enabled is derived from wan_type_v6, so both have to
			// read the same value: an empty wan_type_v6 is dropped as
			// unset, and must not leave ipv6_enabled asserting IPv6 off a
			// field that was not sent.
			"ipv6_enabled": func() (any, bool) {
				v6 := n.WANTypeV6
				return v6 != nil && *v6 != "" && *v6 != "disabled", true
			},
		}
	}
	return nil
}

type networkWireField struct {
	index     []int
	omitEmpty bool
}

// networkFieldByWire indexes the generated Network struct by wire name,
// once. The json tag carries each field's own emission contract, which is
// what networkFieldValue applies.
var networkFieldByWire = sync.OnceValue(func() map[string]networkWireField {
	typ := reflect.TypeFor[Network]()
	out := make(map[string]networkWireField, typ.NumField())
	for i := range typ.NumField() {
		field := typ.Field(i)
		if field.PkgPath != "" { // unexported
			continue
		}
		name, opts, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name == "" || name == "-" {
			continue
		}
		out[name] = networkWireField{
			index:     field.Index,
			omitEmpty: strings.Contains(opts, "omitempty"),
		}
	}
	return out
})

// networkFieldValue applies the generated declaration's emission rule to one
// field, with the measured exceptions layered on:
//
//   - networkEmptyStringOmitted drops the empty for two unconditional
//     strings still awaiting measurement;
//   - an unset pointer without omitempty goes out as its zero value;
//   - an optional *string that is empty is absent, because several fields
//     reject "" outright (measured by TestIntegrationClearingSemantics) --
//     except the networkClearableSlots, where "" is the only way to clear.
//     Omitting the key does NOT clear it: the same probe measures this PUT
//     as a merge, so a caller emptying a field outside that list gets a 200
//     and no change;
//   - networkAlwaysArrays sends [] where the controller demands an array.
//
// Everything else is exactly what marshalling the generated struct would do.
func networkFieldValue(wire string, fv reflect.Value, omitEmpty bool) (any, bool) {
	switch fv.Kind() {
	case reflect.Pointer:
		if fv.IsNil() {
			return reflect.Zero(fv.Type().Elem()).Interface(), !omitEmpty && !networkEmptyStringOmitted[wire]
		}
		if s, ok := fv.Interface().(*string); ok && *s == "" &&
			(omitEmpty && !networkClearableSlots[wire] || networkEmptyStringOmitted[wire]) {
			return nil, false
		}
		return fv.Interface(), true
	case reflect.String:
		s := fv.String()
		if s == "" && (omitEmpty || networkEmptyStringOmitted[wire]) {
			return nil, false
		}
		return s, true
	case reflect.Bool:
		b := fv.Bool()
		return b, b || !omitEmpty
	case reflect.Slice:
		if networkAlwaysArrays[wire] {
			if fv.Len() == 0 {
				return reflect.MakeSlice(fv.Type(), 0, 0).Interface(), true
			}
			return fv.Interface(), true
		}
		return fv.Interface(), fv.Len() > 0 || !omitEmpty
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		i := fv.Int()
		return i, i != 0 || !omitEmpty
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		u := fv.Uint()
		return u, u != 0 || !omitEmpty
	case reflect.Float32, reflect.Float64:
		f := fv.Float()
		return f, f != 0 || !omitEmpty
	default:
		return fv.Interface(), true
	}
}

// dhcpRange derives the controller's default DHCP range for a subnet.
func dhcpRange(cidr string) (start, end string, err error) {
	prefix, err := netip.ParsePrefix(cidr)
	if err != nil {
		return "", "", err
	}

	// Only support IPv4
	if !prefix.Addr().Is4() {
		return "", "", fmt.Errorf("only IPv4 supported")
	}

	networkAddr := prefix.Masked().Addr()
	bits := prefix.Bits()

	// Calculate the number of host addresses
	hostBits := 32 - bits
	numHosts := uint32(1) << hostBits

	// UniFi's rules based on subnet size:
	// /30 or smaller (4 or fewer IPs): No DHCP (too small)
	// /29 (8 IPs): Start at +2, End at -2 (gives 4 usable IPs)
	// /28 to /24: Start at +6, End at -1 (broadcast)
	// /23 and larger: Start at +6, End at -1

	if bits >= 30 {
		return "", "", fmt.Errorf("subnet too small for DHCP (/%d)", bits)
	}

	// Convert network address to uint32 for arithmetic
	ip4 := networkAddr.As4()
	baseIP := uint32(ip4[0])<<24 | uint32(ip4[1])<<16 | uint32(ip4[2])<<8 | uint32(ip4[3])

	var startOffset, endOffset uint32

	if bits == 29 {
		// /29: 8 IPs total
		// Network: .0, Gateway: .1, DHCP: .2-.5, Reserved: .6, Broadcast: .7
		startOffset = 2
		endOffset = 2
	} else {
		// /28 and larger
		// Network: .0, Gateway: .1, Reserved: .2-.5, DHCP: .6 to (broadcast-1)
		startOffset = 6
		endOffset = 1
	}

	startIP := baseIP + startOffset
	endIP := baseIP + numHosts - 1 - endOffset

	// Convert back to netip.Addr
	start = netip.AddrFrom4([4]byte{
		byte(startIP >> 24),
		byte(startIP >> 16),
		byte(startIP >> 8),
		byte(startIP),
	}).String()

	end = netip.AddrFrom4([4]byte{
		byte(endIP >> 24),
		byte(endIP >> 16),
		byte(endIP >> 8),
		byte(endIP),
	}).String()

	return start, end, nil
}
