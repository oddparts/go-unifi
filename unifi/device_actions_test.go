package unifi

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
)

func TestDeviceActions(t *testing.T) {
	const path = "/proxy/network/api/s/default/cmd/devmgr"
	ctx := context.Background()
	srv, seen := recordingServer(t, nil, `{"meta":{"rc":"ok"},"data":[]}`)
	c := recordingClient(t, srv)

	const mac = "AA-BB-CC-00-11-22"
	for _, tc := range []struct {
		send func() error
		body string
	}{
		{func() error { return c.RestartDevice(ctx, "default", mac) }, `{"cmd":"restart","mac":"aa:bb:cc:00:11:22"}`},
		{func() error { return c.LocateDevice(ctx, "default", mac) }, `{"cmd":"set-locate","mac":"aa:bb:cc:00:11:22"}`},
		{func() error { return c.StopLocatingDevice(ctx, "default", mac) }, `{"cmd":"unset-locate","mac":"aa:bb:cc:00:11:22"}`},
		{func() error { return c.UpgradeDevice(ctx, "default", mac) }, `{"cmd":"upgrade","mac":"aa:bb:cc:00:11:22"}`},
		{func() error { return c.UpgradeDeviceExternal(ctx, "default", mac, "http://fw/a.bin") }, `{"cmd":"upgrade-external","mac":"aa:bb:cc:00:11:22","url":"http://fw/a.bin"}`},
		{func() error { return c.PowerCyclePort(ctx, "default", mac, 3) }, `{"cmd":"power-cycle","mac":"aa:bb:cc:00:11:22","port_idx":3}`},
	} {
		*seen = nil
		if err := tc.send(); err != nil {
			t.Fatalf("%s: %v", tc.body, err)
		}
		if len(*seen) != 1 || (*seen)[0].Method != http.MethodPost || (*seen)[0].Path != path {
			t.Fatalf("%s: writes = %v", tc.body, *seen)
		}
		wantWrite(t, (*seen)[0], tc.body)
	}

	*seen = nil
	if err := c.RestartDevice(ctx, "default", ""); err == nil {
		t.Error("RestartDevice without a MAC succeeded")
	}
	if err := c.UpgradeDeviceExternal(ctx, "default", mac, ""); err == nil {
		t.Error("UpgradeDeviceExternal without a url succeeded")
	}
	if len(*seen) != 0 {
		t.Errorf("a refused call still wrote: %v", *seen)
	}
}

// A command that may have run is reported, never sent again.
func TestDeviceActionIsNotRepeated(t *testing.T) {
	for name, tc := range map[string]struct {
		status int
		body   string
	}{
		"server error":   {http.StatusInternalServerError, `{"meta":{"rc":"error","msg":"api.err.Boom"},"data":[]}`},
		"gateway error":  {http.StatusBadGateway, ``},
		"refused as 200": {http.StatusOK, `{"meta":{"rc":"error","msg":"api.err.InvalidTarget"},"data":[]}`},
	} {
		t.Run(name, func(t *testing.T) {
			var posts atomic.Int32
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if handleNewStyleSetup(w, r) {
					return
				}
				posts.Add(1)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			err := recordingClient(t, srv).PowerCyclePort(context.Background(), "default", "aa:bb:cc:00:11:22", 1)
			if err == nil || errors.Is(err, context.DeadlineExceeded) {
				t.Errorf("error = %v, want the controller's", err)
			}
			if n := posts.Load(); n != 1 {
				t.Errorf("command sent %d times, want 1", n)
			}
		})
	}
}

func TestRefusedExternalUpgradeHidesTheURL(t *testing.T) {
	const signed = "https://user:synthetic-pw@firmware.example/image.bin?signature=synthetic%2Fsecret&expires=1"
	for _, body := range []string{
		"{}", `{"message":"cannot fetch ` + signed + `"}`, `{"meta":{"rc":"error","msg":"bad signature synthetic/secret for synthetic-pw"}}`,
	} {
		for _, payload := range []bool{true, false} {
			srv := scripted(t, func(w http.ResponseWriter, _ *http.Request) { answer(http.StatusBadRequest, body)(w) })
			c := apiKeyClient(t, Config{BaseURL: srv.URL, IncludeRequestBodyInErrors: payload})
			err := c.UpgradeDeviceExternal(context.Background(), "default", "aa:bb:cc:00:11:22", signed)
			if err == nil || strings.Contains(err.Error(), "synthetic") || strings.Contains(err.Error(), "image.bin") ||
				strings.Contains(err.Error(), "upgrade-external") != payload {
				t.Errorf("%s with payload %t: err = %v", body, payload, err)
			}
		}
	}
}
