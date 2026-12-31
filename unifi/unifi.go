package unifi

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"
)

//go:generate go run ../cmd/fields/ -output-dir=../unifi/

const (
	loginPath    = "/api/login"
	loginPathNew = "/api/auth/login"

	// maxResponseBytes is far above any real answer; it stops an endless one.
	maxResponseBytes = 128 << 20
)

// errLoginNotEstablished is returned by login when the controller answers with a
// success status but no session was established (e.g. an empty body returned
// under a login rate-limit). It is retryable by loginWithRetry.
var errLoginNotEstablished = errors.New("login response did not establish a session")

// Login retry tuning. These are vars (not consts) so tests can shorten the
// backoff; production code never mutates them.
var (
	// loginRetryMax bounds how many times loginWithRetry will attempt a login
	// before giving up. UniFi rate-limits POST /api/auth/login, so a normal
	// Terraform workflow (several back-to-back operations) needs more than the
	// transport-level retry budget to ride out the limit.
	loginRetryMax = 8
	// loginRetryBackoff is the base wait between login attempts when the
	// controller sends no usable Retry-After hint. UniFi's login 429 carries
	// none, so the wait grows exponentially from this base (capped by
	// loginRetryBackoffCap) — with the defaults the total budget is ~90s, enough
	// to ride out a real login-throttle window (observed ~45s on a live UDM-Pro
	// after several back-to-back runs).
	loginRetryBackoff = 1 * time.Second
	// loginRetryBackoffCap caps each exponential-fallback wait.
	loginRetryBackoffCap = 30 * time.Second
	// loginRetryMaxWait caps an honored Retry-After so a pathological hint
	// (e.g. Retry-After: 3600) cannot stall the whole run.
	loginRetryMaxWait = 2 * time.Minute
)

// New creates a fully initialized ApiClient from the provided configuration.
// For cloud connector mode, set CloudConnector=true and optionally HardwareID.
// For direct connection, provide BaseURL and either APIKey or Username/Password.
func New(ctx context.Context, cfg *Config) (*ApiClient, error) {
	httpClient, err := newHTTPClient(cfg)
	if err != nil {
		return nil, err
	}
	c := newRetryClient(httpClient)
	c.logger = cfg.Logger
	if cfg.RetryMax != nil {
		c.retryMax = *cfg.RetryMax
	}

	client := &ApiClient{
		c:                          c,
		session:                    newSession(),
		apiKey:                     cfg.APIKey,
		username:                   cfg.Username,
		password:                   cfg.Password,
		userAgent:                  cmp.Or(cfg.UserAgent, defaultUserAgent),
		includeRequestBodyInErrors: cfg.IncludeRequestBodyInErrors,
		maxBody:                    maxResponseBytes,
	}
	kind := cfg.ControllerKind
	switch kind {
	case ControllerAuto, ControllerUniFiOS, ControllerStandalone:
	default:
		return nil, fmt.Errorf("unknown ControllerKind %q", kind)
	}
	if cfg.CloudConnector && kind == ControllerStandalone {
		return nil, errors.New("CloudConnector reaches UniFi OS consoles only")
	}

	if cfg.CloudConnector {
		var err error
		if cfg.HardwareID != "" {
			_, err = client.enableCloudConnectorByHardwareID(ctx, cfg.HardwareID)
		} else {
			_, err = client.enableCloudConnector(ctx)
		}
		if err != nil {
			return nil, fmt.Errorf("unable to enable cloud connector: %w", err)
		}
	} else {
		if err := client.setBaseURL(cfg.BaseURL); err != nil {
			return nil, fmt.Errorf("invalid base URL: %w", err)
		}
	}

	// Newer UniFi OS firmware can answer the probe with the 302 a standalone
	// controller sends, and API keys were only ever used with UniFi OS here.
	if kind == ControllerAuto && client.apiKey != "" {
		kind = ControllerUniFiOS
	}
	if kind == ControllerAuto {
		if kind, err = client.probeKind(ctx); err != nil {
			return nil, fmt.Errorf("unable to tell what kind of controller this is: %w", err)
		}
	}
	client.setKind(kind)

	// Not shared with anyone yet, so this login runs on the caller's context.
	if client.usesPassword() {
		if client.session, err = client.loginWithRetry(ctx); err != nil {
			return nil, fmt.Errorf("unable to login: %w", err)
		}
	}

	// Version detection is best-effort; version info is not required for
	// operation. The cause is kept so a caller can say why it is missing.
	client.versionErr = client.setServerVersion(ctx)

	return client, nil
}

