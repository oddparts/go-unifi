package unifi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const loginRequiredBody = `{"meta":{"rc":"error","msg":"api.err.LoginRequired"},"data":[]}`

// console is a UniFi OS stand-in that accepts only the token its last login
// handed out. onLogin and onRequest, when set, may answer first.
type console struct {
	logins, requests atomic.Int32
	valid            atomic.Value // the accepted token
	refusal          string       // the body of a 401
	onLogin          func(n int32, w http.ResponseWriter) bool
	onRequest        func(w http.ResponseWriter, r *http.Request) bool
}

func (f *console) client(t *testing.T) *ApiClient {
	t.Helper()
	if f.refusal == "" {
		f.refusal = loginRequiredBody
	}
	srv := scripted(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == loginPathNew {
			n := f.logins.Add(1)
			if f.onLogin == nil || !f.onLogin(n, w) {
				token := fmt.Sprint("token-", n)
				f.valid.Store(token)
				w.Header().Set("X-Csrf-Token", token)
			}
			return
		}
		f.requests.Add(1)
		if f.onRequest != nil && f.onRequest(w, r) {
			return
		}
		if r.Header.Get("X-Csrf-Token") != f.valid.Load() {
			w.WriteHeader(http.StatusUnauthorized)
			_, _ = io.WriteString(w, f.refusal)
		}
	})
	c, err := New(context.Background(), &Config{BaseURL: srv.URL, Username: "admin", Password: "synthetic-pw"})
	if err != nil {
		t.Fatal(err)
	}
	f.logins.Store(0)
	return c
}

// revoke makes the console refuse the session it handed out.
func (f *console) revoke() { f.valid.Store("none") }

func get(ctx context.Context, c *ApiClient) error {
	return c.do(ctx, http.MethodGet, "api/thing", nil, nil)
}

func hangUp(w http.ResponseWriter) {
	conn, _, _ := w.(http.Hijacker).Hijack()
	_ = conn.Close()
}

