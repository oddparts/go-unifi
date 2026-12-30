package unifi

import (
	"bytes"
	"cmp"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
)

// maxRetryWait bounds what one call spends waiting between attempts. The HTTP
// timeout covers each attempt alone.
const maxRetryWait = 2 * time.Minute

// retryClient is an http.Client that sends a request again when that is safe.
type retryClient struct {
	http             *http.Client
	logger           any // a leveledLogger, a printfLogger, or nothing is logged
	retryMax         int
	waitMin, waitMax time.Duration
	after            func(time.Duration) <-chan time.Time
}

type leveledLogger interface {
	Error(msg string, keysAndValues ...any)
	Info(msg string, keysAndValues ...any)
	Debug(msg string, keysAndValues ...any)
	Warn(msg string, keysAndValues ...any)
}

type printfLogger interface {
	Printf(format string, v ...any)
}

// Failures net/http does not type, which another attempt cannot fix.
var (
	neverSentErrorRe = regexp.MustCompile(`unsupported protocol scheme|net/http: invalid header field|certificate is not trusted`)
	redirectsErrorRe = regexp.MustCompile(`stopped after \d+ redirects\z`)
)

var (
	errStoppedWaiting  = errors.New("stopped waiting to send the request again")
	errUnsafeRedirect  = errors.New("refused a redirect to another scheme, host or port; set the base URL to the address that serves the API")
	errRedirectedWrite = errors.New("refused to follow a redirect of a write; the write may have been carried out")
)

// checkRedirect keeps credentials with the service they were given for: net/http
// forwards X-Api-Key, X-Csrf-Token and a login body to any other.
func checkRedirect(req *http.Request, via []*http.Request) error {
	if origin(req.URL) != origin(via[0].URL) {
		return errUnsafeRedirect
	}
	// Any status can send the write a second time, or to a page that says yes.
	if !readOnly(via[0].Method) {
		return errRedirectedWrite
	}
	if len(via) >= 10 {
		return errors.New("stopped after 10 redirects") // the net/http default
	}
	return nil
}

func origin(u *url.URL) string {
	port := cmp.Or(u.Port(), map[string]string{"http": "80", "https": "443"}[u.Scheme])
	return u.Scheme + "://" + net.JoinHostPort(strings.ToLower(u.Hostname()), port)
}

func newTransport() *http.Transport {
	return &http.Transport{
		Proxy: http.ProxyFromEnvironment,
		DialContext: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          100,
		MaxIdleConnsPerHost:   runtime.GOMAXPROCS(0) + 1,
		IdleConnTimeout:       90 * time.Second,
		TLSHandshakeTimeout:   10 * time.Second,
		ExpectContinueTimeout: time.Second,
	}
}

func newRetryClient(client *http.Client) *retryClient {
	return &retryClient{
		http:     client,
		retryMax: 4,
		waitMin:  time.Second,
		waitMax:  30 * time.Second,
		after:    time.After,
	}
}

// do sends req with jar's cookies, retrying up to retryMax times. The last
// response is returned whatever its status, for the caller to decode. unsure says
// that an attempt before the last may have been carried out.
func (c *retryClient) do(req *http.Request, jar http.CookieJar) (resp *http.Response, unsure bool, err error) {
	client := *c.http
	client.Jar = jar
	ctx := req.Context()
	target := location(req.URL)
	switch l := c.logger.(type) {
	case leveledLogger:
		l.Debug("performing request", "method", req.Method, "url", target)
	case printfLogger:
		l.Printf("[DEBUG] %s %s", req.Method, target)
	}

	var waited time.Duration
	for attempt := 0; ; attempt++ {
		// http.Client adds cookies to the request it is given and consumes its body.
		try := req.Clone(ctx)
		if req.GetBody != nil {
			body, err := req.GetBody()
			if err != nil {
				return nil, unsure, err
			}
			try.Body = body
		}

		resp, err := client.Do(try)
		hideTarget(err)
		if resp != nil && resp.Request == nil { // a custom RoundTripper need not set it
			resp.Request = try
		}
		retry, ctxErr := shouldRetry(ctx, req.Method, resp, err)
		if err != nil {
			switch l := c.logger.(type) {
			case leveledLogger:
				l.Error("request failed", "error", err, "method", req.Method, "url", target)
			case printfLogger:
				l.Printf("[ERR] %s %s request failed: %v", req.Method, target, err)
			}
		}

		wait := c.backoff(attempt, resp)
		if retry && attempt < c.retryMax && wait <= maxRetryWait-waited {
			waited += wait
			unsure = unsure || !dialFailed(err) && (resp == nil || resp.StatusCode != http.StatusTooManyRequests)
			if err == nil {
				drain(resp)
			}
			desc := req.Method + " " + target
			if resp != nil {
				desc = fmt.Sprintf("%s (status: %d)", desc, resp.StatusCode)
			}
			switch l := c.logger.(type) {
			case leveledLogger:
				l.Debug("retrying request", "request", desc, "timeout", wait, "remaining", c.retryMax-attempt)
			case printfLogger:
				l.Printf("[DEBUG] %s: retrying in %s (%d left)", desc, wait, c.retryMax-attempt)
			}
			select {
			case <-ctx.Done():
				c.http.CloseIdleConnections()
				return nil, unsure, fmt.Errorf("%w: %w", errStoppedWaiting, ctx.Err())
			case <-c.after(wait):
			}
			continue
		}

		if ctxErr != nil {
			if err == nil {
				drain(resp)
			}
			err = ctxErr
		}
		if err != nil {
			c.http.CloseIdleConnections()
			return nil, unsure, err
		}
		// Any other answer about the object settles what became of it.
		undecided := resp.StatusCode == http.StatusUnauthorized || resp.StatusCode == http.StatusTooManyRequests
		return resp, unsure && undecided, nil
	}
}

