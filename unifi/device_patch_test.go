package unifi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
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
		{"removing every port leaves a bare one", ports(nil, 1, 2), `{"_id":"dev1","port_overrides":[{"port_idx":1}]}`},
		{"no entries", ports(nil), ""},
		{"a value already stored", ports([]DevicePortOverridesPatch{{PortIDX: port(2), Name: Set("desk")}}), ""},
		{"removing an absent port", ports(nil, 7), ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv, seen := recordingServer(t, map[string]string{statDevice: storedPatchDevice}, `{"meta":{"rc":"ok"},"data":[]}`)
			got, err := tc.write(t.Context(), recordingClient(t, srv))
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
	srv, seen := recordingServer(t, map[string]string{statDevice: `{"meta":{"rc":"ok"},"data":[{"_id":"dev1"}]}`},
		`{"meta":{"rc":"ok"},"data":[]}`)
	c := recordingClient(t, srv)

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
	srv, seen := recordingServer(t, map[string]string{statDevice: storedPatchDevice}, `{}`)
	c := recordingClient(t, srv)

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

// The radio table merges on the controller, so the body is only
// the named radios and their set members, with no read first.
func TestPatchDeviceRadios(t *testing.T) {
	srv, seen := recordingServer(t, map[string]string{statDevice: storedPatchDevice}, `{"meta":{"rc":"ok"},"data":[]}`)
	c := recordingClient(t, srv)

	_, err := c.PatchDeviceRadios(t.Context(), "default", "dev1", []DeviceRadioTablePatch{
		{Name: Set("wifi-na"), Channel: Set("36"), MinRssiEnabled: Set(false)},
		{Name: Set("wifi-ng"), Channel: Set("6"), MinRssiEnabled: Set(true)},
	})
	if err != nil {
		t.Fatal(err)
	}
	w := expectOneWrite(t, *seen, "PUT", "/proxy/network/api/s/default/rest/device/dev1")
	wantWrite(t, w, `{"_id":"dev1","radio_table":[{"name":"wifi-na","channel":"36","min_rssi_enabled":false},{"name":"wifi-ng","channel":"6","min_rssi_enabled":true}]}`)

	// No server read is canned here, so a write that read first would fail.
	srv, seen = recordingServer(t, nil, `{"meta":{"rc":"ok"},"data":[]}`)
	_, err = recordingClient(t, srv).PatchDeviceRadios(t.Context(), "default", "dev1",
		[]DeviceRadioTablePatch{{Name: Set("wifi-na"), Channel: Set("36")}})
	// The write still lands; only the read after it fails.
	if err == nil || len(*seen) != 1 {
		t.Errorf("err=%v writes=%d", err, len(*seen))
	}
}

func TestPatchDeviceRadiosRefuses(t *testing.T) {
	srv, seen := recordingServer(t, map[string]string{statDevice: storedPatchDevice}, `{}`)
	c := recordingClient(t, srv)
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
	srv, seen := recordingServer(t, map[string]string{statDevice: storedPatchDevice}, `{"meta":{"rc":"ok"},"data":[{"_id":"dev1"}]}`)
	c := recordingClient(t, srv)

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
	w := expectOneWrite(t, *seen, "PUT", "/proxy/network/api/s/default/rest/device/dev1")
	// The id is in the path; like the other v1 patches it is not repeated.
	wantWrite(t, w, `{"name":"x"}`)
}

// The controller sends some numbers as text, and a reader sees the same port.
func TestPatchDevicePortsMatchesAQuotedIndex(t *testing.T) {
	stored := `{"meta":{"rc":"ok"},"data":[{"_id":"dev1","port_overrides":[{"port_idx":"3","name":"desk"},{"port_idx":4}]}]}`
	srv, seen := recordingServer(t, map[string]string{statDevice: stored}, `{"meta":{"rc":"ok"},"data":[]}`)
	c := recordingClient(t, srv)
	if _, err := c.PatchDevicePorts(t.Context(), "default", "dev1", []DevicePortOverridesPatch{{PortIDX: Set(int64(3)), Name: Set("desk")}}, nil); err != nil {
		t.Fatal(err)
	}
	if len(*seen) != 0 {
		t.Fatalf("writes = %d for a patch that changes nothing", len(*seen))
	}
	if _, err := c.PatchDevicePorts(t.Context(), "default", "dev1", []DevicePortOverridesPatch{{PortIDX: Set(int64(3)), PoeMode: Set("off")}}, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := c.PatchDevicePorts(t.Context(), "default", "dev1", nil, []int64{3}); err != nil {
		t.Fatal(err)
	}
	if len(*seen) != 2 {
		t.Fatalf("writes = %d, want 2", len(*seen))
	}
	wantWrite(t, (*seen)[0], `{"_id":"dev1","port_overrides":[{"port_idx":3,"name":"desk","poe_mode":"off"},{"port_idx":4}]}`)
	wantWrite(t, (*seen)[1], `{"_id":"dev1","port_overrides":[{"port_idx":4}]}`)
}

func TestPatchDevicePortsRefusesAPortHeldOrNamedTwice(t *testing.T) {
	stored := `{"meta":{"rc":"ok"},"data":[{"_id":"dev1","port_overrides":[{"port_idx":1},{"port_idx":3,"name":"a"},{"port_idx":"3","name":"b"}]}]}`
	srv, seen := recordingServer(t, map[string]string{statDevice: stored}, `{"meta":{"rc":"ok"},"data":[]}`)
	c := recordingClient(t, srv)
	port := func(idx int64) DevicePortOverridesPatch {
		return DevicePortOverridesPatch{PortIDX: Set(idx), Name: Set("x")}
	}
	for name, entries := range map[string][]DevicePortOverridesPatch{"stored": {port(3)}, "declared": {port(1), port(1)}} {
		if _, err := c.PatchDevicePorts(t.Context(), "default", "dev1", entries, nil); err == nil || !strings.Contains(err.Error(), "twice") {
			t.Errorf("%s: err = %v", name, err)
		}
	}
	if len(*seen) != 0 {
		t.Fatalf("writes = %d, want none", len(*seen))
	}
	// Removing the port is the way out.
	if _, err := c.PatchDevicePorts(t.Context(), "default", "dev1", nil, []int64{3}); err != nil || len(*seen) != 1 {
		t.Fatalf("remove: err = %v after %d writes", err, len(*seen))
	}
	wantWrite(t, (*seen)[0], `{"_id":"dev1","port_overrides":[{"port_idx":1}]}`)
}

// Network 11 answers ok to an empty list and keeps what it has.
func TestPatchDevicePortsRemovesTheLastOverride(t *testing.T) {
	overrides := `[{"port_idx":4,"name":"desk","poe_mode":"off"}]`
	writes := 0
	srv := scripted(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPut {
			writes++
			var body struct {
				Overrides json.RawMessage `json:"port_overrides"`
			}
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			if string(body.Overrides) != "[]" {
				overrides = string(body.Overrides)
			}
		}
		fmt.Fprintf(w, `{"meta":{"rc":"ok"},"data":[{"_id":"dev1","port_overrides":%s}]}`, overrides)
	})
	c := recordingClient(t, srv)
	for range 2 { // the second time there is nothing left to do
		got, err := c.PatchDevicePorts(t.Context(), "default", "dev1", nil, []int64{4})
		if err != nil {
			t.Fatal(err)
		}
		if len(got.PortOverrides) != 1 || got.PortOverrides[0].Name != nil || got.PortOverrides[0].PoeMode != nil {
			t.Errorf("the settings stayed: %s", overrides)
		}
	}
	if writes != 1 {
		t.Errorf("writes = %d, want 1", writes)
	}
}
