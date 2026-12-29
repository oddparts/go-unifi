package unifi

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// networkPointers returns the wire names of Network's *T fields, with whether
// each has omitempty.
func networkPointers[T any]() map[string]bool {
	out := map[string]bool{}
	for f := range reflect.TypeFor[Network]().Fields() {
		if f.Type == reflect.TypeFor[*T]() {
			wire, opts, _ := strings.Cut(f.Tag.Get("json"), ",")
			out[wire] = opts == "omitempty"
		}
	}
	return out
}

// A false bool must reach the wire for every purpose that sends the field. A
// site-vpn create with IPSecPfs=false once emitted no ipsec_pfs at all, so PFS
// could be turned on and never off.
func TestPurposeEncodersDoNotDropFalseBools(t *testing.T) {
	bools := networkPointers[bool]()
	for _, purpose := range networkPurposes {
		t.Run(purpose, func(t *testing.T) {
			n := &Network{Purpose: new(purpose)}
			for _, v := range reflect.ValueOf(n).Elem().Fields() {
				if b, ok := v.Addr().Interface().(**bool); ok {
					*b = new(false)
				}
			}
			emitted, checked := marshalKeys(t, n), 0
			for wire := range networkEmittedKeys(t, purpose) {
				if _, ok := bools[wire]; !ok {
					continue
				}
				checked++
				if value, present := emitted[wire]; !present || value != false {
					t.Errorf("%s set to false is emitted as %v (present %v)", wire, value, present)
				}
			}
			if checked == 0 {
				t.Fatalf("purpose %q sends no bools; the check has stopped covering anything", purpose)
			}
		})
	}
}

// Every string Network sends unconditionally goes out as "" too, except the two
// measured on 10.6.101 to need dropping: dhcpd_boot_server rejects "", and
// mac_override clears on it, which a create has never asked for. An entry
// joins or leaves with a measurement of what an explicit "" does.
func TestKnownStringOmitemptyDriftIsUnchanged(t *testing.T) {
	var dropped []string
	for _, purpose := range networkPurposes {
		emitted := marshalKeys(t, &Network{Purpose: new(purpose)})
		for wire, omitEmpty := range networkPointers[string]() {
			_, present := emitted[wire]
			if sends := networkEmittedKeys(t, purpose)[wire]; sends && !omitEmpty && !present && !slices.Contains(dropped, wire) {
				dropped = append(dropped, wire)
			}
		}
	}
	slices.Sort(dropped)
	if want := []string{"dhcpd_boot_server", "mac_override"}; !slices.Equal(dropped, want) {
		t.Errorf("dropped when empty = %v, want %v", dropped, want)
	}
}
