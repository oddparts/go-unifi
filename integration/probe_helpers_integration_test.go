//go:build integration

// integration/probe_helpers_integration_test.go
package unifi_test

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"oddparts.dev/go-unifi/integration/livetest"
	"oddparts.dev/go-unifi/internal/behavior"
	"oddparts.dev/go-unifi/internal/fields"
	"oddparts.dev/go-unifi/internal/probe"
	. "oddparts.dev/go-unifi/unifi"
)

// The probe primitives live in internal/probe so the capture-time behaviour
// stage and these tests share one implementation. These file-local wrappers
// keep the ~30 existing call sites unchanged while the definitions collapse
// to one place.

func firstData(_ *testing.T, body any) map[string]any { return probe.FirstData(body) }

// createdID is the id a successful create answered. Without one, a cleanup or a
// read of the object would go to its whole collection.
func createdID(t *testing.T, body any) string {
	t.Helper()
	id := objectID(firstData(t, body))
	if id == "" {
		t.Fatal("the create answered no id") // the answer can repeat a key
	}
	return id
}

func jsonEqual(a, b any) bool { return probe.JSONEqual(a, b) }

// mustTransport stops the test when the request never reached the controller.
// That is distinct from a rejection the controller reported, which every probe
// here treats as a measurement rather than a failure, so the two must not
// share a code path. t.Helper puts the failure on the caller's line.
func mustTransport(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatalf("transport: %v", err)
	}
}

// discardedFields reports, per asked field, what the controller did not store
// as asked -- Changed or Dropped, keyed by wire name with a before/after.
func discardedFields(asked, stored map[string]any) map[string]string {
	out := map[string]string{}
	for _, r := range probe.Classify(asked, stored) {
		out[r.Wire] = r.Detail
	}
	return out
}

// probeDeps carries ids resolved from the live controller that a payload has
// to reference by value. A well-formed but nonexistent id is rejected, and a
// rejected write measures the rejection rather than the thing under test.
type probeDeps struct {
	apGroupID    string
	wanNetworkID string
}

// firstAPGroupID resolves the site's default AP group. Every site ships one,
// and a WLAN cannot be created without naming a real group.
func firstAPGroupID(ctx context.Context, t *testing.T, s *livetest.Session, site string) string {
	t.Helper()
	body, status, err := s.GetJSON(ctx, "/v2/api/site/"+site+"/apgroups")
	if err != nil || status != 200 {
		t.Logf("no AP groups available (status %d, %v); WLAN probes will be rejected", status, err)
		return ""
	}
	items, ok := body.([]any)
	if !ok || len(items) == 0 {
		t.Logf("AP group list is empty; WLAN probes will be rejected")
		return ""
	}
	m, _ := items[0].(map[string]any)
	return objectID(m)
}

// ensureWANNetwork gives the site a WAN networkconf and returns its id.
//
// A demo site ships without one, and adoption does not create it either. The
// v2 collections reference it, and a request that names nothing is answered
// with a non-JSON HTTP 500 rather than a rejection.
func ensureWANNetwork(ctx context.Context, t *testing.T, s *livetest.Session, site string) string {
	t.Helper()

	body, status, err := s.PostJSON(ctx, "/api/s/"+site+"/rest/networkconf", map[string]any{
		"name": "probe-wan", "purpose": PurposeWAN, "enabled": true,
		"wan_networkgroup": "WAN", "wan_type": "dhcp", "wan_type_v6": "disabled",
		// Required on create from 11.0.104 (api.err.WanLoadBalanceTypeMissing).
		"wan_load_balance_type": "failover-only",
	})
	if err != nil || (status != 200 && status != 201) {
		t.Logf("unable to seed a WAN network (status %d, %v); v2 probes will fail", status, err)
		return ""
	}
	id, _ := firstData(t, body)["_id"].(string)
	if id != "" {
		t.Cleanup(func() {
			s.DeleteJSON(context.WithoutCancel(ctx), "/api/s/"+site+"/rest/networkconf/"+id) //nolint:errcheck
		})
	}
	return id
}

