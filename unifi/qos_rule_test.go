package unifi

import (
	"errors"
	"testing"
)

func TestQOSRule(t *testing.T) {
	const path = "v2/api/site/default/qos-rules"
	stored := `{"_id":"q1","name":"voip","enabled":true,"objective":"PRIORITIZE",` +
		`"destination":{"matching_target":"APP","app_ids":[5],"unmodelled":9007199254740993}}`
	srv, seen := maskedUpdateServer(t, map[string]string{"/proxy/network/" + path: "[" + stored + "]"}, `{"_id":"q1"}`)
	c := maskedUpdateClient(t, srv)
	ctx := t.Context()

	if _, err := c.CreateQOSRule(ctx, "default", &QOSRule{Name: new("new"), Objective: new("LIMIT")}); err != nil {
		t.Fatalf("create: %v", err)
	}
	got, err := c.GetQOSRule(ctx, "default", "q1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if *got.Name != "voip" || got.Destination.AppIDs[0] != 5 {
		t.Errorf("read %+v", got)
	}
	patch := &QOSRulePatch{Destination: Set(QOSRuleDestinationPatch{AppIDs: SetSlice([]int64{7})})}
	if _, err := c.PatchQOSRule(ctx, "default", "q1", patch); err != nil {
		t.Fatalf("patch: %v", err)
	}
	if _, err := c.ReorderQOSRules(ctx, "default", []string{"q2", "q1"}); err == nil {
		t.Error("reorder decoded a single object as the list")
	}
	if err := c.DeleteQOSRule(ctx, "default", "q1"); err != nil {
		t.Fatalf("delete: %v", err)
	}

	var notFound *NotFoundError
	if _, err := c.PatchQOSRule(ctx, "default", "gone", patch); !errors.As(err, &notFound) {
		t.Errorf("patch of a missing rule: %v", err)
	}

	writes := *seen
	if len(writes) != 4 {
		t.Fatalf("writes = %d, want 4: %v", len(writes), writes)
	}
	const root = "/proxy/network/" + path
	for i, want := range []string{"POST " + root, "PUT " + root + "/q1", "PUT " + root + "/batch-reorder", "DELETE " + root + "/q1"} {
		if got := writes[i].Method + " " + writes[i].Path; got != want {
			t.Errorf("write %d = %s, want %s", i, got, want)
		}
	}
	wantWrite(t, writes[1], `{"_id":"q1","name":"voip","enabled":true,"objective":"PRIORITIZE",`+
		`"destination":{"matching_target":"APP","app_ids":[7],"unmodelled":9007199254740993}}`)
	wantWrite(t, writes[2], `["q2","q1"]`)
}
