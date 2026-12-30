package unifi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"oddparts.dev/go-unifi/unifi/types"
)

const radioTableMember = "radio_table"

// PatchDeviceRadios writes the set members of the named radios; the controller
// keeps the rest. Delete() is refused, and no entries only reads the device.
//
// Unlike port_overrides, radio_table merges by radio and by member (measured on
// 10.6.101), and a radio the device does not have is refused.
func (c *ApiClient) PatchDeviceRadios(ctx context.Context, site, id string, entries []DeviceRadioTablePatch) (*Device, error) {
	declared := make([]json.RawMessage, len(entries))
	seen := map[string]bool{}
	for i := range entries {
		name, ok := entries[i].Name.Get()
		if !ok || name == "" {
			return nil, fmt.Errorf("radio %d carries no name to address it by", i)
		}
		if seen[name] {
			return nil, fmt.Errorf("radio %s is declared twice", name)
		}
		seen[name] = true
		body, err := encodePatch(entries[i])
		if err != nil {
			return nil, err
		}
		if types.HasDelete(body) {
			return nil, errDeleteOnMerge
		}
		declared[i] = body
	}
	if len(entries) == 0 {
		return c.GetDevice(ctx, site, id)
	}

	var respBody struct {
		Meta meta              `json:"meta"`
		Data []json.RawMessage `json:"data"`
	}
	if err := c.do(ctx, http.MethodPut, fmt.Sprintf("api/s/%s/rest/device/%s", site, id),
		map[string]any{"_id": id, radioTableMember: declared}, &respBody); err != nil {
		return nil, err
	}
	device, err := c.GetDevice(ctx, site, id)
	return device, afterWrite(err)
}
