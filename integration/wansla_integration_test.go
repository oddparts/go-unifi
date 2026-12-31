//go:build integration

package unifi_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"oddparts.dev/go-unifi/integration/livetest"
	. "oddparts.dev/go-unifi/unifi"
)

// TestIntegrationWANSLARoundTrip creates, patches and deletes a WAN SLA
// profile, and fails on any field the controller does not keep.
func TestIntegrationWANSLARoundTrip(t *testing.T) {
	ctx, c, _ := livetest.MutatingHarness(t, 10*time.Minute)
	api := harnessClient(ctx, t, c)

	// The classes require an alert and bound interval and time_period from 1.
	created, err := api.CreateWANSLA(ctx, c.Site, &WANSLA{
		Name: new("probe-sla"), MonitorHealthType: new("ALL"),
		Monitors: []WANSLAMonitors{{
			Type: new("ICMP"), Target: new("192.0.2.1"), Interval: new(int64(10)), TimePeriod: new(int64(60)),
			Alert: &WANSLAAlert{ThresholdPolicy: new("any"), LatencyThreshold: new(int64(100)), LossThreshold: new(int64(5))},
		}},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	t.Cleanup(func() { api.DeleteWANSLA(context.WithoutCancel(ctx), c.Site, created.ID) }) //nolint:errcheck

	before, err := api.GetWANSLA(ctx, c.Site, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if _, err := api.PatchWANSLA(ctx, c.Site, created.ID, &WANSLAPatch{Name: Set("probe-sla-renamed")}); err != nil {
		t.Fatalf("patch: %v", err)
	}
	got, err := api.GetWANSLA(ctx, c.Site, created.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if valueOf(got.Name) != "probe-sla-renamed" || valueOf(got.MonitorHealthType) != "ALL" || len(got.Monitors) != 1 ||
		valueOf(got.Monitors[0].Target) != "192.0.2.1" || got.Monitors[0].Alert == nil ||
		valueOf(got.Monitors[0].Alert.ThresholdPolicy) != "any" ||
		valueOf(got.Monitors[0].Alert.LatencyThreshold) != 100 || valueOf(got.Monitors[0].Alert.LossThreshold) != 5 {
		t.Errorf("after the patch: %+v", got)
	}
	wantMoved(t, before, got, "name")

	if err := api.DeleteWANSLA(ctx, c.Site, created.ID); err != nil {
		t.Fatalf("delete: %v", err)
	}
	if _, err := api.GetWANSLA(ctx, c.Site, created.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("reading the profile after its delete: %v, want ErrNotFound", err)
	}
}
