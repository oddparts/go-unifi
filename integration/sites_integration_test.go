//go:build integration

package unifi_test

import (
	"context"
	"os"
	"testing"
	"time"

	"oddparts.dev/go-unifi/integration/livetest"
	. "oddparts.dev/go-unifi/unifi"
)

// harnessClient builds the real client against the disposable controller,
// so a test can drive a public method end to end rather than only the raw
// request it is expected to make.
func harnessClient(ctx context.Context, t *testing.T, c *livetest.Controller) *ApiClient {
	t.Helper()
	cfg := &Config{
		BaseURL:       c.BaseURL,
		Username:      c.Username,
		Password:      c.Password,
		AllowInsecure: true,
	}
	// A seeded console's key drives the production UniFi OS dialect. The
	// client finds /proxy/network itself from the console root, so it is
	// given the root, not the proxied base the raw session uses.
	if c.APIKey != "" {
		cfg = &Config{BaseURL: c.RootURL, APIKey: c.APIKey, AllowInsecure: true}
	}
	client, err := New(ctx, cfg)
	if err != nil {
		t.Fatalf("client against the harness controller: %v", err)
	}
	return client
}

// TestIntegrationPatchSite drives update-site end to end. From 2020 until
// this test existed the site commands posted to s/<site>/cmd/sitemgr -- no
// api/ prefix, unlike every other command in the package -- which resolves
// to /s/... on a classic controller and /proxy/network/s/... on UniFi OS,
// and neither is served. This is the first proof the path is right.
func TestIntegrationPatchSite(t *testing.T) {
	if os.Getenv("UNIFI_TEST_URL") != "" {
		t.Skip("mutating probe only runs against the disposable container")
	}

	ctx, cancel := context.WithTimeout(context.Background(), livetest.HarnessBoot()+10*time.Minute)
	defer cancel()
	c := livetest.StartForHarness(ctx, t)
	client := harnessClient(ctx, t, c)

	before, err := client.GetSiteByName(ctx, c.Site)
	if err != nil {
		t.Fatalf("GetSiteByName: %v", err)
	}

	if _, err := client.PatchSite(ctx, c.Site, &SitePatch{Description: Set("renamed-by-update-site")}); err != nil {
		t.Fatalf("PatchSite: %v", err)
	}

	after, err := client.GetSiteByName(ctx, c.Site)
	if err != nil {
		t.Fatalf("GetSiteByName after the write: %v", err)
	}
	if valueOf(after.Description) != "renamed-by-update-site" {
		t.Errorf("desc did not land: %q", valueOf(after.Description))
	}
	if after.ID != before.ID || valueOf(after.Name) != valueOf(before.Name) {
		t.Errorf("update-site changed the site's identity: before %+v, after %+v", before, after)
	}
}
