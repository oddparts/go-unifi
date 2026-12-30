package livetest

import (
	"context"
	"fmt"
	"io"
	"log"
	"os"
	"sync"
	"testing"
	"time"

	tcexec "github.com/testcontainers/testcontainers-go/exec"
	"oddparts.dev/unifi-containers/testkit"
)

// sharedSites provisions the sites on this test binary's shared controller and
// holds the one session every test shares: UniFi OS rate-limits logins.
var sharedSites = &siteProvisioner{}

var sharedController = sync.OnceValue(func() *testkit.Shared {
	opts := standaloneOptions()
	switch {
	case harnessIs("uos"):
		opts = uosOptions()
	case harnessIs("uos-seeded"):
		opts = seededOptions()
	}
	return &testkit.Shared{Options: opts, Sites: sharedSites}
})

// sharedSite returns the shared controller on a fresh site of the test's own.
func sharedSite(t *testing.T) (*Controller, *Session) {
	t.Helper()
	c := bootShared(t)
	switch {
	case harnessIs("uos"):
		withoutDevices(c)
	case harnessIs("uos-seeded"):
		mustMayRecord(t, c)
	}
	return c, sharedSites.session
}

// MutatingHarness opens a probe that writes: a disposable controller, or a site
// of its own on the shared one, with a session and a context for the work.
func MutatingHarness(t *testing.T, work time.Duration) (context.Context, *Controller, *Session) {
	t.Helper()
	if os.Getenv(testkit.SharedEnv) == "" {
		return PrivateMutatingHarness(t, work)
	}
	skipExternalTarget(t)
	c, s := sharedSite(t)
	return workContext(t, work), c, s
}

// PrivateMutatingHarness is for a probe that touches controller-wide state:
// admins, the super site, site management, device adoption.
func PrivateMutatingHarness(t *testing.T, work time.Duration) (context.Context, *Controller, *Session) {
	t.Helper()
	skipExternalTarget(t)
	// testkit bounds the boot itself; only an external target would use ctx.
	c := StartForHarness(context.Background(), t)
	ctx := workContext(t, work)
	return ctx, c, SessionFor(ctx, t, c)
}

// workContext is cancelled in cleanup, after any delete the test registers
// with it; cancelling first would turn those into no-ops.
func workContext(t testing.TB, work time.Duration) context.Context {
	ctx, cancel := context.WithTimeout(context.Background(), work)
	t.Cleanup(cancel)
	return ctx
}

func skipExternalTarget(t *testing.T) {
	t.Helper()
	if os.Getenv("UNIFI_TEST_URL") != "" {
		t.Skip("mutating probe only runs against the disposable container")
	}
}

