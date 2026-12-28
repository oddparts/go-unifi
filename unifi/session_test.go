package unifi

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"
)

// Run under -race: any response may replace the CSRF token and its expiry
// while other requests are reading them.
func TestSessionHeadersOnParallelRequests(t *testing.T) {
	for name, cfg := range map[string]Config{
		"password": {Username: "admin", Password: "admin"},
		"api key":  {APIKey: "test-key"},
	} {
		t.Run(name, func(t *testing.T) {
			srv := scripted(t, func(w http.ResponseWriter, r *http.Request) {
				expiry := fmt.Sprint(time.Now().Add(time.Hour).UnixMilli())
				w.Header().Set("X-Token-Expire-Time", expiry)
				// Login and reads answer with one header, writes with the other.
				if r.Method == http.MethodGet || r.URL.Path == loginPathNew {
					w.Header().Set("X-Csrf-Token", "tok")
				} else {
					w.Header().Set("X-Updated-Csrf-Token", "updated")
				}
			})
			cfg.BaseURL = srv.URL
			c, err := New(context.Background(), &cfg)
			if err != nil {
				t.Fatalf("New: %v", err)
			}

			var wg sync.WaitGroup
			for range 8 {
				for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodPut} {
					wg.Go(func() {
						if err := c.do(context.Background(), method, "api/thing", nil, nil); err != nil {
							t.Error(err)
						}
					})
				}
			}
			wg.Wait()
		})
	}
}
