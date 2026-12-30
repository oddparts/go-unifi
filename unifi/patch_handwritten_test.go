package unifi

import (
	"context"
	"errors"
	"testing"
)

// Each hand-written resource has a method, path and body shape of its own. All
// keep unmodelled keys and drop what a write is refused.
func TestPatchHandWrittenResources(t *testing.T) {
	const unmodelled = `"unmodelled":{"n":9007199254740993}`
	for _, tc := range []struct {
		name, read, stored, reply string
		patch, empty              func(context.Context, *ApiClient) error
		method, path, want        string
		notFound                  string // the read that finds nothing; "" for a singleton object
	}{
		{
			name:   "network members group",
			read:   "v2/api/site/default/network-members-groups",
			stored: `[{"id":"other"},{"id":"id1","name":"old","members":["a"],"type":"CLIENTS",` + unmodelled + `}]`,
			reply:  `{"id":"id1"}`,
			patch: func(ctx context.Context, c *ApiClient) error {
				_, err := c.PatchNetworkMembersGroup(ctx, "default", "id1", &NetworkMembersGroupPatch{Name: Set("x")})
				return err
			},
			empty: func(ctx context.Context, c *ApiClient) error {
				_, err := c.PatchNetworkMembersGroup(ctx, "default", "id1", &NetworkMembersGroupPatch{})
				return err
			},
			method:   "PUT",
			path:     "v2/api/site/default/network-members-group/id1",
			want:     `{"id":"id1","name":"x","members":["a"],"type":"CLIENTS",` + unmodelled + `}`,
			notFound: `[]`,
		},
		{
			name: "power supervisor",
			read: "v2/api/site/default/power-supervisors",
			stored: `[{"id":"id1","client_mac":"m","enabled":true,"power_sources":[],` +
				`"settings":{"heartbeat_interval":1,"silence_threshold":2,"extra":3},` + unmodelled + `}]`,
			reply: `{"id":"id1"}`,
			patch: func(ctx context.Context, c *ApiClient) error {
				_, err := c.PatchPowerSupervisor(ctx, "default", "id1", &PowerSupervisorPatch{
					Settings: Set(PowerSupervisorSettingsPatch{SilenceThreshold: Set(9)}),
				})
				return err
			},
			empty: func(ctx context.Context, c *ApiClient) error {
				_, err := c.PatchPowerSupervisor(ctx, "default", "id1", &PowerSupervisorPatch{})
				return err
			},
			method: "PUT",
			path:   "v2/api/site/default/power-supervisors/id1",
			want: `{"id":"id1","client_mac":"m","enabled":true,"power_sources":[],` +
				`"settings":{"heartbeat_interval":1,"silence_threshold":9,"extra":3},` + unmodelled + `}`,
			notFound: `[]`,
		},
		{
			name:   "wireguard peer",
			read:   "v2/api/site/default/wireguard/net1/users",
			stored: `[{"_id":"id1","name":"old","legacy_id":"abc","allowed_ips":[],` + unmodelled + `}]`,
			reply:  `[{"_id":"id1"}]`,
			patch: func(ctx context.Context, c *ApiClient) error {
				_, err := c.PatchWireGuardPeer(ctx, "default", "net1", "id1", &WireGuardPeerPatch{Name: Set("x")})
				return err
			},
			empty: func(ctx context.Context, c *ApiClient) error {
				_, err := c.PatchWireGuardPeer(ctx, "default", "net1", "id1", &WireGuardPeerPatch{})
				return err
			},
			method:   "PUT",
			path:     "v2/api/site/default/wireguard/net1/users/batch",
			want:     `[{"_id":"id1","name":"x","allowed_ips":[],` + unmodelled + `}]`,
			notFound: `[]`,
		},
		{
			name:   "bgp config",
			read:   "v2/api/site/default/bgp/config",
			stored: `[{"_id":"id1","enabled":true,"description":"old","error":false,"last_error":"boom",` + unmodelled + `}]`,
			reply:  `{"_id":"id1"}`,
			patch: func(ctx context.Context, c *ApiClient) error {
				_, err := c.PatchBGPConfig(ctx, "default", &BGPConfigPatch{Description: Set("x")})
				return err
			},
			empty: func(ctx context.Context, c *ApiClient) error {
				_, err := c.PatchBGPConfig(ctx, "default", &BGPConfigPatch{})
				return err
			},
			method:   "POST",
			path:     "v2/api/site/default/bgp/config",
			want:     `{"_id":"id1","enabled":true,"description":"x",` + unmodelled + `}`,
			notFound: `[]`,
		},
		{
			name:   "global config network",
			read:   "v2/api/site/default/global/config/network",
			stored: `{"default_security_posture":"ALLOW","mdns_enabled_for":"all",` + unmodelled + `}`,
			reply:  `{"mdns_enabled_for":"none"}`,
			patch: func(ctx context.Context, c *ApiClient) error {
				_, err := c.PatchGlobalConfigNetwork(ctx, "default", &GlobalConfigNetworkPatch{MdnsEnabledFor: Set("none")})
				return err
			},
			empty: func(ctx context.Context, c *ApiClient) error {
				got, err := c.PatchGlobalConfigNetwork(ctx, "default", &GlobalConfigNetworkPatch{})
				if err == nil && *got.MdnsEnabledFor != "all" {
					return errors.New("the empty patch did not return the stored object")
				}
				return err
			},
			method: "PUT",
			path:   "v2/api/site/default/global/config/network",
			want:   `{"default_security_posture":"ALLOW","mdns_enabled_for":"none",` + unmodelled + `}`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			read := "/proxy/network/" + tc.read
			srv, seen := recordingServer(t, map[string]string{read: tc.stored}, tc.reply)
			c := recordingClient(t, srv)

			if err := tc.empty(t.Context(), c); err != nil || len(*seen) != 0 {
				t.Fatalf("empty patch: err=%v writes=%d", err, len(*seen))
			}
			if err := tc.patch(t.Context(), c); err != nil || len(*seen) != 1 {
				t.Fatalf("patch: err=%v writes=%d", err, len(*seen))
			}
			got := (*seen)[0]
			if got.Method != tc.method || got.Path != "/proxy/network/"+tc.path {
				t.Errorf("patch is %s %s", got.Method, got.Path)
			}
			wantWrite(t, got, tc.want)

			if tc.notFound == "" {
				return
			}
			srv, seen = recordingServer(t, map[string]string{read: tc.notFound}, tc.reply)
			var missing *NotFoundError
			if err := tc.patch(t.Context(), recordingClient(t, srv)); !errors.As(err, &missing) || len(*seen) != 0 {
				t.Errorf("missing object: err=%v writes=%d", err, len(*seen))
			}
		})
	}
}

// Leaving relay_state out turns the outlet on.
func TestPatchDeviceSendsExplicitZerosInsideLists(t *testing.T) {
	srv, seen := recordingServer(t, nil, `{"meta":{"rc":"ok"},"data":[{"_id":"dev1"}]}`)
	_, err := recordingClient(t, srv).PatchDevice(t.Context(), "default", "dev1", &DevicePatch{
		OutletOverrides: SetSlice([]DeviceOutletOverrides{{Index: new(int64(1)), RelayState: new(false)}}),
	})
	if err != nil {
		t.Fatal(err)
	}
	w := expectOneWrite(t, *seen, "PUT", "/proxy/network/api/s/default/rest/device/dev1")
	wantWrite(t, w, `{"outlet_overrides":[{"index":1,"relay_state":false}]}`)
}
