package unifi

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"
	"time"
)

// refusedWrite serves one stored thing. The first write gets refuse, and
// meanwhile someone else switches the thing off.
type refusedWrite struct {
	console
	stored string
	mu     sync.Mutex // a dropped connection does not order the handler before the test
	bodies []string
}

func (f *refusedWrite) writes() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.bodies
}

func (f *refusedWrite) start(t *testing.T, stored, changed string, refuse func(http.ResponseWriter)) *ApiClient {
	t.Helper()
	c := f.client(t)
	c.c.waitMin = time.Millisecond
	f.stored = stored
	f.onRequest = func(w http.ResponseWriter, r *http.Request) bool {
		if r.Method == http.MethodGet {
			_, _ = io.WriteString(w, f.stored)
			return true
		}
		body, _ := io.ReadAll(r.Body)
		f.mu.Lock()
		defer f.mu.Unlock()
		f.bodies = append(f.bodies, string(body))
		if len(f.bodies) == 1 {
			f.stored = changed
			refuse(w)
			return true
		}
		_, _ = io.WriteString(w, "{}")
		return true
	}
	return c
}

func answer(status int, body string) func(http.ResponseWriter) {
	return func(w http.ResponseWriter) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}
}

// Each caller overlays a patch on what it read, so sending the same body again
// could undo what changed in between.
func TestReadModifyWriteNeverResendsAStaleBody(t *testing.T) {
	policy := func(c *ApiClient) error {
		_, err := c.PatchFirewallPolicy(context.Background(), "default", "id1", &FirewallPolicyPatch{Description: Set("new")})
		return err
	}
	ports := func(c *ApiClient) error {
		_, err := c.PatchDevicePorts(context.Background(), "default", "id1",
			[]DevicePortOverridesPatch{{PortIDX: Set(int64(1)), Name: Set("new")}}, nil)
		return err
	}
	for name, tc := range map[string]struct {
		patch                  func(*ApiClient) error
		stored, changed, fresh string
	}{
		"object": {
			policy, `[{"_id":"id1","enabled":true}]`, `[{"_id":"id1","enabled":false}]`,
			`{"_id":"id1","description":"new","enabled":false}`,
		},
		"ports": {
			ports, `{"data":[{"_id":"id1","port_overrides":[{"port_idx":1},{"port_idx":2,"poe_mode":"auto"}]}]}`,
			`{"data":[{"_id":"id1","port_overrides":[{"port_idx":1},{"port_idx":2,"poe_mode":"off"}]}]}`,
			`{"_id":"id1","port_overrides":[{"name":"new","port_idx":1},{"port_idx":2,"poe_mode":"off"}]}`,
		},
	} {
		for refusal, refuse := range map[string]func(http.ResponseWriter){
			"401": answer(http.StatusUnauthorized, loginRequiredBody),
			"429": answer(http.StatusTooManyRequests, ""),
		} {
			t.Run(name+" "+refusal, func(t *testing.T) {
				var f refusedWrite
				c := f.start(t, tc.stored, tc.changed, refuse)
				if err := tc.patch(c); err != nil {
					t.Fatal(err)
				}
				if len(f.writes()) != 2 {
					t.Fatalf("writes = %q, want two", f.writes())
				}
				wantWrite(t, recordedWrite{Body: []byte(f.writes()[1])}, tc.fresh)
			})
		}
		for failure, fail := range map[string]func(http.ResponseWriter){
			"502":             answer(http.StatusBadGateway, ""),
			"coded 500":       answer(http.StatusInternalServerError, `{"code":"api.err.Boom"}`),
			"500 about login": answer(http.StatusInternalServerError, loginRequiredBody),
			"connection lost": hangUp,
			"a login page":    answer(http.StatusOK, "<html>Sign in</html>"),
		} {
			t.Run(name+" "+failure, func(t *testing.T) {
				var f refusedWrite
				c := f.start(t, tc.stored, tc.changed, fail)
				if err := tc.patch(c); !errors.Is(err, ErrOutcomeUnknown) {
					t.Errorf("err = %v", err)
				}
				if len(f.writes()) != 1 {
					t.Errorf("writes = %q, want one", f.writes())
				}
			})
		}
		for refusal, refuse := range map[string]func(http.ResponseWriter){
			"400": answer(http.StatusBadRequest, `{"code":"api.err.Invalid"}`),
			"200": answer(http.StatusOK, `{"meta":{"rc":"error","msg":"api.err.Invalid"}}`),
		} {
			t.Run(name+" refused with "+refusal, func(t *testing.T) {
				var f refusedWrite
				err := tc.patch(f.start(t, tc.stored, tc.changed, refuse))
				var apiErr *APIError
				if !errors.As(err, &apiErr) || errors.Is(err, ErrOutcomeUnknown) || len(f.writes()) != 1 {
					t.Errorf("err = %v after %d writes", err, len(f.writes()))
				}
			})
		}
	}
}