// firewallZonePair seeds two probe zones and returns ids to address a
// policy's source and destination with. Empty ids mean the controller
// offered no zones at all; each caller decides whether that is a skip or a
// failure. Three tests used to carry this block each.
func firewallZonePair(ctx context.Context, t *testing.T, s *livetest.Session, site string) (src, dst string) {
	t.Helper()
	for _, name := range []string{"probe-zone-src", "probe-zone-dst"} {
		s.PostJSON(ctx, "/v2/api/site/"+site+"/firewall/zone", //nolint:errcheck
			map[string]any{"name": name, "network_ids": []string{}})
	}
	zones, status, err := s.GetJSON(ctx, "/v2/api/site/"+site+"/firewall/zone")
	if err != nil || status != 200 {
		t.Fatalf("list zones (HTTP %d): %v", status, err)
	}
	var ids []string
	for _, z := range asSlice(zones) {
		if m, _ := z.(map[string]any); m != nil {
			if id, _ := m["_id"].(string); id != "" {
				ids = append(ids, id)
			}
		}
	}
	if len(ids) == 0 {
		return "", ""
	}
	return ids[0], ids[len(ids)-1]
}

// natDNATBranch is what a DNAT rule needs beside its type, by dotted path,
// on a base body built for MASQUERADE: no out_interface, the WAN as
// in_interface, and a tcp port translated to an address. A rule that
// translates a port must also filter on a destination port: 10.6.109 and
// 11.0.104 refuse it otherwise with api.err.NatRuleInvalidParameters ("If a
// port/IP translation is set, a corresponding destination filter must also
// be set"). The same DNAT without the port is stored with no destination
// filter, and a destination filter of this shape is stored on a DNAT
// (TestIntegrationV2ClassTypesNat).
func natDNATBranch(wanID string) map[string]any {
	return map[string]any{
		"out_interface": nil, "in_interface": wanID,
		"ip_address": "192.168.1.50", "protocol": "tcp", "port": "8080",
		"destination_filter.filter_type": "ADDRESS_AND_PORT",
		"destination_filter.address":     "198.51.100.7",
		"destination_filter.port":        "8080",
	}
}

// firewallPolicyProbeBase is the smallest policy body the controller
// accepts, addressed at the given zones. index must be unique among the
// policies one probe creates: the controller refuses a duplicate index.
func firewallPolicyProbeBase(name string, index int, src, dst string) map[string]any {
	return map[string]any{
		"name": name, "enabled": true,
		"action": "ALLOW", "predefined": false, "index": index,
		"protocol": "all", "ip_version": "BOTH",
		"connection_state_type": "ALL", "connection_states": []string{},
		"source":      map[string]any{"zone_id": src, "matching_target": "ANY"},
		"destination": map[string]any{"zone_id": dst, "matching_target": "ANY"},
		"logging":     false, "create_allow_respond": true,
		"schedule": map[string]any{"mode": "ALWAYS", "time_all_day": true, "repeat_on_days": []string{}},
	}
}

// wlanBase is the smallest WLAN a bare controller accepts. Without
// ap_group_ids the create is rejected with api.err.ApGroupMissing.
func wlanBase(name string, deps probeDeps) map[string]any {
	return map[string]any{
		"name":          name,
		"enabled":       true,
		"security":      "wpapsk",
		"wpa_mode":      "wpa2",
		"wpa_enc":       "ccmp",
		"x_passphrase":  "preference-probe",
		"ap_group_ids":  []string{deps.apGroupID},
		"ap_group_mode": "all",
	}
}

// hotspotZoneID returns the site's built-in hotspot zone, or "" on a site
// that has none (anything before Network 11 that was never migrated to the
// zone-based firewall).
//
// It matters for guest networks. On 11.0.104 a network's purpose follows its
// zone: a purpose=guest create that names no zone is stored as corporate in
// the Internal zone, and one that names the hotspot zone stays a guest
// network. A guest probe that does not name the zone measures a corporate
// network.
//
// It reads the zone collection, so it must not run before a test's own first
// zone POST on a pre-11 site; see seedFirewallZone.
func hotspotZoneID(ctx context.Context, t *testing.T, s *livetest.Session, site string) string {
	t.Helper()
	return zoneIDByKey(ctx, t, s, site, "hotspot")
}

// asGuest names the hotspot zone on a purpose=guest seed that names no zone,
// so it stays a guest network on Network 11. It leaves every other seed, and
// any site without a hotspot zone, untouched.
func asGuest(seed map[string]any, hotspotZone string) {
	if seed["purpose"] != PurposeGuest || hotspotZone == "" {
		return
	}
	if _, named := seed["firewall_zone_id"]; !named {
		seed["firewall_zone_id"] = hotspotZone
	}
}