type ApiClient struct {
	c       *retryClient
	baseURL *url.URL

	includeRequestBodyInErrors bool
	maxBody                    int64

	apiKey    string
	username  string
	password  string
	userAgent string
	loginPath string
	apiPath   string // path to API, e.g. "proxy/network" for new style API, "/api" for old style API

	// sessionMu guards the fields below it. Never held across a request.
	sessionMu  sync.Mutex
	session    *session
	login      *loginCall // the login in progress, if any
	loginErr   error      // the controller's last refusal of a login
	loginErrAt time.Time

	writesMu sync.Mutex
	writes   map[string]*writeLock // by URL

	version        string
	versionErr     error
	controllerUUID string

	// Cloud Connector support
	cloudConsoleID string // Console ID for Cloud Connector API proxy
}

// Format implements fmt.Formatter, so that printing a client never prints its
// credentials.
func (c *ApiClient) Format(f fmt.State, _ rune) {
	if c == nil || c.baseURL == nil {
		fmt.Fprint(f, "unifi.ApiClient")
		return
	}
	fmt.Fprintf(f, "unifi.ApiClient(%s)", location(c.baseURL))
}

func (c *ApiClient) Version() string {
	return c.version
}

// VersionErr reports why Version is empty: every endpoint the client asked
// for the controller version, and how each one failed. It is nil when the
// version is known.
func (c *ApiClient) VersionErr() error {
	return c.versionErr
}

// ControllerUUID returns the controller identity reported by the status
// endpoint. It is empty when the endpoint did not provide one.
func (c *ApiClient) ControllerUUID() string {
	return c.controllerUUID
}

func (c *ApiClient) setBaseURL(base string) error {
	var err error
	c.baseURL, err = url.Parse(base)
	if err != nil {
		return errBadURL
	}

	// error for people who are still passing hard coded old paths
	if path := strings.TrimSuffix(c.baseURL.Path, "/"); path == "/api" {
		return fmt.Errorf("expected a base URL without the `/api`, got: %q", location(c.baseURL))
	}

	return nil
}

// getHosts retrieves the list of UniFi hosts from the Site Manager API.
// This requires an API key and is typically the first step in using the Cloud Connector API.
func (c *ApiClient) getHosts(ctx context.Context) (*UnifiHostList, error) {
	if c.apiKey == "" {
		return nil, errors.New("API key required to fetch hosts from Site Manager API")
	}

	var hostList UnifiHostList
	err := c.do(ctx, "GET", "https://api.ui.com/v1/hosts", nil, &hostList)
	if err != nil {
		return nil, fmt.Errorf("unable to fetch hosts: %w", err)
	}

	return &hostList, nil
}

// setCloudConsoleID configures the client to use the Cloud Connector API for all requests.
// When set, all API calls will be proxied through https://api.ui.com/v1/connector/consoles/{consoleId}/proxy/...
// This requires an API key and console firmware >= 5.0.3.
func (c *ApiClient) setCloudConsoleID(consoleID string) {
	c.cloudConsoleID = consoleID
	if consoleID != "" {
		// When using cloud connector, force the base URL to api.ui.com
		// and default to new-style paths (cloud connector is always UniFi OS).
		c.baseURL, _ = url.Parse("https://api.ui.com")
		c.apiPath = "/proxy/network"
		c.loginPath = loginPathNew
	}
}

// enableCloudConnector fetches available hosts and configures the client to use
// the Cloud Connector API, taking the first host that claims owner=true and
// falling back to the first host when none does.
// Returns the selected console ID and any error encountered.
func (c *ApiClient) enableCloudConnector(ctx context.Context) (string, error) {
	hosts, err := c.getHosts(ctx)
	if err != nil {
		return "", err
	}

	if len(hosts.Data) == 0 {
		return "", errors.New("no hosts found in Site Manager API")
	}

	selectedHost := findOwnerHost(hosts)
	if selectedHost == nil {
		selectedHost = &hosts.Data[0]
	}

	c.setCloudConsoleID(selectedHost.ID)
	return selectedHost.ID, nil
}

