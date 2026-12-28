package livetest

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"testing"
)

// TestSiteProvisionerCreatesAndDeletesASite pins the sitemgr calls behind
// shared mode, which otherwise run only against a live controller.
func TestSiteProvisionerCreatesAndDeletesASite(t *testing.T) {
	var cmds []string
	mux := http.NewServeMux()
	mux.HandleFunc("/api/login", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(`{"meta":{"rc":"ok"}}`))
	})
	mux.HandleFunc("/api/s/default/cmd/sitemgr", func(w http.ResponseWriter, r *http.Request) {
		var body map[string]string
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		cmds = append(cmds, body["cmd"]+" "+body["desc"]+body["site"])
		w.Write([]byte(`{"meta":{"rc":"ok"},"data":[{"name":"abc123","_id":"id1"}]}`))
	})
	mux.HandleFunc("/api/s/abc123/stat/sysinfo", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(`{"meta":{"rc":"ok"}}`))
	})
	srv := httptest.NewTLSServer(mux)
	defer srv.Close()

	c := &Controller{BaseURL: srv.URL, Username: "admin", Password: "admin"}
	name, remove, err := (&siteProvisioner{}).CreateSite(context.Background(), c, "test-1")
	if err != nil || name != "abc123" {
		t.Fatalf("CreateSite = %q, %v; want abc123", name, err)
	}
	if err := remove(context.Background()); err != nil {
		t.Fatalf("remove: %v", err)
	}
	if want := []string{"add-site test-1", "delete-site id1"}; !slices.Equal(cmds, want) {
		t.Errorf("sitemgr saw %v, want %v", cmds, want)
	}
}