// forRelease returns floor on the floor release (schemas/FLOOR_VERSION) and
// captured on the captured release (schemas/VERSION), for an assertion
// whose measured answer differs between them. Any other release fails: an
// expectation nobody measured is not one to assert.
//
// Each value stays strict. This picks which measured outcome to hold the
// controller to; it never accepts either.
func forRelease[T any](ctx context.Context, t *testing.T, s *livetest.Session, site string, floor, captured T) T {
	t.Helper()
	root, capturedVersion := capturedBehaviorVersion(t)
	running := runningControllerVersion(ctx, t, s, site)
	if running == capturedVersion {
		return captured
	}
	raw, _ := os.ReadFile(filepath.Join(root, "schemas", "FLOOR_VERSION"))
	if running == strings.TrimSpace(string(raw)) {
		return floor
	}
	t.Fatalf("no measured expectation for UniFi Network %s: the captured release is %s and the floor %q",
		running, capturedVersion, strings.TrimSpace(string(raw)))
	return captured
}

// statusAsMeasured reports whether an HTTP status is the measured outcome:
// any 2xx when the measurement was a success (200), the exact status when it
// was a failure.
func statusAsMeasured(got, want int) bool {
	if want/100 == 2 {
		return got/100 == 2
	}
	return got == want
}

// zoneIDByKey returns the id of the site's built-in zone with zone_key key,
// or "" on a site that has none. It reads the zone collection, so on a pre-11
// site it must not run before a test's own first zone POST.
func zoneIDByKey(ctx context.Context, t *testing.T, s *livetest.Session, site, key string) string {
	t.Helper()
	body, status, err := s.GetJSON(ctx, "/v2/api/site/"+site+"/firewall/zone")
	if err != nil || status != 200 {
		return ""
	}
	items, _ := body.([]any)
	for _, it := range items {
		if m, _ := it.(map[string]any); m["zone_key"] == key {
			id, _ := m["_id"].(string)
			return id
		}
	}
	return ""
}

// recordedOwnership returns the auto|manual ownership recorded for the
// running release: the floor's on 10.6.109, the captured release's on
// 11.0.104. Reading only the captured release's record made every ownership
// probe on the floor skip as "recorded on 11.0.104", so the floor's record
// was never checked.
func recordedOwnership(t *testing.T, live string) map[string]map[string]fields.Preference {
	t.Helper()
	releases, err := fields.LoadReleasePreferences()
	if err != nil {
		t.Fatalf("load the recorded ownership: %v", err)
	}
	for _, r := range releases {
		if r.Release == live {
			return r.Tables
		}
	}
	t.Fatalf("no ownership recorded for UniFi Network %s", live)
	return nil
}

// settledReader wraps a read of something that applies writes
// asynchronously, such as an adopted device: it returns a read only once
// three reads two seconds apart agree, so a check right after a write sees
// the value the write left rather than the one before it.
func settledReader(read func() map[string]any) func() map[string]any {
	return func() map[string]any {
		got := read()
		for agreed, tries := 1, 0; agreed < 3 && tries < 10; tries++ {
			time.Sleep(2 * time.Second)
			next := read()
			if jsonEqual(next, got) {
				agreed++
			} else {
				agreed = 1
			}
			got = next
		}
		return got
	}
}

// behaviorWriteRequested reports whether this run records into the artifact
// rather than comparing against it.
func behaviorWriteRequested() bool {
	return os.Getenv("BEHAVIOR_WRITE") == "1"
}

// capturedBehaviorVersion returns the module root and the pinned controller
// version from schemas/VERSION -- the version the artifact claims to
// describe.
func capturedBehaviorVersion(t *testing.T) (root, version string) {
	t.Helper()
	root = fields.ModuleRoot()
	if root == "" {
		t.Fatal("unable to locate the module root (go.mod)")
	}
	raw, err := os.ReadFile(filepath.Join(root, "schemas", "VERSION"))
	if err != nil {
		t.Fatalf("read schemas/VERSION: %v", err)
	}
	version = strings.TrimSpace(string(raw))
	if version == "" {
		t.Fatal("schemas/VERSION is empty")
	}
	return root, version
}

// runningControllerVersion asks the booted controller what build it actually
// is, because the artifact must never be written from -- or compared against
// -- a controller other than the one it names.
func runningControllerVersion(ctx context.Context, t *testing.T, s *livetest.Session, site string) string {
	t.Helper()
	body, status, err := s.GetJSON(ctx, "/api/s/"+site+"/stat/sysinfo")
	if err != nil || status != 200 {
		t.Fatalf("sysinfo: status=%d err=%v", status, err)
	}
	v, _ := firstData(t, body)["version"].(string)
	if v == "" {
		t.Fatalf("sysinfo carries no version: %#v", body)
	}
	return v
}

