package unifi

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"
)

// A caller forgets an object it is told does not exist, so only an answer about
// that object may say so.
func TestOnlyAnAnswerAboutTheObjectSaysItIsMissing(t *testing.T) {
	ctx := context.Background()
	const v1, v2 = `{"meta":{"rc":"ok"},"data":`, ""
	reads := map[string]struct {
		read         func(*ApiClient) error
		prefix, tail string
	}{
		"v1 by id":   {func(c *ApiClient) error { _, err := c.GetWLAN(ctx, "default", "id1"); return err }, v1, "}"},
		"v1 setting": {func(c *ApiClient) error { _, _, err := c.settingDocument(ctx, "default", "ntp"); return err }, v1, "}"},
		"v1 list":    {func(c *ApiClient) error { _, err := c.GetDevice(ctx, "default", "id1"); return err }, v1, "}"},
		"v1 ports patch": {func(c *ApiClient) error {
			_, err := c.PatchDevicePorts(ctx, "default", "id1", nil, []int64{1})
			return err
		}, v1, "}"},
		"v1 by name": {func(c *ApiClient) error { _, err := c.GetWLANByName(ctx, "default", "x"); return err }, v1, "}"},
		"v1 client":  {func(c *ApiClient) error { _, err := c.GetClientByMAC(ctx, "default", "00:00:5e:00:53:01"); return err }, v1, "}"},
		"v1 site":    {func(c *ApiClient) error { _, err := c.GetSite(ctx, "id1"); return err }, v1, "}"},
		"v1 command": {func(c *ApiClient) error { return c.DeleteClientByMAC(ctx, "default", "00:00:5e:00:53:01") }, v1, "}"},
		"v2 list":    {func(c *ApiClient) error { _, err := c.GetACLRule(ctx, "default", "id1"); return err }, v2, ""},
		"v2 patch": {func(c *ApiClient) error {
			_, err := c.PatchFirewallPolicy(ctx, "default", "id1", &FirewallPolicyPatch{Name: Set("x")})
			return err
		}, v2, ""},
		"v2 singleton":  {func(c *ApiClient) error { _, err := c.GetBGPConfig(ctx, "default"); return err }, v2, ""},
		"v2 supervisor": {func(c *ApiClient) error { _, err := c.GetPowerSupervisor(ctx, "default", "id1"); return err }, v2, ""},
		"v2 peer":       {func(c *ApiClient) error { _, err := c.GetWireGuardPeer(ctx, "default", "net1", "id1"); return err }, v2, ""},
		"v2 peer patch": {func(c *ApiClient) error {
			_, err := c.PatchWireGuardPeer(ctx, "default", "net1", "id1", &WireGuardPeerPatch{Name: Set("x")})
			return err
		}, v2, ""},
	}
	for name, tc := range reads {
		for answer, a := range map[string]struct {
			respond func(http.ResponseWriter, *http.Request)
			missing bool
		}{
			"404": {func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) }, false},
			"redirected to a 404": {func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/login" {
					w.WriteHeader(http.StatusNotFound)
					return
				}
				http.Redirect(w, r, "/login", http.StatusFound)
			}, false},
			"empty list": {func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, tc.prefix+"[]"+tc.tail) }, true},
			"null":       {func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, tc.prefix+"null"+tc.tail) }, false},
			"no body":    {func(http.ResponseWriter, *http.Request) {}, false},
		} {
			t.Run(name+" "+answer, func(t *testing.T) {
				srv := scripted(t, a.respond)
				err := tc.read(apiKeyClient(t, Config{BaseURL: srv.URL}))
				var typed *NotFoundError
				if err == nil || errors.Is(err, ErrNotFound) != a.missing || errors.As(err, &typed) != a.missing {
					t.Errorf("err = %v, want not found: %v", err, a.missing)
				}
				var apiErr *APIError
				if strings.Contains(answer, "404") && name != "v1 command" && (!errors.As(err, &apiErr) || apiErr.Status != http.StatusNotFound) {
					t.Errorf("err = %v does not carry the 404", err)
				}
			})
		}
	}
}

// An object that is there twice, or a write answered with a list, is not missing.
func TestOtherAnswersAreNotNotFound(t *testing.T) {
	ctx := context.Background()
	for name, tc := range map[string]struct {
		body string
		call func(*ApiClient) error
	}{
		"two objects":  {`{"data":[{"_id":"a"},{"_id":"b"}]}`, func(c *ApiClient) error { _, err := c.GetWLAN(ctx, "default", "id1"); return err }},
		"empty create": {`{"data":[]}`, func(c *ApiClient) error { _, err := c.CreateWLAN(ctx, "default", &WLAN{}); return err }},
		"empty batch": {`[]`, func(c *ApiClient) error {
			_, err := c.CreateWireGuardPeer(ctx, "default", "n", &WireGuardPeer{})
			return err
		}},
		"broken entry":   {`["x"]`, func(c *ApiClient) error { _, err := rawFindByID(ctx, c, testListPath, "id1"); return err }},
		"null v2 object": {`null`, func(c *ApiClient) error { _, err := c.GetGlobalConfigNetwork(ctx, "default"); return err }},
		"null v2 group":  {`null`, func(c *ApiClient) error { _, err := c.GetNetworkMembersGroup(ctx, "default", "id1"); return err }},
	} {
		t.Run(name, func(t *testing.T) {
			srv := scripted(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, tc.body) })
			if err := tc.call(apiKeyClient(t, Config{BaseURL: srv.URL})); err == nil || errors.Is(err, ErrNotFound) {
				t.Errorf("err = %v", err)
			}
		})
	}
}

