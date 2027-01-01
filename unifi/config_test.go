package unifi

import (
	"bytes"
	"context"
	"errors"
	"log"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestControllerKind(t *testing.T) {
	for _, tc := range []struct {
		cfg   Config
		paths string
	}{
		{Config{ControllerKind: ControllerUniFiOS}, loginPathNew + " /proxy/network/status /proxy/network/api/x"},
		{Config{ControllerKind: ControllerStandalone}, loginPath + " /status /api/x"},
		{Config{ControllerKind: ControllerStandalone, APIKey: "test-key"}, "/status /api/x"},
	} {
		var paths []string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			paths = append(paths, r.URL.Path)
			w.Header().Set("X-Csrf-Token", "token")
			http.SetCookie(w, &http.Cookie{Name: "unifises", Value: "s", Path: "/"})
			_, _ = w.Write([]byte(`{"meta":{"rc":"ok","server_version":"10.6.109"}}`))
		}))
		defer srv.Close()
		tc.cfg.BaseURL = srv.URL
		if tc.cfg.APIKey == "" {
			tc.cfg.Username, tc.cfg.Password = "admin", "admin"
		}
		c, err := New(context.Background(), &tc.cfg)
		if err != nil {
			t.Fatal(err)
		}
		if err := c.do(context.Background(), http.MethodGet, "api/x", nil, nil); err != nil {
			t.Fatal(err)
		}
		if got := strings.Join(paths, " "); got != tc.paths {
			t.Errorf("%s: requested %s, want %s", tc.cfg.ControllerKind, got, tc.paths)
		}
	}

	for _, cfg := range []Config{
		{BaseURL: "http://controller.invalid", ControllerKind: "udm"},
		{CloudConnector: true, APIKey: "test-key", ControllerKind: ControllerStandalone},
	} {
		if _, err := New(context.Background(), &cfg); err == nil || errors.As(err, new(*url.Error)) {
			t.Errorf("%s: err = %v", cfg.ControllerKind, err)
		}
	}
}

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestCustomHTTPClient(t *testing.T) {
	var agents []string
	srv := scripted(t, func(_ http.ResponseWriter, r *http.Request) { agents = append(agents, r.UserAgent()) })
	trips := 0
	own := &http.Client{
		Timeout: time.Minute,
		Transport: roundTripper(func(r *http.Request) (*http.Response, error) {
			trips++
			return http.DefaultTransport.RoundTrip(r)
		}),
	}
	c := apiKeyClient(t, Config{BaseURL: srv.URL, HTTPClient: own, UserAgent: "tool/1.2"})
	trips = 0
	if err := c.do(context.Background(), http.MethodGet, "api/x", nil, nil); err != nil {
		t.Fatal(err)
	}
	if trips != 1 || strings.Join(agents, " ") != "tool/1.2" {
		t.Errorf("trips = %d, agents = %q", trips, agents)
	}
	if c.c.http.Timeout != time.Minute || own.Jar != nil || own.CheckRedirect != nil {
		t.Errorf("timeout = %s, own client = %+v", c.c.http.Timeout, own)
	}
	if c := apiKeyClient(t, Config{BaseURL: srv.URL, HTTPClient: own, TimeoutSeconds: Ptr(5)}); c.c.http.Timeout != 5*time.Second {
		t.Errorf("timeout = %s", c.c.http.Timeout)
	}

	_, err := New(context.Background(), &Config{BaseURL: srv.URL, HTTPClient: own, AllowInsecure: true})
	if err == nil || !strings.Contains(err.Error(), "*http.Transport") {
		t.Errorf("err = %v", err)
	}
}

func TestCloudConnectorReportsARefusedKey(t *testing.T) {
	// A RoundTripper need not set Response.Request, and this one does not.
	refuse := roundTripper(func(*http.Request) (*http.Response, error) {
		w := httptest.NewRecorder()
		w.WriteHeader(http.StatusUnauthorized)
		return w.Result(), nil
	})
	_, err := New(context.Background(), &Config{
		CloudConnector: true, APIKey: "test-key", HTTPClient: &http.Client{Transport: refuse},
	})
	if !errors.Is(err, ErrLoginRequired) {
		t.Errorf("err = %v", err)
	}
}

