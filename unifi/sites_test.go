package unifi

import (
	"errors"
	"net/http"
	"testing"
)

// The command is acknowledged without the site, so only a read tells.
func TestPatchSiteReadsTheSiteBack(t *testing.T) {
	for list, want := range map[string]error{
		`[{"_id":"s1","name":"default","desc":"New"}]`: nil,
		`[{"_id":"s1","name":"default","desc":"Old"}]`: ErrOutcomeUnknown,
		`[]`:   ErrOutcomeUnknown,
		`null`: ErrOutcomeUnknown,
	} {
		srv, _ := recordingServer(t, map[string]string{
			"/proxy/network/api/self/sites": `{"meta":{"rc":"ok"},"data":` + list + `}`,
		}, `{"meta":{"rc":"ok"},"data":[]}`)
		got, err := recordingClient(t, srv).PatchSite(t.Context(), "default", &SitePatch{Description: Set("New")})
		if !errors.Is(err, want) || (got != nil) != (want == nil) {
			t.Errorf("site list %s: %+v, %v", list, got, err)
		}
	}
}

func TestPatchSite(t *testing.T) {
	srv, seen := recordingServer(t, map[string]string{
		"/proxy/network/api/self/sites": `{"meta":{"rc":"ok"},"data":[{"_id":"s1","name":"default","desc":"Old"}]}`,
	}, `{"meta":{"rc":"ok"},"data":[{"_id":"s2","name":"other","desc":"Other"},{"_id":"s1","name":"default","desc":""}]}`)
	c := recordingClient(t, srv)

	got, err := c.PatchSite(t.Context(), "default", &SitePatch{})
	if err != nil || got.ID != "s1" || *got.Description != "Old" {
		t.Errorf("empty patch: %+v, %v", got, err)
	}
	for _, desc := range []Opt[string]{Null[string](), Delete[string]()} {
		if _, err := c.PatchSite(t.Context(), "default", &SitePatch{Description: desc}); err == nil {
			t.Error("a patch the command cannot express was accepted")
		}
	}
	if _, err := c.PatchSite(t.Context(), "", &SitePatch{Description: Set("x")}); err == nil {
		t.Error("a patch without the site's name was accepted")
	}
	if len(*seen) != 0 {
		t.Fatalf("wrote %+v", *seen)
	}

	got, err = c.PatchSite(t.Context(), "default", &SitePatch{Description: Set("")})
	if err != nil || got.ID != "s1" {
		t.Fatalf("PatchSite: %+v, %v", got, err)
	}
	w := expectOneWrite(t, *seen, http.MethodPost, "/proxy/network/api/s/default/cmd/sitemgr")
	wantWrite(t, w, `{"cmd":"update-site","desc":""}`)
}