// enableCloudConnectorByHardwareID fetches available hosts and configures the client
// to use the Cloud Connector API with the host matching the specified hardware ID.
// Returns the selected console ID and any error encountered.
func (c *ApiClient) enableCloudConnectorByHardwareID(ctx context.Context, hardwareID string) (string, error) {
	hosts, err := c.getHosts(ctx)
	if err != nil {
		return "", err
	}

	host := findHostByHardwareID(hosts, hardwareID)
	if host == nil {
		return "", fmt.Errorf("no host found with hardware ID: %s", hardwareID)
	}

	c.setCloudConsoleID(host.ID)
	return host.ID, nil
}

// findHostByHardwareID searches a host list for a specific hardware ID.
// Returns nil if not found.
func findHostByHardwareID(hostList *UnifiHostList, hardwareID string) *UnifiHost {
	if hostList == nil {
		return nil
	}

	for i := range hostList.Data {
		if hostList.Data[i].HardwareID == hardwareID {
			return &hostList.Data[i]
		}
	}
	return nil
}

// findOwnerHost returns the first host where owner=true.
// Returns nil if no owner host found.
func findOwnerHost(hostList *UnifiHostList) *UnifiHost {
	if hostList == nil {
		return nil
	}

	for i := range hostList.Data {
		if hostList.Data[i].Owner {
			return &hostList.Data[i]
		}
	}
	return nil
}

func (c *ApiClient) setKind(kind ControllerKind) {
	c.apiPath, c.loginPath = "/proxy/network", loginPathNew
	if kind == ControllerStandalone {
		c.apiPath, c.loginPath = "/", loginPath
	}
}

// probeKind asks for / without following the answer: UniFi OS serves a page
// there and a standalone controller redirects to /manage.
//
// Modified from the unifi-poller (https://github.com/unifi-poller/unifi) implementation.
// See https://github.com/unifi-poller/unifi/blob/4dc44f11f61a2e08bf7ec5b20c71d5bced837b5d/unifi.go#L101-L104
// and https://github.com/unifi-poller/unifi/commit/43a6b225031a28f2b358f52d03a7217c7b524143
func (c *ApiClient) probeKind(ctx context.Context) (ControllerKind, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL.String(), nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", c.userAgent)

	httpClient := *c.c.http
	httpClient.CheckRedirect = func(*http.Request, []*http.Request) error {
		return http.ErrUseLastResponse
	}
	probe := *c.c
	probe.http = &httpClient
	// Its cookies must not reach other requests, so it gets no jar.
	resp, _, err := probe.do(req, nil)
	if err != nil {
		return "", err
	}
	drain(resp)

	switch resp.StatusCode {
	case http.StatusOK:
		return ControllerUniFiOS, nil
	case http.StatusFound:
		return ControllerStandalone, nil
	}
	return "", fmt.Errorf("GET %s answered %s; set ControllerKind if this is a controller",
		location(c.baseURL), strings.TrimSpace(resp.Status))
}

func (c *ApiClient) setServerVersion(ctx context.Context) error {
	var status struct {
		Meta struct {
			ServerVersion string `json:"server_version"`
			UUID          string `json:"uuid"`
		} `json:"meta"`
	}

	// A failed status means the controller is not answering at all, and
	// asking two more endpoints would only multiply the wait.
	if err := c.do(ctx, http.MethodGet, "status", nil, &status); err != nil {
		return fmt.Errorf("unable to determine controller version: status: %w", err)
	}
	c.controllerUUID = status.Meta.UUID
	if status.Meta.ServerVersion != "" {
		c.version = status.Meta.ServerVersion
		return nil
	}
	errs := []error{errors.New("status: no server_version")}

	// Controllers since 6.0, and every UniFi OS console with an API key,
	// leave server_version out of status (measured on Network 11.0.104).
	// sysinfo still reports it, but only for a site that exists, so the
	// default site is a guess.
	if si, err := c.sysinfo(ctx, "default"); err != nil {
		errs = append(errs, fmt.Errorf("sysinfo on site default: %w", err))
	} else if si.Version != "" {
		c.version = si.Version
		return nil
	} else {
		errs = append(errs, errors.New("sysinfo on site default: no version"))
	}

	// The Integration API reports the application version without naming a
	// site, which covers a controller that has no site called default.
	var info struct {
		ApplicationVersion string `json:"applicationVersion"`
	}
	if err := c.do(ctx, http.MethodGet, "integration/v1/info", nil, &info); err != nil {
		errs = append(errs, fmt.Errorf("integration/v1/info: %w", err))
	} else if info.ApplicationVersion != "" {
		c.version = info.ApplicationVersion
		return nil
	} else {
		errs = append(errs, errors.New("integration/v1/info: no applicationVersion"))
	}

	return fmt.Errorf("unable to determine controller version: %w", errors.Join(errs...))
}