// Some controllers may spell an empty list this way.
func TestEntryWithoutAnIDMayBeTheObject(t *testing.T) {
	ctx := context.Background()
	for name, read := range map[string]func(*ApiClient) error{
		"get": func(c *ApiClient) error { _, err := c.GetACLRule(ctx, "default", "id1"); return err },
		"patch": func(c *ApiClient) error {
			_, err := c.PatchACLRule(ctx, "default", "id1", &ACLRulePatch{Name: Set("x")})
			return err
		},
		"supervisor": func(c *ApiClient) error { _, err := c.GetPowerSupervisor(ctx, "default", "id1"); return err },
		"peer":       func(c *ApiClient) error { _, err := c.GetWireGuardPeer(ctx, "default", "net1", "id1"); return err },
	} {
		for body, missing := range map[string]bool{`[{"_id":"id2"},{"other":"x"}]`: false, `[{"_id":"id2","id":"id2"}]`: true} {
			c, _ := answering(t, http.StatusOK, body)
			if err := read(c); err == nil || errors.Is(err, ErrNotFound) != missing {
				t.Errorf("%s from %s: err = %v", name, body, err)
			}
		}
	}
	const mac = "00:00:5e:00:53:01"
	for name, tc := range map[string]struct {
		read  func(*ApiClient) error
		other string
	}{
		"device": {func(c *ApiClient) error { _, err := c.GetDevice(ctx, "default", "id1"); return err }, `{"_id":"id2"}`},
		"ports": {func(c *ApiClient) error {
			_, err := c.PatchDevicePorts(ctx, "default", "id1", nil, []int64{1})
			return err
		}, `{"_id":"id2"}`},
		"site by name": {func(c *ApiClient) error { _, err := c.GetSiteByName(ctx, "x"); return err }, `{"name":"y"}`},
		"wlan by name": {func(c *ApiClient) error { _, err := c.GetWLANByName(ctx, "default", "x"); return err }, `{"name":"y"}`},
		"client":       {func(c *ApiClient) error { _, err := c.GetClientByMAC(ctx, "default", mac); return err }, `{"mac":"00:00:5e:00:53:02"}`},
		"setting":      {func(c *ApiClient) error { _, _, err := c.settingDocument(ctx, "default", "ntp"); return err }, `{"key":"mgmt"}`},
	} {
		for body, missing := range map[string]bool{`{"data":[` + tc.other + `,{"other":"x"}]}`: false, `{"data":[` + tc.other + `]}`: true} {
			c, _ := answering(t, http.StatusOK, body)
			if err := tc.read(c); err == nil || errors.Is(err, ErrNotFound) != missing {
				t.Errorf("%s from %s: err = %v", name, body, err)
			}
		}
	}
	supervisor := func(c *ApiClient) error { _, err := c.GetPowerSupervisorByMAC(ctx, "default", mac); return err }
	for name, read := range map[string]func(*ApiClient) error{"supervisor by mac": supervisor} {
		for body, missing := range map[string]bool{`[{"_id":"id2"}]`: false, `[{"client_mac":"00:00:5e:00:53:02"}]`: true} {
			c, _ := answering(t, http.StatusOK, body)
			if err := read(c); err == nil || errors.Is(err, ErrNotFound) != missing {
				t.Errorf("%s from %s: err = %v", name, body, err)
			}
		}
	}
}

func TestClientCommandThatNamesNoClient(t *testing.T) {
	const mac = "00:00:5e:00:53:01"
	for _, reply := range []string{`[]`, `[{}]`, `[{"mac":"00:00:5e:00:53:02"}]`} {
		for list, missing := range map[string]bool{`[{"mac":"` + mac + `"}]`: false, `[{}]`: false, `[]`: true} {
			c := apiKeyClient(t, Config{BaseURL: scripted(t, func(w http.ResponseWriter, r *http.Request) {
				data := reply
				if r.Method == http.MethodGet {
					data = list
				}
				_, _ = io.WriteString(w, `{"meta":{"rc":"ok"},"data":`+data+`}`)
			}).URL})
			err := c.DeleteClientByMAC(context.Background(), "default", mac)
			if errors.Is(err, ErrNotFound) != missing || errors.Is(err, ErrOutcomeUnknown) == missing {
				t.Errorf("answered %s, listed %s: err = %v", reply, list, err)
			}
		}
	}
}

