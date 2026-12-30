package unifi

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

const thingPath = "api/s/default/rest/thing/id1"

// Someone may have changed the object since the first write, which a second
// would undo.
func TestWriteThatMayBeDoneIsNotRepeated(t *testing.T) {
	ctx := context.Background()
	for name, write := range map[string]func(*ApiClient) error{
		"PUT":   func(c *ApiClient) error { return c.Do(ctx, http.MethodPut, thingPath, struct{}{}, nil) },
		"POST":  func(c *ApiClient) error { return c.Do(ctx, http.MethodPost, thingPath, struct{}{}, nil) },
		"PATCH": func(c *ApiClient) error { return c.Do(ctx, http.MethodPatch, thingPath, struct{}{}, nil) },
		"patch": func(c *ApiClient) error {
			_, err := c.PatchHotspotOp(ctx, "default", "id1", &HotspotOpPatch{Password: Set("b")})
			return err
		},
		"delete without an id": func(c *ApiClient) error { return c.DeleteBGPConfig(ctx, "default") },
		"cleared fingerprint": func(c *ApiClient) error {
			return c.OverrideClientFingerprint(ctx, "default", "00:00:5e:00:53:01", 0)
		},
	} {
		for failure, fail := range map[string]func(http.ResponseWriter){
			"502": answer(http.StatusBadGateway, ""), "503": answer(http.StatusServiceUnavailable, ""),
			"504": answer(http.StatusGatewayTimeout, ""), "connection lost": hangUp,
		} {
			t.Run(name+" "+failure, func(t *testing.T) {
				var f refusedWrite
				c := f.start(t, "{}", "{}", fail)
				if err := write(c); !errors.Is(err, ErrOutcomeUnknown) || len(f.writes()) != 1 {
					t.Errorf("err = %v after %d writes", err, len(f.writes()))
				}
			})
		}
	}
}

func TestWriteThatWasNotDoneIsRepeated(t *testing.T) {
	for name, refuse := range map[string]func(http.ResponseWriter){
		"429": answer(http.StatusTooManyRequests, ""), "401": answer(http.StatusUnauthorized, loginRequiredBody),
	} {
		for _, method := range []string{http.MethodPut, http.MethodPost} {
			t.Run(method+" "+name, func(t *testing.T) {
				var f refusedWrite
				c := f.start(t, "{}", "{}", refuse)
				if err := c.Do(context.Background(), method, thingPath, struct{}{}, nil); err != nil || len(f.writes()) != 2 {
					t.Errorf("err = %v after %d writes", err, len(f.writes()))
				}
			})
		}
	}
}

// A 500 can name the login although the write was carried out.
func TestPutIsNotRepeatedForALoginErrorIn500(t *testing.T) {
	var f refusedWrite
	c := f.start(t, "{}", "{}", answer(http.StatusInternalServerError, loginRequiredBody))
	err := c.Do(context.Background(), http.MethodPut, thingPath, struct{}{}, nil)
	if !errors.Is(err, ErrOutcomeUnknown) || len(f.writes()) != 1 {
		t.Errorf("err = %v after %d writes", err, len(f.writes()))
	}
}

func TestDeleteOfAnIDIsRepeated(t *testing.T) {
	var f refusedWrite
	c := f.start(t, "{}", "{}", answer(http.StatusBadGateway, ""))
	if err := c.DeleteWLAN(context.Background(), "default", "id1"); err != nil || len(f.writes()) != 2 {
		t.Errorf("err = %v after %d writes", err, len(f.writes()))
	}
}

