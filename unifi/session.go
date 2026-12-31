package unifi

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"
)

const (
	// loginTimeout bounds a login shared between callers. It leaves room for
	// loginWithRetry to sit out a rate limit.
	loginTimeout = 5 * time.Minute
	// loginPause is how long the client waits before logging in again after the
	// controller refused the login, or refused a request despite a new session.
	loginPause = time.Minute
)

// session is what one login earned. Each login makes a new one, so a late answer
// to an old request cannot change it. ApiClient.sessionMu guards the rest.
type session struct {
	jar     http.CookieJar
	csrf    string
	expiry  time.Time
	refused time.Time // when a request got a 401 although the session was new
	noTime  bool      // the login was already over by our clock, so do not go by it
}

// loginCall is a login that every caller needing one waits for. session and err
// are set before done is closed.
type loginCall struct {
	done    chan struct{}
	session *session
	err     error
}

func newSession() *session {
	jar, _ := cookiejar.New(nil) // never fails without options
	return &session{jar: jar}
}

// isNewStyle returns true if the client is configured for UniFi OS authentication
// (TOKEN cookie + X-CSRF-Token via /api/auth/login). Returns false for standalone
// Network Application authentication (unifises cookie via /api/login).
func (c *ApiClient) isNewStyle() bool {
	return c.loginPath == loginPathNew
}

// isLoggedIn reports whether s holds a login: a CSRF token on UniFi OS, a
// unifises cookie on a standalone controller. The caller holds sessionMu.
func (c *ApiClient) isLoggedIn(s *session) bool {
	if c.isNewStyle() {
		return s.csrf != ""
	}
	return slices.ContainsFunc(s.jar.Cookies(c.baseURL), func(cookie *http.Cookie) bool {
		return cookie.Name == "unifises"
	})
}

func (c *ApiClient) usesPassword() bool {
	return c.apiKey == "" && c.username != "" && c.password != ""
}

// currentSession returns a session to send with. It logs in when there is none,
// it expired, or it is the one the controller rejected. Callers share one login,
// and each waits no longer than its own context allows.
func (c *ApiClient) currentSession(ctx context.Context, rejected *session) (*session, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	c.sessionMu.Lock()
	if s := c.session; s != rejected && c.usable(s) {
		c.sessionMu.Unlock()
		return s, nil
	}
	call := c.login
	if call == nil {
		if c.loginErr != nil && time.Since(c.loginErrAt) < loginPause {
			defer c.sessionMu.Unlock()
			return nil, fmt.Errorf("login failed: %w", c.loginErr)
		}
		call = &loginCall{done: make(chan struct{})}
		c.login = call
		go c.sharedLogin(context.WithoutCancel(ctx), call)
	}
	c.sessionMu.Unlock()

	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-call.done:
	}
	if call.err != nil {
		return nil, fmt.Errorf("login failed: %w", call.err)
	}
	return call.session, nil
}

// usable reports whether s can be sent with. The caller holds sessionMu.
func (c *ApiClient) usable(s *session) bool {
	return c.isLoggedIn(s) && (s.expiry.IsZero() || time.Now().Before(s.expiry))
}

// heldSession returns the session at hand, without waiting for a login, and
// whether it can be sent with.
func (c *ApiClient) heldSession() (*session, bool) {
	c.sessionMu.Lock()
	defer c.sessionMu.Unlock()
	return c.session, !c.usesPassword() || c.usable(c.session)
}

func (c *ApiClient) sharedLogin(ctx context.Context, call *loginCall) {
	ctx, cancel := context.WithTimeout(ctx, loginTimeout)
	defer cancel()
	s, err := c.loginWithRetry(ctx)

	c.sessionMu.Lock()
	defer c.sessionMu.Unlock()
	call.session, call.err = s, err
	c.login, c.loginErr = nil, nil
	if err == nil {
		c.session = s
	} else if loginRefused(err) {
		c.loginErr, c.loginErrAt = err, time.Now()
	}
	close(call.done)
}

// loginRefused reports whether the controller itself turned the login down.
// Anything else, such as a lost connection, may work on the next try.
func loginRefused(err error) bool {
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return false
	}
	var apiErr *APIError
	return errors.Is(err, errLoginNotEstablished) || errors.As(err, &apiErr) && apiErr.Status < 500
}

// doLogin logs in once, into a session of its own.
func (c *ApiClient) doLogin(ctx context.Context) (*session, error) {
	s := newSession()
	err := c.doRequest(ctx, c.c, s, http.MethodPost, c.loginPath, &struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}{
		Username: c.username,
		Password: c.password,
	}, nil)
	if err != nil {
		return nil, err
	}

	// A 2xx with no session (empty body / missing CSRF cookie) happens when the
	// controller throttles login without a clear error status. Treat it as a
	// retryable failure instead of a silent "logged-in but broken" state.
	c.sessionMu.Lock()
	defer c.sessionMu.Unlock()
	if !c.isLoggedIn(s) {
		return nil, errLoginNotEstablished
	}
	if s.noTime = !c.usable(s); s.noTime {
		s.expiry = time.Time{}
	}
	return s, nil
}

