package unifi

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// onWait sees each wait the transport is about to take and picks the one it
// really takes.
func onWait(c *ApiClient, f func(time.Duration) time.Duration) {
	c.c.after = func(d time.Duration) <-chan time.Time { return time.After(f(d)) }
}

// recordWaits skips every wait and returns what each would have been.
func recordWaits(c *ApiClient) *[]time.Duration {
	waits := new([]time.Duration)
	onWait(c, func(d time.Duration) time.Duration {
		*waits = append(*waits, d)
		return 0
	})
	return waits
}

// scripted serves handler for everything but the client's setup requests.
func scripted(t *testing.T, handler http.HandlerFunc) *httptest.Server {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !handleNewStyleSetup(w, r) {
			handler(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func apiKeyClient(t *testing.T, cfg Config) *ApiClient {
	t.Helper()
	cfg.APIKey = "test-key"
	c, err := New(context.Background(), &cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return c
}

func TestTransportDefaultRetryBudgetResendsBody(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		t.Run(method, func(t *testing.T) {
			var bodies []string
			srv := scripted(t, func(w http.ResponseWriter, r *http.Request) {
				b, _ := io.ReadAll(r.Body)
				bodies = append(bodies, string(b))
				w.WriteHeader(http.StatusBadGateway)
			})
			c := apiKeyClient(t, Config{BaseURL: srv.URL})
			waits := recordWaits(c)

			var body any
			want := ""
			if method != http.MethodGet {
				body, want = map[string]string{"name": "x"}, `{"name":"x"}`
			}
			err := c.do(context.Background(), method, "api/thing", body, nil)
			if err == nil || !strings.Contains(err.Error(), "502 Bad Gateway") {
				t.Fatalf("err = %v", err)
			}
			if !slices.Equal(bodies, []string{want, want, want, want, want}) {
				t.Errorf("bodies = %q", bodies)
			}
			s := time.Second
			if !slices.Equal(*waits, []time.Duration{s, 2 * s, 4 * s, 8 * s}) {
				t.Errorf("waits = %v", *waits)
			}
		})
	}
}

func TestTransportBackoff(t *testing.T) {
	for _, tc := range []struct {
		name       string
		status     int
		retryAfter string
		min, max   time.Duration
	}{
		{"429 seconds", 429, "7", 7 * time.Second, 7 * time.Second},
		{"429 beyond the cap", 429, "120", 2 * time.Minute, 2 * time.Minute},
		{"429 zero", 429, "0", 0, 0},
		{"503 date", 503, time.Now().Add(time.Minute).UTC().Format(http.TimeFormat), 58 * time.Second, time.Minute},
		{"503 past date", 503, "Fri, 31 Dec 1999 23:59:59 GMT", 0, 0},
		{"429 unparseable", 429, "soon", time.Second, time.Second},
		{"429 negative", 429, "-1", time.Second, time.Second},
		{"500 ignores the header", 500, "7", time.Second, time.Second},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var hits atomic.Int32
			srv := scripted(t, func(w http.ResponseWriter, _ *http.Request) {
				if hits.Add(1) == 1 {
					w.Header().Set("Retry-After", tc.retryAfter)
					w.WriteHeader(tc.status)
				}
			})
			c := apiKeyClient(t, Config{BaseURL: srv.URL})
			waits := recordWaits(c)
			if err := c.do(context.Background(), http.MethodGet, "api/thing", nil, nil); err != nil {
				t.Fatal(err)
			}
			if len(*waits) != 1 || (*waits)[0] < tc.min || (*waits)[0] > tc.max {
				t.Errorf("waits = %v, want one in [%v, %v]", *waits, tc.min, tc.max)
			}
		})
	}
}

func TestTransportBoundsTheTotalWait(t *testing.T) {
	for _, tc := range []struct {
		status     int
		retryAfter string
		waits      []time.Duration
	}{
		{http.StatusServiceUnavailable, "86400", nil},
		{http.StatusTooManyRequests, "121", nil},
		{http.StatusTooManyRequests, "50", []time.Duration{50 * time.Second, 50 * time.Second}},
	} {
		t.Run(fmt.Sprint(tc.status, " ", tc.retryAfter), func(t *testing.T) {
			srv := scripted(t, func(w http.ResponseWriter, _ *http.Request) {
				w.Header().Set("Retry-After", tc.retryAfter)
				w.WriteHeader(tc.status)
			})
			c := apiKeyClient(t, Config{BaseURL: srv.URL})
			waits := recordWaits(c)
			err := c.do(context.Background(), http.MethodGet, "api/thing", nil, nil)
			var apiErr *APIError
			if !errors.As(err, &apiErr) || apiErr.Status != tc.status {
				t.Errorf("err = %v", err)
			}
			if !slices.Equal(*waits, tc.waits) {
				t.Errorf("waits = %v, want %v", *waits, tc.waits)
			}
		})
	}
}

// A 429 is a refusal, so even a POST is sent again.
func TestTransportRetriesPostOn429(t *testing.T) {
	var bodies []string
	srv := scripted(t, func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		bodies = append(bodies, string(b))
		if len(bodies) == 1 {
			w.Header().Set("Retry-After", "0")
			w.WriteHeader(http.StatusTooManyRequests)
		}
	})
	c := apiKeyClient(t, Config{BaseURL: srv.URL})
	if err := c.do(context.Background(), http.MethodPost, "api/thing", map[string]int{"n": 1}, nil); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(bodies, []string{`{"n":1}`, `{"n":1}`}) {
		t.Errorf("bodies = %q", bodies)
	}
}

