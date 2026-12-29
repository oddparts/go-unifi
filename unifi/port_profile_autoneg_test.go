package unifi

import (
	"encoding/json"
	"strings"
	"testing"
)

// TestPortProfileAutonegKeepsUnsetOffTheWire pins autoneg to a pointer. As a
// plain bool with no omitempty, a profile that never set it was written as
// autoneg false, which turns autonegotiation off on the port.
func TestPortProfileAutonegKeepsUnsetOffTheWire(t *testing.T) {
	raw, err := json.Marshal(PortProfile{})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), `"autoneg"`) {
		t.Errorf("an unset autoneg reaches the wire: %s", raw)
	}

	for _, tc := range []struct {
		body string
		want *bool
	}{
		{`{}`, nil},
		{`{"autoneg":false}`, new(false)},
		{`{"autoneg":true}`, new(true)},
	} {
		var p PortProfile
		if err := json.Unmarshal([]byte(tc.body), &p); err != nil {
			t.Fatalf("%s: %v", tc.body, err)
		}
		if (p.Autoneg == nil) != (tc.want == nil) || (p.Autoneg != nil && *p.Autoneg != *tc.want) {
			t.Errorf("%s decodes autoneg as %v, want %v", tc.body, deref(p.Autoneg), deref(tc.want))
		}
		out, err := json.Marshal(p)
		if err != nil {
			t.Fatal(err)
		}
		if tc.want != nil && !strings.Contains(string(out), tc.body[1:len(tc.body)-1]) {
			t.Errorf("%s re-encodes as %s", tc.body, out)
		}
	}
}

func deref(b *bool) any {
	if b == nil {
		return nil
	}
	return *b
}
