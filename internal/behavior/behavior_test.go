package behavior

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestWriteThenLoadRoundTrips(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "schemas"), 0o755); err != nil {
		t.Fatal(err)
	}
	want := Artifact{
		ControllerVersion: "10.6.101",
		Ownership: map[string]map[string][]string{
			"Network": {"setting_preference": {"igmp_snooping", "upnp_lan_enabled"}},
		},
		Discarded: map[string][]string{"Network": {"dhcpd_dns_enabled"}},
		Empty: map[string]map[string]EmptySemantics{
			"Network": {"dhcpd_gateway": {Empty: "EMPTY-REJECTED", Omit: "OMIT-CLEARS"}},
			"Nat":     {"ip_address": {Empty: "EMPTY-REJECTED", Omit: "OMIT-VARIES-BY-TYPE"}},
		},
		EmptyWhen: map[string]map[string]map[string]EmptySemantics{
			"Nat": {
				"ip_address": {
					"type=DNAT":       {Empty: "EMPTY-REJECTED", Omit: "OMIT-REJECTED"},
					"type=SNAT":       {Empty: "EMPTY-REJECTED", Omit: "OMIT-REJECTED"},
					"type=MASQUERADE": {Empty: "EMPTY-REJECTED", Omit: "OMIT-OK"},
				},
			},
		},
		Coercions: map[string]map[string]Coercion{
			"SettingUsg": {"icmp_timeout": {Wrote: "1", Stored: "30"}},
		},
		Writes: map[string]WriteContract{
			"Nat": {
				CreateVerb: "POST", CreatePath: "rest/nat",
				UpdateVerb: "PUT", UpdatePath: "rest/nat/{id}",
				RequiredOnCreate: []string{"protocol", "source_filter"},
			},
			"OSPFRouter": {
				CreateVerb: "POST", CreatePath: "rest/ospf",
				MinItems: map[string]int{"areas[].network_ids": 1},
			},
			"Network": {
				CreateVerb: "POST", CreatePath: "rest/networkconf",
				RequiredOnCreateWhen: map[string][]string{
					"purpose=corporate": {"vlan_enabled", "vlan"},
					"purpose=wan":       {},
				},
			},
		},
		UOSWrites: map[string]WriteContract{
			"DeviceTag": {
				CreateVerb: "POST", CreatePath: "v2/api/site/{site}/device-tags",
				RequiredOnCreate: []string{"name"},
			},
		},
		Capabilities: map[string]map[string]Capability{
			"FirewallPolicy": {
				"ip_version=IPV4,protocol=tcp":    {Accepted: true},
				"ip_version=IPV6,protocol=icmp":   {Accepted: false, Error: "icmp unsupported on IP version IPV6"},
				"ip_version=BOTH,protocol=icmpv6": {Accepted: false, Error: "icmpv6 unsupported on IP version BOTH"},
			},
		},
	}
	if err := Write(dir, want); err != nil {
		t.Fatal(err)
	}
	got, found, err := Load(dir)
	if err != nil || !found {
		t.Fatalf("Load: found=%v err=%v", found, err)
	}
	if got.ControllerVersion != "10.6.101" {
		t.Errorf("version = %q", got.ControllerVersion)
	}
	if got.Writes["Nat"].CreatePath != "rest/nat" {
		t.Errorf("write contract lost: %+v", got.Writes["Nat"])
	}
	if got.Writes["OSPFRouter"].MinItems["areas[].network_ids"] != 1 {
		t.Errorf("min-items lost: %+v", got.Writes["OSPFRouter"])
	}
	// UOSWrites is a harness-scoped sibling of Writes: a resource can carry
	// a contract there without ever appearing in Writes at all, and the two
	// must not merge on round-trip.
	if got.UOSWrites["DeviceTag"].CreatePath != "v2/api/site/{site}/device-tags" {
		t.Errorf("UOS-only write contract lost: %+v", got.UOSWrites["DeviceTag"])
	}
	if _, inWrites := got.Writes["DeviceTag"]; inWrites {
		t.Errorf("DeviceTag leaked into Writes: %+v", got.Writes["DeviceTag"])
	}
	if got.Coercions["SettingUsg"]["icmp_timeout"].Stored != "30" {
		t.Errorf("coercion lost: %+v", got.Coercions)
	}
	// A branch measured to require nothing has to survive as an empty list.
	// Losing it would make "no field is required for a WAN create" look like
	// "nobody measured a WAN create".
	when := got.Writes["Network"].RequiredOnCreateWhen
	if branch, has := when["purpose=wan"]; !has || branch == nil || len(branch) != 0 {
		t.Errorf("empty branch lost: %+v", when)
	}
	if branch := when["purpose=corporate"]; len(branch) != 2 || branch[0] != "vlan" {
		t.Errorf("branch not sorted on write: %v", branch)
	}
	// EmptyWhen mirrors RequiredOnCreateWhen one level down: resource, then
	// field, then branch. A branch's verdict must survive round-tripping
	// distinctly from its siblings, and the flat Empty entry beside it must
	// not silently pick up one branch's answer.
	ipWhen := got.EmptyWhen["Nat"]["ip_address"]
	if len(ipWhen) != 3 {
		t.Fatalf("expected 3 branches for Nat.ip_address, got %v", ipWhen)
	}
	if got := ipWhen["type=MASQUERADE"]; got != (EmptySemantics{Empty: "EMPTY-REJECTED", Omit: "OMIT-OK"}) {
		t.Errorf("MASQUERADE branch lost or changed: %+v", got)
	}
	if got := ipWhen["type=SNAT"]; got != (EmptySemantics{Empty: "EMPTY-REJECTED", Omit: "OMIT-REJECTED"}) {
		t.Errorf("SNAT branch lost or changed: %+v", got)
	}
	if flat := got.Empty["Nat"]["ip_address"]; flat.Omit != "OMIT-VARIES-BY-TYPE" {
		t.Errorf("flat Nat.ip_address.omit = %q, want the branch-disagreement marker, not one branch's own answer", flat.Omit)
	}
	// Capabilities is keyed like RequiredOnCreateWhen -- a branch key joining
	// two discriminators, sorted by field name -- and an accepted branch
	// carries no error while a refused one carries the controller's own
	// message. Both must survive round-tripping distinctly.
	fwPolicy := got.Capabilities["FirewallPolicy"]
	if len(fwPolicy) != 3 {
		t.Fatalf("expected 3 measured (protocol, ip_version) branches for FirewallPolicy, got %v", fwPolicy)
	}
	if got := fwPolicy["ip_version=IPV4,protocol=tcp"]; got != (Capability{Accepted: true}) {
		t.Errorf("accepted branch lost or changed: %+v", got)
	}
	if got := fwPolicy["ip_version=IPV6,protocol=icmp"]; got.Accepted || got.Error == "" {
		t.Errorf("refused branch lost its error: %+v", got)
	}
}