// The login after the session ran out can take minutes, and the object can change
// meanwhile.
func TestReadModifyWriteBuildsAfterTheLogin(t *testing.T) {
	var f refusedWrite
	c := f.start(t, `[{"_id":"id1","enabled":true}]`, `[{"_id":"id1"}]`, answer(http.StatusOK, "{}"))
	serve := f.onRequest
	reads := 0
	f.onRequest = func(w http.ResponseWriter, r *http.Request) bool {
		if r.Method == http.MethodGet {
			if reads++; reads == 1 {
				w.Header().Set("X-Token-Expire-Time", fmt.Sprint(time.Now().Add(-time.Minute).UnixMilli()))
			}
		}
		return serve(w, r)
	}
	f.onLogin = func(int32, http.ResponseWriter) bool {
		f.stored = `[{"_id":"id1","enabled":false}]`
		return false
	}
	_, err := c.PatchFirewallPolicy(context.Background(), "default", "id1", &FirewallPolicyPatch{Description: Set("new")})
	if err != nil || len(f.writes()) != 1 {
		t.Fatalf("err = %v after writes %q", err, f.writes())
	}
	wantWrite(t, recordedWrite{Body: []byte(f.writes()[0])}, `{"_id":"id1","description":"new","enabled":false}`)
}

// The second read of a build can wait for a login while the first one ages.
func TestDoFreshBuildsAgainAfterALoginInTheBuild(t *testing.T) {
	var f console
	c := f.client(t)
	stored, sent := "old", ""
	f.onLogin = func(int32, http.ResponseWriter) bool { stored = "changed"; return false }
	f.onRequest = func(w http.ResponseWriter, r *http.Request) bool {
		if r.Method == http.MethodPut {
			body, _ := io.ReadAll(r.Body)
			sent = string(body)
			return true
		}
		if r.Header.Get("X-Csrf-Token") != f.valid.Load() {
			return false
		}
		_, _ = fmt.Fprintf(w, "%q", stored)
		return true
	}
	builds := 0
	err := c.DoFresh(context.Background(), http.MethodPut, "x", func() (any, error) {
		builds++
		var device, profile string
		if err := c.Do(context.Background(), http.MethodGet, "device", nil, &device); err != nil {
			return nil, err
		}
		if builds == 1 {
			f.valid.Store("revoked")
		}
		return device, c.Do(context.Background(), http.MethodGet, "profile", nil, &profile)
	}, nil)
	if err != nil || sent != `"changed"` || builds != 2 {
		t.Errorf("err = %v, sent %s after %d builds", err, sent, builds)
	}
}

// Someone changes the first thing read while the second read waits.
func TestDoFreshBuildsAgainAfterASlowBuild(t *testing.T) {
	for limited, wantBuilds := range map[int]int{1: 2, 3: 3} {
		stored, sent, listed, refusals := "old", "", 0, 0
		c := apiKeyClient(t, Config{BaseURL: scripted(t, func(w http.ResponseWriter, r *http.Request) {
			switch {
			case r.Method == http.MethodPut:
				body, _ := io.ReadAll(r.Body)
				sent = string(body)
			case strings.HasSuffix(r.URL.Path, "/profile"):
				_, _ = fmt.Fprintf(w, "%q", stored)
			default:
				if listed++; listed%2 == 1 && refusals < limited {
					refusals++
					w.Header().Set("Retry-After", "60")
					w.WriteHeader(http.StatusTooManyRequests)
				}
			}
		}).URL})
		var clock time.Time
		c.c.now = func() time.Time { return clock }
		onWait(c, func(d time.Duration) time.Duration {
			clock, stored = clock.Add(d), "changed"
			return 0
		})
		builds := 0
		err := c.DoFresh(context.Background(), http.MethodPut, "x", func() (any, error) {
			builds++
			var profile string
			if err := c.Do(context.Background(), http.MethodGet, "profile", nil, &profile); err != nil {
				return nil, err
			}
			return profile, c.Do(context.Background(), http.MethodGet, "networks", nil, nil)
		}, nil)
		ok := err == nil && sent == `"changed"`
		if limited == 3 {
			ok = err != nil && !errors.Is(err, ErrOutcomeUnknown) && sent == ""
		}
		if !ok || builds != wantBuilds {
			t.Errorf("%d slow builds: err = %v, sent %s after %d builds", limited, err, sent, builds)
		}
	}
}

