package livetest

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"sync"
	"testing"
	"time"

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
	c := sharedController().Controller(t)
	if harnessIs("uos") {
		withoutDevices(c)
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
	if err := awaitSiteAccess(ctx, s, name); err != nil {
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

// siteFromReply reads the new site's short name and _id from add-site's
// {"meta":...,"data":[{...}]} answer.
func siteFromReply(body any) (name, id string) {
	m, _ := body.(map[string]any)
	data, _ := m["data"].([]any)
	if len(data) == 0 {
		return "", ""
	}
	site, _ := data[0].(map[string]any)
	name, _ = site["name"].(string)
	id, _ = site["_id"].(string)
	return name, id
}

// siteAccessTimeout bounds the wait for a new site to accept the session.
const siteAccessTimeout = time.Minute

// awaitSiteAccess waits until the new site answers the session. Measured on
// Network 11.0.104 with an API key: about half of new sites answer HTTP 401
// api.err.NoSiteContext for roughly ten seconds after add-site, then work,
// and a delete-site in that window is refused with 403.
func awaitSiteAccess(ctx context.Context, s *Session, site string) error {
	deadline := time.Now().Add(siteAccessTimeout)
	refreshed := false
	for {
		_, status, err := s.GetJSON(ctx, "/api/s/"+site+"/stat/sysinfo")
		if err == nil && status == 200 {
			if refreshed {
				log.Printf("new site %s answered only after the session logged in again", site)
			}
			return nil
		}
		// On the UniFi OS 5.1.42 harness a new site refused the session with
		// 401 for the whole minute. The likeliest reason is that the session
		// is granted only the sites that existed when it logged in, so log in
		// once more, half way through.
		if !refreshed && status == http.StatusUnauthorized && time.Until(deadline) < siteAccessTimeout/2 {
			refreshed = true
			if ok, rerr := s.Refresh(ctx); ok {
				log.Printf("new site %s still answers 401 after %s; logged the session in again (error: %v)",
					site, siteAccessTimeout/2, rerr)
			}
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