// Do calls an endpoint the SDK does not model. A path without a leading slash is
// relative to the Network API; with one it starts at the console's root. Escape
// site and ID segments with url.PathEscape. out gets the whole response body. A
// 404 is a *NotFoundError even when path names a list. After a failure such as a
// 502 a DELETE is sent again only if its path ends in an id.
func (c *ApiClient) Do(ctx context.Context, method, path string, body, out any) error {
	target, err := c.resolve(path)
	if err != nil {
		return err
	}
	// There may be a new object at a path without an id by then.
	if method == http.MethodDelete && !endsInIDRe.MatchString(target) {
		if body == nil {
			body = struct{}{} // nil would send nothing
		}
		return c.writeFresh(ctx, method, target, func() (any, error) { return body, nil }, out)
	}
	return c.do(ctx, method, target, body, out)
}

var endsInIDRe = regexp.MustCompile(`(?i)/([0-9a-f]{24}|[0-9a-f]{8}(-[0-9a-f]{4}){3}-[0-9a-f]{12})(\?|$)`)

// DoFresh is Do for a write whose body replaces something the controller holds.
// build reads that and returns the body, or nil to write nothing. It runs again
// before every repeat, and a write with an open outcome is not repeated but
// fails with ErrOutcomeUnknown. Writes of this client to one path take turns, from
// the first read to the answer, so build must not write to that path itself.
func (c *ApiClient) DoFresh(ctx context.Context, method, path string, build func() (any, error), out any) error {
	target, err := c.resolve(path)
	if err != nil {
		return err
	}
	return c.writeFresh(ctx, method, target, build, out)
}

// resolve turns a path given to Do into the whole URL.
func (c *ApiClient) resolve(path string) (string, error) {
	ref, err := url.Parse(path)
	if err != nil {
		return "", fmt.Errorf("unable to parse path: %w", errBadURL)
	}
	// The credentials go with the request, so the path may not pick its host.
	if ref.Scheme != "" || ref.Host != "" {
		return "", fmt.Errorf("path must not name a scheme or host: %q", location(ref))
	}

	// Built here because doRequest's path.Join drops escapes and trailing slashes.
	escaped := ref.EscapedPath()
	if !strings.HasPrefix(escaped, "/") {
		escaped = strings.TrimSuffix(c.apiPath, "/") + "/" + escaped
	}
	if c.cloudConsoleID != "" && !strings.HasPrefix(escaped, "/v1/hosts") {
		escaped = "/v1/connector/consoles/" + url.PathEscape(c.cloudConsoleID) + escaped
	}
	if ref.Path, err = url.PathUnescape(escaped); err != nil {
		return "", fmt.Errorf("unable to parse path: %w", err)
	}
	ref.RawPath = escaped

	return c.baseURL.ResolveReference(ref).String(), nil
}