// SessionFor returns an authenticated raw session against the controller,
// using whichever dialect the target speaks: the console's API key when APIKey
// is set, UniFi OS SSO when only RootURL is, the classic /api/login otherwise.
//
// Call it once per controller and share the session: UniFi OS rate-limits
// logins hard (see LoginUOS).
func SessionFor(ctx context.Context, t testing.TB, c *Controller) *Session {
	t.Helper()
	s, err := login(ctx, c)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func login(ctx context.Context, c *Controller) (*Session, error) {
	s := NewSession(c.BaseURL)
	s.rootURL = c.RootURL
	switch {
	case c.APIKey != "":
		s.apiKey = c.APIKey
	case c.RootURL != "":
		if err := s.LoginUOS(ctx, c.Username, c.Password); err != nil {
			return nil, fmt.Errorf("UniFi OS login to %s: %w", c.RootURL, err)
		}
	default:
		if err := s.Login(ctx, c.Username, c.Password); err != nil {
			return nil, fmt.Errorf("login to %s: %w", c.BaseURL, err)
		}
	}
	return s, nil
}

// siteProvisioner is the testkit.SiteProvisioner over the raw session.
type siteProvisioner struct {
	once    sync.Once
	session *Session
	err     error
}

// CreateSite adds a site and waits for the session to be let into it.
func (p *siteProvisioner) CreateSite(ctx context.Context, c *testkit.Controller, desc string) (string, func(context.Context) error, error) {
	p.once.Do(func() {
		if harnessIs("uos-seeded") {
			logCoreStartup(c, log.Printf)
		}
		p.session, p.err = login(ctx, c)
	})
	if p.err != nil {
		return "", nil, p.err
	}
	s := p.session

	body, status, err := s.PostJSON(ctx, "/api/s/default/cmd/sitemgr", map[string]any{"cmd": "add-site", "desc": desc})
	if err != nil || status != 200 {
		return "", nil, fmt.Errorf("add-site %s: HTTP %d: %v %w", desc, status, body, err)
	}
	name, id := siteFromReply(body)
	if name == "" || id == "" {
		return "", nil, fmt.Errorf("add-site %s answered no site name and id: %v", desc, body)
	}
	if networkDirect(c) {
		if err := grantSite(ctx, c, s, id); err != nil {
			return "", nil, fmt.Errorf("grant site %s: %w", name, err)
		}
	}
	if err := AwaitSiteAccess(ctx, s, name); err != nil {
		return "", nil, err
	}
	return name, func(ctx context.Context) error {
		_, status, err := s.PostJSON(ctx, "/api/s/default/cmd/sitemgr", map[string]any{"cmd": "delete-site", "site": id})
		if err != nil || status != 200 {
			return fmt.Errorf("delete-site %s (%s): HTTP %d: %w", name, id, status, err)
		}
		return nil
	}, nil
}

// siteFromReply reads the new site's short name and _id from add-site's answer.
func siteFromReply(body any) (name, id string) {
	return firstString(body, "name"), firstString(body, "_id")
}

// firstString reads a field of data[0] in a {"meta":...,"data":[{...}]} answer.
func firstString(body any, key string) string {
	m, _ := body.(map[string]any)
	data, _ := m["data"].([]any)
	if len(data) == 0 {
		return ""
	}
	first, _ := data[0].(map[string]any)
	v, _ := first[key].(string)
	return v
}

// networkDirect reports a console reached past UniFi OS, as the uos -sim is.
func networkDirect(c *testkit.Controller) bool {
	return c.Labels["org.unifi-containers.runtime"] != "" && c.RootURL == ""
}

// grantSite lets the session into a new site on a network-direct console, where
// add-site records no privilege and a login only sees the sites it had one for.
func grantSite(ctx context.Context, c *testkit.Controller, s *Session, siteID string) error {
	body, status, err := s.GetJSON(ctx, "/api/self")
	admin := firstString(body, "admin_id")
	if err != nil || status != 200 || admin == "" {
		return fmt.Errorf("read the session's admin: HTTP %d: %v %w", status, body, err)
	}
	insert := fmt.Sprintf("db.privilege.insertOne({admin_id:%q,site_id:%q,permissions:[],role:'admin'})", admin, siteID)
	code, out, err := c.Container.Exec(ctx, []string{"mongo", "--quiet", "--port", "27117", "ace", "--eval", insert}, tcexec.Multiplexed())
	if err != nil {
		return fmt.Errorf("insert privilege: %w", err)
	}
	if code != 0 {
		raw, _ := io.ReadAll(io.LimitReader(out, 2<<10))
		return fmt.Errorf("insert privilege: mongo exit %d: %s", code, raw)
	}
	return s.Login(ctx, c.Username, c.Password)
}

// siteAccessTimeout bounds the wait for a new site to accept the session.
const siteAccessTimeout = time.Minute

// AwaitSiteAccess waits until the new site answers the session. Measured on
// Network 11.0.104 with an API key: about half of new sites answer HTTP 401
// api.err.NoSiteContext for roughly ten seconds after add-site, then work,
// and a delete-site in that window is refused with 403.
func AwaitSiteAccess(ctx context.Context, s *Session, site string) error {
	deadline := time.Now().Add(siteAccessTimeout)
	for {
		_, status, err := s.GetJSON(ctx, "/api/s/"+site+"/stat/sysinfo")
		if err == nil && status == 200 {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("new site %s still refuses the session after %s: HTTP %d: %w", site, siteAccessTimeout, status, err)
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("waiting for site %s: %w", site, ctx.Err())
		case <-time.After(500 * time.Millisecond):
		}
	}
}
