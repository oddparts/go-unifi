package unifi

import (
	"encoding/json"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"oddparts.dev/go-unifi/internal/probe"
)

// TestRedactSensitivePayload guards that secrets embedded in a request body are
// not leaked when the body is included in an error message
// (ubiquiti-community/terraform-provider-unifi#256).
func TestRedactSensitivePayload(t *testing.T) {
	const (
		wgKey     = "fake-wireguard-key-value"
		pass      = "fake-passphrase-value"
		ipsecPSK  = "fake-ipsec-psk-value"
		radiusSec = "fake-radius-secret-value"
		pw        = "fake-password-value"
	)
	body := []byte(`{
		"name": "wgadmin",
		"purpose": "vpn-server",
		"x_wireguard_private_key": "` + wgKey + `",
		"x_passphrase": "` + pass + `",
		"x_ipsec_pre_shared_key": "` + ipsecPSK + `",
		"vlan": 50,
		"nested": {"radius_secret": "` + radiusSec + `", "ok": "keep"},
		"list": [{"password": "` + pw + `"}]
	}`)

	out := redactBody(body, nil)

	for _, leak := range []string{wgKey, pass, ipsecPSK, radiusSec, pw} {
		if strings.Contains(out, leak) {
			t.Errorf("redacted payload still leaks %q: %s", leak, out)
		}
	}

	// Non-sensitive fields must survive.
	var m map[string]any
	if err := json.Unmarshal([]byte(out), &m); err != nil {
		t.Fatalf("redacted payload is not valid JSON: %v\n%s", err, out)
	}
	if m["purpose"] != "vpn-server" || m["vlan"] != float64(50) {
		t.Errorf("fields the controller does not list as sensitive were lost: purpose %v, vlan %v", m["purpose"], m["vlan"])
	}
	// name is on the controller's sensitive list, as an anonymization entry,
	// so it is redacted from error text along with the secrets.
	if m["name"] != "REDACTED" {
		t.Errorf("name, which the controller lists as sensitive, was not redacted: %v", m["name"])
	}
	if m["x_wireguard_private_key"] != "REDACTED" {
		t.Errorf("private key not redacted: %v", m["x_wireguard_private_key"])
	}
	if nested, ok := m["nested"].(map[string]any); !ok || nested["ok"] != "keep" {
		t.Errorf("nested non-sensitive value lost: %v", m["nested"])
	}
}

// TestRedactCoversTheControllersOwnSensitiveFields is the case the test above
// could not have caught: it uses five secrets whose names happen to match the
// six hand-written substrings, so it passed while every OpenVPN private key
// printed in full.
//
// The controller publishes sensitive_metadata.json. Of the 64 field names it
// marks sensitive, the substring list matched 13. x_ca_key, x_server_key,
// x_shared_client_key and x_dh_key -- the whole OpenVPN key set -- were
// among the 51 that did not, as were the SSH password hashes, the SSO and API
// tokens and the SIM PIN. wireguard_client_preshared_key missed by a single
// underscore against "pre_shared_key".
//
// The set is derived from that metadata now. This pins both directions,
// because a redactor that hides the object's name makes the error
// undiagnosable and gains nothing.
func TestRedactCoversTheControllersOwnSensitiveFields(t *testing.T) {
	secrets := []string{
		"x_ca_key", "x_server_key", "x_shared_client_key", "x_dh_key",
		"x_ssh_md5passwd", "x_ssh_sha512passwd", "x_sso_token", "x_api_token",
		"lte_sim_pin", "x_stripe_api_key", "google_maps_api_key", "auth_token",
		"wireguard_client_preshared_key", "wireguard_client_private_key",
		"x_iapp_key", "zone_key", "x_mgmt_key", "x_ble_adopt_key",
	}
	keep := []string{"name", "desc", "hostname", "purpose", "ip_subnet"}

	payload := map[string]any{
		"nested": map[string]any{"x_server_key": "SUPERSECRET"},
		"list":   []any{map[string]any{"x_ca_key": "SUPERSECRET"}},
	}
	for _, k := range secrets {
		payload[k] = "SUPERSECRET"
	}
	for _, k := range keep {
		payload[k] = "diagnostic-value"
	}
	body, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}

	out := redactBody(body, nil)
	if strings.Contains(out, "SUPERSECRET") {
		for _, k := range secrets {
			if !isSensitiveKey(k) {
				t.Errorf("%s is not redacted; it prints in full in every non-2xx error", k)
			}
		}
		t.Fatalf("secret material survived redaction:\n%s", out)
	}
	for _, k := range keep {
		if !strings.Contains(out, k) {
			t.Errorf("%s vanished from the payload; an error that hides it is not diagnosable", k)
		}
	}
	if !strings.Contains(out, "diagnostic-value") {
		t.Error("every non-secret value was redacted; the error carries no diagnostic content")
	}
}

// An empty generated set silently reduces redaction to the substring fallback,
// which is where the defect was, and every other test here would still pass.
func TestSensitiveWireFieldsReachTheClient(t *testing.T) {
	if len(sensitiveWireFields) < 20 {
		t.Fatalf("sensitiveWireFields has %d entries; the generated set is not reaching the client",
			len(sensitiveWireFields))
	}
	for _, want := range []string{"x_ca_key", "x_server_key", "x_dh_key", "x_shared_client_key"} {
		if !sensitiveWireFields[want] {
			t.Errorf("%s missing from the generated set", want)
		}
	}
}

