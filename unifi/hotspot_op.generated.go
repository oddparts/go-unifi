// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package unifi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type HotspotOp struct {
	ID     string `json:"_id,omitempty"`
	SiteID string `json:"site_id,omitempty"`

	Hidden   bool   `json:"attr_hidden,omitempty"`
	HiddenID string `json:"attr_hidden_id,omitempty"`
	NoDelete bool   `json:"attr_no_delete,omitempty"`
	NoEdit   bool   `json:"attr_no_edit,omitempty"`

	Name     *string `json:"name,omitempty"` // .{1,256}
	Note     *string `json:"note,omitempty"`
	Password *string `json:"x_password,omitempty"` // .{1,256}
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src HotspotOp) MarshalJSON() ([]byte, error) {
	type Alias HotspotOp
	src.Name = nonZero(src.Name)
	src.Note = nonZero(src.Note)
	src.Password = nonZero(src.Password)
	return json.Marshal((*Alias)(&src))
}

func (dst *HotspotOp) UnmarshalJSON(b []byte) error {
	type Alias HotspotOp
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

func (c *ApiClient) ListHotspotOp(ctx context.Context, site string) ([]HotspotOp, error) {
	return envelopeList[HotspotOp](ctx, c, fmt.Sprintf("api/s/%s/rest/hotspotop", site))
}

func (c *ApiClient) GetHotspotOp(ctx context.Context, site string, id string) (*HotspotOp, error) {
	return envelopeOne[HotspotOp](ctx, c, http.MethodGet, fmt.Sprintf("api/s/%s/rest/hotspotop/%s", site, id), nil)
}

func (c *ApiClient) DeleteHotspotOp(ctx context.Context, site string, id string) error {
	return deleteResource(ctx, c, fmt.Sprintf("api/s/%s/rest/hotspotop/%s", site, id))
}

func (c *ApiClient) CreateHotspotOp(ctx context.Context, site string, d *HotspotOp) (*HotspotOp, error) {
	return envelopeCreate(ctx, c, http.MethodPost, fmt.Sprintf("api/s/%s/rest/hotspotop", site), d, func(v *HotspotOp) string { return v.ID })
}

// UpdateHotspotOpFields writes only the named wire fields and leaves
// the rest of the stored object untouched. Use it when the caller models some
// of the object rather than all of it: an unnamed field keeps its stored
// value, where a full write would assert this struct's zero value for it.
// See maskedBody for how the named fields become the request body.
func (c *ApiClient) UpdateHotspotOpFields(ctx context.Context, site string, d *HotspotOp, fields ...string) (*HotspotOp, error) {
	return envelopeMasked(ctx, c, fmt.Sprintf("api/s/%s/rest/hotspotop/%s", site, d.ID), d, fields, func() (*HotspotOp, error) { return c.GetHotspotOp(ctx, site, d.ID) })
}

func (c *ApiClient) UpdateHotspotOp(ctx context.Context, site string, d *HotspotOp) (*HotspotOp, error) {
	return envelopeUpdate(ctx, c, fmt.Sprintf("api/s/%s/rest/hotspotop/%s", site, d.ID), d, func() (*HotspotOp, error) { return c.GetHotspotOp(ctx, site, d.ID) })
}

// HotspotOpPatch is a partial write of HotspotOp: unset fields are not sent.
type HotspotOpPatch struct {
	Name     Opt[string] `json:"name,omitzero"` // .{1,256}
	Note     Opt[string] `json:"note,omitzero"`
	Password Opt[string] `json:"x_password,omitzero"` // .{1,256}
}

// PatchHotspotOp writes only the fields set in p; the controller keeps the rest.
// A set object or array is sent whole, and Delete() is refused.
func (c *ApiClient) PatchHotspotOp(ctx context.Context, site, id string, p *HotspotOpPatch) (*HotspotOp, error) {
	return mergePut(ctx, c, fmt.Sprintf("api/s/%s/rest/hotspotop/%s", site, id), p, func(ctx context.Context) (*HotspotOp, error) {
		return c.GetHotspotOp(ctx, site, id)
	})
}
