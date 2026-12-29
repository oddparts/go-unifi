package unifi

import (
	"encoding/json"
	"strings"
	"testing"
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