// Re-measuring the same behaviour must produce a byte-identical file, or every
// controller bump shows spurious diff noise and the reviewable-diff promise
// fails. Slice values are sorted on write for this reason.
func TestWriteIsDeterministic(t *testing.T) {
	a := Artifact{
		ControllerVersion: "10.6.101",
		Discarded:         map[string][]string{"Network": {"upnp_lan_enabled", "dhcpd_dns_enabled", "igmp_snooping"}},
	}
	// Writing twice and comparing bytes proved nothing: Write sorts through
	// the artifact's maps, which are shared with the caller, so the second
	// call marshals an already-sorted value. The sort itself is the thing to
	// assert.
	d1 := t.TempDir()
	if err := os.MkdirAll(filepath.Join(d1, "schemas"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := Write(d1, a); err != nil {
		t.Fatal(err)
	}
	b1, _ := os.ReadFile(filepath.Join(d1, Path))
	if !strings.HasSuffix(string(b1), "\n") {
		t.Error("artifact does not end with a newline")
	}
	// sorted, not insertion order
	if !strings.Contains(string(b1), `"dhcpd_dns_enabled",`) {
		t.Fatal("expected member missing")
	}
	if strings.Index(string(b1), "dhcpd_dns_enabled") > strings.Index(string(b1), "igmp_snooping") {
		t.Error("discarded slice was not sorted")
	}
}

func TestAgreesComparesTheWrite(t *testing.T) {
	recorded := EmptySemantics{Empty: "EMPTY-CLEARS", Wrote: `""`}
	if !recorded.Agrees(recorded) || recorded.Agrees(EmptySemantics{Empty: "EMPTY-CLEARS", Wrote: "0"}) {
		t.Error("clearing with another value counts as the same measurement")
	}
	if old := (EmptySemantics{Empty: "EMPTY-CLEARS"}); !old.Agrees(recorded) {
		t.Error("an entry that does not say what was written fails")
	}
}

func TestEqualVocabulariesInAnyOrder(t *testing.T) {
	v := EnumVocabulary{Accepted: map[string]string{"all": "all"}, Refused: []string{"ALL", "SOME", "NONE"}}
	if !v.Equal(EnumVocabulary{Accepted: map[string]string{"all": "all"}, Refused: []string{"ALL", "NONE", "SOME"}, Unmeasured: []string{}}) {
		t.Error("the same spellings in another order differ")
	}
	if v.Equal(EnumVocabulary{Accepted: map[string]string{"all": "all"}, Refused: []string{"ALL", "NONE", "Some"}}) {
		t.Error("another spelling is equal")
	}
	if v.Refused[1] != "SOME" {
		t.Error("the comparison reordered the list")
	}
}

func TestFloorDeltaRoundTripAndBaseUpdate(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "schemas"), 0o755); err != nil {
		t.Fatal(err)
	}

	base1 := Artifact{
		ControllerVersion: "11.1.61",
		Ownership: map[string]map[string][]string{
			"Network": {"setting_preference": {"domain_name", "igmp_snooping"}},
		},
		Discarded: map[string][]string{"Network": {"dhcpd_dns_enabled"}, "WLAN": {"fast_roaming"}},
		Empty: map[string]map[string]EmptySemantics{
			"Network": {"dhcpd_gateway": {Empty: "EMPTY-REJECTED", Omit: "OMIT-CLEARS"}},
		},
		Writes: map[string]WriteContract{
			"Network": {
				CreateVerb: "POST", CreatePath: "rest/networkconf",
				RequiredOnCreate: []string{"name", "purpose"},
				RequiredOnCreateWhen: map[string][]string{
					"purpose=wan": {"wan_load_balance_type"},
				},
			},
			"Account": {CreateVerb: "POST", CreatePath: "rest/account", RequiredOnCreate: []string{"name"}},
		},
	}
	floor := Artifact{
		ControllerVersion: "10.6.109",
		Ownership: map[string]map[string][]string{
			"Network": {"setting_preference": {"domain_name", "igmp_snooping"}},
		},
		Discarded: map[string][]string{"Network": {"dhcpd_dns_enabled"}},
		Empty: map[string]map[string]EmptySemantics{
			"Network": {"dhcpd_gateway": {Empty: "EMPTY-REJECTED", Omit: "OMIT-CLEARS"}},
		},
		Writes: map[string]WriteContract{
			"Network": {
				CreateVerb: "POST", CreatePath: "rest/networkconf",
				RequiredOnCreate: []string{"name", "purpose"},
				RequiredOnCreateWhen: map[string][]string{
					"purpose=wan": {},
				},
			},
			"FirewallRule": {CreateVerb: "POST", CreatePath: "rest/firewallrule", RequiredOnCreate: []string{"action"}},
		},
	}

	if err := WriteAt(dir, Path, base1); err != nil {
		t.Fatal(err)
	}
	if err := WriteAt(dir, FloorPath, floor); err != nil {
		t.Fatal(err)
	}

	// The floor file on disk should only store the delta, omitting shared Ownership.
	deltaBytes, err := os.ReadFile(filepath.Join(dir, FloorPath))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(deltaBytes), `"ownership"`) {
		t.Fatalf("expected shared ownership to be omitted from floor delta:\n%s", deltaBytes)
	}

	got, ok, err := LoadAt(dir, FloorPath)
	if err != nil || !ok {
		t.Fatalf("LoadAt(FloorPath): ok=%v err=%v", ok, err)
	}
	if !reflect.DeepEqual(got, floor) {
		t.Fatalf("round-trip mismatch:\ngot:  %+v\nwant: %+v", got, floor)
	}
	wantMaterialized, err := json.MarshalIndent(got, "", "  ")
	if err != nil {
		t.Fatal(err)
	}

	// Updating behavior.json must re-emit the floor delta so the materialized
	// floor artifact stays byte-for-byte identical.
	base2 := Artifact{
		ControllerVersion: "11.2.0",
		Ownership: map[string]map[string][]string{
			"Network": {"setting_preference": {"igmp_snooping"}},
		},
		Writes: map[string]WriteContract{
			"PortProfile": {CreateVerb: "POST", CreatePath: "rest/portconf"},
		},
	}
	if err := WriteAt(dir, Path, base2); err != nil {
		t.Fatal(err)
	}
	after, ok, err := LoadAt(dir, FloorPath)
	if err != nil || !ok {
		t.Fatalf("LoadAt(FloorPath) after Path update: ok=%v err=%v", ok, err)
	}
	gotMaterialized, err := json.MarshalIndent(after, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(gotMaterialized, wantMaterialized) {
		t.Fatalf("materialized floor changed after base update:\ngot:\n%s\nwant:\n%s", gotMaterialized, wantMaterialized)
	}
}
