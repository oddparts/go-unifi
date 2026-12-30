package unifi

import (
	"encoding/json"
	"strings"
	"testing"

	facts "oddparts.dev/go-unifi/meta"
)

// The controller fails a create whose connection_states is null.
func TestFirewallPolicySendsNoConnectionStatesAsAnEmptyList(t *testing.T) {
	body, err := json.Marshal(&FirewallPolicy{Name: new("block")})
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(body), `"connection_states":[]`) {
		t.Errorf("body = %s, want an empty connection_states list", body)
	}
}

func TestExternalSourceIsRefusedWhereItBreaksTheList(t *testing.T) {
	const list = "/proxy/network/v2/api/site/default/firewall-policies"
	for _, tc := range []struct {
		version string
		refused bool
	}{{"10.6.109", true}, {"11.1.61", true}, {"12.0.1", false}, {"", false}} {
		if q, err := facts.QuirksFor(tc.version); tc.refused != (err == nil && !q.ExternalSourceAccepted) {
			t.Errorf("%q: meta says %+v, %v", tc.version, q, err)
		}
		srv, seen := recordingServer(t, map[string]string{list: `[{"_id":"id1"}]`}, `{"_id":"id1"}`)
		c := recordingClient(t, srv)
		c.version = tc.version
		for name, write := range map[string]func(target string) error{
			"create": func(target string) error {
				_, err := c.CreateFirewallPolicy(t.Context(), "default", &FirewallPolicy{Source: &FirewallPolicySource{MatchingTarget: &target}})
				return err
			},
			"patch": func(target string) error {
				_, err := c.PatchFirewallPolicy(t.Context(), "default", "id1",
					&FirewallPolicyPatch{Source: Set(FirewallPolicySourcePatch{MatchingTarget: Set(target)})})
				return err
			},
		} {
			*seen = nil
			if err := write("EXTERNAL_SOURCE"); (err != nil) != tc.refused || (len(*seen) == 0) != tc.refused {
				t.Errorf("%s on %q: err = %v after %d writes", name, tc.version, err, len(*seen))
			}
			if err := write("ANY"); err != nil {
				t.Errorf("%s ANY on %q: %v", name, tc.version, err)
			}
		}
	}
}