func TestTransportSpentBudgetKeepsRateLimitHint(t *testing.T) {
	var hits atomic.Int32
	srv := scripted(t, func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.Header().Set("Retry-After", "7")
		w.WriteHeader(http.StatusTooManyRequests)
	})
	c := apiKeyClient(t, Config{BaseURL: srv.URL, RetryMax: Ptr(2)})
	recordWaits(c)
	err := c.do(context.Background(), http.MethodGet, "api/thing", nil, nil)
	var rle *RateLimitError
	if !errors.As(err, &rle) || rle.RetryAfter != 7*time.Second {
		t.Fatalf("err = %v", err)
	}
	if n := hits.Load(); n != 3 {
		t.Errorf("attempts = %d", n)
	}
}

func TestTransportLeavesLoginRateLimitToTheCaller(t *testing.T) {
	for _, path := range []string{loginPath, loginPathNew} {
		var hits atomic.Int32
		srv := scripted(t, func(w http.ResponseWriter, _ *http.Request) {
			hits.Add(1)
			w.WriteHeader(http.StatusTooManyRequests)
		})
		c := apiKeyClient(t, Config{BaseURL: srv.URL})
		recordWaits(c)
		err := c.do(context.Background(), http.MethodPost, path, nil, nil)
		var rle *RateLimitError
		if !errors.As(err, &rle) || hits.Load() != 1 {
			t.Errorf("%s: err = %v after %d attempts", path, err, hits.Load())
		}
	}
}

func TestTransportRetryMaxZero(t *testing.T) {
	var hits atomic.Int32
	srv := scripted(t, func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	})
	c := apiKeyClient(t, Config{BaseURL: srv.URL, RetryMax: Ptr(0)})
	err := c.do(context.Background(), http.MethodGet, "api/thing", nil, nil)
	if err == nil || hits.Load() != 1 {
		t.Errorf("err = %v after %d attempts", err, hits.Load())
	}
}

func TestTransportRetryStopsOnCancel(t *testing.T) {
	var hits atomic.Int32
	srv := scripted(t, func(w http.ResponseWriter, _ *http.Request) {
		hits.Add(1)
		w.WriteHeader(http.StatusInternalServerError)
	})
	c := apiKeyClient(t, Config{BaseURL: srv.URL})
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	ctx, stop := context.WithCancel(ctx)
	onWait(c, func(time.Duration) time.Duration {
		stop()
		return time.Hour
	})
	err := c.do(ctx, http.MethodGet, "api/thing", nil, nil)
	if !errors.Is(err, context.Canceled) || hits.Load() != 1 {
		t.Errorf("err = %v after %d attempts", err, hits.Load())
	}
}

func TestTransportDoesNotRetryUntrustedCertificate(t *testing.T) {
	srv := httptest.NewTLSServer(http.NotFoundHandler())
	defer srv.Close()
	// RetryMax 0 keeps New's own status request from backing off.
	c := apiKeyClient(t, Config{BaseURL: srv.URL, RetryMax: Ptr(0)})
	c.c.retryMax = 4
	waits := recordWaits(c)
	attempts := countAttempts(t, c)
	err := c.do(context.Background(), http.MethodGet, "api/thing", nil, nil)
	if err == nil || !strings.Contains(err.Error(), "certificate") {
		t.Fatalf("err = %v", err)
	}
	if attempts.Load() != 1 || len(*waits) != 0 {
		t.Errorf("attempts = %d, waits = %v", attempts.Load(), *waits)
	}
}