// doRequest sends one request through client in session s. It is separated from
// do so that login can call it directly without triggering login-check recursion.
func (c *ApiClient) doRequest(
	ctx context.Context,
	client *retryClient,
	s *session,
	method, relativeURL string,
	reqBody any,
	respBody any,
	query ...map[string]string,
) (err error) {
	var (
		reqReader io.Reader
		reqBytes  []byte
	)
	reqURL, err := url.Parse(relativeURL)
	if err != nil {
		return fmt.Errorf("unable to parse URL: %s %w", method, errBadURL)
	}
	target := location(reqURL) // for errors: Do passes a whole URL
	fromDo := reqURL.IsAbs()
	if reqBody != nil {
		reqBytes, err = json.Marshal(reqBody)
		if err != nil {
			return fmt.Errorf("unable to marshal JSON: %s %s %w", method, target, err)
		}
		reqReader = bytes.NewReader(reqBytes)
	}
	// path.Join below would turn an object's path into its collection's.
	if !reqURL.IsAbs() && (strings.HasSuffix(reqURL.Path, "/") || strings.Contains(reqURL.Path, "//")) {
		return fmt.Errorf("%w: %s %s", errEmptyID, method, target)
	}

	if len(query) > 0 {
		queryValues := reqURL.Query()
		for _, q := range query {
			for key, value := range q {
				queryValues.Set(key, value)
			}
		}
		reqURL.RawQuery = queryValues.Encode()
	}

	// Handle Cloud Connector API routing
	if c.cloudConsoleID != "" && !reqURL.IsAbs() && !strings.HasPrefix(relativeURL, "/v1/hosts") {
		// Route through Cloud Connector proxy: /v1/connector/consoles/{id}/proxy/...
		if !strings.HasPrefix(relativeURL, "/") {
			reqURL.Path = path.Join(c.apiPath, reqURL.Path)
		}
		reqURL.Path = path.Join("/v1/connector/consoles", c.cloudConsoleID, reqURL.Path)
	} else if !strings.HasPrefix(relativeURL, "/") && !reqURL.IsAbs() {
		// Regular API path handling
		reqURL.Path = path.Join(c.apiPath, reqURL.Path)
	}

	reqURL = c.baseURL.ResolveReference(reqURL)
	req, err := http.NewRequestWithContext(ctx, method, reqURL.String(), reqReader)
	if err != nil {
		hideTarget(err)
		return fmt.Errorf("unable to create request: %s %s %w", method, target, err)
	}

	req.Header.Set("User-Agent", c.userAgent)
	req.Header.Add("Accept", "application/json")
	req.Header.Add("Content-Type", "application/json; charset=utf-8")

	if c.apiKey != "" {
		req.Header.Set("X-Api-Key", c.apiKey)
	}
	c.sessionMu.Lock()
	csrf := s.csrf
	c.sessionMu.Unlock()
	if csrf != "" {
		req.Header.Set("X-Csrf-Token", csrf)
	}

	if err := ctx.Err(); err != nil {
		return err
	}
	unsure := false
	defer func() {
		if err != nil && !readOnly(method) && relativeURL != c.loginPath && (unsure || mayHaveWritten(err)) {
			err = fmt.Errorf("%w: %w", ErrOutcomeUnknown, err)
		}
	}()
	resp, unsure, err := client.do(req, s.jar)
	if err != nil {
		return fmt.Errorf("unable to perform request: %s %s %w", method, target, err)
	}
	defer resp.Body.Close()
	c.updateSession(s, resp.Header)

	body, readErr := readBody(resp.Body, c.maxBody)
	successCodes := []int{http.StatusOK, http.StatusCreated, http.StatusAccepted, http.StatusNoContent}
	refused := !slices.Contains(successCodes, resp.StatusCode)
	if !refused && readErr != nil {
		return fmt.Errorf("unable to read body: %s %s %w", method, target, readErr)
	}
	// Such as a proxy's login page, which must not count as a completed write.
	notJSON := !refused && len(bytes.TrimSpace(body)) > 0 && !json.Valid(body)
	// The v1 API can refuse a request and still answer 200.
	if refused || notJSON || envelopeRefuses(body) {
		apiErr := decodeAPIError(body, append(c.secrets(resp), payloadSecrets(reqBytes)...))
		apiErr.Status, apiErr.Method, apiErr.Path = resp.StatusCode, method, reqURL.EscapedPath()
		redirected := resp.Request.Response != nil
		apiErr.notObject = !fromDo || redirected
		if notJSON {
			apiErr.Message = "the answer is not JSON"
		}
		return c.requestError(apiErr, resp, respBody, reqBytes, location(reqURL))
	}

	if respBody == nil || resp.ContentLength == 0 {
		return nil
	}
	if err := json.NewDecoder(bytes.NewReader(body)).Decode(respBody); err != nil {
		return fmt.Errorf("unable to decode body: %s %s %w", method, target, err)
	}
	return nil
}

func (c *ApiClient) updateSession(s *session, h http.Header) {
	c.sessionMu.Lock()
	defer c.sessionMu.Unlock()
	if csrf := cmp.Or(h.Get("X-Updated-Csrf-Token"), h.Get("X-Csrf-Token")); csrf != "" {
		s.csrf = csrf
	}
	if ms, err := strconv.ParseInt(h.Get("X-Token-Expire-Time"), 10, 64); err == nil && !s.noTime {
		s.expiry = time.UnixMilli(ms)
	}
}

// readBody reads all of r, and fails rather than return the start of a body
// longer than limit.
func readBody(r io.Reader, limit int64) ([]byte, error) {
	body, err := io.ReadAll(io.LimitReader(r, limit+1))
	if int64(len(body)) > limit {
		return body[:limit], fmt.Errorf("the answer is longer than %d bytes", limit)
	}
	return body, err
}

