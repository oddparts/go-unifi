package unifi

import (
	"bytes"
	"encoding/json"
	"reflect"
	"sort"
	"strings"
	"testing"

	"oddparts.dev/go-unifi/internal/probe"
)

// This file guards against silent drift between the generated Network struct
// and the per-purpose field lists in overrides/fields.toml. A newly generated
// field is in no Create or Patch type until a list names it.
// TestNetworkEncoderCoversGeneratedFields fails loudly when that happens.

// networkEmittedKeys marshals a fully-populated Network with the given purpose
// and returns the set of top-level JSON keys the encoder emitted.
func networkEmittedKeys(t *testing.T, purpose string) map[string]bool {
	t.Helper()

	var n Network
	populateNonZero(reflect.ValueOf(&n).Elem(), 10)

	// A parseable subnet keeps the encoder's DHCP-range calculation from
	// logging errors about the "x" placeholder. Coverage is unaffected.
	subnet := "10.0.0.0/24"
	n.IPSubnet = &subnet
	n.Purpose = new(purpose)

	data, err := encodeCreate(&n)
	if err != nil {
		t.Fatalf("marshal Network with purpose %q: %v", purpose, err)
	}

	var payload map[string]json.RawMessage
	if err := json.Unmarshal(data, &payload); err != nil {
		t.Fatalf("unmarshal encoder output for purpose %q: %v", purpose, err)
	}

	keys := make(map[string]bool, len(payload))
	for k := range payload {
		keys[k] = true
	}
	return keys
}

// TestNetworkEncoderCoversGeneratedFields fails when a field generated on the
// Network struct is neither sent by a create of any purpose nor present in
// probe.NetworkEncoderAllowlist.
func TestNetworkEncoderCoversGeneratedFields(t *testing.T) {
	// Assigned by the controller, so no create carries them.
	covered := map[string]bool{
		"_id": true, "site_id": true, "attr_hidden": true, "attr_hidden_id": true,
		"attr_no_delete": true, "attr_no_edit": true,
	}
	for _, purpose := range networkPurposes {
		for key := range networkEmittedKeys(t, purpose) {
			covered[key] = true
		}
	}

	generated := map[string]bool{}
	var missing []string
	for _, name := range probe.WireNames(reflect.TypeFor[Network]()) {
		generated[name] = true
		if !covered[name] && !probe.NetworkEncoderAllowlist[name] {
			missing = append(missing, name)
		}
	}
	sort.Strings(missing)

	if len(missing) > 0 {
		t.Errorf("generated Network fields that no purpose sends:\n  %s\n\n"+
			"No Create or Patch type has these fields. Add each one to the purposes that send it\n"+
			"in overrides/fields.toml, or -- if it is intentionally not sent to the controller --\n"+
			"add it to probe.NetworkEncoderAllowlist with a comment justifying why.",
			strings.Join(missing, "\n  "))
	}

	// Keep the allowlist honest: entries must still exist on the generated
	// struct and must still be uncovered by the encoder.
	var stale []string
	for name := range probe.NetworkEncoderAllowlist {
		if !generated[name] || covered[name] {
			stale = append(stale, name)
		}
	}
	sort.Strings(stale)

	if len(stale) > 0 {
		t.Errorf("stale probe.NetworkEncoderAllowlist entries (no longer generated, or now emitted by the encoder):\n  %s\n\n"+
			"Remove them from probe.NetworkEncoderAllowlist.",
			strings.Join(stale, "\n  "))
	}
}

// ---------------------------------------------------------------------------
// Value-flow check
//
// The presence test above proves every generated wire name is emitted by some
// purpose marshaler, but not that the emitted value comes from the RIGHT
// struct field. A real bug of that shape existed: marshalCorporate emitted
// dhcp_relay_servers sourced from n.RemoteVPNSubnets (correct key, wrong
// source field), which presence coverage cannot catch.
// TestNetworkEncoderValueFlow catches it by giving every generated field a
// value derived from its own wire name and asserting each emitted key carries
// the value of the same-named generated field.

// networkEncoderSyntheticKeys lists keys a create sends that do not
// exist on the generated Network struct at all (client-only synthetic keys).
// They have no same-named generated field to compare against, so the value
// check skips them; the map keeps them enumerated so a new unexplained key
// still fails the test. Every entry needs a justification.
var networkEncoderSyntheticKeys = map[string]string{
	// WANCreate derives ipv6_enabled from wan_type_v6 != "disabled"; the
	// controller schema has no ipv6_enabled field on networks.
	"ipv6_enabled": "synthetic bool derived by WANCreate from wan_type_v6",
}

// networkEncoderValueFlowExemptions lists emitted keys whose value is
// intentionally NOT a verbatim copy of the same-named generated field for some
// purpose. Every entry needs a justification; cross-sourced values that are
// not clearly intentional must be marked "TODO: possibly a real bug:".
//
// Currently empty.
var networkEncoderValueFlowExemptions = map[string]string{}

// isNetworkValueCheckableKind reports whether a generated field of type t can
// carry a value unique to its wire name: strings, string slices, and numbers
// (optionally behind one pointer). Bools are excluded -- every bool is
// populated true, so a bool sourced from the wrong bool field is
// indistinguishable. Nested structs and slices of structs are excluded too;
// they are passed through wholesale and have no single per-key signature.
func isNetworkValueCheckableKind(typ reflect.Type) bool {
	if typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	switch typ.Kind() {
	case reflect.String:
		return true
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	case reflect.Slice:
		return typ.Elem().Kind() == reflect.String
	default:
		return false
	}
}