func TestWriteThatNeverLeftHasAKnownOutcome(t *testing.T) {
	var f refusedWrite
	c := f.start(t, "{}", "{}", answer(http.StatusTooManyRequests, ""))
	put := func(ctx context.Context, body any) error { return c.Do(ctx, http.MethodPut, thingPath, body, nil) }
	check := func(name string, err error) {
		t.Helper()
		if err == nil || errors.Is(err, ErrOutcomeUnknown) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	check("body that cannot be encoded", put(context.Background(), func() {}))
	ctx, cancel := context.WithCancel(context.Background())
	onWait(c, func(time.Duration) time.Duration { cancel(); return time.Hour })
	check("canceled between attempts", put(ctx, struct{}{}))
	check("canceled before", put(ctx, struct{}{}))
	gone := httptest.NewServer(http.NotFoundHandler())
	gone.Close()
	c.baseURL, _ = url.Parse(gone.URL)
	recordWaits(c)
	attempts := countAttempts(t, c)
	check("no connection", put(context.Background(), struct{}{}))
	if attempts.Load() != int32(c.c.retryMax)+1 {
		t.Errorf("%d attempts to connect", attempts.Load())
	}
}

func TestDeleteStoppedAfterAFailureIsUncertain(t *testing.T) {
	var f refusedWrite
	c := f.start(t, "{}", "{}", answer(http.StatusBadGateway, ""))
	ctx, cancel := context.WithCancel(context.Background())
	onWait(c, func(time.Duration) time.Duration { cancel(); return time.Hour })
	err := c.DeleteWLAN(ctx, "default", "id1")
	if !errors.Is(err, context.Canceled) || !errors.Is(err, ErrOutcomeUnknown) || len(f.writes()) != 1 {
		t.Errorf("err = %v after %d writes", err, len(f.writes()))
	}
}

// The first attempt may have deleted the object, whatever the later ones say.
func TestDeleteRefusedAfterAFailureIsUncertain(t *testing.T) {
	refused := answer(http.StatusForbidden, `{"meta":{"rc":"error","msg":"api.err.NoPermission"}}`)
	bad, login := answer(http.StatusBadGateway, ""), answer(http.StatusUnauthorized, loginRequiredBody)
	missing := answer(http.StatusNotFound, "")
	for name, tc := range map[string]struct {
		answers  []func(http.ResponseWriter)
		list     string
		unsure   bool
		notFound bool
	}{
		"refused":                   {[]func(http.ResponseWriter){bad, refused}, "", true, false},
		"refused after a login":     {[]func(http.ResponseWriter){bad, login, refused}, "", true, false},
		"done after a login":        {[]func(http.ResponseWriter){bad, login, answer(http.StatusOK, "{}")}, "", false, false},
		"refused at once":           {[]func(http.ResponseWriter){refused}, "", false, false},
		"gone":                      {[]func(http.ResponseWriter){bad, missing}, `{"data":[]}`, false, true},
		"404 but it is still there": {[]func(http.ResponseWriter){bad, missing}, `{"data":[{"_id":"id1"}]}`, true, false},
	} {
		t.Run(name, func(t *testing.T) {
			var f console
			c := f.client(t)
			c.c.waitMin = time.Millisecond
			n := 0
			f.onRequest = func(w http.ResponseWriter, r *http.Request) bool {
				if r.Method == http.MethodGet {
					_, _ = io.WriteString(w, tc.list)
					return true
				}
				tc.answers[n](w)
				n++
				return true
			}
			err := c.DeleteWLAN(context.Background(), "default", "id1")
			if n != len(tc.answers) || (err == nil) != (name == "done after a login") ||
				errors.Is(err, ErrOutcomeUnknown) != tc.unsure || errors.Is(err, ErrNotFound) != tc.notFound {
				t.Errorf("err = %v after %d deletes", err, n)
			}
		})
	}
}

func TestZoneCreateThatIsStoredDespiteItsErrorIsUncertain(t *testing.T) {
	c, _ := answering(t, http.StatusNotFound, `{"code":"api.err.CouldNotFindHotspotFirewallZone","errorCode":404}`)
	_, err := c.CreateFirewallZone(context.Background(), "default", &FirewallZone{Name: new("lab")})
	if !errors.Is(err, ErrOutcomeUnknown) || errors.Is(err, ErrNotFound) {
		t.Errorf("err = %v", err)
	}
}

// The controller accepts the write, answers without the object, and then fails
// the read that looks for it.
func TestWriteThatCannotBeReadBackIsUncertain(t *testing.T) {
	ctx := context.Background()
	const v1 = `{"meta":{"rc":"ok"},"data":[%s]}`
	for name, tc := range map[string]struct {
		stored, none string
		write        func(*ApiClient) error
	}{
		"merging patch": {fmt.Sprintf(v1, `{"_id":"id1"}`), fmt.Sprintf(v1, ""), func(c *ApiClient) error {
			_, err := c.PatchWLAN(ctx, "default", "id1", &WLANPatch{Name: Set("x")})
			return err
		}},
		"replacing patch": {`[{"_id":"id1"}]`, `[]`, func(c *ApiClient) error {
			_, err := c.PatchACLRule(ctx, "default", "id1", &ACLRulePatch{Name: Set("x")})
			return err
		}},
		"batch": {`[{"_id":"id1"}]`, `[]`, func(c *ApiClient) error {
			_, err := c.PatchWireGuardPeer(ctx, "default", "net1", "id1", &WireGuardPeerPatch{Name: Set("x")})
			return err
		}},
		"ports": {fmt.Sprintf(v1, `{"_id":"id1"}`), fmt.Sprintf(v1, ""), func(c *ApiClient) error {
			_, err := c.PatchDevicePorts(ctx, "default", "id1", []DevicePortOverridesPatch{{PortIDX: Set(int64(1)), Name: Set("x")}}, nil)
			return err
		}},
		"radios": {fmt.Sprintf(v1, `{"_id":"id1"}`), fmt.Sprintf(v1, ""), func(c *ApiClient) error {
			_, err := c.PatchDeviceRadios(ctx, "default", "id1", []DeviceRadioTablePatch{{Name: Set("ra0")}})
			return err
		}},
		"create": {`[]`, `[]`, func(c *ApiClient) error {
			_, err := c.CreatePowerSupervisor(ctx, "default", &PowerSupervisor{ClientMAC: new("00:00:5e:00:53:01")})
			return err
		}},
	} {
		reads := map[string]bool{`{"meta":{"rc":"error","msg":"api.err.Broken"}}`: false, tc.none: true}
		if name == "batch" {
			reads[`{"code":"api.err.CannotFindNetworkBySiteAndId"}`] = true
		}
		for after, missing := range reads {
			written := false
			c := apiKeyClient(t, Config{BaseURL: scripted(t, func(w http.ResponseWriter, r *http.Request) {
				switch {
				case r.Method != http.MethodGet:
					written = true
					if strings.Contains(r.URL.Path, "/v2/") {
						return
					}
					_, _ = fmt.Fprintf(w, v1, "")
				case !written:
					_, _ = io.WriteString(w, tc.stored)
				default:
					switch {
					case strings.Contains(after, "CannotFind"):
						w.WriteHeader(http.StatusNotFound)
					case !missing:
						w.WriteHeader(http.StatusInternalServerError)
					}
					_, _ = io.WriteString(w, after)
				}
			}).URL})
			err := tc.write(c)
			var api *APIError
			if !written || !errors.Is(err, ErrOutcomeUnknown) || errors.Is(err, ErrNotFound) != missing || !missing && !errors.As(err, &api) {
				t.Errorf("%s, then %s: err = %v", name, after, err)
			}
		}
	}
}
