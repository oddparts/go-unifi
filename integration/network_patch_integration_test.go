//go:build integration

package unifi_test

import (
	"testing"
	"time"

	"oddparts.dev/go-unifi/integration/livetest"
	. "oddparts.dev/go-unifi/unifi"
)

// A guarded network rejects a write that names no dhcpd_ip_1; a patch names
// only what it changes, so this asks whether the stored slot satisfies that.
func TestIntegrationPatchGuardedNetwork(t *testing.T) {
	ctx, c, _ := livetest.MutatingHarness(t, 10*time.Minute)

	const trusted = "10.98.93.2"
	api := harnessClient(ctx, t, c)
	created, err := api.CreateNetworkLAN(ctx, c.Site, &LANCreate{
		Name:             strPtr("patch-guarded"),
		Enabled:          true,
		IPSubnet:         strPtr("10.98.93.1/24"),
		VLAN:             new(int64(193)),
		VLANEnabled:      true,
		DHCPDEnabled:     true,
		DHCPguardEnabled: true,
		DHCPDIP1:         trusted,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	t.Cleanup(func() { _ = api.DeleteNetwork(ctx, c.Site, created.ID, "patch-guarded") })

	if _, err := api.PatchNetworkLAN(ctx, c.Site, created.ID, &LANPatch{Name: Set("patch-guarded-renamed")}); err != nil {
		t.Fatalf("rename-only patch of a guarded network: %v", err)
	}
	after, err := api.GetNetwork(ctx, c.Site, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if after.Name == nil || *after.Name != "patch-guarded-renamed" || !valueOf(after.DHCPguardEnabled) || valueOf(after.DHCPDIP1) != trusted {
		t.Errorf("after the patch: name %v, guard %v, dhcpd_ip_1 %q", after.Name, valueOf(after.DHCPguardEnabled), valueOf(after.DHCPDIP1))
	}
}