// TestSensitiveFormsAgree ties the exported per-collection declaration to the
// flat set the redactor consults. Both are emitted from one pass today, but
// this is what keeps an emitter edit from quietly splitting them into two
// definitions of "secret" -- one consumers derive from, one the redactor uses.
func TestSensitiveFormsAgree(t *testing.T) {
	// 8 of the metadata's 17 collections declare actual secrets; the other 9
	// carry only anonymization entries and are filtered out. Pin presence by
	// known members rather than a guessed count.
	if len(SensitiveFieldsByCollection) == 0 {
		t.Fatal("SensitiveFieldsByCollection is empty; the export is not populated")
	}
	for collection, field := range map[string]string{
		"device":     "x_authkey",
		"dynamicdns": "x_password", //nolint:misspell // the controller collection name
		"setting":    "x_ssh_password",
	} {
		found := false
		for _, f := range SensitiveFieldsByCollection[collection] {
			if f == field {
				found = true
			}
		}
		if !found {
			t.Errorf("%s.%s missing from the export", collection, field)
		}
	}
	union := map[string]bool{}
	for collection, fields := range SensitiveFieldsByCollection {
		if len(fields) == 0 {
			t.Errorf("collection %q declares no fields; an empty entry is noise", collection)
		}
		for _, f := range fields {
			union[f] = true
			if !probe.HoldsSecret(f, "") {
				t.Errorf("a probe would record the value of %s.%s", collection, f)
			}
			if !sensitiveWireFields[f] {
				t.Errorf("%s.%s is exported as sensitive but the redactor does not know it", collection, f)
			}
		}
	}
	// The reverse no longer holds: the redactor takes every field the
	// controller lists, anonymization-only entries included, while the export
	// keeps only the secrets. TestRedactorCoversEveryControllerSensitiveField
	// holds the redactor to the controller's whole list.
}

// TestRedactWireGuardPeerPresharedKey pins the peer's pre-shared key on the
// redaction list. The controller returns it in clear text, and the batch
// endpoints take an array, so a failed peer write would otherwise print the
// key inside the error's echo of the body.
func TestRedactWireGuardPeerPresharedKey(t *testing.T) {
	if !sensitiveWireFields["preshared_key"] {
		t.Error("preshared_key is not on the exact-name redaction list")
	}
	if !slices.Contains(SensitiveFieldsByCollection["wireguardpeer"], "preshared_key") {
		t.Errorf("SensitiveFieldsByCollection[wireguardpeer] = %v, want preshared_key", SensitiveFieldsByCollection["wireguardpeer"])
	}

	const psk = "dGhpcy1pcy1hLWZha2UtcHNrLW9mLTMyLWJ5dGVzISE="
	body, err := json.Marshal([]WireGuardPeer{{Name: new("laptop"), InterfaceIP: new("10.199.0.9"), PresharedKey: new(psk)}})
	if err != nil {
		t.Fatal(err)
	}
	out := redactBody(body, nil)
	if strings.Contains(out, psk) {
		t.Errorf("redacted peer body still carries the pre-shared key: %s", out)
	}
	if !strings.Contains(out, "10.199.0.9") {
		t.Errorf("redaction removed the peer's interface address too, which the controller does not list: %s", out)
	}
}

// TestRedactorCoversEveryControllerSensitiveField fails if a value of any
// field the controller's sensitive_metadata.json lists reaches error text.
// It reads the controller's own file rather than the generated set, so a
// filter between the two -- like the secret-name rule that once left x_wep
// and x_ssh_hostkey in errors -- cannot pass it by agreeing with itself.
func TestRedactorCoversEveryControllerSensitiveField(t *testing.T) {
	for _, release := range []string{"", "floor/"} {
		path := "../schemas/" + release + "metadata/sensitive_metadata.json"
		t.Run(path, func(t *testing.T) { testRedactorCovers(t, path) })
	}
}

func testRedactorCovers(t *testing.T, path string) {
	raw, err := os.ReadFile(path)
	if os.IsNotExist(err) && os.Getenv("UNIFI_TEST_REQUIRE") == "" {
		t.Skip("no extracted definitions: run .github/scripts/fetch-locked-artifacts.sh <store> and " +
			"GO_UNIFI_CONTENT_STORE=<store> go generate ./...")
	}
	if err != nil {
		t.Fatal(err)
	}
	var file map[string]json.RawMessage
	if err := json.Unmarshal(raw, &file); err != nil {
		t.Fatal(err)
	}
	names := map[string]bool{}
	for _, section := range []string{"sensitive_db_fields_by_collection", "sensitive_distinct_db_fields_by_collection"} {
		var bySection map[string]any
		if err := json.Unmarshal(file[section], &bySection); err != nil {
			t.Fatalf("decode %s: %v", section, err)
		}
		for _, v := range bySection {
			list, ok := v.([]any)
			if !ok {
				list = []any{v}
			}
			for _, f := range list {
				parts := strings.Split(f.(string), ".")
				names[parts[len(parts)-1]] = true
			}
		}
	}
	if len(names) < 20 {
		t.Fatalf("read %d names from %s; the file is not being parsed", len(names), path)
	}
	top := map[string]any{}
	nested := map[string]any{}
	for name := range names {
		top[name] = "leak-top-" + name
		nested[name] = "leak-nested-" + name
	}
	top["list"] = []any{nested}
	body, err := json.Marshal(top)
	if err != nil {
		t.Fatal(err)
	}
	out := redactBody(body, nil)
	for _, name := range slices.Sorted(maps.Keys(names)) {
		if strings.Contains(out, "leak-top-"+name) || strings.Contains(out, "leak-nested-"+name) {
			t.Errorf("%s (listed sensitive in %s) reaches error text", name, path)
		}
	}
}
