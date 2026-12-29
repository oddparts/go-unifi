package unifi

import "testing"

func TestReorderFirewallPolicies(t *testing.T) {
	srv, seen := maskedUpdateServer(t, nil, `[{"_id":"p2","index":10000}]`)
	c := maskedUpdateClient(t, srv)

	got, err := c.ReorderFirewallPolicies(t.Context(), "default", &FirewallPolicyOrder{
		SourceZoneID: "z1", DestinationZoneID: "z2", BeforePredefinedIDs: []string{"p2", "p1"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 || got[0].ID != "p2" {
		t.Errorf("answered %+v", got)
	}
	if _, err := c.ReorderFirewallPolicies(t.Context(), "default", &FirewallPolicyOrder{SourceZoneID: "z1"}); err == nil {
		t.Error("an order without a destination zone was sent")
	}
	if len(*seen) != 1 {
		t.Fatalf("writes = %d, want 1", len(*seen))
	}
	w := (*seen)[0]
	if w.Method != "PUT" || w.Path != "/proxy/network/v2/api/site/default/firewall-policies/batch-reorder" {
		t.Errorf("wrote %s %s", w.Method, w.Path)
	}
	wantWrite(t, w, `{"source_zone_id":"z1","destination_zone_id":"z2",`+
		`"before_predefined_ids":["p2","p1"],"after_predefined_ids":[]}`)
}