// behaviorGate resolves what every artifact probe needs before it measures
// anything: the module root, the controller version the capture pinned, and
// the version the booted controller reports. Recording against a controller
// the capture does not name files the measurement under the wrong build, so
// that is refused in one place rather than restated in each probe.
//
// The release a probe records for is the running one, whichever artifact
// that selects, so the second result is the running version too.
func behaviorGate(ctx context.Context, t *testing.T, s *livetest.Session, site string) (root, recordAs, running string) {
	t.Helper()
	root, _ = capturedBehaviorVersion(t)
	running = runningControllerVersion(ctx, t, s, site)
	// One artifact per release: the captured release's, or the floor's.
	// A controller that is neither has nothing to compare against, and
	// writing for it would file the measurement under a release it is not.
	if err := behavior.SelectFor(root, running); err != nil {
		t.Fatal(err)
	}
	return root, running, running
}

// mergeBehaviorArtifact load-modify-writes the artifact so each probe owns
// only its own section and a partial re-measure never erases the rest.
func mergeBehaviorArtifact(t *testing.T, root, version string, mutate func(*behavior.Artifact)) {
	t.Helper()
	art, _, err := behavior.Load(root)
	if err != nil {
		t.Fatalf("load %s: %v", behavior.Path, err)
	}
	art.ControllerVersion = version
	mutate(&art)
	if err := behavior.Write(root, art); err != nil {
		t.Fatalf("write %s: %v", behavior.Path, err)
	}
	t.Logf("recorded into %s (controller %s)", behavior.Active(), version)
}

// v2Rejection names why a v2 write was refused, in one line.
//
// Bean validation answers with a Spring paragraph under "message" that
// repeats the obfuscated handler's signature and then every failing
// constraint; v2ErrCode has no case for it and falls back to printing the
// whole envelope, which buries the one fact a reader wants. Pull the failing
// fields and their constraints out of it, and leave every other shape to
// v2ErrCode.
func v2Rejection(body any) string {
	if m, ok := body.(map[string]any); ok {
		if msg, _ := m["message"].(string); msg != "" {
			if fields := beanValidationFailures(msg); fields != "" {
				return fields
			}
		}
	}
	return probe.HideObfuscatedClasses(v2ErrCode(body))
}

// beanValidationFailureRe matches one field error inside Spring's
// bean-validation message: the field's path and the constraint that fired.
var beanValidationFailureRe = regexp.MustCompile(`on field '([^']+)': [^;]*; codes \[([A-Za-z]+)\.`)

// beanValidationFailures renders the field errors as "field NotEmpty" pairs,
// or "" when the message is not a bean-validation one.
func beanValidationFailures(msg string) string {
	var out []string
	for _, m := range beanValidationFailureRe.FindAllStringSubmatch(msg, -1) {
		out = append(out, m[1]+" "+m[2])
	}
	return strings.Join(out, ", ")
}

// v1ErrCode names why a v1 rest write was refused. A validation failure
// echoes the offending document under data[0] with its own msg, which says
// which rule fired; the envelope's meta.msg is the generic code and is all
// there is when the controller sent no document. Prefer the specific one.
func v1ErrCode(body any) string {
	if data := probe.FirstData(body); data != nil {
		if msg, _ := data["msg"].(string); msg != "" {
			return msg
		}
	}
	if envelope, ok := body.(map[string]any); ok {
		if meta, ok := envelope["meta"].(map[string]any); ok {
			if msg, _ := meta["msg"].(string); msg != "" {
				return msg
			}
		}
	}
	return "no reason given"
}

// defaultLANNetworkID returns the site's stock corporate network, which is
// what an OSPF area can safely name.
func defaultLANNetworkID(ctx context.Context, t *testing.T, s *livetest.Session, site string) string {
	t.Helper()
	nets, err := listNetworks(ctx, s, site)
	if err != nil {
		t.Fatalf("list networkconf: %v", err)
	}
	for _, obj := range nets {
		if purpose, _ := obj["purpose"].(string); purpose == PurposeCorporate {
			if id, _ := obj["_id"].(string); id != "" {
				return id
			}
		}
	}
	return ""
}

