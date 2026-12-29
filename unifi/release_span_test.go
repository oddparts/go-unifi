package unifi

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

// TestVersionSpanMatchesTheLocks pins the span a consumer reads to choose
// its test lanes: the captured release and the floor, as the locks record
// them, not a copy someone has to keep in step.
func TestVersionSpanMatchesTheLocks(t *testing.T) {
	for name, got := range map[string]string{"VERSION": UnifiVersion, "FLOOR_VERSION": FloorVersion} {
		raw, err := os.ReadFile("../schemas/" + name)
		if err != nil {
			t.Fatal(err)
		}
		if want := strings.TrimSpace(string(raw)); got != want {
			t.Errorf("schemas/%s is %s, the generated constant is %s", name, want, got)
		}
	}
	if FloorVersion != "10.6.109" || UnifiVersion != "11.1.61" {
		t.Errorf("span is %s..%s, want 10.6.109..11.1.61", FloorVersion, UnifiVersion)
	}
}

// TestFirewallRuleKeepsTheFloorContractOnTheWire pins the struct tags to the
// union of the releases. FirewallRule's action and ruleset are required by
// 10.6.109 and by no 11.x measurement, and one json tag serves both, so the
// field keeps its zero value on the wire rather than leaving 10.6 callers
// with a create the controller refuses.
func TestFirewallRuleKeepsTheFloorContractOnTheWire(t *testing.T) {
	raw, err := json.Marshal(FirewallRule{})
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]any
	if err := json.Unmarshal(raw, &got); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"action", "ruleset"} {
		if _, ok := got[key]; !ok {
			t.Errorf("an empty FirewallRule leaves %s off the wire: %s", key, raw)
		}
	}
}

// TestEmptyNameStaysOffTheWire pins the names Network 11 alone requires to
// omitempty. Measured on 10.6.109, a create with name omitted is stored and
// one with name "" is refused on five of these types; on 11.1.61 an empty
// name fails either way. Sending "" would break 10.6 and fix nothing on 11.
func TestEmptyNameStaysOffTheWire(t *testing.T) {
	for name, v := range map[string]any{
		"Account":                         Account{Name: new("")},
		"DHCPOption":                      DHCPOption{Name: new("")},
		"Hotspot2Conf":                    Hotspot2Conf{Name: new("")},
		"Hotspot2ConfCellularNetworkList": Hotspot2ConfCellularNetworkList{Name: new("")},
		"HotspotOp":                       HotspotOp{Name: new("")},
		"HotspotPackage":                  HotspotPackage{Name: new("")},
		"PortProfile":                     PortProfile{Name: new("")},
		"RADIUSProfile":                   RADIUSProfile{Name: new("")},
	} {
		raw, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		var got map[string]any
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatal(err)
		}
		if _, ok := got["name"]; ok {
			t.Errorf("an empty %s sends name: %s", name, raw)
		}
	}
}
