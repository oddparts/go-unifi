package unifi

import (
	"errors"
	"testing"
)

func TestACLRule(t *testing.T) {
	const path = "v2/api/site/default/acl-rules"
	stored := `{"_id":"a1","name":"block","type":"IPV4","action":"BLOCK","enabled":true,"acl_index":0,` +
		`"specific_enforcers":[],"traffic_source":{"type":"NETWORK","network_ids":["n1"],"unmodelled":9007199254740993}}`
	srv, seen := maskedUpdateServer(t, map[string]string{"/proxy/network/" + path: "[" + stored + "]"}, `{"_id":"a1"}`)
	c := maskedUpdateClient(t, srv)
	ctx := t.Context()

	if _, err := c.CreateACLRule(ctx, "default", &ACLRule{
		Name: new("new"), ACLIndex: new(int64(1)),
		TrafficDestination: &ACLRuleTrafficDestination{Type: new("NETWORK"), NetworkIDs: []string{}},
	}); err != nil {
		t.Fatalf("create: %v", err)
	}
	got, err := c.GetACLRule(ctx, "default", "a1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if *got.Name != "block" || got.ACLIndex == nil || got.TrafficSource.NetworkIDs[0] != "n1" {
		t.Errorf("read %+v", got)
	}
	patch := &ACLRulePatch{TrafficSource: Set(ACLRuleTrafficSourcePatch{NetworkIDs: SetSlice([]string{"n2"})})}
	if _, err := c.PatchACLRule(ctx, "default", "a1", patch); err != nil {
		t.Fatalf("patch: %v", err)
	}
	if _, err := c.ReorderACLRules(ctx, "default", []ACLRuleIndex{{ID: "a1", ACLIndex: 0}}); err == nil {
		t.Error("reorder decoded a single object as the list")
	}
	if err := c.DeleteACLRule(ctx, "default", "a1"); err != nil {
		t.Fatalf("delete: %v", err)
	}

	var notFound *NotFoundError
	if _, err := c.PatchACLRule(ctx, "default", "gone", patch); !errors.As(err, &notFound) {
		t.Errorf("patch of a missing rule: %v", err)
	}

	writes := *seen
	if len(writes) != 4 {
		t.Fatalf("writes = %d, want 4: %v", len(writes), writes)
	}
	const root = "/proxy/network/" + path
	for i, want := range []string{"POST " + root, "PUT " + root + "/a1", "PUT " + root, "DELETE " + root + "/a1"} {
		if got := writes[i].Method + " " + writes[i].Path; got != want {
			t.Errorf("write %d = %s, want %s", i, got, want)
		}
	}
	if got := string(decodeObject(t, writes[0].Body)["specific_enforcers"]); got != "[]" {
		t.Errorf("create sent specific_enforcers %q", got)
	}
	// An empty list matches any network; the lists left nil are not sent.
	if got := string(decodeObject(t, writes[0].Body)["traffic_destination"]); got != `{"network_ids":[],"type":"NETWORK"}` {
		t.Errorf("create sent traffic_destination %s", got)
	}
	wantWrite(t, writes[1], `{"_id":"a1","name":"block","type":"IPV4","action":"BLOCK","enabled":true,"acl_index":0,`+
		`"specific_enforcers":[],"traffic_source":{"type":"NETWORK","network_ids":["n2"],"unmodelled":9007199254740993}}`)
	wantWrite(t, writes[2], `[{"_id":"a1","acl_index":0}]`)
}
