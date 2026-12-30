package unifi

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRedirectKeepsCredentialsOnHost(t *testing.T) {
	received := ""
	target := func(_ http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		received = r.Method + " " + r.Header.Get("X-Api-Key") + " " + string(body)
	}
	plain := httptest.NewServer(http.HandlerFunc(target))
	t.Cleanup(plain.Close)
	var location string
	redirect := func(w http.ResponseWriter, r *http.Request) {
		if !handleNewStyleSetup(w, r) {
			http.Redirect(w, r, location, http.StatusTemporaryRedirect)
		}
	}
	src := httptest.NewServer(http.HandlerFunc(redirect))
	t.Cleanup(src.Close)
	srcTLS := httptest.NewTLSServer(http.HandlerFunc(redirect))
	t.Cleanup(srcTLS.Close)

	for name, tc := range map[string]struct {
		from, to string
		refused  bool
	}{
		"same host, other port": {src.URL, plain.URL, false},
		"other host":            {src.URL, strings.Replace(plain.URL, "127.0.0.1", "localhost", 1), true},
		"https to http":         {srcTLS.URL, plain.URL, true},
	} {
		for _, method := range []string{http.MethodGet, http.MethodPost} {
			t.Run(name+" "+method, func(t *testing.T) {
				received, location = "", tc.to
				c := apiKeyClient(t, Config{BaseURL: tc.from, AllowInsecure: true})
				waits := recordWaits(c)

				err := c.Do(context.Background(), method, "x", map[string]string{"a": "b"}, nil)
				if errors.Is(err, errUnsafeRedirect) != tc.refused || !tc.refused && err != nil {
					t.Errorf("err = %v", err)
				}
				want := method + ` test-key {"a":"b"}`
				if tc.refused {
					want = ""
				}
				if received != want {
					t.Errorf("target received %q, want %q", received, want)
				}
				if len(*waits) != 0 {
					t.Errorf("retried: %v", *waits)
				}
			})
		}
	}
}

// net/http follows a 301, 302 or 303 with a GET, whose answer says nothing
// about the write.
func TestRedirectedWriteIsNotFollowedOrRepeated(t *testing.T) {
	for _, status := range []int{http.StatusServiceUnavailable, http.StatusUnauthorized, http.StatusOK} {
		t.Run(http.StatusText(status), func(t *testing.T) {
			var f console
			c := f.client(t)
			recordWaits(c)
			posts, gets := 0, 0
			f.onRequest = func(w http.ResponseWriter, r *http.Request) bool {
				if r.Method == http.MethodPost {
					posts++
					http.Redirect(w, r, "/done", http.StatusSeeOther)
					return true
				}
				gets++
				w.WriteHeader(status)
				_, _ = io.WriteString(w, loginRequiredBody)
				return true
			}
			err := c.PowerCyclePort(context.Background(), "default", "00:00:5e:00:53:01", 1)
			if err == nil || !strings.Contains(err.Error(), "redirect") {
				t.Errorf("err = %v", err)
			}
			if posts != 1 || gets != 0 {
				t.Errorf("%d POSTs and %d GETs, want one POST", posts, gets)
			}
		})
	}
}
