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
// Removing the last override leaves its port_idx alone, which sets nothing:
// Network 11 ignores an empty array.
//
// The controller replaces the array and each entry in it, so an entry sent with
// some of its members, or an array with some of its ports, would lose the rest.
func (c *ApiClient) PatchDevicePorts(ctx context.Context, site, id string, entries []DevicePortOverridesPatch, remove []int64) (*Device, error) {
	declared := make([]any, len(entries))
	for i := range entries {
		declared[i] = entries[i]
	}

	var unchanged json.RawMessage
	err := c.writeFresh(ctx, http.MethodPut, fmt.Sprintf("api/s/%s/rest/device/%s", site, id), func() (any, error) {
		raw, stored, err := c.storedPortOverrides(ctx, site, id)
		if err != nil {
			return nil, err
		}
		merged, err := overlayKeyed(stored, portOverridesKey, declared, remove)
		if err != nil {
			return nil, err
		}
		if len(merged) == 0 && len(stored) > 0 {
			var last DevicePortOverrides
			if err := json.Unmarshal(stored[0], &last); err != nil {
				return nil, fmt.Errorf("unable to read a stored port override: %w", err)
			}
			merged = append(merged, fmt.Appendf(nil, `{"port_idx":%d}`, value(last.PortIDX)))
		}
		same, err := sameEntries(stored, merged)
		if err != nil {
			return nil, err
		}
		if same {
			unchanged = raw
			return nil, nil
		}
		return map[string]any{"_id": id, portOverridesMember: merged}, nil
	}, nil)
	if err != nil {
		return nil, err
	}
	if unchanged != nil {
		return decodeDocument[Device](unchanged)
	}
	device, err := c.GetDevice(ctx, site, id)
	return device, afterWrite(err)
}

// storedPortOverrides reads one device as stored, and its overrides.
func (c *ApiClient) storedPortOverrides(ctx context.Context, site, id string) (json.RawMessage, []json.RawMessage, error) {
	devices, err := notNull(envelopeList[json.RawMessage](ctx, c, fmt.Sprintf("api/s/%s/stat/device", site)))
	if err != nil {
		return nil, nil, err
	}
	unnamed := false
	for _, raw := range devices {
		var device map[string]json.RawMessage
		if err := json.Unmarshal(raw, &device); err != nil {
			return nil, nil, fmt.Errorf("unable to read a stored device: %w", err)
		}
		if string(device["_id"]) != strconv.Quote(id) {
			unnamed = unnamed || len(bytes.Trim(device["_id"], `nul"`)) == 0
			continue
		}
		var stored []json.RawMessage
		if v, ok := device[portOverridesMember]; ok {
			if err := json.Unmarshal(v, &stored); err != nil {
				return nil, nil, fmt.Errorf("unable to read the stored port overrides: %w", err)
			}
		}
		return raw, stored, nil
	}
	return nil, nil, notListed(&NotFoundError{Type: "Device", Attr: "_id", Value: id}, unnamed)
}

// sameEntries compares two arrays of overrides as JSON values, ignoring member
// order and whether port_idx is text.
func sameEntries(a, b []json.RawMessage) (bool, error) {
	if len(a) != len(b) {
		return false, nil
	}
	decode := func(raw json.RawMessage) (v any, err error) {
		d := json.NewDecoder(bytes.NewReader(raw))
		d.UseNumber()
		err = d.Decode(&v)
		if entry, ok := v.(map[string]any); ok {
			if text, ok := entry[portOverridesKey].(string); ok {
				entry[portOverridesKey] = json.Number(text)
			}
		}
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