// requestError picks the type callers match for a status and adds the request.
func (c *ApiClient) requestError(apiErr *APIError, resp *http.Response, respBody any, reqBytes []byte, target string) error {
	switch {
	case errors.Is(apiErr, ErrNotFound):
		var typeName string
		if t := reflect.TypeOf(respBody); t != nil {
			typeName = t.String()
		}
		return &NotFoundError{Type: typeName, api: apiErr}
	case apiErr.Status == http.StatusTooManyRequests:
		return &RateLimitError{RetryAfter: parseRetryAfter(resp), api: apiErr}
	case errors.Is(apiErr, ErrLoginRequired):
		return &LoginRequiredError{APIKey: c.apiKey != "", api: apiErr}
	}
	err := fmt.Errorf("%w (%s) for %s %s", apiErr, strings.TrimSpace(resp.Status), apiErr.Method, target)
	if c.includeRequestBodyInErrors {
		err = fmt.Errorf("%w\npayload: %s", err, redactSensitivePayload(reqBytes))
	}
	return err
}

type meta struct {
	RC      string `json:"rc"`
	Message string `json:"msg"`
	// Validation is the controller's field-level rejection detail. It rides
	// in the same object as rc and msg when the controller has one.
	Validation *ValidationError `json:"validationError"`
}

func (m *meta) error() error {
	if m.RC != "ok" {
		return &APIError{
			RC:         m.RC,
			Message:    m.Message,
			Validation: m.Validation,
		}
	}

	return nil
}

// parseRetryAfter reads the Retry-After header from a 429 response, supporting
// both the delta-seconds form ("120") and the HTTP-date form. Returns 0 when the
// header is absent or unparseable.
func parseRetryAfter(resp *http.Response) time.Duration {
	if resp == nil {
		return 0
	}
	v := resp.Header.Get("Retry-After")
	if v == "" {
		return 0
	}
	if secs, err := strconv.Atoi(v); err == nil {
		if secs <= 0 {
			return 0
		}
		return time.Duration(secs) * time.Second
	}
	if t, err := http.ParseTime(v); err == nil {
		if d := time.Until(t); d > 0 {
			return d
		}
	}
	return 0
}

// sensitivePayloadKeys are substrings of JSON field names whose values carry
// secrets (WireGuard/IPsec keys, passphrases, RADIUS secrets, …) and must be
// redacted from error messages and logs.
var sensitivePayloadKeys = []string{
	"private_key",
	"passphrase",
	"pre_shared_key",
	"password",
	"secret",
	"psk",
}

// redactSensitivePayload returns the JSON request body with the values of any
// sensitive fields replaced by "REDACTED", so secrets (e.g.
// x_wireguard_private_key, x_passphrase, x_ipsec_pre_shared_key) are never
// leaked into error messages. If the body is not valid JSON it is omitted.
func redactSensitivePayload(b []byte) string {
	if len(b) == 0 {
		return ""
	}
	v, err := decodeAny(b)
	if err != nil {
		return "[non-JSON payload omitted]"
	}
	out, err := json.Marshal(redactValue(v, false))
	if err != nil {
		return "[payload omitted]"
	}
	return string(out)
}

// decodeAny decodes b and keeps numbers as they were written.
func decodeAny(b []byte) (v any, err error) {
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	err = d.Decode(&v)
	return v, err
}

// redactValue hides every string and number under a sensitive name, however
// deep below it, and the credentials in any other URL.
func redactValue(v any, sensitive bool) any {
	switch t := v.(type) {
	case map[string]any:
		for k, val := range t {
			t[k] = redactValue(val, sensitive || isSensitiveKey(k) || isFirmwareURL(t, k))
		}
	case []any:
		for i := range t {
			t[i] = redactValue(t[i], sensitive)
		}
	case string:
		if sensitive {
			return "REDACTED"
		}
		return scrub(t, urlSecrets(t))
	case json.Number:
		if sensitive {
			return "REDACTED"
		}
	}
	return v
}

func isSensitiveKey(k string) bool {
	lk := strings.ToLower(k)
	// The controller's own list first: exact names it marks sensitive.
	// sensitivePayloadKeys below is a substring fallback for shapes the
	// metadata does not enumerate (x_passphrase and friends); it is not
	// sufficient alone -- it misses 51 of the controller's 64 names.
	if sensitiveWireFields[lk] {
		return true
	}
	if sensitiveNamePattern.MatchString(lk) {
		return true
	}
	for _, s := range sensitivePayloadKeys {
		if strings.Contains(lk, s) {
			return true
		}
	}
	return false
}

