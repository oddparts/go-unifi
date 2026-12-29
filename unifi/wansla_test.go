package unifi

import (
	"errors"
	"testing"
)

func TestWANSLA(t *testing.T) {
	const path = "v2/api/site/default/wan-slas"
	stored := `{"_id":"s1","name":"voice","monitor_health_type":"ALL","unmodelled":9007199254740993,` +
		`"monitors":[{"monitor_id":1,"type":"ICMP","target":"192.0.2.1","interval":5,"time_period":60}]}`
	srv, seen := maskedUpdateServer(t, map[string]string{"/proxy/network/" + path: "[" + stored + "]"}, `{"_id":"s1"}`)
	c := maskedUpdateClient(t, srv)
	ctx := t.Context()

	if _, err := c.CreateWANSLA(ctx, "default", &WANSLA{Name: new("new")}); err != nil {
		t.Fatalf("create: %v", err)
	}
	got, err := c.GetWANSLA(ctx, "default", "s1")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if *got.Name != "voice" || *got.Monitors[0].MonitorID != 1 {
		t.Errorf("read %+v", got)
	}
	patch := &WANSLAPatch{Name: Set("video")}
	if _, err := c.PatchWANSLA(ctx, "default", "s1", patch); err != nil {
		t.Fatalf("patch: %v", err)
	}
	if err := c.DeleteWANSLA(ctx, "default", "s1"); err != nil {
		t.Fatalf("delete: %v", err)
	}

	var notFound *NotFoundError
	if _, err := c.PatchWANSLA(ctx, "default", "gone", patch); !errors.As(err, &notFound) {
		t.Errorf("patch of a missing profile: %v", err)
	}

	writes := *seen
	if len(writes) != 3 {
		t.Fatalf("writes = %d, want 3: %v", len(writes), writes)
	}
	const root = "/proxy/network/" + path
	for i, want := range []string{"POST " + root, "PUT " + root + "/s1", "DELETE " + root + "/s1"} {
		if got := writes[i].Method + " " + writes[i].Path; got != want {
			t.Errorf("write %d = %s, want %s", i, got, want)
		}
	}
	wantWrite(t, writes[1], `{"_id":"s1","name":"video","monitor_health_type":"ALL","unmodelled":9007199254740993,`+
		`"monitors":[{"monitor_id":1,"type":"ICMP","target":"192.0.2.1","interval":5,"time_period":60}]}`)
}
