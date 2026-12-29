// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package unifi

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"oddparts.dev/go-unifi/unifi/types"
)

type SpatialRecord struct {
	ID     string `json:"_id,omitempty"`
	SiteID string `json:"site_id,omitempty"`

	Hidden   bool   `json:"attr_hidden,omitempty"`
	HiddenID string `json:"attr_hidden_id,omitempty"`
	NoDelete bool   `json:"attr_no_delete,omitempty"`
	NoEdit   bool   `json:"attr_no_edit,omitempty"`

	Devices []SpatialRecordDevices `json:"devices,omitempty"`
	Name    *string                `json:"name"` // .{1,128}
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src SpatialRecord) MarshalJSON() ([]byte, error) {
	type Alias SpatialRecord
	src.Name = orZero(src.Name)
	return json.Marshal((*Alias)(&src))
}

func (dst *SpatialRecord) UnmarshalJSON(b []byte) error {
	type Alias SpatialRecord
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

type SpatialRecordDevices struct {
	MAC      *string                `json:"mac"` // ^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$
	Position *SpatialRecordPosition `json:"position,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src SpatialRecordDevices) MarshalJSON() ([]byte, error) {
	type Alias SpatialRecordDevices
	src.MAC = orZero(src.MAC)
	return json.Marshal((*Alias)(&src))
}

func (dst *SpatialRecordDevices) UnmarshalJSON(b []byte) error {
	type Alias SpatialRecordDevices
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

type SpatialRecordPosition struct {
	X *float64 `json:"x"` // (^([-]?[\d]+)$)|(^([-]?[\d]+[.]?[\d]+)$)
	Y *float64 `json:"y"` // (^([-]?[\d]+)$)|(^([-]?[\d]+[.]?[\d]+)$)
	Z *float64 `json:"z"` // (^([-]?[\d]+)$)|(^([-]?[\d]+[.]?[\d]+)$)
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src SpatialRecordPosition) MarshalJSON() ([]byte, error) {
	type Alias SpatialRecordPosition
	src.X = orZero(src.X)
	src.Y = orZero(src.Y)
	src.Z = orZero(src.Z)
	return json.Marshal((*Alias)(&src))
}

func (dst *SpatialRecordPosition) UnmarshalJSON(b []byte) error {
	type Alias SpatialRecordPosition
	aux := &struct {
		X *types.Number `json:"x"`
		Y *types.Number `json:"y"`
		Z *types.Number `json:"z"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.X != nil {
		if val, err := aux.X.Float64(); err == nil {
			dst.X = &val
		} else if string(*aux.X) == "" {
			dst.X = new(float64)
		}
	}
	if aux.Y != nil {
		if val, err := aux.Y.Float64(); err == nil {
			dst.Y = &val
		} else if string(*aux.Y) == "" {
			dst.Y = new(float64)
		}
	}
	if aux.Z != nil {
		if val, err := aux.Z.Float64(); err == nil {
			dst.Z = &val
		} else if string(*aux.Z) == "" {
			dst.Z = new(float64)
		}
	}

	return nil
}

func (c *ApiClient) ListSpatialRecord(ctx context.Context, site string) ([]SpatialRecord, error) {
	return envelopeList[SpatialRecord](ctx, c, fmt.Sprintf("api/s/%s/rest/spatialrecord", site))
}

func (c *ApiClient) GetSpatialRecord(ctx context.Context, site string, id string) (*SpatialRecord, error) {
	return envelopeOne[SpatialRecord](ctx, c, http.MethodGet, fmt.Sprintf("api/s/%s/rest/spatialrecord/%s", site, id), nil)
}

func (c *ApiClient) DeleteSpatialRecord(ctx context.Context, site string, id string) error {
	return deleteResource(ctx, c, fmt.Sprintf("api/s/%s/rest/spatialrecord/%s", site, id))
}

func (c *ApiClient) CreateSpatialRecord(ctx context.Context, site string, d *SpatialRecord) (*SpatialRecord, error) {
	return envelopeCreate(ctx, c, http.MethodPost, fmt.Sprintf("api/s/%s/rest/spatialrecord", site), d, func(v *SpatialRecord) string { return v.ID })
}

// UpdateSpatialRecordFields writes only the named wire fields and leaves
// the rest of the stored object untouched. Use it when the caller models some
// of the object rather than all of it: an unnamed field keeps its stored
// value, where a full write would assert this struct's zero value for it.
// See maskedBody for how the named fields become the request body.
func (c *ApiClient) UpdateSpatialRecordFields(ctx context.Context, site string, d *SpatialRecord, fields ...string) (*SpatialRecord, error) {
	return envelopeMasked(ctx, c, fmt.Sprintf("api/s/%s/rest/spatialrecord/%s", site, d.ID), d, fields, func() (*SpatialRecord, error) { return c.GetSpatialRecord(ctx, site, d.ID) })
}

func (c *ApiClient) UpdateSpatialRecord(ctx context.Context, site string, d *SpatialRecord) (*SpatialRecord, error) {
	return envelopeUpdate(ctx, c, fmt.Sprintf("api/s/%s/rest/spatialrecord/%s", site, d.ID), d, func() (*SpatialRecord, error) { return c.GetSpatialRecord(ctx, site, d.ID) })
}

// SpatialRecordPatch is a partial write of SpatialRecord: unset fields are not sent.
type SpatialRecordPatch struct {
	Devices OptSlice[SpatialRecordDevices] `json:"devices,omitzero"`
	Name    Opt[string]                    `json:"name,omitzero"` // .{1,128}
}

// PatchSpatialRecord writes only the fields set in p; the controller keeps the rest.
// A set object or array is sent whole, and Delete() is refused.
func (c *ApiClient) PatchSpatialRecord(ctx context.Context, site, id string, p *SpatialRecordPatch) (*SpatialRecord, error) {
	return mergePut(ctx, c, fmt.Sprintf("api/s/%s/rest/spatialrecord/%s", site, id), p, func(ctx context.Context) (*SpatialRecord, error) {
		return c.GetSpatialRecord(ctx, site, id)
	})
}