// location spells u without what may be a credential: the user, the query and the
// fragment. Every log line and error that names a URL uses it.
func location(u *url.URL) string {
	return (&url.URL{Scheme: u.Scheme, Host: u.Host, Path: u.Path, RawPath: u.RawPath}).String()
}

// errBadURL replaces the error of url.Parse, which quotes parts of the URL.
var errBadURL = errors.New("not a valid URL")

// hideTarget takes what may be a credential, such as a login ticket, out of the
// URL that net/http reports a failure for: after a redirect it is the target.
func hideTarget(err error) {
	var urlErr *url.Error
	if !errors.As(err, &urlErr) {
		return
	}
	u, parseErr := url.Parse(urlErr.URL)
	if parseErr != nil {
		urlErr.URL = "an unreadable URL"
	} else {
		urlErr.URL = location(u)
	}
	if strings.HasPrefix(urlErr.Err.Error(), "failed to parse Location header") {
		urlErr.Err = errors.New("failed to parse the Location header")
	}
}

func readOnly(method string) bool {
	return slices.Contains([]string{http.MethodGet, http.MethodHead, http.MethodOptions}, method)
}

func idempotent(method string) bool {
	return readOnly(method) || method == http.MethodPut || method == http.MethodDelete
}

// reportsCode looks for the controller's own error code in a response, and
// leaves the body readable.
func reportsCode(resp *http.Response) bool {
	head, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	resp.Body = struct {
		io.Reader
		io.Closer
	}{io.MultiReader(bytes.NewReader(head), resp.Body), resp.Body}
	return bytes.Contains(head, []byte("api.err."))
}

// shouldRetry reports whether the attempt may be sent again. The error is set
// when the context ended and should be reported instead.
func shouldRetry(ctx context.Context, method string, resp *http.Response, err error) (bool, error) {
	if resp != nil && resp.StatusCode == http.StatusTooManyRequests {
		// Login 429s go straight back: loginWithRetry has its own, longer budget.
		path := resp.Request.URL.Path
		return !strings.HasSuffix(path, loginPath) && !strings.HasSuffix(path, loginPathNew), nil
	}
	// The failed write may have been carried out, and changed by someone since.
	// Deleting an id twice is harmless: ids are not used again.
	if !readOnly(method) && method != http.MethodDelete && !dialFailed(err) {
		return false, nil
	}
	if ctx.Err() != nil {
		return false, ctx.Err()
	}
	if err != nil {
		var urlErr *url.Error
		if !errors.As(err, &urlErr) {
			return true, nil
		}
		var certErr *tls.CertificateVerificationError
		return !neverSentErrorRe.MatchString(urlErr.Error()) && !redirectsErrorRe.MatchString(urlErr.Error()) && !errors.As(urlErr.Err, &certErr) &&
			!errors.Is(urlErr.Err, errUnsafeRedirect) && !errors.Is(urlErr.Err, errRedirectedWrite), nil
	}
	// A coded refusal is the controller's decision, not an outage.
	return resp.StatusCode >= 500 && resp.StatusCode != http.StatusNotImplemented && !reportsCode(resp), nil
}

// dialFailed reports whether the request never left.
func dialFailed(err error) bool {
	var opErr *net.OpError
	return errors.As(err, &opErr) && opErr.Op == "dial"
}

// backoff honours Retry-After on 429 and 503, and otherwise doubles from waitMin
// up to waitMax.
func (c *retryClient) backoff(attempt int, resp *http.Response) time.Duration {
	if resp != nil && (resp.StatusCode == http.StatusTooManyRequests ||
		resp.StatusCode == http.StatusServiceUnavailable) {
		v := resp.Header.Get("Retry-After")
		if secs, err := strconv.ParseInt(v, 10, 64); err == nil && secs >= 0 {
			return time.Duration(min(secs, math.MaxInt32)) * time.Second
		}
		if at, err := time.Parse(time.RFC1123, v); err == nil {
			return max(time.Until(at), 0)
		}
	}
	if d := float64(c.waitMin) * math.Pow(2, float64(attempt)); d < float64(c.waitMax) {
		return time.Duration(d)
	}
	return c.waitMax
}

// drain reads a little of a discarded body so its connection can be reused.
func drain(resp *http.Response) {
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	_ = resp.Body.Close()
}
