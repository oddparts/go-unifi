//go:build integration

package unifi_test

import (
	"cmp"
	"context"
	"slices"
	"testing"
	"time"

	"oddparts.dev/go-unifi/integration/livetest"
	. "oddparts.dev/go-unifi/unifi"
)

// TestIntegrationFirewallPolicyReorder swaps two policies of one zone pair and
// reads the order back from their index.
func TestIntegrationFirewallPolicyReorder(t *testing.T) {
	ctx, c, _ := livetest.MutatingHarness(t, 10*time.Minute)
	api := harnessClient(ctx, t, c)
	zones := migrateWithClient(ctx, t, api, c.Site)
	src, dst := zones["internal"], zones["external"]

	create := func(name string) *FirewallPolicy {
		t.Helper()
		p, err := api.CreateFirewallPolicy(ctx, c.Site, &FirewallPolicy{
			Name: new(name), Enabled: new(true), Action: new("BLOCK"), Protocol: new("all"), Version: new("BOTH"),
			ConnectionStateType: new("ALL"), Schedule: &FirewallPolicySchedule{Mode: new("ALWAYS")},
			Source:      &FirewallPolicySource{ZoneID: new(src), MatchingTarget: new("ANY")},
			Destination: &FirewallPolicyDestination{ZoneID: new(dst), MatchingTarget: new("ANY")},
		})
		if err != nil {
			t.Fatalf("create %s: %v", name, err)
		}
		t.Cleanup(func() { api.DeleteFirewallPolicy(context.WithoutCancel(ctx), c.Site, p.ID) }) //nolint:errcheck
		return p
	}
	first, second := create("probe-order-1"), create("probe-order-2")

	ordered := func() []string {
		t.Helper()
		policies, err := api.ListFirewallPolicy(ctx, c.Site)
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		policies = slices.DeleteFunc(policies, func(p FirewallPolicy) bool { return p.ID != first.ID && p.ID != second.ID })
		slices.SortFunc(policies, func(a, b FirewallPolicy) int {
			if a.Index == nil || b.Index == nil {
				t.Fatalf("a policy has no index: %+v %+v", a, b)
			}
			return cmp.Compare(*a.Index, *b.Index)
		})
		var ids []string
		for _, p := range policies {
			ids = append(ids, p.ID)
		}
		return ids
	}

	for _, want := range [][]string{{second.ID, first.ID}, {first.ID, second.ID}} {
		if _, err := api.ReorderFirewallPolicies(ctx, c.Site, &FirewallPolicyOrder{
			SourceZoneID: src, DestinationZoneID: dst, BeforePredefinedIDs: want,
		}); err != nil {
			t.Fatalf("reorder: %v", err)
		}
		if got := ordered(); !slices.Equal(got, want) {
			t.Errorf("order by index = %v, want %v", got, want)
		}
	}
}
