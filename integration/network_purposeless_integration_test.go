//go:build integration

// integration/network_purposeless_integration_test.go
package unifi_test

import (
	"context"
	"testing"
	"time"

	"oddparts.dev/go-unifi/integration/livetest"
	. "oddparts.dev/go-unifi/unifi"
)

// TestIntegrationNetworkWithNoPurposeCanBePatched asks whether the client can
// change a network that has no purpose.
//
// Measured on 10.6.101: a create whose body names no "purpose" key at all is
// accepted (HTTP 200), and neither the create response nor a later GET
// carries a "purpose" key either.
//
// This SDK does not create such a network -- every create sends the key -- so
// this client has to survive documents it did not write.
func TestIntegrationNetworkWithNoPurposeCanBePatched(t *testing.T) {
	ctx, c, s := livetest.MutatingHarness(t, 15*time.Minute)
	client := harnessClient(ctx, t, c)

	path := "/api/s/" + c.Site + "/rest/networkconf"
	seed := map[string]any{
		"name": "no-purpose-rt", "enabled": true,
		"ip_subnet": "10.79.5.1/24", "vlan_enabled": true, "vlan": 795,
		"networkgroup": "LAN",
	}
	body, status, err := s.PostJSON(ctx, path, seed)
	mustTransport(t, err)
	if status != 200 {
		t.Fatalf("a purposeless create is the whole premise of this test; it was rejected (HTTP %d): %v", status, body)
	}
	created := firstData(t, body)
	id := objectID(created)
	if id == "" {
		t.Fatalf("no id in create response: %v", created)
	}
	defer s.DeleteJSON(context.WithoutCancel(ctx), path+"/"+id) //nolint:errcheck

	if _, has := created["purpose"]; has {
		t.Fatalf("the create response already carries a purpose key (%v); "+
			"this harness no longer reproduces the case this test measures", created["purpose"])
	}

	read := storedReader(ctx, t, s, c.Site, "networkconf", id)
	baseline := read()

	net, err := client.GetNetwork(ctx, c.Site, id)
	if err != nil {
		t.Fatalf("GetNetwork: %v", err)
	}
	if valueOf(net.Purpose) != "" {
		t.Fatalf("expected Purpose to decode as the empty string, got %q", valueOf(net.Purpose))
	}

	// The rename must land without disturbing anything else or the
	// still-absent purpose.
	if _, err := client.PatchNetworkLAN(ctx, c.Site, id, &LANPatch{Name: Set("no-purpose-rt-renamed")}); err != nil {
		t.Fatalf("renaming a purposeless network: %v", err)
	}

	afterRename := read()
	if got, _ := afterRename["name"].(string); got != "no-purpose-rt-renamed" {
		t.Errorf("rename did not land: name is %q", got)
	}
	for wire, want := range baseline {
		if wire == "name" || wire == "purpose" {
			continue
		}
		if got, ok := afterRename[wire]; !ok || !jsonEqual(got, want) {
			t.Errorf("renaming changed %s: was %v, now %v (present=%v)", wire, want, got, ok)
		}
	}
	if _, has := afterRename["purpose"]; has {
		t.Errorf("renaming invented a purpose key (%v) where none was stored", afterRename["purpose"])
	}
}