// storedPortOverride reads the stored override entry for one port off
// stat/device, or nil while none is stored yet.
func storedPortOverride(ctx context.Context, t *testing.T, s *livetest.Session, site, mac string, portIdx int) map[string]any {
	t.Helper()
	body, status, err := s.GetJSON(ctx, "/api/s/"+site+"/stat/device/"+mac)
	if err != nil || status != 200 {
		t.Fatalf("read stat/device/%s (HTTP %d): %v", mac, status, err)
	}
	device := firstData(t, body)
	overrides, _ := device["port_overrides"].([]any)
	for _, o := range overrides {
		entry, ok := o.(map[string]any)
		if !ok {
			continue
		}
		if jsonEqual(entry["port_idx"], portIdx) {
			return entry
		}
	}
	return nil
}

// storedEmptySemantics writes blank and omits field against seed, returning
// the measured behavior.EmptySemantics pair.
func storedEmptySemantics(
	t *testing.T,
	field string,
	blank any,
	controllerDefault any,
	seed map[string]any,
	put func(map[string]any) int,
	read func() map[string]any,
) behavior.EmptySemantics {
	t.Helper()

	original := seed[field]
	if blankValue(original) {
		t.Errorf("%s is empty in the seed document, so clearing it measures nothing", field)
	}

	classify := func(prefix string, status int) string {
		mustJudge(t, field, status, nil)
		if status/100 != 2 {
			return prefix + "-REJECTED"
		}
		after := read()
		if err := probe.SameObject(seed, after); err != nil {
			t.Fatalf("%s: %v", field, err)
		}
		switch got := after[field]; {
		case blankValue(got):
			return prefix + "-CLEARS"
		case jsonEqual(got, original):
			if prefix == "EMPTY" {
				return "EMPTY-IGNORED"
			}
			return "OMIT-KEEPS"
		case controllerDefault != nil && jsonEqual(got, controllerDefault):
			return prefix + "-REPLACED-default"
		case probe.HoldsSecret(field, got):
			return prefix + "-REPLACED-secret"
		default:
			return fmt.Sprintf("%s-REPLACED-%v", prefix, got)
		}
	}

	doc := clone(seed)
	doc[field] = blank
	empty := classify("EMPTY", put(doc))
	mustRestore(t, field, put(clone(seed)))

	doc = clone(seed)
	delete(doc, field)
	omit := classify("OMIT", put(doc))
	mustRestore(t, field, put(clone(seed)))

	return behavior.EmptySemantics{Empty: empty, Omit: omit, Wrote: string(mustJSON(t, blank))}
}

// neverHeldEmptySemantics measures empty-vs-absent for a field that a branch
// of its resource never lets hold a real value at all -- nat.ip_address on a
// MASQUERADE rule, which the controller rejects for any value, seed
// included (api.err.NatRuleInvalidParameters). storedEmptySemantics refuses
// that case outright (its seed must already carry a value, or EMPTY-CLEARS
// and EMPTY-IGNORED are indistinguishable), and rightly so for the ordinary
// case: a field nobody happened to seed. This is a different case -- one a
// direct create was used to CONFIRM can never be seeded -- so the absence in
// stored is not a gap in the measurement, it is the measurement.
//
// classify only ever needs REJECTED or the null hypothesis (still blank)
// here, but the branches route through the same shape as
// storedEmptySemantics' so a controller change that starts accepting a real
// value on this branch shows up as a REPLACED verdict instead of silently
// passing.
func neverHeldEmptySemantics(
	t *testing.T,
	field string,
	stored map[string]any,
	put func(map[string]any) int,
	read func() map[string]any,
) behavior.EmptySemantics {
	t.Helper()

	if !blankValue(stored[field]) {
		t.Fatalf("%s already carries a value in the seed document; this is for a field the seed "+
			"proved can never hold one, not for measuring an ordinary clear", field)
	}

	classify := func(prefix string, status int) string {
		mustJudge(t, field, status, nil)
		if status/100 != 2 {
			return prefix + "-REJECTED"
		}
		if got := read()[field]; !blankValue(got) {
			return fmt.Sprintf("%s-REPLACED-%v", prefix, got)
		}
		return prefix + "-OK"
	}

	doc := clone(stored)
	doc[field] = ""
	empty := classify("EMPTY", put(doc))
	mustRestore(t, field, put(clone(stored)))

	doc = clone(stored)
	delete(doc, field)
	omit := classify("OMIT", put(doc))
	mustRestore(t, field, put(clone(stored)))

	return behavior.EmptySemantics{Empty: empty, Omit: omit}
}

