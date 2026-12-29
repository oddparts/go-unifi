package unifi

import (
	"context"
	"errors"
	"strings"
	"testing"
)

const statDevice = "/proxy/network/api/s/default/stat/device"

const storedPatchDevice = `{"meta":{"rc":"ok"},"data":[{"_id":"other"},{"_id":"dev1","name":"switch",` +
	`"port_overrides":[` +
	`{"port_idx":1,"name":"uplink","eee_enabled":false,"unmodelled":9007199254740993,"qos_profile":{"qos_profile_mode":"custom","qos_policies":[]}},` +
	`{"unmodelled":{"b":1,"a":2},"port_idx":2,"name":"desk"}]}]}`

const (
	port1 = `{"port_idx":1,"name":"uplink","eee_enabled":false,"unmodelled":9007199254740993,"qos_profile":{"qos_profile_mode":"custom","qos_policies":[]}}`
	port2 = `{"unmodelled":{"b":1,"a":2},"port_idx":2,"name":"desk"}`
)

func TestPatchDevicePorts(t *testing.T) {
	ports := func(entries []DevicePortOverridesPatch, remove ...int64) func(context.Context, *ApiClient) (*Device, error) {
		return func(ctx context.Context, c *ApiClient) (*Device, error) {
			return c.PatchDevicePorts(ctx, "default", "dev1", entries, remove)
		}
	}
	port := func(idx int64) Opt[int64] { return Set(idx) }

	for _, tc := range []struct {
		name  string
		write func(context.Context, *ApiClient) (*Device, error)
		// want is the exact body, so entries nobody named are compared byte for byte.
		want string // "" writes nothing
	}{
		{
			"a patched port merges, the other is untouched",
			ports([]DevicePortOverridesPatch{{PortIDX: port(1), Name: Set("trunk")}}),
			`{"_id":"dev1","port_overrides":[{"eee_enabled":false,"name":"trunk","port_idx":1,"qos_profile":{"qos_profile_mode":"custom","qos_policies":[]},"unmodelled":9007199254740993},` + port2 + `]}`,
		},
		{
			"a nested object merges and Delete drops a member",
			ports([]DevicePortOverridesPatch{{PortIDX: port(1), Name: Delete[string](), QOSProfile: Set(DeviceQOSProfilePatch{QOSProfileMode: Set("unifi_play")})}}),
			`{"_id":"dev1","port_overrides":[{"eee_enabled":false,"port_idx":1,"qos_profile":{"qos_policies":[],"qos_profile_mode":"unifi_play"},"unmodelled":9007199254740993},` + port2 + `]}`,
		},
		{
			"a port with no override is added",
			ports([]DevicePortOverridesPatch{{PortIDX: port(5), PoeMode: Set("off")}}),
			`{"_id":"dev1","port_overrides":[` + port1 + `,` + port2 + `,{"poe_mode":"off","port_idx":5}]}`,
		},
		{
			"remove",
			ports(nil, 1, 7),
			`{"_id":"dev1","port_overrides":[` + port2 + `]}`,
		},
		{"removing every port writes an empty list", ports(nil, 1, 2), `{"_id":"dev1","port_overrides":[]}`},
		{"no entries", ports(nil), ""},
		{"a value already stored", ports([]DevicePortOverridesPatch{{PortIDX: port(2), Name: Set("desk")}}), ""},
		{"removing an absent port", ports(nil, 7), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv, seen := maskedUpdateServer(t, map[string]string{statDevice: storedPatchDevice}, `{"meta":{"rc":"ok"},"data":[]}`)
			got, err := tc.write(t.Context(), maskedUpdateClient(t, srv))
			if err != nil || got == nil || got.ID != "dev1" {
				t.Fatalf("got %+v, err %v", got, err)
			}
			if tc.want == "" {
				if len(*seen) != 0 {
					t.Fatalf("wrote %s", (*seen)[0].Body)
				}
				return
			}
			if len(*seen) != 1 {
				t.Fatalf("writes = %d", len(*seen))
			}
			w := (*seen)[0]
			if w.Method != "PUT" || w.Path != "/proxy/network/api/s/default/rest/device/dev1" {
				t.Errorf("write is %s %s", w.Method, w.Path)
			}
			if string(w.Body) != tc.want {
				t.Errorf("wrote %s\nwant  %s", w.Body, tc.want)
			}
		})
	}
}

func TestPatchDevicePortsOnADeviceWithNoOverrides(t *testing.T) {
	srv, seen := maskedUpdateServer(t, map[string]string{statDevice: `{"meta":{"rc":"ok"},"data":[{"_id":"dev1"}]}`},
		`{"meta":{"rc":"ok"},"data":[]}`)
	c := maskedUpdateClient(t, srv)

	if _, err := c.PatchDevicePorts(t.Context(), "default", "dev1", nil, []int64{1}); err != nil || len(*seen) != 0 {
		t.Fatalf("remove: err=%v writes=%d", err, len(*seen))
	}
	_, err := c.PatchDevicePorts(t.Context(), "default", "dev1", []DevicePortOverridesPatch{{PortIDX: Set(int64(3)), Name: Set("x")}}, nil)
	if err != nil || len(*seen) != 1 {
		t.Fatalf("add: err=%v writes=%d", err, len(*seen))
	}
	wantWrite(t, (*seen)[0], `{"_id":"dev1","port_overrides":[{"port_idx":3,"name":"x"}]}`)
}