// setNetworkTaggedValue sets a value-checkable field to a value derived from
// its own wire name: strings get "v-<wirename>", string slices get
// ["v-<wirename>"], and numbers get 1000+fieldIndex (stable and unique per
// field, since every wire name maps to exactly one field).
func setNetworkTaggedValue(fv reflect.Value, wireName string, fieldIndex int) {
	switch fv.Kind() {
	case reflect.Pointer:
		fv.Set(reflect.New(fv.Type().Elem()))
		setNetworkTaggedValue(fv.Elem(), wireName, fieldIndex)
	case reflect.String:
		fv.SetString("v-" + wireName)
	case reflect.Slice:
		elem := reflect.New(fv.Type().Elem()).Elem()
		elem.SetString("v-" + wireName)
		fv.Set(reflect.Append(reflect.MakeSlice(fv.Type(), 0, 1), elem))
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		fv.SetInt(int64(1000 + fieldIndex))
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		fv.SetUint(uint64(1000 + fieldIndex))
	case reflect.Float32, reflect.Float64:
		fv.SetFloat(float64(1000 + fieldIndex))
	}
}

// newTaggedNetwork returns a Network where every value-checkable generated
// field carries a value derived from its own wire name. Fields that cannot
// carry a unique signature (bools, nested structs, ...) are populated with
// generic non-zero values so encoder code paths still run.
func newTaggedNetwork(t *testing.T) *Network {
	t.Helper()

	n := &Network{}
	v := reflect.ValueOf(n).Elem()
	typ := v.Type()
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if field.PkgPath != "" { // unexported
			continue
		}
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name == "" || name == "-" || !isNetworkValueCheckableKind(field.Type) {
			populateNonZero(v.Field(i), 10)
			continue
		}
		setNetworkTaggedValue(v.Field(i), name, i)
	}
	return n
}

// networkValueExpectations maps each value-checkable generated wire name to
// the JSON encoding of the value the struct currently carries for it. It reads
// the live struct (rather than re-deriving from the wire name) so that
// per-purpose overrides like Purpose and IPSubnet are reflected automatically.
func networkValueExpectations(t *testing.T, n *Network) map[string]json.RawMessage {
	t.Helper()

	v := reflect.ValueOf(n).Elem()
	typ := v.Type()
	expected := make(map[string]json.RawMessage, typ.NumField())
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if field.PkgPath != "" { // unexported
			continue
		}
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name == "" || name == "-" || !isNetworkValueCheckableKind(field.Type) {
			continue
		}
		raw, err := json.Marshal(v.Field(i).Interface())
		if err != nil {
			t.Fatalf("marshal generated field %s (%s): %v", field.Name, name, err)
		}
		expected[name] = raw
	}
	return expected
}

// TestNetworkEncoderValueFlow asserts that for every purpose, each emitted
// top-level key whose generated field is a string / []string / number carries
// exactly the value of the generated field with that wire name. A mismatch
// means the encoder sourced the key from a different struct field.
func TestNetworkEncoderValueFlow(t *testing.T) {
	generated := map[string]bool{}
	for _, name := range probe.WireNames(reflect.TypeFor[Network]()) {
		generated[name] = true
	}

	for _, purpose := range networkPurposes {
		t.Run(purpose, func(t *testing.T) {
			n := newTaggedNetwork(t)
			n.Purpose = new(purpose)

			// A parseable subnet keeps the encoder's DHCP-range calculation
			// from logging errors about the "v-ip_subnet" placeholder.
			// Expectations are computed from the struct afterwards, so
			// ip_subnet is still value-checked.
			subnet := "10.0.0.0/24"
			n.IPSubnet = &subnet

			expected := networkValueExpectations(t, n)

			data, err := encodeCreate(n)
			if err != nil {
				t.Fatalf("marshal Network with purpose %q: %v", purpose, err)
			}

			var payload map[string]json.RawMessage
			if err := json.Unmarshal(data, &payload); err != nil {
				t.Fatalf("unmarshal encoder output for purpose %q: %v", purpose, err)
			}

			checked := 0
			for key, got := range payload {
				want, ok := expected[key]
				if !ok {
					// No comparable expectation: either a generated field of a
					// non-checkable kind (bool, nested struct, ...) or a
					// synthetic client-only key. Unknown keys still fail.
					if _, synthetic := networkEncoderSyntheticKeys[key]; !generated[key] && !synthetic {
						t.Errorf("purpose %q emits key %q that is neither on the generated Network struct nor in networkEncoderSyntheticKeys; add it there with a justification", purpose, key)
					}
					continue
				}
				if _, exempt := networkEncoderValueFlowExemptions[key]; exempt {
					continue
				}
				if !bytes.Equal(got, want) {
					t.Errorf(
						"purpose %q key %q: encoder emitted %s but the generated field with that wire name carries %s -- "+
							"the encoder is likely sourcing %q from a different struct field. If the transform is "+
							"intentional, add the key to networkEncoderValueFlowExemptions with a justification.",
						purpose, key, got, want, key)
				}
				checked++
			}

			if checked == 0 {
				t.Errorf("purpose %q: value-checked no keys; the value-flow test has stopped covering anything", purpose)
			}
			t.Logf("purpose %q: value-checked %d emitted keys", purpose, checked)
		})
	}
}