// blankValue reports whether a stored value is the empty form of its field:
// absent, JSON null, the empty string, the empty list, false, or zero. The
// controller spells a cleared field every one of those ways depending on the
// collection -- firewallgroup drops the key, trafficroutes stores null for a
// string and [] for a list, static-dns binds its numbers and its boolean to a
// fresh object and stores 0 and false -- and they all mean the same thing to
// a caller.
//
// The cost of covering the last two is that a field already sitting at zero
// cannot be told from one that was cleared, which is why
// storedEmptySemantics refuses a seed that does not carry a value.
func blankValue(v any) bool {
	switch t := v.(type) {
	case nil:
		return true
	case string:
		return t == ""
	case []any:
		return len(t) == 0
	case bool:
		return !t
	case float64:
		return t == 0
	}
	return false
}

// randomWireGuardKey returns a fresh base64-shaped 32-byte key, so create
// sweeps never collide on a previously-used one (PublicKeyUsedByAnotherUser
// masquerading as a required-field rejection is exactly the trap a prior
// measurement of this resource fell into and had to work around).
func randomWireGuardKey(t *testing.T) string {
	t.Helper()
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		t.Fatalf("crypto/rand: %v", err)
	}
	return base64.StdEncoding.EncodeToString(buf)
}

// lane names the harness a run is on, which is what decides the answers:
// the same Network release can behave differently inside UniFi OS.
func lane() string {
	if h := os.Getenv("UNIFI_TEST_HARNESS"); h != "" {
		return h
	}
	return "network"
}

// verdict reduces a write's reply to what the facts below record: stored,
// or rejected with the controller's reason.
func verdict(status int, body any) string {
	if status/100 == 2 {
		return "stored"
	}
	// v2 endpoints carry the reason as a top-level code, which v1ErrCode
	// does not read (it answers "no reason given"), so look there first.
	if m, _ := body.(map[string]any); m != nil {
		if code, _ := m["code"].(string); code != "" {
			return fmt.Sprintf("rejected %d %s", status, code)
		}
	}
	if code := v1ErrCode(body); code != "" {
		return fmt.Sprintf("rejected %d %s", status, code)
	}
	return fmt.Sprintf("rejected %d", status)
}

// skipUnmeasured ends a probe that cannot measure here. When recording it fails:
// the previous release's answers would pass for this one's.
func skipUnmeasured(t *testing.T, format string, args ...any) {
	t.Helper()
	if behaviorWriteRequested() {
		t.Fatalf("not measured: "+format, args...)
	}
	t.Skipf(format, args...)
}

// mustJudge stops the probe unless the answer to a write without field, or with
// it empty, was about that write.
func mustJudge(t *testing.T, field string, status int, body any) {
	t.Helper()
	code := strings.TrimPrefix(verdict(status, body), fmt.Sprintf("rejected %d ", status))
	if err := probe.Judged(field, status, code); err != nil {
		t.Fatal(err)
	}
}

// mustRestore puts the seed back; the next measurement starts from it.
func mustRestore(t *testing.T, field string, status int) {
	t.Helper()
	if status/100 != 2 {
		t.Fatalf("the document could not be restored after the probe of %s: HTTP %d", field, status)
	}
}

// refusedOutcome is behavior.OutcomeRefused for an answer that refused the
// write. Any other failure would be published as the controller's rule.
func refusedOutcome(t *testing.T, status int, code string, sent any, secret bool) string {
	t.Helper()
	if !probe.Refused(status, code) {
		t.Fatalf("a write answered HTTP %d %s, which measures nothing", status, code)
	}
	return behavior.OutcomeRefused(status, code, sent, secret)
}

// wantMoved fails unless a patch changed these fields of an object and no other.
func wantMoved(t *testing.T, before, after any, fields ...string) {
	t.Helper()
	if moved, err := probe.Moved(before, after); err != nil || !slices.Equal(moved, fields) {
		t.Errorf("the patch changed %v, want %v (%v): before %s, after %s", moved, fields, err, jsonText(before), jsonText(after))
	}
}