// loginWithRetry performs login, retrying on controller rate-limiting (HTTP 429)
// and on success-without-session responses. It honors the controller's
// Retry-After hint (capped by loginRetryMaxWait) so a normal Terraform workflow
// survives the login rate-limit instead of failing with a confusing error. All
// its waits together stay within maxRetryWait.
func (c *ApiClient) loginWithRetry(ctx context.Context) (*session, error) {
	var lastErr error
	var waited time.Duration
	for attempt := 0; attempt < loginRetryMax; attempt++ {
		s, err := c.doLogin(ctx)
		if err == nil {
			return s, nil
		}
		lastErr = err

		var rle *RateLimitError
		isRateLimit := errors.As(err, &rle)
		if !isRateLimit && !errors.Is(err, errLoginNotEstablished) {
			return nil, err // not a transient rate-limit condition
		}

		if attempt == loginRetryMax-1 {
			break // don't sleep after the final attempt
		}

		var wait time.Duration
		if isRateLimit && rle.RetryAfter > 0 {
			// Honor the controller's Retry-After hint, capped.
			wait = min(rle.RetryAfter, loginRetryMaxWait)
		} else {
			// No usable Retry-After (UniFi's login 429 sends none): back off
			// exponentially from the base so a single run rides out the window.
			wait = loginRetryBackoff << attempt
			if wait <= 0 || wait > loginRetryBackoffCap {
				wait = loginRetryBackoffCap
			}
		}
		if waited += wait; waited > maxRetryWait {
			break
		}

		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("%w, waiting to repeat a login: %w", ctx.Err(), lastErr)
		case <-c.c.after(wait):
		}
	}
	return nil, lastErr
}

// do sends one request. Under username and password it logs in first when
// needed, and once more when the controller no longer accepts the session.
func (c *ApiClient) do(
	ctx context.Context,
	method, relativeURL string,
	reqBody any,
	respBody any,
	query ...map[string]string,
) error {
	if !c.usesPassword() {
		return c.doRequest(ctx, c.c, c.session, method, relativeURL, reqBody, respBody, query...)
	}

	s, err := c.currentSession(ctx, nil)
	if err != nil {
		return err
	}
	err = c.doRequest(ctx, c.c, s, method, relativeURL, reqBody, respBody, query...)
	if !errors.Is(err, ErrLoginRequired) || c.recentlyRefused(s) {
		return err
	}

	next, loginErr := c.currentSession(ctx, s)
	if loginErr != nil {
		return fmt.Errorf("%w; %w", err, loginErr)
	}
	unsure := errors.Is(err, ErrOutcomeUnknown)
	undone := readOnly(method) || refusedUnprocessed(err) || idempotent(method) && refusedLogin(err)
	if !undone {
		return err
	}
	err = c.doRequest(ctx, c.c, next, method, relativeURL, reqBody, respBody, query...)
	if errors.Is(err, ErrLoginRequired) {
		c.markRefused(next)
	}
	if err != nil && unsure && !errors.Is(err, ErrOutcomeUnknown) {
		err = fmt.Errorf("%w: %w", ErrOutcomeUnknown, err)
	}
	return err
}

func (c *ApiClient) markRefused(s *session) {
	c.sessionMu.Lock()
	defer c.sessionMu.Unlock()
	s.refused = time.Now()
}

// recentlyRefused reports whether a login lately did not help. A controller also
// answers 401 for a site the account cannot see, and logins are rate-limited.
func (c *ApiClient) recentlyRefused(s *session) bool {
	c.sessionMu.Lock()
	defer c.sessionMu.Unlock()
	return time.Since(s.refused) < loginPause
}

// refusedUnprocessed reports whether a 401 came from the login check that runs
// before a request is handled: Network's own code, or UniFi OS's plain text.
func refusedUnprocessed(err error) bool {
	var apiErr *APIError
	return errors.As(err, &apiErr) && apiErr.Status == http.StatusUnauthorized &&
		(apiErr.loginRequired || apiErr.Body == "Unauthorized")
}

// secrets returns every credential that went out with resp's request or came
// back in its headers. Either can be rotated by the answer that repeats it.
func (c *ApiClient) secrets(resp *http.Response) []string {
	sent := resp.Request
	out := []string{
		c.apiKey, c.password, sent.Header.Get("X-Csrf-Token"),
		resp.Header.Get("X-Csrf-Token"), resp.Header.Get("X-Updated-Csrf-Token"),
	}
	if c.baseURL != nil { // nil while the cloud connector looks for its console
		p, _ := c.baseURL.User.Password()
		out = append(out, p)
	}
	for _, cookie := range append(sent.Cookies(), resp.Cookies()...) {
		out = append(out, cookie.Value)
	}
	for r := sent; r != nil; r = r.Response.Request {
		out = append(out, querySecrets(r.URL.RawQuery)...)
		if r.Response == nil {
			break
		}
	}
	return out
}

var credentialParam = regexp.MustCompile(`(?i)pass|pwd|secret|token|ticket|key|auth|cred|sig|session|code|(^|_)pin$`)

// querySecrets returns the values of a query, raw and decoded. A short one under
// a plain name is more likely a filter such as true than a credential.
func querySecrets(query string) []string {
	var out []string
	for _, pair := range strings.Split(query, "&") {
		name, raw, _ := strings.Cut(pair, "=")
		value, _ := url.QueryUnescape(raw) // empty when it is escaped badly
		if plain, err := url.QueryUnescape(name); err == nil {
			name = plain
		}
		for _, v := range []string{raw, value} {
			if len(v) >= 5 || fourDigits.MatchString(v) || credentialParam.MatchString(name) {
				out = append(out, v)
			}
		}
	}
	return out
}
