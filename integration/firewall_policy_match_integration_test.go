//go:build integration

package unifi_test

import (
	"context"
	"slices"
	"testing"
	"time"

	"oddparts.dev/go-unifi/integration/livetest"
	. "oddparts.dev/go-unifi/unifi"
)

// TestIntegrationFirewallPolicyMatches creates a policy per region, application,
// web, MAC and client match and reads the matched values back.
func TestIntegrationFirewallPolicyMatches(t *testing.T) {
	ctx, c, _ := livetest.MutatingHarness(t, 15*time.Minute)
	api := harnessClient(ctx, t, c)
	zones := migrateWithClient(ctx, t, api, c.Site)
	internal, external := zones["internal"], zones["external"]

	domains, err := api.CreateFirewallGroup(ctx, c.Site, &FirewallGroup{
		Name: "probe-match-domains", GroupType: "domain-group", GroupMembers: []string{"example.com"},
	})
	if err != nil {
		t.Fatalf("create the domain group: %v", err)
	}
	// Registered first, so it runs after the policies that refer to it are gone.
	t.Cleanup(func() { api.DeleteFirewallGroup(context.WithoutCancel(ctx), c.Site, domains.ID) }) //nolint:errcheck

	const mac = "00:11:22:33:44:66"
	anySource := func() *FirewallPolicySource { return &FirewallPolicySource{ZoneID: internal, MatchingTarget: "ANY"} }
	anyDestination := func() *FirewallPolicyDestination {
		return &FirewallPolicyDestination{ZoneID: external, MatchingTarget: "ANY"}
	}
	destination := func(set func(*FirewallPolicyDestination)) (*FirewallPolicySource, *FirewallPolicyDestination) {
		d := anyDestination()
		set(d)
		return anySource(), d
	}
	source := func(set func(*FirewallPolicySource)) (*FirewallPolicySource, *FirewallPolicyDestination) {
		s := anySource()
		set(s)
		return s, anyDestination()
	}
	for _, tc := range []struct {
		name   string
		sides  func() (*FirewallPolicySource, *FirewallPolicyDestination)
		stored func(*FirewallPolicy) bool
	}{
		{
			"region", func() (*FirewallPolicySource, *FirewallPolicyDestination) {
				return destination(func(d *FirewallPolicyDestination) { d.MatchingTarget, d.Regions = "REGION", []string{"US"} })
			},
			func(p *FirewallPolicy) bool { return slices.Equal(p.Destination.Regions, []string{"US"}) },
		},
		{
			// 65538 is "BitTorrent Series" in the controller's list; it refuses an id it does not know.
			"application", func() (*FirewallPolicySource, *FirewallPolicyDestination) {
				return destination(func(d *FirewallPolicyDestination) { d.MatchingTarget, d.AppIDs = "APP", []int64{65538} })
			},
			func(p *FirewallPolicy) bool { return slices.Equal(p.Destination.AppIDs, []int64{65538}) },
		},
		{
			"application-category", func() (*FirewallPolicySource, *FirewallPolicyDestination) {
				return destination(func(d *FirewallPolicyDestination) {
					d.MatchingTarget, d.AppCategoryIDs = "APP_CATEGORY", []int64{4}
				})
			},
			func(p *FirewallPolicy) bool { return slices.Equal(p.Destination.AppCategoryIDs, []int64{4}) },
		},
		{
			"web-domains", func() (*FirewallPolicySource, *FirewallPolicyDestination) {
				return destination(func(d *FirewallPolicyDestination) {
					d.MatchingTarget, d.MatchingTargetType, d.WebDomains = "WEB", "SPECIFIC", []string{"example.com"}
				})
			},
			func(p *FirewallPolicy) bool { return slices.Equal(p.Destination.WebDomains, []string{"example.com"}) },
		},
		{
			"web-group", func() (*FirewallPolicySource, *FirewallPolicyDestination) {
				return destination(func(d *FirewallPolicyDestination) {
					d.MatchingTarget, d.MatchingTargetType, d.WebGroupID = "WEB", "OBJECT", domains.ID
				})
			},
			func(p *FirewallPolicy) bool { return p.Destination.WebGroupID == domains.ID },
		},
		{
			"mac", func() (*FirewallPolicySource, *FirewallPolicyDestination) {
				return source(func(s *FirewallPolicySource) {
					s.MatchingTarget, s.MatchingTargetType, s.MACs = "MAC", "SPECIFIC", []string{mac}
				})
			},
			func(p *FirewallPolicy) bool { return slices.Equal(p.Source.MACs, []string{mac}) },
		},
		{
			"client", func() (*FirewallPolicySource, *FirewallPolicyDestination) {
				return source(func(s *FirewallPolicySource) { s.MatchingTarget, s.ClientMACs = "CLIENT", []string{mac} })
			},
			func(p *FirewallPolicy) bool { return slices.Equal(p.Source.ClientMACs, []string{mac}) },
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src, dst := tc.sides()
			created, err := api.CreateFirewallPolicy(ctx, c.Site, &FirewallPolicy{
				Name: "probe-match-" + tc.name, Enabled: true, Action: "BLOCK", Protocol: "all", Version: "BOTH",
				ConnectionStateType: "ALL", Schedule: &FirewallPolicySchedule{Mode: "ALWAYS"},
				Source: src, Destination: dst,
			})
			if err != nil {
				t.Fatalf("create: %v", err)
			}
			t.Cleanup(func() { api.DeleteFirewallPolicy(context.WithoutCancel(ctx), c.Site, created.ID) }) //nolint:errcheck
			got, err := api.GetFirewallPolicy(ctx, c.Site, created.ID)
			if err != nil {
				t.Fatalf("get: %v", err)
			}
			if got.Source == nil || got.Destination == nil || !tc.stored(got) {
				t.Errorf("stored source %+v destination %+v", got.Source, got.Destination)
			}
		})
	}
}
