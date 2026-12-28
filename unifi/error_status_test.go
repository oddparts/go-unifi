package unifi

import (
	"context"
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
