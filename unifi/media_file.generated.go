// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package unifi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type MediaFile struct {
	ID     string `json:"_id,omitempty"`
	SiteID string `json:"site_id,omitempty"`

	Hidden   bool   `json:"attr_hidden,omitempty"`
	HiddenID string `json:"attr_hidden_id,omitempty"`
	NoDelete bool   `json:"attr_no_delete,omitempty"`
	NoEdit   bool   `json:"attr_no_edit,omitempty"`

	Name *string `json:"name,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src MediaFile) MarshalJSON() ([]byte, error) {
	type Alias MediaFile
	src.Name = nonZero(src.Name)
	return json.Marshal((*Alias)(&src))
}

func (dst *MediaFile) UnmarshalJSON(b []byte) error {
	type Alias MediaFile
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

func (c *ApiClient) ListMediaFile(ctx context.Context, site string) ([]MediaFile, error) {
	return envelopeList[MediaFile](ctx, c, fmt.Sprintf("api/s/%s/rest/mediafile", site))
}

func (c *ApiClient) GetMediaFile(ctx context.Context, site string, id string) (*MediaFile, error) {
	return envelopeOne[MediaFile](ctx, c, http.MethodGet, fmt.Sprintf("api/s/%s/rest/mediafile/%s", site, id), nil)
}

func (c *ApiClient) DeleteMediaFile(ctx context.Context, site string, id string) error {
	return deleteResource(ctx, c, fmt.Sprintf("api/s/%s/rest/mediafile/%s", site, id))
}

func (c *ApiClient) CreateMediaFile(ctx context.Context, site string, d *MediaFile) (*MediaFile, error) {
	return envelopeCreate(ctx, c, http.MethodPost, fmt.Sprintf("api/s/%s/rest/mediafile", site), d, func(v *MediaFile) string { return v.ID })
}

// UpdateMediaFileFields writes only the named wire fields and leaves
// the rest of the stored object untouched. Use it when the caller models some
// of the object rather than all of it: an unnamed field keeps its stored
// value, where a full write would assert this struct's zero value for it.
// See maskedBody for how the named fields become the request body.
func (c *ApiClient) UpdateMediaFileFields(ctx context.Context, site string, d *MediaFile, fields ...string) (*MediaFile, error) {
	return envelopeMasked(ctx, c, fmt.Sprintf("api/s/%s/rest/mediafile/%s", site, d.ID), d, fields, func() (*MediaFile, error) { return c.GetMediaFile(ctx, site, d.ID) })
}

func (c *ApiClient) UpdateMediaFile(ctx context.Context, site string, d *MediaFile) (*MediaFile, error) {
	return envelopeUpdate(ctx, c, fmt.Sprintf("api/s/%s/rest/mediafile/%s", site, d.ID), d, func() (*MediaFile, error) { return c.GetMediaFile(ctx, site, d.ID) })
}

// MediaFilePatch is a partial write of MediaFile: unset fields are not sent.
type MediaFilePatch struct {
	Name Opt[string] `json:"name,omitzero"`
}

// PatchMediaFile writes only the fields set in p; the controller keeps the rest.
// A set object or array is sent whole, and Delete() is refused.
func (c *ApiClient) PatchMediaFile(ctx context.Context, site, id string, p *MediaFilePatch) (*MediaFile, error) {
	return mergePut(ctx, c, fmt.Sprintf("api/s/%s/rest/mediafile/%s", site, id), p, func(ctx context.Context) (*MediaFile, error) {
		return c.GetMediaFile(ctx, site, id)
	})
}
