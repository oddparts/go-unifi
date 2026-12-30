package unifi

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestRefusedLoginIsNotRepeatedAtOnce(t *testing.T) {
	var f console
	c := f.client(t)
	f.onLogin = func(n int32, w http.ResponseWriter) bool {
		if n == 1 {
			w.WriteHeader(http.StatusForbidden)
			_, _ = io.WriteString(w, `{"code":"AUTHENTICATION_FAILED_INVALID_CREDENTIALS","message":"Invalid username or password"}`)
		}
		return n == 1
	}
	f.revoke()
	for range 3 {
		err := get(context.Background(), c)
		var apiErr *APIError
		if !errors.As(err, &apiErr) || f.logins.Load() != 1 {
			t.Fatalf("err = %v after %d logins", err, f.logins.Load())
		}
	}
	c.loginErrAt = time.Now().Add(-loginPause)
	if err := get(context.Background(), c); err != nil {
		t.Errorf("after the pause: %v", err)
	}
}

// A controller answers 401 for a site the account cannot see, whatever the
// session.
func Test401DespiteANewSessionStopsLogins(t *testing.T) {
	var f console
	c := f.client(t)
	f.onRequest = func(w http.ResponseWriter, _ *http.Request) bool {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = io.WriteString(w, loginRequiredBody)
		return true
	}
	for range 3 {
		if err := get(context.Background(), c); !errors.Is(err, ErrLoginRequired) {
			t.Fatalf("err = %v", err)
		}
	}
	if n := f.logins.Load(); n != 1 {
		t.Errorf("logins = %d, want 1", n)
	}
	c.session.refused = time.Now().Add(-loginPause)
	_ = get(context.Background(), c)
	if n := f.logins.Load(); n != 2 {
		t.Errorf("logins after the pause = %d, want 2", n)
	}
}

// Callers drop an object from their records on a not-found error, so a login
// endpoint that answers 404 must not look like one.
func TestFailedLoginIsNotANotFoundError(t *testing.T) {
	for _, when := range []string{"expired session", "refused session"} {
		t.Run(when, func(t *testing.T) {
			var f console
			c := f.client(t)
			f.onLogin = func(_ int32, w http.ResponseWriter) bool {
				w.WriteHeader(http.StatusNotFound)
				return true
			}
			if when == "expired session" {
				c.session.expiry = time.Now().Add(-time.Minute)
			}
			f.revoke()
			for _, attempt := range []string{"first", "within the login pause"} {
				_, err := c.GetWLAN(context.Background(), "default", "id1")
				var notFound *NotFoundError
				if err == nil || errors.As(err, &notFound) || errors.Is(err, ErrNotFound) {
					t.Errorf("%s: err = %v", attempt, err)
				}
				if !strings.Contains(err.Error(), "login failed") || !strings.Contains(err.Error(), "404 Not Found") {
					t.Errorf("%s: err = %v, want the login's own failure", attempt, err)
				}
				var apiErr *APIError
				if when == "expired session" && (!errors.As(err, &apiErr) || apiErr.Status != http.StatusNotFound || apiErr.Path != loginPathNew) {
					t.Errorf("%s: APIError = %+v", attempt, apiErr)
				}
			}
		})
	}
}
