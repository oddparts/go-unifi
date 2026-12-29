package unifi

import (
	"bytes"
	"context"
	"errors"
	"io"
	"log"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
)

// answering serves one status and body to every request but the setup ones.
func answering(t *testing.T, status int, body string) (*ApiClient, *atomic.Int32) {
	t.Helper()
	hits := new(atomic.Int32)
	srv := scripted(t, func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	})
	c := apiKeyClient(t, Config{BaseURL: srv.URL})
	recordWaits(c)
	hits.Store(0)
	return c, hits
}

func TestRefusalWith200IsAnError(t *testing.T) {
	c, _ := answering(t, http.StatusOK, `{"meta":{"rc":"error","msg":"api.err.NoSiteContext"},"data":[]}`)
	ctx := context.Background()
	for name, call := range map[string]func() error{
		"list":    func() error { _, err := c.ListWLAN(ctx, "s"); return err },
		"get":     func() error { _, err := c.GetWLAN(ctx, "s", "id"); return err },
		"create":  func() error { _, err := c.CreateWLAN(ctx, "s", &WLAN{}); return err },
		"patch":   func() error { _, err := c.PatchWLAN(ctx, "s", "id", &WLANPatch{Name: Set("x")}); return err },
		"delete":  func() error { return c.DeleteWLAN(ctx, "s", "id") },
		"setting": func() error { _, err := c.ListSettings(ctx, "s"); return err },
		"adopt":   func() error { return c.AdoptDevice(ctx, "s", "aa:bb:cc:dd:ee:ff") },
		"raw":     func() error { return c.Do(ctx, http.MethodGet, "api/s/s/self", nil, nil) },
	} {
		var apiErr *APIError
		if err := call(); !errors.As(err, &apiErr) || apiErr.Message != "api.err.NoSiteContext" {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestCodedServerErrorIsNotRetried(t *testing.T) {
	for _, body := range []string{
		`{"meta":{"rc":"error","msg":"api.err.Boom"},"data":[]}`,
		`{"code":"api.err.Boom","message":"it broke"}`,
	} {
		c, hits := answering(t, http.StatusInternalServerError, body)
		err := c.do(context.Background(), http.MethodPut, "api/thing", nil, nil)
		var apiErr *APIError
		if !errors.As(err, &apiErr) || !strings.Contains(apiErr.Message, "api.err.Boom") || hits.Load() != 1 {
			t.Errorf("err = %v after %d attempts", err, hits.Load())
		}
	}
}

func TestLastServerErrorIsDecoded(t *testing.T) {
	c, hits := answering(t, http.StatusServiceUnavailable, `{"code":"STARTING","message":"try later"}`)
	err := c.do(context.Background(), http.MethodGet, "api/thing", nil, nil)
	if err == nil || !strings.Contains(err.Error(), "STARTING: try later (503") || hits.Load() != 5 {
		t.Errorf("err = %v after %d attempts", err, hits.Load())
	}
}

func TestPatchMethodIsNotRetried(t *testing.T) {
	c, hits := answering(t, http.StatusBadGateway, "")
	if err := c.do(context.Background(), http.MethodPatch, "api/thing", nil, nil); err == nil || hits.Load() != 1 {
		t.Errorf("err = %v after %d attempts", err, hits.Load())
	}
}

func TestControllerThatCannotBeProbed(t *testing.T) {
	srv := errorBodyServer(t, http.StatusOK, "")
	_, err := New(context.Background(), &Config{BaseURL: srv.URL + "/not-a-controller"})
	if err != nil {
		t.Errorf("200: %v", err)
	}
	srv.Config.Handler = http.NotFoundHandler()
	_, err = New(context.Background(), &Config{BaseURL: srv.URL})
	if err == nil || !strings.Contains(err.Error(), "404 Not Found") {
		t.Errorf("err = %v", err)
	}
}

func TestBadSubnetIsNotLogged(t *testing.T) {
	var out bytes.Buffer
	defer log.SetOutput(log.Writer())
	log.SetOutput(&out)
	if _, err := (&Network{Purpose: Ptr(PurposeCorporate), IPSubnet: Ptr("nonsense")}).MarshalJSON(); err != nil {
		t.Fatal(err)
	}
	if out.Len() != 0 {
		t.Errorf("logged %q", out.String())
	}
}
