package unifi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strconv"
)

const (
	portOverridesMember = "port_overrides"
	portOverridesKey    = "port_idx" // identifies an entry
)

// PatchDevicePorts merges entries into the overrides by port_idx, adding new ones,
// and drops remove. Other ports go back as stored; no change means no write.
//
// The controller replaces the array and each entry in it, so an entry sent with
// some of its members, or an array with some of its ports, would lose the rest.
func (c *ApiClient) PatchDevicePorts(ctx context.Context, site, id string, entries []DevicePortOverridesPatch, remove []int64) (*Device, error) {
	declared := make([]any, len(entries))
	for i := range entries {
		declared[i] = entries[i]
	}
	removed := make([]string, len(remove))
	for i, port := range remove {
		removed[i] = strconv.FormatInt(port, 10)
	}

	var respBody struct {
		Meta meta              `json:"meta"`
		Data []json.RawMessage `json:"data"`
	}
	if err := c.do(ctx, http.MethodGet, fmt.Sprintf("api/s/%s/stat/device", site), nil, &respBody); err != nil {
		return nil, err
	}

	for _, raw := range respBody.Data {
		var device map[string]json.RawMessage
		if err := json.Unmarshal(raw, &device); err != nil {
			return nil, fmt.Errorf("unable to read a stored device: %w", err)
		}
		if string(device["_id"]) != strconv.Quote(id) {
			continue
		}
		var stored []json.RawMessage
		if v, ok := device[portOverridesMember]; ok {
			if err := json.Unmarshal(v, &stored); err != nil {
				return nil, fmt.Errorf("unable to read the stored port overrides: %w", err)
			}
		}
		merged, err := overlayKeyed(stored, portOverridesKey, declared, removed)
		if err != nil {
			return nil, err
		}
		same, err := sameEntries(stored, merged)
		if err != nil {
			return nil, err
		}
		if same {
			return decodeDocument[Device](raw)
		}
		if err := c.do(ctx, http.MethodPut, fmt.Sprintf("api/s/%s/rest/device/%s", site, id),
			map[string]any{"_id": id, portOverridesMember: merged}, &respBody); err != nil {
			return nil, err
		}
		return c.GetDevice(ctx, site, id)
	}

	return nil, &NotFoundError{Type: "Device", Attr: "_id", Value: id}
}

// sameEntries compares two arrays as JSON values, ignoring member order.
func sameEntries(a, b []json.RawMessage) (bool, error) {
	if len(a) != len(b) {
		return false, nil
	}
	decode := func(raw json.RawMessage) (v any, err error) {
		d := json.NewDecoder(bytes.NewReader(raw))
		d.UseNumber()
		err = d.Decode(&v)
		return v, err
	}
	for i := range a {
		x, err := decode(a[i])
		if err != nil {
			return false, err
		}
		y, err := decode(b[i])
		if err != nil {
			return false, err
		}
		if !reflect.DeepEqual(x, y) {
			return false, nil
		}
	}
	return true, nil
}