// isSecretKey is isSensitiveKey without the plain names on the controller's list,
// such as name and hostname: blotting out their values would garble an error.
func isSecretKey(k string) bool {
	lk := strings.ToLower(k)
	return sensitiveNamePattern.MatchString(lk) || strings.Contains(lk, "pre_shared_key") ||
		sensitiveWireFields[lk] && strings.HasPrefix(lk, "x_")
}

// isFirmwareURL picks the URL of an external upgrade, which can be signed. Other
// objects have a plain url.
func isFirmwareURL(object map[string]any, k string) bool {
	return k == "url" && object["cmd"] == cmdUpgradeExternal
}

// urlSecrets returns the parts of s that can be a credential of their own, if it
// is a URL. The controller accepts some that url.Parse does not.
func urlSecrets(s string) []string {
	if strings.ContainsFunc(s, unicode.IsSpace) {
		return nil
	}
	s, _, _ = strings.Cut(s, "#")
	s, query, _ := strings.Cut(s, "?")
	out := querySecrets(query)
	if _, rest, ok := strings.Cut(s, "://"); ok {
		authority, _, _ := strings.Cut(rest, "/")
		user := authority[:max(0, strings.LastIndex(authority, "@"))]
		// A lone user name is often a token.
		if name, password, _ := strings.Cut(user, ":"); password != "" {
			user = password
		} else {
			user = name
		}
		out = append(out, user)
		if plain, err := url.PathUnescape(user); err == nil {
			out = append(out, plain)
		}
	}
	return out
}

// payloadSecrets returns the values a request body holds under secret names and
// in URLs, as the controller may repeat one in an error.
func payloadSecrets(b []byte) []string {
	var out []string
	var walk func(v any, secret bool)
	walk = func(v any, secret bool) {
		switch t := v.(type) {
		case map[string]any:
			for k, val := range t {
				walk(val, secret || isSecretKey(k) || isFirmwareURL(t, k))
			}
		case []any:
			for _, item := range t {
				walk(item, secret)
			}
		case string:
			if secret {
				out = append(out, t)
				// A refusal of a configuration may quote one line of it.
				for line := range strings.Lines(t) {
					if line = strings.TrimSpace(line); len(line) >= 5 && line != t {
						out = append(out, line)
					}
				}
			}
			out = append(out, urlSecrets(t)...)
		case json.Number:
			if secret {
				out = append(out, t.String())
			}
		}
	}
	if v, err := decodeAny(b); err == nil {
		walk(v, false)
	}
	return out
}

const redactedText = "[redacted]"

var fourDigits = regexp.MustCompile(`^\d{4}$`)

// scrub blots secrets out of text. One under five characters goes only where it
// is a word of its own, as it can be part of ordinary ones, unless it is a PIN.
func scrub(text string, secrets []string) string {
	for _, secret := range secrets {
		if secret == "" {
			continue
		}
		replace := strings.ReplaceAll
		if len(secret) < 5 && !fourDigits.MatchString(secret) {
			replace = replaceWord
		}
		text = replace(text, secret, redactedText)
		if b, err := json.Marshal(secret); err == nil {
			if quoted := string(b[1 : len(b)-1]); quoted != secret {
				text = replace(text, quoted, redactedText)
			}
		}
	}
	return text
}

// replaceWord replaces each old in text that no letter, digit or _ adjoins.
func replaceWord(text, old, with string) string {
	inWord := func(r rune) bool { return r == '_' || unicode.IsLetter(r) || unicode.IsDigit(r) }
	var out strings.Builder
	for done := 0; ; {
		i := strings.Index(text[done:], old)
		if i < 0 {
			return out.String() + text[done:]
		}
		start, end := done+i, done+i+len(old)
		before, _ := utf8.DecodeLastRuneInString(text[:start])
		after, _ := utf8.DecodeRuneInString(text[end:])
		if inWord(before) || inWord(after) {
			_, size := utf8.DecodeRuneInString(text[start:])
			out.WriteString(text[done : start+size])
			done = start + size
			continue
		}
		out.WriteString(text[done:start] + with)
		done = end
	}
}

func Ptr[T any](in T) *T {
	return &in
}
