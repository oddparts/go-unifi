//go:build integration

package unifi_test

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"oddparts.dev/go-unifi/integration/livetest"
	. "oddparts.dev/go-unifi/unifi"
)

// TestIntegrationACLRuleRoundTrip creates, patches, reorders and deletes ACL
// rules, and fails on any field the controller does not keep.
func TestIntegrationACLRuleRoundTrip(t *testing.T) {
	ctx, c, s := livetest.MutatingHarness(t, 10*time.Minute)
	api := harnessClient(ctx, t, c)
	lan := defaultLANNetworkID(ctx, t, s, c.Site)

	create := func(name string, index int64) *ACLRule {
		t.Helper()
		rule, err := api.CreateACLRule(ctx, c.Site, &ACLRule{
			Name: new(name), Enabled: new(true), Type: new("IPV4"), Action: new("BLOCK"), IPACLProtocol: new("ALL"), ACLIndex: &index,
			TrafficSource:      &ACLRuleTrafficSource{Type: new("NETWORK"), NetworkIDs: []string{lan}},
			TrafficDestination: &ACLRuleTrafficDestination{Type: new("IP_OR_SUBNET"), IPsOrSubnets: []string{"192.0.2.0/24"}},
		})
		if err != nil {
			t.Fatalf("create %s: %v", name, err)
		}
		t.Cleanup(func() { api.DeleteACLRule(context.WithoutCancel(ctx), c.Site, rule.ID) }) //nolint:errcheck
		return rule
	}
	first, second := create("probe-acl-1", 0), create("probe-acl-2", 1)

	before, err := api.GetACLRule(ctx, c.Site, first.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if _, err := api.PatchACLRule(ctx, c.Site, first.ID, &ACLRulePatch{
		TrafficDestination: Set(ACLRuleTrafficDestinationPatch{IPsOrSubnets: SetSlice([]string{"198.51.100.0/24"})}),
	}); err != nil {
		t.Fatalf("patch: %v", err)
	}
	got, err := api.GetACLRule(ctx, c.Site, first.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if valueOf(got.Name) != "probe-acl-1" || got.TrafficDestination == nil || valueOf(got.TrafficDestination.Type) != "IP_OR_SUBNET" ||
		len(got.TrafficDestination.IPsOrSubnets) != 1 || got.TrafficDestination.IPsOrSubnets[0] != "198.51.100.0/24" ||
		got.TrafficSource == nil || !slices.Equal(got.TrafficSource.NetworkIDs, []string{lan}) {
		t.Errorf("after the patch: %+v", got)
	}
	wantMoved(t, before, got, "traffic_destination")

	if _, err := api.ReorderACLRules(ctx, c.Site, []ACLRuleIndex{{ID: second.ID, ACLIndex: 0}, {ID: first.ID, ACLIndex: 1}}); err != nil {
		t.Fatalf("reorder: %v", err)
	}
	for id, want := range map[string]int64{second.ID: 0, first.ID: 1} {
		got, err := api.GetACLRule(ctx, c.Site, id)
		if err != nil {
			t.Fatalf("get %s: %v", id, err)
		}
		if got.ACLIndex == nil || *got.ACLIndex != want {
			t.Errorf("rule %s: acl_index = %v, want %d", valueOf(got.Name), got.ACLIndex, want)
		}
	}

	if err := api.DeleteACLRule(ctx, c.Site, first.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := api.GetACLRule(ctx, c.Site, first.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("reading the rule after its delete: %v, want ErrNotFound", err)
	}
}
