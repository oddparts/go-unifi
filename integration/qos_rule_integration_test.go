//go:build integration

package unifi_test

import (
	"cmp"
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"oddparts.dev/go-unifi/integration/livetest"
	. "oddparts.dev/go-unifi/unifi"
)

// TestIntegrationQOSRuleRoundTrip creates, patches, reorders and deletes QoS
// rules, and fails on any field the controller does not keep.
func TestIntegrationQOSRuleRoundTrip(t *testing.T) {
	ctx, c, s := livetest.MutatingHarness(t, 10*time.Minute)
	api := harnessClient(ctx, t, c)
	wan := ensureWANNetwork(ctx, t, s, c.Site)

	create := func(name string) *QOSRule {
		t.Helper()
		rule, err := api.CreateQOSRule(ctx, c.Site, &QOSRule{
			Name: new(name), Enabled: new(true), Objective: new("LIMIT"), WANOrVPNNetwork: new(wan),
			DownloadLimitKbps: new(int64(10000)), UploadLimitKbps: new(int64(5000)),
			DownloadBurst: new("OFF"), UploadBurst: new("OFF"),
			Schedule:    &QOSRuleSchedule{Mode: new("ALWAYS")},
			Source:      &QOSRuleSource{MatchingTarget: new("ANY")},
			Destination: &QOSRuleDestination{MatchingTarget: new("ANY"), PortMatchingType: new("ANY")},
		})
		if err != nil {
			t.Fatalf("create %s: %v", name, err)
		}
		t.Cleanup(func() { api.DeleteQOSRule(context.WithoutCancel(ctx), c.Site, rule.ID) }) //nolint:errcheck
		return rule
	}
	first, second := create("probe-qos-1"), create("probe-qos-2")

	before, err := api.GetQOSRule(ctx, c.Site, first.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if _, err := api.PatchQOSRule(ctx, c.Site, first.ID, &QOSRulePatch{DownloadLimitKbps: Set(int64(20000))}); err != nil {
		t.Fatalf("patch: %v", err)
	}
	got, err := api.GetQOSRule(ctx, c.Site, first.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.DownloadLimitKbps == nil || *got.DownloadLimitKbps != 20000 || valueOf(got.Name) != "probe-qos-1" ||
		valueOf(got.Objective) != "LIMIT" || got.Destination == nil || valueOf(got.Destination.PortMatchingType) != "ANY" ||
		valueOf(got.UploadLimitKbps) != 5000 {
		t.Errorf("after the patch: %+v", got)
	}
	wantMoved(t, before, got, "download_limit_kbps")

	if _, err := api.ReorderQOSRules(ctx, c.Site, []string{second.ID, first.ID}); err != nil {
		t.Fatalf("reorder: %v", err)
	}
	rules, err := api.ListQOSRule(ctx, c.Site)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	index := func(r QOSRule) int64 {
		if r.Index == nil {
			t.Fatalf("rule %s has no index", r.ID)
		}
		return *r.Index
	}
	slices.SortFunc(rules, func(a, b QOSRule) int { return cmp.Compare(index(a), index(b)) })
	var order []string
	for _, r := range rules {
		if r.ID == first.ID || r.ID == second.ID {
			order = append(order, r.ID)
		}
	}
	if !slices.Equal(order, []string{second.ID, first.ID}) {
		t.Errorf("order by index = %v, want %v", order, []string{second.ID, first.ID})
	}

	if err := api.DeleteQOSRule(ctx, c.Site, first.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := api.GetQOSRule(ctx, c.Site, first.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("reading the rule after its delete: %v, want ErrNotFound", err)
	}
}