func TestTransportDefaults(t *testing.T) {
	srv := scripted(t, func(http.ResponseWriter, *http.Request) {})
	c := apiKeyClient(t, Config{BaseURL: srv.URL})
	tr, ok := c.c.http.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("transport is %T", c.c.http.Transport)
	}
	if tr == http.DefaultTransport || tr.Proxy == nil || tr.DialContext == nil || !tr.ForceAttemptHTTP2 ||
		tr.MaxIdleConns != 100 || tr.MaxIdleConnsPerHost < 2 || tr.IdleConnTimeout != 90*time.Second ||
		tr.TLSHandshakeTimeout != 10*time.Second || tr.ExpectContinueTimeout != time.Second {
		t.Errorf("transport settings changed: %+v", tr)
	}
}

type printfRecorder struct{ lines []string }

func (r *printfRecorder) Printf(format string, v ...any) {
	r.lines = append(r.lines, fmt.Sprintf(format, v...))
}

type leveledRecorder struct{ printfRecorder }

func (r *leveledRecorder) record(level, msg string, kv []any) {
	r.lines = append(r.lines, level+" "+msg+" "+fmt.Sprint(kv[0]))
}
func (r *leveledRecorder) Error(msg string, kv ...any) { r.record("error", msg, kv) }
func (r *leveledRecorder) Info(msg string, kv ...any)  { r.record("info", msg, kv) }
func (r *leveledRecorder) Debug(msg string, kv ...any) { r.record("debug", msg, kv) }
func (r *leveledRecorder) Warn(msg string, kv ...any)  { r.record("warn", msg, kv) }

func TestTransportLogger(t *testing.T) {
	srv := scripted(t, func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	})
	plain, leveled := &printfRecorder{}, &leveledRecorder{}
	for _, tc := range []struct {
		logger any
		lines  *[]string
		want   []string
	}{
		{plain, &plain.lines, []string{
			"[DEBUG] GET " + srv.URL + "/proxy/network/api/thing",
			"[DEBUG] GET " + srv.URL + "/proxy/network/api/thing (status: 500): retrying in 1ms (1 left)",
		}},
		{leveled, &leveled.lines, []string{
			"debug performing request method",
			"debug retrying request request",
		}},
	} {
		c := apiKeyClient(t, Config{BaseURL: srv.URL, Logger: tc.logger, RetryMax: Ptr(1)})
		c.c.waitMin = time.Millisecond
		*tc.lines = nil
		_ = c.do(context.Background(), http.MethodGet, "api/thing", nil, nil)
		if !slices.Equal(*tc.lines, tc.want) {
			t.Errorf("lines = %q, want %q", *tc.lines, tc.want)
		}
	}

	// A dropped connection is also reported as a failed request.
	gone := scripted(t, func(http.ResponseWriter, *http.Request) {})
	c := apiKeyClient(t, Config{BaseURL: gone.URL, Logger: leveled, RetryMax: Ptr(0)})
	gone.Close()
	leveled.lines = nil
	_ = c.do(context.Background(), http.MethodGet, "api/thing", nil, nil)
	if !slices.Contains(leveled.lines, "error request failed error") {
		t.Errorf("lines = %q", leveled.lines)
	}
}

func TestLoginExpiredSessionLogsInOnce(t *testing.T) {
	var logins atomic.Int32
	srv := scripted(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == loginPathNew {
			logins.Add(1)
			w.Header().Set("X-Csrf-Token", "tok")
			w.Header().Set("X-Token-Expire-Time", fmt.Sprint(time.Now().Add(time.Hour).UnixMilli()))
		}
	})
	c, err := New(context.Background(), &Config{BaseURL: srv.URL, Username: "admin", Password: "admin"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	logins.Store(0)
	c.session.expiry = time.Now().Add(-time.Minute)

	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if err := c.do(context.Background(), http.MethodGet, "api/thing", nil, nil); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if n := logins.Load(); n != 1 {
		t.Errorf("logins = %d, want 1", n)
	}
}
