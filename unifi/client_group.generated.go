// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package unifi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"oddparts.dev/go-unifi/unifi/types"
)

type ClientGroup struct {
	ID     string `json:"_id,omitempty"`
	SiteID string `json:"site_id,omitempty"`

	Hidden   bool   `json:"attr_hidden,omitempty"`
	HiddenID string `json:"attr_hidden_id,omitempty"`
	NoDelete bool   `json:"attr_no_delete,omitempty"`
	NoEdit   bool   `json:"attr_no_edit,omitempty"`

	Name           *string `json:"name,omitempty"`              // .{1,128}
	QOSRateMaxDown *int64  `json:"qos_rate_max_down,omitempty"` // -1|[2-9]|[1-9][0-9]{1,4}|100000
	QOSRateMaxUp   *int64  `json:"qos_rate_max_up,omitempty"`   // -1|[2-9]|[1-9][0-9]{1,4}|100000
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src ClientGroup) MarshalJSON() ([]byte, error) {
	type Alias ClientGroup
	src.Name = nonZero(src.Name)
	return json.Marshal((*Alias)(&src))
}

func (dst *ClientGroup) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a ClientGroup")
	}
	type Alias ClientGroup
	aux := &struct {
		QOSRateMaxDown *types.Number `json:"qos_rate_max_down"`
		QOSRateMaxUp   *types.Number `json:"qos_rate_max_up"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.QOSRateMaxDown != nil {
		if val, err := aux.QOSRateMaxDown.Int64(); err == nil {
			dst.QOSRateMaxDown = &val
		} else if string(*aux.QOSRateMaxDown) == "" {
			dst.QOSRateMaxDown = new(int64)
		}
	}
	if aux.QOSRateMaxUp != nil {
		if val, err := aux.QOSRateMaxUp.Int64(); err == nil {
			dst.QOSRateMaxUp = &val
		} else if string(*aux.QOSRateMaxUp) == "" {
			dst.QOSRateMaxUp = new(int64)
		}
	}

	return nil
}

func (c *ApiClient) ListClientGroup(ctx context.Context, site string) ([]ClientGroup, error) {
	return envelopeList[ClientGroup](ctx, c, fmt.Sprintf("api/s/%s/rest/usergroup", site))
}

func (c *ApiClient) GetClientGroup(ctx context.Context, site string, id string) (*ClientGroup, error) {
	return envelopeOne[ClientGroup](ctx, c, http.MethodGet, fmt.Sprintf("api/s/%s/rest/usergroup/%s", site, id), nil)
}

func (c *ApiClient) DeleteClientGroup(ctx context.Context, site string, id string) error {
	return deleteResource(ctx, c, fmt.Sprintf("api/s/%s/rest/usergroup/%s", site, id))
}

func (c *ApiClient) CreateClientGroup(ctx context.Context, site string, d *ClientGroup) (*ClientGroup, error) {
	return envelopeCreate(ctx, c, http.MethodPost, fmt.Sprintf("api/s/%s/rest/usergroup", site), d, func(v *ClientGroup) string { return v.ID })
}

// ClientGroupPatch is a partial write of ClientGroup: unset fields are not sent.
type ClientGroupPatch struct {
	Name           Opt[string] `json:"name,omitzero"`              // .{1,128}
	QOSRateMaxDown Opt[int64]  `json:"qos_rate_max_down,omitzero"` // -1|[2-9]|[1-9][0-9]{1,4}|100000
	QOSRateMaxUp   Opt[int64]  `json:"qos_rate_max_up,omitzero"`   // -1|[2-9]|[1-9][0-9]{1,4}|100000
}

// PatchClientGroup writes only the fields set in p; the controller keeps the rest.
// A set object or array is sent whole, and Delete() is refused.
func (c *ApiClient) PatchClientGroup(ctx context.Context, site, id string, p *ClientGroupPatch) (*ClientGroup, error) {
	return mergePut(ctx, c, fmt.Sprintf("api/s/%s/rest/usergroup/%s", site, id), p, func(ctx context.Context) (*ClientGroup, error) {
		return c.GetClientGroup(ctx, site, id)
	})
}
