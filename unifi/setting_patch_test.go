package unifi

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"oddparts.dev/go-unifi/unifi/settings"
)

const settingReply = `{"meta":{"rc":"ok"},"data":[{"_id":"id1","key":"ntp","ntp_server_1":"stored"}]}`

// A patch puts on the wire what a masked write of the same values does, for the
// sections whose values are nested, secret or specially decoded.
func TestPatchSettingWireMatchesMaskedWrite(t *testing.T) {
	gid := new(int64(7))
	alerts := []settings.SettingIpsSuppressionAlerts{{
		Gid: gid, Type: new("track"),
		Tracking: []settings.SettingIpsSuppressionTracking{{Value: new("10.0.0.1")}},
	}}
	geo := settings.SettingUsgGeoIPFiltering{Action: new("block"), Countries: new("AU,NZ")}
	keys := []settings.SettingMgmtSSHKeys{{Name: new("k"), Key: new("not-a-real-key")}}
	queriers := []settings.SettingIgmpSnoopingQuerierAddresses{{QuerierAddress: new("10.0.0.1")}}

	for _, tc := range []struct {
		name   string
		full   settings.Setting
		patch  settings.Patch
		fields []string
	}{
		{
			"ips_suppression",
			&settings.IpsSuppression{Alerts: alerts},
			&settings.IpsSuppressionPatch{Alerts: SetSlice(alerts), Whitelist: SetSlice[settings.SettingIpsSuppressionWhitelist](nil)},
			[]string{"alerts", "whitelist"},
		},
		{
			"usg_geo",
			&settings.UsgGeo{IPFiltering: &geo},
			&settings.UsgGeoPatch{IPFiltering: Set(geo)},
			[]string{"ip_filtering"},
		},
		{
			"mgmt secrets and false",
			&settings.Mgmt{SSHPassword: new("placeholder"), SSHKeys: keys},
			&settings.MgmtPatch{SSHPassword: Set("placeholder"), SSHKeys: SetSlice(keys), SSHEnabled: Set(false)},
			[]string{"x_ssh_password", "x_ssh_keys", "x_ssh_enabled"},
		},
		{
			"radius secret with identity",
			&settings.Radius{BaseSetting: settings.BaseSetting{ID: "id1", SiteID: "s1"}, Secret: new("placeholder")},
			&settings.RadiusPatch{Secret: Set("placeholder")},
			[]string{"x_secret"},
		},
		{
			"igmp querier addresses",
			&settings.IgmpSnooping{QuerierAddresses: queriers},
			&settings.IgmpSnoopingPatch{QuerierAddresses: SetSlice(queriers)},
			[]string{"querier_addresses"},
		},
		{
			"hand-written section",
			&settings.ProviderCapabilities{Download: new(int64(1000))},
			&settings.ProviderCapabilitiesPatch{Download: Set(int64(1000))},
			[]string{"download"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv, seen := maskedUpdateServer(t, nil, `{"meta":{"rc":"ok"},"data":[{}]}`)
			c := maskedUpdateClient(t, srv)

			// The patch goes first: the masked write decodes its reply into full.
			out := reflect.New(reflect.TypeOf(tc.full).Elem())
			out.Elem().FieldByName("BaseSetting").Set(reflect.ValueOf(tc.full).Elem().FieldByName("BaseSetting"))
			if err := c.PatchSetting(t.Context(), "default", tc.patch, out.Interface().(settings.Setting)); err != nil {
				t.Fatalf("patch: %v", err)
			}
			if err := c.UpdateSettingFields(t.Context(), "default", tc.full, tc.fields...); err != nil {
				t.Fatalf("masked write: %v", err)
			}
			if len(*seen) != 2 {
				t.Fatalf("writes = %d, want 2", len(*seen))
			}
			patched, masked := (*seen)[0], (*seen)[1]
			if patched.Method != masked.Method || patched.Path != masked.Path {
				t.Errorf("patch is %s %s, masked write is %s %s", patched.Method, patched.Path, masked.Method, masked.Path)
			}
			wantWrite(t, patched, string(masked.Body))
		})
	}
}

func TestPatchSetting(t *testing.T) {
	const get = "/proxy/network/api/s/default/get/setting/ntp"

	t.Run("writes the set fields and decodes the reply", func(t *testing.T) {
		srv, seen := maskedUpdateServer(t, nil, settingReply)
		out := &settings.Ntp{}
		err := maskedUpdateClient(t, srv).PatchSetting(t.Context(), "default",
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
		srv, seen := maskedUpdateServer(t, map[string]string{get: settingReply}, settingReply)
		out := &settings.Ntp{}
		err := maskedUpdateClient(t, srv).PatchSetting(t.Context(), "default", &settings.NtpPatch{}, out)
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
			srv, seen := maskedUpdateServer(t, nil, settingReply)
			err := maskedUpdateClient(t, srv).PatchSetting(t.Context(), "default", tc.patch, tc.out)
			if err == nil || !strings.Contains(err.Error(), tc.want) || len(*seen) != 0 {
				t.Errorf("err=%v writes=%d", err, len(*seen))
			}
		})
	}

	t.Run("an explicit null is sent", func(t *testing.T) {
		srv, seen := maskedUpdateServer(t, nil, settingReply)
		out := &settings.RawSetting{BaseSetting: settings.BaseSetting{Key: "ntp"}}
		err := maskedUpdateClient(t, srv).PatchSetting(t.Context(), "default",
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