// checkFacts compares what a probe saw with the answers recorded for this
// lane. A case missing from the recording fails as UNPINNED.
func checkFacts(t *testing.T, probe string, running string, got map[string]string, recorded map[string]map[string]string) {
	t.Helper()
	for _, k := range sortedKeys(got) {
		t.Logf("FACT %s [%s, Network %s] %s: %s", probe, lane(), running, k, got[k])
	}
	want, ok := recorded[lane()]
	if !ok {
		t.Errorf("UNPINNED %s on lane %s (Network %s): record %v", probe, lane(), running, got)
		return
	}
	for _, k := range sortedKeys(got) {
		if w, ok := want[k]; !ok {
			t.Errorf("UNPINNED %s on lane %s: %s = %q", probe, lane(), k, got[k])
		} else if !strings.HasPrefix(got[k], w) {
			t.Errorf("%s on lane %s: %s = %q, recorded %q", probe, lane(), k, got[k], w)
		}
	}
}

func sortedKeys(m map[string]string) []string {
	return slices.Sorted(maps.Keys(m))
}

// plainNumber formats a decoded JSON number as an integer when it is one:
// encoding/json reads it as a float64, which %v prints as 2.147483647e+09.
func plainNumber(v any) string {
	if f, ok := v.(float64); ok && f == float64(int64(f)) {
		return strconv.FormatInt(int64(f), 10)
	}
	return fmt.Sprint(v)
}

// applicabilityCandidate is one field the probes write, with the values
// derived for it: the first is written, the second is the different value a
// read-only check writes. A field with no values carries why. invalid is a
// value of the same JSON type the field's pattern refuses, or, when there
// is none, noInvalid says why.
type applicabilityCandidate struct {
	wire       string
	values     []any
	unmeasured string
	invalid    any
	noInvalid  string
}

// networkDefinitionsPath picks the field definitions of the release
// running: the floor's tracked copy, or the captured release's staged by
// generation, falling back to the merged definitions of both, whose extra
// fields the captured release then simply does not store.
func networkDefinitionsPath(root, running string) string {
	floor, _ := os.ReadFile(filepath.Join(root, "schemas", "FLOOR_VERSION"))
	if strings.TrimSpace(string(floor)) == running {
		return filepath.Join(root, "schemas", "floor", "fields", "NetworkConf.json")
	}
	staged := filepath.Join(root, "schemas", "fields", "NetworkConf.json")
	if _, err := os.Stat(staged); err == nil {
		return staged
	}
	return filepath.Join(root, "schemas", "union", "fields", "NetworkConf.json")
}

// applicabilityValues derives up to two different values for a field from
// its definition, or says why none can be.
func applicabilityValues(def any, typ reflect.Type) ([]any, string) {
	switch d := def.(type) {
	case map[string]any:
		return nil, "an object; no single value follows from its patterns"
	case []any:
		if len(d) != 1 {
			return nil, "a list definition without one element pattern"
		}
		pattern, ok := d[0].(string)
		if !ok {
			return nil, "a list of objects; no single value follows from its patterns"
		}
		values, why := stringValues(pattern)
		var lists []any
		for _, v := range values {
			lists = append(lists, []any{v})
		}
		return lists, why
	case string:
		kind := reflect.String
		if typ != nil {
			kind = typ.Kind()
		} else if alts, ok := probe.Alternatives(d); ok && slices.Contains(alts, "true") && slices.Contains(alts, "false") {
			kind = reflect.Bool
		}
		switch kind {
		case reflect.Bool:
			return []any{true, false}, ""
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			return intValues(d)
		case reflect.String:
			values, why := stringValues(d)
			out := make([]any, len(values))
			for i, v := range values {
				out[i] = v
			}
			return out, why
		}
		return nil, fmt.Sprintf("a %s field with a string pattern", kind)
	}
	return nil, fmt.Sprintf("a definition of type %T", def)
}

// stringValues derives string values: "probe" where the pattern allows it
// or there is none, an enumeration's first alternatives, or samples.
func stringValues(pattern string) ([]string, string) {
	if pattern == "" {
		return []string{"probe", "probe2"}, ""
	}
	if match, readable := probe.Matches(pattern, "probe"); readable && match {
		if again, _ := probe.Matches(pattern, "probe2"); again {
			return []string{"probe", "probe2"}, ""
		}
		return []string{"probe"}, ""
	}
	if alts, ok := probe.Alternatives(pattern); ok {
		return alts[:min(2, len(alts))], ""
	}
	first, err := probe.Sample(pattern, 0)
	if err != nil {
		return nil, err.Error()
	}
	out := []string{first}
	if second, err := probe.Sample(pattern, 1); err == nil && second != first {
		out = append(out, second)
	}
	return out, ""
}