func TestPatchDevicePortsRefuse(t *testing.T) {
	srv, seen := maskedUpdateServer(t, map[string]string{statDevice: storedPatchDevice}, `{}`)
	c := maskedUpdateClient(t, srv)

	var missing *NotFoundError
	if _, err := c.PatchDevicePorts(t.Context(), "default", "gone", nil, nil); !errors.As(err, &missing) {
		t.Errorf("missing device: %v", err)
	}
	if _, err := c.PatchDevicePorts(t.Context(), "default", "dev1", []DevicePortOverridesPatch{{Name: Set("x")}}, nil); err == nil || !strings.Contains(err.Error(), "port_idx") {
		t.Errorf("entry with no port: %v", err)
	}
	if len(*seen) != 0 {
		t.Errorf("writes = %d, want none", len(*seen))
	}
}

// The radio table merges on the controller, so the body is the masked
// write's: the named radios and their set members, with no read first.
func TestPatchDeviceRadios(t *testing.T) {
	srv, seen := maskedUpdateServer(t, map[string]string{statDevice: storedPatchDevice}, `{"meta":{"rc":"ok"},"data":[]}`)
	c := maskedUpdateClient(t, srv)

	_, err := c.PatchDeviceRadios(t.Context(), "default", "dev1", []DeviceRadioTablePatch{
		{Name: Set("wifi-na"), Channel: Set("36"), MinRssiEnabled: Set(false)},
		{Name: Set("wifi-ng"), Channel: Set("6"), MinRssiEnabled: Set(true)},
	})
	if err != nil {
		t.Fatal(err)
	}
	_, err = c.UpdateDeviceRadioTable(t.Context(), "default", &Device{ID: "dev1"}, []DeviceRadioTable{
		{Name: new("wifi-na"), Channel: new("36")},
		{Name: new("wifi-ng"), Channel: new("6"), MinRssiEnabled: new(true)},
	}, "channel", "min_rssi_enabled")
	if err != nil || len(*seen) != 2 {
		t.Fatalf("err=%v writes=%d", err, len(*seen))
	}
	patched, masked := (*seen)[0], (*seen)[1]
	if patched.Method != masked.Method || patched.Path != masked.Path {
		t.Errorf("patch is %s %s, the masked update is %s %s", patched.Method, patched.Path, masked.Method, masked.Path)
	}
	wantWrite(t, patched, string(masked.Body))

	// No server read is canned here, so a write that read first would fail.
	srv, seen = maskedUpdateServer(t, nil, `{"meta":{"rc":"ok"},"data":[]}`)
	_, err = maskedUpdateClient(t, srv).PatchDeviceRadios(t.Context(), "default", "dev1",
		[]DeviceRadioTablePatch{{Name: Set("wifi-na"), Channel: Set("36")}})
	// The write still lands; only the read after it fails.
	if err == nil || len(*seen) != 1 {
		t.Errorf("err=%v writes=%d", err, len(*seen))
	}
}

func TestPatchDeviceRadiosRefuses(t *testing.T) {
	srv, seen := maskedUpdateServer(t, map[string]string{statDevice: storedPatchDevice}, `{}`)
	c := maskedUpdateClient(t, srv)
	radio := DeviceRadioTablePatch{Name: Set("wifi-na"), Channel: Set("36")}

	for name, entries := range map[string][]DeviceRadioTablePatch{
		"unset name":     {radio, {Channel: Set("1")}},
		"empty name":     {{Name: Set("")}},
		"null name":      {{Name: Null[string]()}},
		"deleted name":   {{Name: Delete[string]()}},
		"Delete":         {{Name: Set("wifi-na"), Channel: Delete[string]()}},
		"declared twice": {radio, radio},
	} {
		if _, err := c.PatchDeviceRadios(t.Context(), "default", "dev1", entries); err == nil {
			t.Errorf("%s was accepted", name)
		}
	}
	if len(*seen) != 0 {
		t.Errorf("writes = %d, want none", len(*seen))
	}
	if got, err := c.PatchDeviceRadios(t.Context(), "default", "dev1", nil); err != nil || got.ID != "dev1" || len(*seen) != 0 {
		t.Errorf("no entries: %+v err=%v writes=%d", got, err, len(*seen))
	}
}

func TestPatchDevice(t *testing.T) {
	srv, seen := maskedUpdateServer(t, map[string]string{statDevice: storedPatchDevice}, `{"meta":{"rc":"ok"},"data":[{"_id":"dev1"}]}`)
	c := maskedUpdateClient(t, srv)

	if got, err := c.PatchDevice(t.Context(), "default", "dev1", &DevicePatch{}); err != nil || *got.Name != "switch" || len(*seen) != 0 {
		t.Fatalf("empty patch: %+v err=%v writes=%d", got, err, len(*seen))
	}
	var missing *NotFoundError
	if _, err := c.PatchDevice(t.Context(), "default", "gone", &DevicePatch{}); !errors.As(err, &missing) {
		t.Errorf("missing device: %v", err)
	}
	if _, err := c.PatchDevice(t.Context(), "default", "dev1", &DevicePatch{Name: Delete[string]()}); err == nil || len(*seen) != 0 {
		t.Errorf("Delete: err=%v writes=%d", err, len(*seen))
	}

	if _, err := c.PatchDevice(t.Context(), "default", "dev1", &DevicePatch{Name: Set("x")}); err != nil {
		t.Fatal(err)
	}
	if _, err := c.UpdateDeviceFields(t.Context(), "default", &Device{ID: "dev1", Name: new("x")}, "name"); err != nil {
		t.Fatal(err)
	}
	if len(*seen) != 2 {
		t.Fatalf("writes = %d, want 2", len(*seen))
	}
	patched, masked := (*seen)[0], (*seen)[1]
	if patched.Method != masked.Method || patched.Path != masked.Path {
		t.Errorf("patch is %s %s, the masked update is %s %s", patched.Method, patched.Path, masked.Method, masked.Path)
	}
	// The id is in the path; like the other v1 patches it is not repeated.
	wantWrite(t, patched, `{"name":"x"}`)
}
