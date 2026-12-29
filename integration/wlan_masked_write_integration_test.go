//go:build integration

// integration/wlan_masked_write_integration_test.go
package unifi_test

import (
	"testing"
	"time"

	"oddparts.dev/go-unifi/integration/livetest"
	. "oddparts.dev/go-unifi/unifi"
)

// TestIntegrationWLANPatchPreservesUnsetFields shows a rename leaving
// roaming_assistant_na_enabled alone. A write that sent every field once
// switched roaming assistant off on 10.4.57, on WLANs nobody had touched.
func TestIntegrationWLANPatchPreservesUnsetFields(t *testing.T) {
	ctx, c, s := livetest.MutatingHarness(t, 10*time.Minute)

	deps := probeDeps{apGroupID: firstAPGroupID(ctx, t, s, c.Site)}

	// The harness exposes a raw session; this test needs the real client,
	// because what is under test is how the client encodes a write.
	api := harnessClient(ctx, t, c)

	payload := wlanBase("patch-preserves", deps)
	payload["roaming_assistant_na_enabled"] = true
	body, status, err := s.PostJSON(ctx, "/api/s/"+c.Site+"/rest/wlanconf", payload)
	if err != nil || status != 200 {
		t.Fatalf("seed rejected (HTTP %d): %v %v", status, body, err)
	}
	created := firstData(t, body)
	id, _ := created["_id"].(string)
	if id == "" {
		t.Fatal("no _id on the created WLAN")
	}
	defer s.DeleteJSON(ctx, "/api/s/"+c.Site+"/rest/wlanconf/"+id) //nolint:errcheck
	if created["roaming_assistant_na_enabled"] != true {
		t.Fatal("seed did not store roaming_assistant_na_enabled")
	}

	if _, err := api.PatchWLAN(ctx, c.Site, id, &WLANPatch{Name: Set("patch-preserves-renamed")}); err != nil {
		t.Fatalf("PatchWLAN: %v", err)
	}

	fresh, status, err := s.GetJSON(ctx, "/api/s/"+c.Site+"/rest/wlanconf/"+id)
	if err != nil || status != 200 {
		t.Fatalf("re-read failed (HTTP %d): %v", status, err)
	}
	after := firstData(t, fresh)
	if got := after["roaming_assistant_na_enabled"]; got != true {
		t.Errorf("roaming_assistant_na_enabled = %v, want true: the patch did not set it", got)
	}
	// The rename has to land, or preservation was achieved by writing nothing.
	if got := after["name"]; got != "patch-preserves-renamed" {
		t.Errorf("name = %v, want patch-preserves-renamed", got)
	}
}