// Each session ends while the object is read, and someone changes the object
// during each login.
func TestReadModifyWriteStopsWhenEverySessionEnds(t *testing.T) {
	var f refusedWrite
	c := f.start(t, `[{"_id":"id1","name":"0"}]`, "", answer(http.StatusOK, "{}"))
	serve := f.onRequest
	f.onRequest = func(w http.ResponseWriter, r *http.Request) bool {
		if r.Method == http.MethodGet {
			c.sessionMu.Lock()
			c.session.expiry = time.Now().Add(-time.Second)
			c.sessionMu.Unlock()
		}
		return serve(w, r)
	}
	logins := 0
	f.onLogin = func(int32, http.ResponseWriter) bool {
		logins++
		f.stored = fmt.Sprintf(`[{"_id":"id1","name":"%d"}]`, logins)
		return false
	}
	read := func() (any, error) {
		var out []map[string]any
		if err := c.Do(context.Background(), http.MethodGet, "a", nil, &out); err != nil {
			return nil, err
		}
		return out, c.Do(context.Background(), http.MethodGet, "b", nil, nil)
	}
	c.baseURL.User = url.UserPassword("u", "synthetic-secret")
	err := c.DoFresh(context.Background(), http.MethodPut, "a?ticket=synthetic-secret", read, nil)
	if strings.Contains(fmt.Sprint(err), "synthetic-secret") {
		t.Errorf("err = %v", err)
	}
	if err == nil || errors.Is(err, ErrOutcomeUnknown) || len(f.writes()) != 0 {
		t.Errorf("err = %v after %d logins and writes %q", err, logins, f.writes())
	}
}

// A console whose clock runs behind hands out sessions that look expired.
func TestReadModifyWriteToleratesAClockBehind(t *testing.T) {
	var f refusedWrite
	c := f.start(t, `[{"_id":"id1"}]`, `[{"_id":"id1"}]`, answer(http.StatusOK, "{}"))
	f.onLogin = func(_ int32, w http.ResponseWriter) bool {
		w.Header().Set("X-Token-Expire-Time", fmt.Sprint(time.Now().Add(-time.Minute).UnixMilli()))
		return false
	}
	c.session.expiry = time.Now().Add(-time.Minute)
	_, err := c.PatchFirewallPolicy(context.Background(), "default", "id1", &FirewallPolicyPatch{Name: Set("x")})
	if err != nil || len(f.writes()) != 1 {
		t.Errorf("err = %v after %d writes", err, len(f.writes()))
	}
}

func TestReadModifyWriteIsNotRedirected(t *testing.T) {
	for _, status := range []int{http.StatusFound, http.StatusTemporaryRedirect, http.StatusPermanentRedirect} {
		var f refusedWrite
		c := f.start(t, `[{"_id":"id1"}]`, `[{"_id":"id1"}]`, func(w http.ResponseWriter) {
			w.Header().Set("Location", "/moved")
			w.WriteHeader(status)
		})
		_, err := c.PatchFirewallPolicy(context.Background(), "default", "id1", &FirewallPolicyPatch{Name: Set("x")})
		if !errors.Is(err, ErrOutcomeUnknown) || len(f.writes()) != 1 {
			t.Errorf("%d: err = %v after %d writes", status, err, len(f.writes()))
		}
	}
}

// Run under -race: another caller logs in while the body is built.
func TestDoFreshWhileAnotherCallerLogsIn(t *testing.T) {
	var f console
	c := f.client(t)
	old := c.session
	err := c.DoFresh(context.Background(), http.MethodPut, "x", func() (any, error) {
		go func() { _, _ = c.currentSession(context.Background(), old) }()
		time.Sleep(50 * time.Millisecond) // waiting for the login would order it before the write
		return "body", nil
	}, nil)
	if err != nil {
		t.Error(err)
	}
}

func TestReadModifyWriteStopsWhenTheObjectIsGone(t *testing.T) {
	var f refusedWrite
	c := f.start(t, `[{"_id":"id1"}]`, `[]`, answer(http.StatusUnauthorized, loginRequiredBody))
	_, err := c.PatchFirewallPolicy(context.Background(), "default", "id1", &FirewallPolicyPatch{Name: Set("x")})
	if !errors.Is(err, ErrNotFound) || len(f.writes()) != 1 {
		t.Errorf("err = %v after %d writes", err, len(f.writes()))
	}
}

