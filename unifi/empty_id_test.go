package unifi

import (
	"context"
	"errors"
	"io"
	"net/http"
	"testing"
)

// Without its last segment an object's path is its collection's, which some
// endpoints reorder or replace.
func TestEmptyIDIsNeverSent(t *testing.T) {
	var sent []string
	srv := scripted(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			sent = append(sent, r.Method+" "+r.URL.Path)
		}
		body := `[{"name":"first, with no id"}]`
		if r.URL.Path == "/proxy/network/api/s/default/rest/wlanconf" {
			body = `{"meta":{"rc":"ok"},"data":` + body + `}`
		}
		_, _ = io.WriteString(w, body)
	})
	c := apiKeyClient(t, Config{BaseURL: srv.URL})
	ctx := context.Background()
	for name, call := range map[string]func() error{
		"v2 patch":       func() error { _, err := c.PatchACLRule(ctx, "default", "", &ACLRulePatch{Name: Set("x")}); return err },
		"v2 empty patch": func() error { _, err := c.PatchACLRule(ctx, "default", "", &ACLRulePatch{}); return err },
		"v2 get":         func() error { _, err := c.GetACLRule(ctx, "default", ""); return err },
		"v2 delete":      func() error { return c.DeleteACLRule(ctx, "default", "") },
		"v1 patch":       func() error { _, err := c.PatchWLAN(ctx, "default", "", &WLANPatch{Name: Set("x")}); return err },
		"v1 get":         func() error { _, err := c.GetWLAN(ctx, "default", ""); return err },
		"v1 delete":      func() error { return c.DeleteWLAN(ctx, "default", "") },
		"no site":        func() error { return c.DeleteWLAN(ctx, "", "id1") },
		"supervisor": func() error {
			_, err := c.PatchPowerSupervisor(ctx, "default", "", &PowerSupervisorPatch{})
			return err
		},
		"peer": func() error {
			_, err := c.PatchWireGuardPeer(ctx, "default", "net", "", &WireGuardPeerPatch{Name: Set("x")})
			return err
		},
		"peer delete": func() error { return c.DeleteWireGuardPeer(ctx, "default", "net", "") },
	} {
		sent = nil
		err := call()
		if err == nil || errors.Is(err, ErrNotFound) {
			t.Errorf("%s: err = %v", name, err)
		}
		if len(sent) != 0 {
			t.Errorf("%s sent %v", name, sent)
		}
	}
}
