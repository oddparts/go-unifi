package unifi

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
)

func TestErrorsNameTheStatus(t *testing.T) {
	for _, tc := range []struct {
		name string
		code int
		body string
	}{
		{"HTML", http.StatusForbidden, "<html>Forbidden</html>"},
		{"empty body", http.StatusForbidden, ""},
		{"retries used up", http.StatusServiceUnavailable, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := scripted(t, func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tc.code)
				_, _ = w.Write([]byte(tc.body))
			})
			c := apiKeyClient(t, Config{BaseURL: srv.URL})
			recordWaits(c)
			err := c.Do(context.Background(), http.MethodGet, "api/thing", nil, nil)
			if err == nil || !strings.Contains(err.Error(), http.StatusText(tc.code)) ||
				!strings.Contains(err.Error(), "/api/thing") {
				t.Fatalf("err = %v", err)
			}
		})
	}
}

// A proxy that ends a session may answer a write with its login page.
func TestAnswerThatIsNotJSONIsAnError(t *testing.T) {
	body := "<html>Sign in</html>"
	srv := scripted(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte(body)) })
	c := apiKeyClient(t, Config{BaseURL: srv.URL})
	ctx := context.Background()
	calls := map[string]func() error{
		"delete":  func() error { return c.DeleteWLAN(ctx, "default", "id1") },
		"command": func() error { return c.RestartDevice(ctx, "default", "00:00:5e:00:53:01") },
		"read":    func() error { _, err := c.GetWLAN(ctx, "default", "id1"); return err },
	}
	for name, call := range calls {
		err := call()
		var apiErr *APIError
		if !errors.As(err, &apiErr) || apiErr.Status != http.StatusOK || apiErr.Body != body || !strings.Contains(err.Error(), "not JSON") {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	for _, body = range []string{"", "\n", "{}"} {
		for _, name := range []string{"delete", "command"} {
			if err := calls[name](); err != nil {
				t.Errorf("%s answered %q: %v", name, body, err)
			}
		}
	}
}