func TestNullListIsEmptyToAList(t *testing.T) {
	for body, list := range map[string]func(*ApiClient) (int, error){
		`null`: func(c *ApiClient) (int, error) {
			l, err := c.ListACLRule(context.Background(), "default")
			return len(l), err
		},
		`{"meta":{"rc":"ok"},"data":null}`: func(c *ApiClient) (int, error) {
			l, err := c.ListWLAN(context.Background(), "default")
			return len(l), err
		},
	} {
		srv := scripted(t, func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, body) })
		if n, err := list(apiKeyClient(t, Config{BaseURL: srv.URL})); n != 0 || err != nil {
			t.Errorf("%s: %d entries, err = %v", body, n, err)
		}
	}
}

// The controller drops a WireGuard server's peers with it, and then refuses the
// path they were under.
func TestPeersOfADeletedServerAreMissing(t *testing.T) {
	ctx := context.Background()
	for name, call := range map[string]func(*ApiClient) error{
		"get": func(c *ApiClient) error { _, err := c.GetWireGuardPeer(ctx, "default", "net1", "id1"); return err },
		"patch": func(c *ApiClient) error {
			_, err := c.PatchWireGuardPeer(ctx, "default", "net1", "id1", &WireGuardPeerPatch{Name: Set("x")})
			return err
		},
		"delete": func(c *ApiClient) error { return c.DeleteWireGuardPeer(ctx, "default", "net1", "id1") },
	} {
		for body, missing := range map[string]bool{
			`{"code":"api.err.CannotFindNetworkBySiteAndId","errorCode":404}`: true,
			`{"code":"api.err.NotFound","errorCode":404}`:                     false,
			``: false,
		} {
			c, _ := answering(t, http.StatusNotFound, body)
			err := call(c)
			var typed *NotFoundError
			var api *APIError
			if errors.Is(err, ErrNotFound) != missing || errors.As(err, &typed) != missing || !errors.As(err, &api) {
				t.Errorf("%s answered %q: err = %v", name, body, err)
			}
		}
	}
}

// A proxy that lost its route answers 404 for an object that is still there.
func TestA404IsCheckedAgainstTheList(t *testing.T) {
	ctx := context.Background()
	for name, tc := range map[string]struct {
		call             func(*ApiClient) error
		list, with, none string
	}{
		"get": {
			func(c *ApiClient) error { _, err := c.GetWLAN(ctx, "default", "id1"); return err },
			"/rest/wlanconf", `{"data":[{"_id":"id1"}]}`, `{"data":[{"_id":"id2"}]}`,
		},
		"get setting": {
			func(c *ApiClient) error { _, _, err := c.settingDocument(ctx, "default", "ntp"); return err },
			"/get/setting", `{"data":[{"key":"ntp"}]}`, `{"data":[{"key":"mgmt"}]}`,
		},
		"get group": {
			func(c *ApiClient) error { _, err := c.GetNetworkMembersGroup(ctx, "default", "id1"); return err },
			"/network-members-groups", `[{"id":"id1"}]`, `[]`,
		},
		"delete v1": {
			func(c *ApiClient) error { return c.DeleteNetwork(ctx, "default", "id1", "n") },
			"/rest/networkconf", `{"data":[{"_id":"id1"}]}`, `{"data":[]}`,
		},
		"delete v2":            {func(c *ApiClient) error { return c.DeleteNat(ctx, "default", "id1") }, "/nat", `[{"_id":"id1"}]`, `[]`},
		"delete without an id": {func(c *ApiClient) error { return c.DeleteBGPConfig(ctx, "default") }, "/bgp/config", `[{"_id":"x"}]`, `[]`},
		"patch": {
			func(c *ApiClient) error {
				_, err := c.PatchWLAN(ctx, "default", "id1", &WLANPatch{Name: Set("x")})
				return err
			},
			"/rest/wlanconf", `{"data":[{"_id":"id1"}]}`, `{"data":[]}`,
		},
	} {
		for list, missing := range map[string]bool{tc.with: false, tc.none: true, "": false} {
			t.Run(name+" "+list, func(t *testing.T) {
				srv := scripted(t, func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodGet || !strings.HasSuffix(r.URL.Path, tc.list) || list == "" {
						w.WriteHeader(http.StatusNotFound)
						return
					}
					_, _ = io.WriteString(w, list)
				})
				err := tc.call(apiKeyClient(t, Config{BaseURL: srv.URL}))
				var api *APIError
				if errors.Is(err, ErrNotFound) != missing || !errors.As(err, &api) || api.Status != http.StatusNotFound {
					t.Errorf("err = %v, want not found: %v", err, missing)
				}
			})
		}
	}
}

func TestACreateIsNeverNotFound(t *testing.T) {
	ctx := context.Background()
	c, _ := answering(t, http.StatusNotFound, `{"code":"api.err.BgpUnsupportedDevice"}`)
	for name, create := range map[string]func() error{
		"v1": func() error { _, err := c.CreateWLAN(ctx, "default", &WLAN{}); return err },
		"v2": func() error { _, err := c.CreateBGPConfig(ctx, "default", &BGPConfig{}); return err },
	} {
		var api *APIError
		if err := create(); errors.Is(err, ErrNotFound) || !errors.As(err, &api) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}
