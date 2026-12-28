package unifi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"
)

func TestDoURL(t *testing.T) {
	var got string
	srv := scripted(t, func(_ http.ResponseWriter, r *http.Request) {
		got = r.Method + " " + r.RequestURI + " " + r.Header.Get("X-Api-Key")
	})

	for _, tc := range []struct{ apiPath, console, path, want string }{
		{path: "api/s/default/rest/tag", want: "/proxy/network/api/s/default/rest/tag"},
		{path: "v2/api/site/default/thing/?q=a%20b&q=2", want: "/proxy/network/v2/api/site/default/thing/?q=a%20b&q=2"},
		{path: "api/s/" + url.PathEscape("a/b? c") + "/x", want: "/proxy/network/api/s/a%2Fb%3F%20c/x"},
		{path: "/proxy/protect/api/a%2Fb/", want: "/proxy/protect/api/a%2Fb/"},
		{apiPath: "/", path: "api/s/default/self", want: "/api/s/default/self"},
		{console: "ab:1", path: "api/a%2Fb/", want: "/v1/connector/consoles/ab:1/proxy/network/api/a%2Fb/"},
		{console: "ab:1", path: "/proxy/protect/api", want: "/v1/connector/consoles/ab:1/proxy/protect/api"},
		{console: "ab:1", path: "/v1/hosts", want: "/v1/hosts"},
	} {
		c := apiKeyClient(t, Config{BaseURL: srv.URL})
		if tc.apiPath != "" {
			c.apiPath = tc.apiPath
		}
		c.cloudConsoleID = tc.console
		if err := c.Do(context.Background(), http.MethodGet, tc.path, nil, nil); err != nil {
			t.Fatalf("%s: %v", tc.path, err)
		}
		if want := "GET " + tc.want + " test-key"; got != want {
			t.Errorf("Do(%q) sent %q, want %q", tc.path, got, want)
		}
	}
}

func TestDoRefusesAnotherHost(t *testing.T) {
	var hits atomic.Int32
	other := scripted(t, func(http.ResponseWriter, *http.Request) { hits.Add(1) })
	srv := scripted(t, func(http.ResponseWriter, *http.Request) { hits.Add(1) })
	c := apiKeyClient(t, Config{BaseURL: srv.URL})
	host := strings.TrimPrefix(other.URL, "http://")

	for _, path := range []string{other.URL + "/x", "//" + host + "/x", "HTTP://" + host, "https:x"} {
		err := c.Do(context.Background(), http.MethodGet, path, nil, nil)
		if err == nil || !strings.Contains(err.Error(), "scheme or host") {
			t.Errorf("Do(%q) = %v", path, err)
		}
	}
	if hits.Load() != 0 {
		t.Errorf("%d requests were sent", hits.Load())
	}
}

func TestDoSessionAndErrors(t *testing.T) {
	srv := scripted(t, func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == loginPathNew:
			w.Header().Set("X-Csrf-Token", "token")
		case r.Header.Get("X-Csrf-Token") != "token":
			w.WriteHeader(http.StatusForbidden)
		case r.URL.Path == "/proxy/network/ok":
			_, _ = w.Write([]byte(`{"data":[1]}`))
		case r.URL.Path == "/proxy/network/bad":
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"meta":{"rc":"error","msg":"api.err.Invalid"}}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	})
	c, err := New(context.Background(), &Config{
		BaseURL: srv.URL, Username: "u", Password: "p", IncludeRequestBodyInErrors: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()

	var out json.RawMessage
	if err := c.Do(ctx, http.MethodGet, "ok", nil, &out); err != nil || string(out) != `{"data":[1]}` {
		t.Errorf("out = %s, err = %v", out, err)
	}

	err = c.Do(ctx, http.MethodPost, "bad", map[string]string{"x_password": "hunter2"}, nil)
	var apiErr *APIError
	if !errors.As(err, &apiErr) || apiErr.Message != "api.err.Invalid" {
		t.Errorf("err = %v", err)
	} else if strings.Contains(err.Error(), "hunter2") {
		t.Errorf("secret in error: %v", err)
	}

	var notFound *NotFoundError
	if err := c.Do(ctx, http.MethodGet, "gone", nil, nil); !errors.As(err, &notFound) {
		t.Errorf("err = %v", err)
	}
}