// intValues derives integers: an enumeration's first two alternatives, or
// samples, with one more than the first as the second value when the
// samples agree and the pattern allows it.
func intValues(pattern string) ([]any, string) {
	if pattern == "" {
		return nil, "an integer with no pattern"
	}
	var texts []string
	if alts, ok := probe.Alternatives(pattern); ok {
		texts = alts[:min(2, len(alts))]
	} else {
		first, err := probe.Sample(pattern, 0)
		if err != nil {
			return nil, err.Error()
		}
		texts = []string{first}
		if second, err := probe.Sample(pattern, 1); err == nil && second != first {
			texts = append(texts, second)
		}
	}
	var out []any
	for _, text := range texts {
		n, err := strconv.ParseInt(text, 10, 64)
		if err != nil {
			return nil, fmt.Sprintf("the pattern's value %q is not an integer", text)
		}
		out = append(out, n)
	}
	if len(out) == 1 {
		next := out[0].(int64) + 1
		if match, _ := probe.Matches(pattern, strconv.FormatInt(next, 10)); match {
			out = append(out, next)
		}
	}
	return out, ""
}

// notServed ends a write-contract probe on a release that no longer serves
// the collection: a known-good create is refused, or answered with no id.
// Network 11.0.104 does both (dpiapp, dpigroup and firewallrule answer ok and
// store nothing; wlangroup refuses; channelplan answers 500), and those are
// facts about the release to record, not probe failures.
//
// Under BEHAVIOR_WRITE it files observed as the resource's NotServed write
// contract. Otherwise it compares against what the artifact recorded, fails
// when the release used to serve the collection or the reply changed, and
// stops the test when the recorded outcome repeated.
func notServed(ctx context.Context, t *testing.T, s *livetest.Session, site, resource, observed string) {
	t.Helper()
	root := fields.ModuleRoot()
	running := runningControllerVersion(ctx, t, s, site)
	if behaviorWriteRequested() {
		mergeBehaviorArtifact(t, root, running, func(a *behavior.Artifact) {
			if a.Writes == nil {
				a.Writes = map[string]behavior.WriteContract{}
			}
			putWrite(a, resource, behavior.WriteContract{NotServed: observed})
		})
		t.Skipf("%s is not served on %s: %s\n%s%s", resource, running, observed, behavior.RecordedMarker, t.Name())
	}
	art, _, err := behavior.Load(root)
	if err != nil {
		t.Fatalf("load %s: %v", behavior.Active(), err)
	}
	recorded := art.Writes[resource].NotServed
	switch {
	case recorded == "":
		t.Fatalf("%s is not served on %s (%s), but %s records it as served; re-measure with BEHAVIOR_WRITE=1",
			resource, running, observed, behavior.Active())
	case recorded != observed:
		t.Fatalf("%s is still not served on %s, but the reply changed: recorded %q, now %q",
			resource, running, recorded, observed)
	}
	t.Skipf("%s is not served on %s, as recorded: %s", resource, running, observed)
}

// skipWhereNotServed stops a test of resource on a release whose artifact
// records the collection as not served. It reads the artifact for the
// release actually running, so a test that measures firewall rules still
// runs everywhere they exist.
func skipWhereNotServed(ctx context.Context, t *testing.T, s *livetest.Session, site, resource string) {
	t.Helper()
	root := fields.ModuleRoot()
	running := runningControllerVersion(ctx, t, s, site)
	if err := behavior.SelectFor(root, running); err != nil {
		return
	}
	art, _, err := behavior.Load(root)
	if err != nil {
		t.Fatalf("load %s: %v", behavior.Active(), err)
	}
	if why := art.Writes[resource].NotServed; why != "" {
		t.Skipf("%s is not served on %s: %s", resource, running, why)
	}
}

// withoutFactFields strips the fact fields another probe owns from a write contract.
func withoutFactFields(w behavior.WriteContract) behavior.WriteContract {
	return w.WithoutFacts()
}

// putWrite records a write-contract probe's measurement for resource,
// keeping the fact fields another probe recorded there.
func putWrite(a *behavior.Artifact, resource string, contract behavior.WriteContract) {
	if a.Writes == nil {
		a.Writes = map[string]behavior.WriteContract{}
	}
	contract = contract.KeepFacts(a.Writes[resource])
	a.Writes[resource] = contract
}

func strPtr(s string) *string { return &s }

// valueOf reads a field the controller may have left out.
func valueOf[T any](p *T) (v T) {
	if p != nil {
		v = *p
	}
	return v
}

func ptrInt64(v int64) *int64 { return &v }
