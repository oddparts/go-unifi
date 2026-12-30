package unifi

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"testing"

	"oddparts.dev/go-unifi/unifi/settings"
)

const settingReply = `{"meta":{"rc":"ok"},"data":[{"_id":"id1","key":"ntp","ntp_server_1":"stored"}]}`

// What the sections whose values are nested, secret or specially decoded send:
// a nested object carries its always-sent members too.
func TestPatchSettingWire(t *testing.T) {
	alerts := []settings.SettingIpsSuppressionAlerts{{
		Gid: new(int64(7)), Type: new("track"),
		Tracking: []settings.SettingIpsSuppressionTracking{{Value: new("10.0.0.1")}},
	}}
	geo := settings.SettingUsgGeoIPFiltering{Action: new("block"), Countries: new("AU,NZ")}
	keys := []settings.SettingMgmtSSHKeys{{Name: new("k"), Key: new("not-a-real-key")}}
	queriers := []settings.SettingIgmpSnoopingQuerierAddresses{{QuerierAddress: new("10.0.0.1")}}

	for _, tc := range []struct {
		name  string
		patch settings.Patch
		out   settings.Setting
		want  string
	}{
		{
			"ips_suppression",
			&settings.IpsSuppressionPatch{Alerts: SetSlice(alerts), Whitelist: SetSlice[settings.SettingIpsSuppressionWhitelist](nil)},
			&settings.IpsSuppression{},
			`{"key":"ips_suppression","alerts":[{"gid":7,"type":"track","tracking":[{"value":"10.0.0.1"}]}],"whitelist":[]}`,
		},
		{
			"usg_geo",
			&settings.UsgGeoPatch{IPFiltering: Set(geo)},
			&settings.UsgGeo{},
			`{"key":"usg_geo","ip_filtering":{"action":"block","countries":"AU,NZ","enabled":false}}`,
		},
		{
			"mgmt secrets and false",
			&settings.MgmtPatch{SSHPassword: Set("placeholder"), SSHKeys: SetSlice(keys), SSHEnabled: Set(false)},
			&settings.Mgmt{},
			`{"key":"mgmt","x_ssh_password":"placeholder","x_ssh_keys":[{"name":"k","key":"not-a-real-key","comment":"","date":"","fingerprint":"","type":""}],"x_ssh_enabled":false}`,
		},
		{
			"radius secret with identity",
			&settings.RadiusPatch{Secret: Set("placeholder")},
			&settings.Radius{BaseSetting: settings.BaseSetting{ID: "id1", SiteID: "s1"}},
			`{"_id":"id1","site_id":"s1","key":"radius","x_secret":"placeholder"}`,
		},
		{
			"igmp querier addresses",
			&settings.IgmpSnoopingPatch{QuerierAddresses: SetSlice(queriers)},
			&settings.IgmpSnooping{},
			`{"key":"igmp_snooping","querier_addresses":[{"querier_address":"10.0.0.1"}]}`,
		},
		{
			"hand-written section",
			&settings.ProviderCapabilitiesPatch{Download: Set(int64(1000))},
			&settings.ProviderCapabilities{},
			`{"key":"provider_capabilities","download":1000}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv, seen := recordingServer(t, nil, `{"meta":{"rc":"ok"},"data":[{}]}`)
			if err := recordingClient(t, srv).PatchSetting(t.Context(), "default", tc.patch, tc.out); err != nil {
				t.Fatal(err)
			}
			w := expectOneWrite(t, *seen, "PUT", "/proxy/network/api/s/default/set/setting/"+tc.patch.SettingKey())
			wantWrite(t, w, tc.want)
		})
	}
}

// The reply replaces the section: a field it leaves out is nil afterwards, and
// a value the caller still points at is not overwritten through that pointer.
func TestPatchSettingReplacesTheSectionWithTheReply(t *testing.T) {
	srv, _ := recordingServer(t, nil, settingReply)
	held := "held"
	ntp := &settings.Ntp{NtpServer1: &held, NtpServer2: new("unreported")}
	if err := recordingClient(t, srv).PatchSetting(t.Context(), "default", &settings.NtpPatch{NtpServer1: Set("sent")}, ntp); err != nil {
		t.Fatal(err)
	}
	if held != "held" {
		t.Errorf("the caller's own string became %q", held)
	}
	if value(ntp.NtpServer1) != "stored" || ntp.NtpServer2 != nil {
		t.Errorf("section = %+v, want the reply alone", ntp)
	}
}

func TestPatchSetting(t *testing.T) {
	const get = "/proxy/network/api/s/default/get/setting/ntp"

	t.Run("writes the set fields and decodes the reply", func(t *testing.T) {
		srv, seen := recordingServer(t, nil, settingReply)
		out := &settings.Ntp{}
		err := recordingClient(t, srv).PatchSetting(t.Context(), "default",
			&settings.NtpPatch{NtpServer1: Set("")}, out)
		if err != nil || len(*seen) != 1 {
			t.Fatalf("err=%v writes=%d", err, len(*seen))
		}
		if got := (*seen)[0]; got.Method != "PUT" || !strings.HasSuffix(got.Path, "/api/s/default/set/setting/ntp") {
			t.Errorf("wrote %s %s", got.Method, got.Path)
		}
		wantWrite(t, (*seen)[0], `{"key":"ntp","ntp_server_1":""}`)
		if out.ID != "id1" || *out.NtpServer1 != "stored" {
			t.Errorf("out = %+v", out)
		}
	})

	t.Run("an empty patch only reads", func(t *testing.T) {
		srv, seen := recordingServer(t, map[string]string{get: settingReply}, settingReply)
		out := &settings.Ntp{}
		err := recordingClient(t, srv).PatchSetting(t.Context(), "default", &settings.NtpPatch{}, out)
		if err != nil || len(*seen) != 0 || *out.NtpServer1 != "stored" {
			t.Errorf("err=%v writes=%d out=%+v", err, len(*seen), out)
		}
	})

	for _, tc := range []struct {
		name  string
		patch settings.Patch
		out   settings.Setting
		want  string
	}{
		{"another section", &settings.NtpPatch{NtpServer1: Set("x")}, &settings.Mgmt{}, `a "ntp" patch`},
		{"an empty patch for another section", &settings.NtpPatch{}, &settings.Mgmt{}, `a "ntp" patch`},
		{"a keyless raw setting", &settings.NtpPatch{}, &settings.RawSetting{}, "no key"},
		{"delete", &settings.NtpPatch{NtpServer1: Delete[string]()}, &settings.Ntp{}, "Delete()"},
	} {
		t.Run("refuses "+tc.name, func(t *testing.T) {
			// With nothing to read, any request would fail with another error.
			srv, seen := recordingServer(t, nil, settingReply)
			err := recordingClient(t, srv).PatchSetting(t.Context(), "default", tc.patch, tc.out)
			if err == nil || !strings.Contains(err.Error(), tc.want) || len(*seen) != 0 {
				t.Errorf("err=%v writes=%d", err, len(*seen))
			}
		})
	}

	t.Run("an explicit null is sent", func(t *testing.T) {
		srv, seen := recordingServer(t, nil, settingReply)
		out := &settings.RawSetting{BaseSetting: settings.BaseSetting{Key: "ntp"}}
		err := recordingClient(t, srv).PatchSetting(t.Context(), "default",
			&settings.NtpPatch{NtpServer1: Null[string]()}, out)
		if err != nil || len(*seen) != 1 {
			t.Fatalf("err=%v writes=%d", err, len(*seen))
		}
		wantWrite(t, (*seen)[0], `{"key":"ntp","ntp_server_1":null}`)
		if _, err := json.Marshal(out); err != nil {
			t.Error(err)
		}
	})
}

// A null entry has no fields to read, and must not wipe what the caller holds.
func TestNullSettingEntry(t *testing.T) {
	const null = `{"meta":{"rc":"ok"},"data":[null]}`
	for read, ok := range map[string]bool{null: false, `{"data":[{"key":"ntp","ntp_server_1":"new"}]}`: true} {
		c := apiKeyClient(t, Config{BaseURL: scripted(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method == http.MethodGet {
				_, _ = io.WriteString(w, read)
				return
			}
			_, _ = io.WriteString(w, null)
		}).URL})
		if _, _, err := GetSetting[*settings.Ntp](c, t.Context(), "default"); (err == nil) != ok || errors.Is(err, ErrNotFound) {
			t.Errorf("read of %s: err = %v", read, err)
		}
		want := map[bool]string{true: "new", false: "old"}[ok]
		out := settings.Ntp{NtpServer1: new("old")}
		err := c.PatchSetting(t.Context(), "default", &settings.NtpPatch{NtpServer1: Set("new")}, &out)
		if (err == nil) != ok || errors.Is(err, ErrOutcomeUnknown) == ok || value(out.NtpServer1) != want {
			t.Errorf("write, then a read of %s: %+v, err = %v", read, out, err)
		}
	}
}

func TestPatchSettingRefusesANilDestination(t *testing.T) {
	srv, seen := recordingServer(t, nil, `{"meta":{"rc":"ok"},"data":[{"key":"ntp"}]}`)
	for _, out := range []settings.Setting{(*settings.Ntp)(nil), (*settings.RawSetting)(nil), nil} {
		err := recordingClient(t, srv).PatchSetting(t.Context(), "default", &settings.NtpPatch{NtpServer1: Set("x")}, out)
		if err == nil || len(*seen) != 0 {
			t.Errorf("%T: err = %v after %d writes", out, err, len(*seen))
		}
	}
}