func TestCustomHTTPClientKeepsRedirectGuard(t *testing.T) {
	var asked int
	own := &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error {
		asked++
		return nil
	}}
	var srv *httptest.Server
	srv = scripted(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/proxy/network/near":
			http.Redirect(w, r, "/there", http.StatusFound)
		case "/proxy/network/far":
			http.Redirect(w, r, strings.Replace(srv.URL, "127.0.0.1", "localhost", 1), http.StatusFound)
		}
	})
	c := apiKeyClient(t, Config{BaseURL: srv.URL, HTTPClient: own})
	if err := c.Do(context.Background(), http.MethodGet, "near", nil, nil); err != nil || asked != 1 {
		t.Errorf("near: err = %v, asked %d times", err, asked)
	}
	if err := c.Do(context.Background(), http.MethodGet, "far", nil, nil); !errors.Is(err, errUnsafeRedirect) || asked != 1 {
		t.Errorf("far: err = %v, asked %d times", err, asked)
	}
}

func TestTLSOptionsKeepCustomTransport(t *testing.T) {
	srv, ca := tlsController(t)
	proxied := 0
	transport := &http.Transport{Proxy: func(*http.Request) (*url.URL, error) {
		proxied++
		return nil, nil
	}}
	for name, cfg := range map[string]Config{"insecure": {AllowInsecure: true}, "bundle": {CABundle: ca}} {
		proxied = 0
		cfg.BaseURL, cfg.HTTPClient = srv.URL, &http.Client{Transport: transport}
		if c := apiKeyClient(t, cfg); c.VersionErr() != nil || proxied == 0 {
			t.Errorf("%s: err = %v, proxy asked %d times", name, c.VersionErr(), proxied)
		}
	}
	if transport.TLSClientConfig != nil && (transport.TLSClientConfig.InsecureSkipVerify || transport.TLSClientConfig.RootCAs != nil) {
		t.Error("the caller's transport was changed")
	}
}

func TestNewRejectsEmptyBaseURL(t *testing.T) {
	for _, base := range []string{"", "   "} {
		_, err := New(context.Background(), &Config{
			BaseURL: base,
			APIKey:  "test-key",
		})
		if !errors.Is(err, errBadURL) {
			t.Errorf("BaseURL %q: err = %v, want %v", base, err, errBadURL)
		}
	}
}

type closingRoundTripper struct {
	fn     func(*http.Request) (*http.Response, error)
	closed int
}

func (rt *closingRoundTripper) RoundTrip(r *http.Request) (*http.Response, error) {
	return rt.fn(r)
}

func (rt *closingRoundTripper) CloseIdleConnections() {
	rt.closed++
}

func TestCustomRoundTripperCloseAndLoggers(t *testing.T) {
	srv := scripted(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	rt := &closingRoundTripper{fn: http.DefaultTransport.RoundTrip}

	var stdBuf bytes.Buffer
	stdLog := log.New(&stdBuf, "", 0)
	c := apiKeyClient(t, Config{
		BaseURL:    srv.URL,
		HTTPClient: &http.Client{Transport: rt},
		Logger:     stdLog,
	})
	if err := c.do(context.Background(), http.MethodGet, "api/x", nil, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdBuf.String(), "[DEBUG] GET ") {
		t.Errorf("expected *log.Logger output, got %q", stdBuf.String())
	}
	c.Close()
	if rt.closed == 0 {
		t.Error("Close() did not call CloseIdleConnections on custom RoundTripper")
	}

	var slogBuf bytes.Buffer
	slogger := slog.New(slog.NewTextHandler(&slogBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))
	c2 := apiKeyClient(t, Config{
		BaseURL:    srv.URL,
		HTTPClient: &http.Client{Transport: rt},
		Logger:     slogger,
	})
	if err := c2.do(context.Background(), http.MethodGet, "api/x", nil, nil); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(slogBuf.String(), "performing request") {
		t.Errorf("expected *slog.Logger output, got %q", slogBuf.String())
	}
	c2.Close()
	var nilClient *ApiClient
	nilClient.Close()
}
