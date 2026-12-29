package livetest

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	tcexec "github.com/testcontainers/testcontainers-go/exec"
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

type execRecorder struct {
	testcontainers.Container
	run func([]string)
}

func (e execRecorder) Exec(_ context.Context, cmd []string, _ ...tcexec.ProcessOption) (int, io.Reader, error) {
	e.run(cmd)
	return 0, strings.NewReader(""), nil
}

// A network-direct console gives the creator no rights on a new site, and a
// session keeps the rights it had when it logged in.
func TestSiteProvisionerGrantsASiteOnANetworkDirectConsole(t *testing.T) {
	var logins, grantedAfter int
	var insert string
	mux := http.NewServeMux()
	mux.HandleFunc("/api/login", func(w http.ResponseWriter, _ *http.Request) {
		logins++
		http.SetCookie(w, &http.Cookie{Name: "login", Value: strconv.Itoa(logins), Path: "/"})
		w.Write([]byte(`{"meta":{"rc":"ok"}}`))
	})
	mux.HandleFunc("/api/self", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(`{"meta":{"rc":"ok"},"data":[{"admin_id":"admin1"}]}`))
	})
	mux.HandleFunc("/api/s/default/cmd/sitemgr", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(`{"meta":{"rc":"ok"},"data":[{"name":"abc123","_id":"id1"}]}`))
	})
	mux.HandleFunc("/api/s/abc123/stat/sysinfo", func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("login")
		if err != nil || insert == "" || cookie.Value <= strconv.Itoa(grantedAfter) {
			w.WriteHeader(http.StatusUnauthorized)
		}
		w.Write([]byte(`{"meta":{"rc":"ok"}}`))
	})
	srv := httptest.NewTLSServer(mux)
	defer srv.Close()

	c := &Controller{
		BaseURL: srv.URL, Username: "admin", Password: "admin",
		Labels: map[string]string{"org.unifi-containers.runtime": "{}"},
		Container: execRecorder{run: func(cmd []string) {
			insert, grantedAfter = cmd[len(cmd)-1], logins
		}},
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, _, err := (&siteProvisioner{}).CreateSite(ctx, c, "test-1"); err != nil {
		t.Fatalf("CreateSite: %v", err)
	}
	if want := `db.privilege.insertOne({admin_id:"admin1",site_id:"id1",permissions:[],role:'admin'})`; insert != want {
		t.Errorf("mongo ran %q, want %q", insert, want)
	}
}
