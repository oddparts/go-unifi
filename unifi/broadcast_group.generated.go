// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package unifi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type BroadcastGroup struct {
	ID     string `json:"_id,omitempty"`
	SiteID string `json:"site_id,omitempty"`

	Hidden   bool   `json:"attr_hidden,omitempty"`
	HiddenID string `json:"attr_hidden_id,omitempty"`
	NoDelete bool   `json:"attr_no_delete,omitempty"`
	NoEdit   bool   `json:"attr_no_edit,omitempty"`

	MemberTable []string `json:"member_table,omitempty"`
	Name        *string  `json:"name,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src BroadcastGroup) MarshalJSON() ([]byte, error) {
	type Alias BroadcastGroup
	src.Name = nonZero(src.Name)
	return json.Marshal((*Alias)(&src))
}

func (dst *BroadcastGroup) UnmarshalJSON(b []byte) error {
	type Alias BroadcastGroup
	aux := &struct {
		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}

	return nil
}

func (c *ApiClient) ListBroadcastGroup(ctx context.Context, site string) ([]BroadcastGroup, error) {
	return envelopeList[BroadcastGroup](ctx, c, fmt.Sprintf("api/s/%s/rest/broadcastgroup", site))
}

func (c *ApiClient) GetBroadcastGroup(ctx context.Context, site string, id string) (*BroadcastGroup, error) {
	return envelopeOne[BroadcastGroup](ctx, c, http.MethodGet, fmt.Sprintf("api/s/%s/rest/broadcastgroup/%s", site, id), nil)
}

func (c *ApiClient) DeleteBroadcastGroup(ctx context.Context, site string, id string) error {
	return deleteResource(ctx, c, fmt.Sprintf("api/s/%s/rest/broadcastgroup/%s", site, id))
}

func (c *ApiClient) CreateBroadcastGroup(ctx context.Context, site string, d *BroadcastGroup) (*BroadcastGroup, error) {
	return envelopeCreate(ctx, c, http.MethodPost, fmt.Sprintf("api/s/%s/rest/broadcastgroup", site), d, func(v *BroadcastGroup) string { return v.ID })
}

// UpdateBroadcastGroupFields writes only the named wire fields and leaves
// the rest of the stored object untouched. Use it when the caller models some
// of the object rather than all of it: an unnamed field keeps its stored
// value, where a full write would assert this struct's zero value for it.
// See maskedBody for how the named fields become the request body.
func (c *ApiClient) UpdateBroadcastGroupFields(ctx context.Context, site string, d *BroadcastGroup, fields ...string) (*BroadcastGroup, error) {
	return envelopeMasked(ctx, c, fmt.Sprintf("api/s/%s/rest/broadcastgroup/%s", site, d.ID), d, fields, func() (*BroadcastGroup, error) { return c.GetBroadcastGroup(ctx, site, d.ID) })
}

func (c *ApiClient) UpdateBroadcastGroup(ctx context.Context, site string, d *BroadcastGroup) (*BroadcastGroup, error) {
	return envelopeUpdate(ctx, c, fmt.Sprintf("api/s/%s/rest/broadcastgroup/%s", site, d.ID), d, func() (*BroadcastGroup, error) { return c.GetBroadcastGroup(ctx, site, d.ID) })
}

// BroadcastGroupPatch is a partial write of BroadcastGroup: unset fields are not sent.
type BroadcastGroupPatch struct {
	MemberTable OptSlice[string] `json:"member_table,omitzero"`
	Name        Opt[string]      `json:"name,omitzero"`
}

// PatchBroadcastGroup writes only the fields set in p; the controller keeps the rest.
// A set object or array is sent whole, and Delete() is refused.
func (c *ApiClient) PatchBroadcastGroup(ctx context.Context, site, id string, p *BroadcastGroupPatch) (*BroadcastGroup, error) {
	return mergePut(ctx, c, fmt.Sprintf("api/s/%s/rest/broadcastgroup/%s", site, id), p, func(ctx context.Context) (*BroadcastGroup, error) {
		return c.GetBroadcastGroup(ctx, site, id)
	})
}
