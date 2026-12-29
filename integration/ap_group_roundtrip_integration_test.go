//go:build integration

// integration/ap_group_roundtrip_integration_test.go
package unifi_test

import (
	"testing"
	"time"

	"oddparts.dev/go-unifi/integration/livetest"
	. "oddparts.dev/go-unifi/unifi"
)

// TestIntegrationAPGroupPatch checks that the site's default AP group can be
// written.
//
// The v2 endpoint replaces the object, so a patch sends the stored one back.
// Two things made that impossible, both measured on 10.4.57:
//
//   - device_macs as null is refused with "deviceMACs: must not be null".
//   - the default group carries attr_hidden_id and attr_no_delete, and the
//     write DTO rejects both -- "hiddenId: must be null", "nonDeletable: must
//     be false". A group created by the test would not carry them.
func TestIntegrationAPGroupPatch(t *testing.T) {
	ctx, c, s := livetest.MutatingHarness(t, 10*time.Minute)

	api := harnessClient(ctx, t, c)

	id := firstAPGroupID(ctx, t, s, c.Site)
	if id == "" {
		t.Skip("no AP group on this controller to round-trip")
	}

	group, err := api.GetAPGroup(ctx, c.Site, id)
	if err != nil {
		t.Fatalf("read the default AP group: %v", err)
	}
	if _, err := api.PatchAPGroup(ctx, c.Site, id, &APGroupPatch{DeviceMacs: SetSlice(group.DeviceMacs)}); err != nil {
		t.Fatalf("writing the default AP group's own members back failed: %v\n\n"+
			"Check that device_macs still marshals as [] rather than null, and that the "+
			"envelope fields are still dropped from the write.", err)
	}
}
