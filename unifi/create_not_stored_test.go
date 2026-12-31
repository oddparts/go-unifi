package unifi

import (
	"context"
	"errors"
	"net/http"
	"reflect"
	"testing"
)

// Network 11 answers a dpiapp POST with rc ok and the body echoed back but no
// _id, and stores nothing. On another release that was not measured.
func TestCreateWithNoIDIsAnError(t *testing.T) {
	srv, _ := recordingServer(t, nil,
		`{"meta":{"rc":"ok"},"data":[{"name":"x","enabled":true,"site_id":"s1"}]}`)
	c := recordingClient(t, srv)

	for version, want := range map[string]error{
		NotServed["DpiApp"].Release: ErrCreateNotStored, "10.6.109": ErrOutcomeUnknown, "": ErrOutcomeUnknown,
	} {
		c.version = version
		_, err := c.CreateDpiApp(context.Background(), "default", &DpiApp{Name: new("x"), Enabled: new(true)})
		if !errors.Is(err, want) || errors.Is(err, ErrCreateNotStored) == errors.Is(err, ErrOutcomeUnknown) {
			t.Errorf("CreateDpiApp with no _id in the reply of %q: err = %v, want %v", version, err, want)
		}
	}
}

// Such an answer was not measured to mean that nothing was stored.
func TestCreateAnsweredWithNoObjectIsUncertain(t *testing.T) {
	ctx := context.Background()
	for name, create := range map[string]func(*ApiClient) (any, error){
		"v1": func(c *ApiClient) (any, error) { return c.CreateWLAN(ctx, "default", &WLAN{}) },
		"v2": func(c *ApiClient) (any, error) { return c.CreateACLRule(ctx, "default", &ACLRule{}) },
		"group": func(c *ApiClient) (any, error) {
			return c.CreateNetworkMembersGroup(ctx, "default", &NetworkMembersGroup{})
		},
		"peer": func(c *ApiClient) (any, error) { return c.CreateWireGuardPeer(ctx, "default", "n", &WireGuardPeer{}) },
		"site": func(c *ApiClient) (any, error) { return c.CreateSite(ctx, "x") },
		"bgp":  func(c *ApiClient) (any, error) { return c.CreateBGPConfig(ctx, "default", &BGPConfig{}) },
	} {
		bodies := []string{"", "null"}
		switch name {
		case "v1", "site":
			bodies = append(bodies, `{"data":[]}`, `{"data":[{}]}`)
		case "peer":
			bodies = append(bodies, `[]`, `[{"name":"x"}]`)
		case "v2", "group", "bgp":
			bodies = append(bodies, `{}`, `{"name":"x"}`)
		}
		for _, body := range bodies {
			c, _ := answering(t, http.StatusOK, body)
			got, err := create(c)
			if !errors.Is(err, ErrOutcomeUnknown) || errors.Is(err, ErrCreateNotStored) || !reflect.ValueOf(got).IsNil() {
				t.Errorf("%s answered %q: %+v, %v", name, body, got, err)
			}
		}
	}
}

func TestCreateWithAnIDSucceeds(t *testing.T) {
	srv, seen := recordingServer(t, nil,
		`{"meta":{"rc":"ok"},"data":[{"_id":"f1","name":"x","group_type":"address-group"}]}`)
	c := recordingClient(t, srv)

	got, err := c.CreateFirewallGroup(context.Background(), "default", &FirewallGroup{Name: new("x"), GroupType: new("address-group")})
	if err != nil || got.ID != "f1" {
		t.Fatalf("CreateFirewallGroup = %+v, %v; want ID f1", got, err)
	}
	expectOneWrite(t, *seen, http.MethodPost, "/proxy/network/api/s/default/rest/firewallgroup")
}