func TestReloginIsSharedAfter401(t *testing.T) {
	const callers = 8
	var f console
	var refusals sync.WaitGroup
	refusals.Add(callers)
	c := f.client(t)
	f.onRequest = func(_ http.ResponseWriter, r *http.Request) bool {
		if r.Header.Get("X-Csrf-Token") != f.valid.Load() {
			refusals.Done() // answer no 401 until every caller is owed one
			refusals.Wait()
		}
		return false
	}
	f.revoke()

	var wg sync.WaitGroup
	for range callers {
		wg.Go(func() {
			if err := get(context.Background(), c); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if n := f.logins.Load(); n != 1 {
		t.Errorf("logins = %d, want 1", n)
	}
}

func TestReloginOutlivesTheCallerThatStartedIt(t *testing.T) {
	var f console
	c := f.client(t)
	started, release := make(chan struct{}), make(chan struct{})
	f.onLogin = func(int32, http.ResponseWriter) bool {
		close(started)
		<-release
		return false
	}
	f.revoke()

	ctx, cancel := context.WithCancel(context.Background())
	first := make(chan error, 1)
	go func() { first <- get(ctx, c) }()
	<-started
	second := make(chan error, 1)
	go func() { second <- get(context.Background(), c) }()

	cancel()
	select {
	case err := <-first:
		if !errors.Is(err, context.Canceled) {
			t.Errorf("err = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Error("a caller waited past its own context")
	}
	close(release)
	if err := <-second; err != nil {
		t.Error(err)
	}
	if n := f.logins.Load(); n != 1 {
		t.Errorf("logins = %d, want 1", n)
	}
}

// The slow answer also carries the old session's token, which must not replace
// the new one.
func TestSlowRequestDoesNotBlockRelogin(t *testing.T) {
	var f console
	c := f.client(t)
	started, release := make(chan struct{}), make(chan struct{})
	f.onRequest = func(w http.ResponseWriter, r *http.Request) bool {
		if r.Method != http.MethodPut {
			return false
		}
		old := r.Header.Get("X-Csrf-Token")
		close(started)
		<-release
		w.Header().Set("X-Csrf-Token", old)
		return true
	}
	slow := make(chan error, 1)
	go func() { slow <- c.do(context.Background(), http.MethodPut, "api/slow", nil, nil) }()
	<-started
	f.revoke()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := get(ctx, c); err != nil {
		t.Errorf("behind a slow request: %v", err)
	}
	close(release)
	if err := <-slow; err != nil {
		t.Error(err)
	}
	if err := get(ctx, c); err != nil || f.logins.Load() != 1 {
		t.Errorf("err = %v after %d logins, want 1", err, f.logins.Load())
	}
}

func TestFailedReloginIsNotSticky(t *testing.T) {
	for name, fail := range map[string]func(http.ResponseWriter){
		"connection lost": hangUp,
		"unavailable":     func(w http.ResponseWriter) { w.WriteHeader(http.StatusServiceUnavailable) },
	} {
		t.Run(name, func(t *testing.T) {
			var f console
			c := f.client(t)
			f.onLogin = func(n int32, w http.ResponseWriter) bool {
				if n == 1 {
					fail(w)
				}
				return n == 1
			}
			f.revoke()
			if err := get(context.Background(), c); err == nil {
				t.Fatal("no error from a failed login")
			}
			if err := get(context.Background(), c); err != nil {
				t.Errorf("the next request: %v", err)
			}
		})
	}
}

// Anything but GET, PUT and DELETE is sent again only if the 401 came from the
// check in front of the request.
func TestReloginReplaysOnlyWhatIsSafe(t *testing.T) {
	for _, tc := range []struct {
		method, refusal string
		replayed        bool
	}{
		{http.MethodPut, "gateway says no", true},
		{http.MethodDelete, "gateway says no", true},
		{http.MethodPost, loginRequiredBody, true},
		{http.MethodPost, "Unauthorized", true},
		{http.MethodPost, "gateway says no", false},
		{http.MethodPost, `{"code":"api.err.Other","message":"no"}`, false},
		{http.MethodPatch, "gateway says no", false},
	} {
		t.Run(tc.method+" "+tc.refusal, func(t *testing.T) {
			f := console{refusal: tc.refusal}
			c := f.client(t)
			var bodies []string
			f.onRequest = func(_ http.ResponseWriter, r *http.Request) bool {
				b, _ := io.ReadAll(r.Body)
				bodies = append(bodies, string(b))
				return false
			}
			f.revoke()

			// The secret is hidden in the answer, which must still be understood.
			err := c.do(context.Background(), tc.method, "api/thing", map[string]string{"x_password": "Unauthorized"}, nil)
			var required *LoginRequiredError
			if tc.replayed && err != nil || !tc.replayed && !errors.As(err, &required) {
				t.Errorf("err = %v", err)
			}
			want := `["{\"x_password\":\"Unauthorized\"}"]`
			if tc.replayed {
				want = `["{\"x_password\":\"Unauthorized\"}","{\"x_password\":\"Unauthorized\"}"]`
			}
			if got, _ := json.Marshal(bodies); string(got) != want {
				t.Errorf("bodies = %s, want %s", got, want)
			}
			// Either way the session is good again.
			bodies = nil
			if err := c.do(context.Background(), tc.method, "api/thing", nil, nil); err != nil || len(bodies) != 1 || f.logins.Load() != 1 {
				t.Errorf("next request: %v, %d sent, %d logins", err, len(bodies), f.logins.Load())
			}
		})
	}
}

// One item of a command can fail for want of a login after others succeeded.
func TestLoginErrorOfAnItemDoesNotReplayACommand(t *testing.T) {
	const item = `"data":[{"rc":"ok"},{"rc":"error","msg":"api.err.LoginRequired"}]`
	for name, tc := range map[string]struct {
		status int
		body   string
	}{
		"500 item":     {http.StatusInternalServerError, `{"meta":{"rc":"error","msg":"api.err.Partial"},` + item + `}`},
		"401 item":     {http.StatusUnauthorized, `{"meta":{"rc":"error","msg":"api.err.Partial"},` + item + `}`},
		"500 envelope": {http.StatusInternalServerError, loginRequiredBody},
	} {
		t.Run(name, func(t *testing.T) {
			var f console
			c := f.client(t)
			f.onRequest = func(w http.ResponseWriter, _ *http.Request) bool {
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
				return true
			}
			err := c.RestartDevice(context.Background(), "default", "00:00:5e:00:53:01")
			if !errors.Is(err, ErrLoginRequired) {
				t.Errorf("err = %v", err)
			}
			if n := f.requests.Load(); n != 1 {
				t.Errorf("sent %d times, want 1", n)
			}
		})
	}
}