func TestReadModifyWriteKeepsTheRetryLimits(t *testing.T) {
	var f refusedWrite
	c := f.start(t, `[{"_id":"id1"}]`, "", nil)
	waits := recordWaits(c)
	inner := f.onRequest
	hint := "86400"
	f.onRequest = func(w http.ResponseWriter, r *http.Request) bool {
		if r.Method == http.MethodGet {
			return inner(w, r)
		}
		f.bodies = append(f.bodies, "")
		w.Header().Set("Retry-After", hint)
		w.WriteHeader(http.StatusTooManyRequests)
		return true
	}
	for _, tc := range []struct {
		hint           string
		writes, waited int
	}{{"86400", 1, 0}, {"1", 5, 4}} {
		f.bodies, *waits, hint = nil, nil, tc.hint
		_, err := c.PatchFirewallPolicy(context.Background(), "default", "id1", &FirewallPolicyPatch{Name: Set("x")})
		var limited *RateLimitError
		if !errors.As(err, &limited) || len(f.writes()) != tc.writes || len(*waits) != tc.waited {
			t.Errorf("Retry-After %s: err = %v after %d writes and waits %v", tc.hint, err, len(f.writes()), *waits)
		}
	}
}

func TestReadModifyWriteStopsOnCancel(t *testing.T) {
	var f refusedWrite
	c := f.start(t, `[{"_id":"id1"}]`, `[{"_id":"id1"}]`, answer(http.StatusTooManyRequests, ""))
	ctx, cancel := context.WithCancel(context.Background())
	onWait(c, func(time.Duration) time.Duration { cancel(); return time.Hour })
	_, err := c.PatchFirewallPolicy(ctx, "default", "id1", &FirewallPolicyPatch{Name: Set("x")})
	if !errors.Is(err, context.Canceled) || errors.Is(err, ErrOutcomeUnknown) || len(f.writes()) != 1 {
		t.Errorf("err = %v after %d writes", err, len(f.writes()))
	}
}

func TestDoFreshBuildsEachBodyAnew(t *testing.T) {
	put := func(c *ApiClient) error {
		const path = "api/s/default/rest/thing/id1"
		return c.DoFresh(context.Background(), http.MethodPut, path, func() (any, error) {
			var stored map[string]any
			if err := c.Do(context.Background(), http.MethodGet, path, nil, &stored); err != nil {
				return nil, err
			}
			stored["name"] = "new"
			return stored, nil
		}, nil)
	}
	t.Run("refused", func(t *testing.T) {
		var f refusedWrite
		c := f.start(t, `{"enabled":true}`, `{"enabled":false}`, answer(http.StatusTooManyRequests, ""))
		if err := put(c); err != nil {
			t.Fatal(err)
		}
		if len(f.writes()) != 2 {
			t.Fatalf("writes = %q, want two", f.writes())
		}
		wantWrite(t, recordedWrite{Body: []byte(f.writes()[1])}, `{"enabled":false,"name":"new"}`)
	})
	t.Run("answer lost", func(t *testing.T) {
		var f refusedWrite
		c := f.start(t, `{"enabled":true}`, `{"enabled":false}`, hangUp)
		if err := put(c); !errors.Is(err, ErrOutcomeUnknown) || len(f.writes()) != 1 {
			t.Errorf("err = %v after %d writes", err, len(f.writes()))
		}
	})
	t.Run("nothing to write", func(t *testing.T) {
		var f refusedWrite
		c := f.start(t, `{}`, `{}`, hangUp)
		nothing := func() (any, error) { return nil, nil }
		if err := c.DoFresh(context.Background(), http.MethodPut, "x", nothing, nil); err != nil || len(f.writes()) != 0 {
			t.Errorf("err = %v after %d writes", err, len(f.writes()))
		}
		if err := c.DoFresh(context.Background(), http.MethodPut, "//elsewhere/x", nothing, nil); err == nil {
			t.Error("a path that names a host was accepted")
		}
	})
}

func TestPatchReadsAgainWhenTheAnswerNamesAnotherObject(t *testing.T) {
	var f console
	c := f.client(t)
	reads := 0
	f.onRequest = func(w http.ResponseWriter, r *http.Request) bool {
		if r.Method != http.MethodGet {
			_, _ = io.WriteString(w, `{"_id":"id2","description":"other"}`)
			return true
		}
		reads++
		fmt.Fprintf(w, `[{"_id":"id1","description":"read %d"}]`, reads)
		return true
	}
	policy, err := c.PatchFirewallPolicy(context.Background(), "default", "id1", &FirewallPolicyPatch{Description: Set("new")})
	if err != nil || policy.ID != "id1" || value(policy.Description) != "read 2" || reads != 2 {
		t.Errorf("policy = %+v after %d reads, err = %v", policy, reads, err)
	}
}
