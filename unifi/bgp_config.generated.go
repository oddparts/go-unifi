// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package unifi

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

type BGPConfig struct {
	ID     string `json:"_id,omitempty"`
	SiteID string `json:"site_id,omitempty"`

	Hidden   bool   `json:"attr_hidden,omitempty"`
	HiddenID string `json:"attr_hidden_id,omitempty"`
	NoDelete bool   `json:"attr_no_delete,omitempty"`
	NoEdit   bool   `json:"attr_no_edit,omitempty"`

	Config                  *string `json:"frr_bgpd_config"`
	Description             *string `json:"description,omitempty"`
	DeviceMAC               *string `json:"device_mac,omitempty"`
	Enabled                 *bool   `json:"enabled"`
	Error                   *bool   `json:"error"`
	LastError               *string `json:"last_error,omitempty"`
	RedistributeToSdWAN     *bool   `json:"redistribute_to_sd_wan"`
	RedistributeToSdWANType *string `json:"redistribute_to_sd_wan_type,omitempty"`
	UploadedFileName        *string `json:"uploaded_file_name"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src BGPConfig) MarshalJSON() ([]byte, error) {
	type Alias BGPConfig
	src.Config = orZero(src.Config)
	src.Description = nonZero(src.Description)
	src.DeviceMAC = nonZero(src.DeviceMAC)
	src.Enabled = orZero(src.Enabled)
	src.Error = orZero(src.Error)
	src.LastError = nonZero(src.LastError)
	src.RedistributeToSdWAN = orZero(src.RedistributeToSdWAN)
	src.RedistributeToSdWANType = nonZero(src.RedistributeToSdWANType)
	src.UploadedFileName = orZero(src.UploadedFileName)
	return json.Marshal((*Alias)(&src))
}

func (dst *BGPConfig) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a BGPConfig")
	}
	type Alias BGPConfig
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

func (c *ApiClient) GetBGPConfig(ctx context.Context, site string) (*BGPConfig, error) {
	stored, err := bareList[BGPConfig](ctx, c, fmt.Sprintf("v2/api/site/%s/bgp/config", site))
	if err != nil {
		return nil, err
	}
	return onlyElement(stored)
}

func (c *ApiClient) DeleteBGPConfig(ctx context.Context, site string) error {
	return deleteSingleton(ctx, c, fmt.Sprintf("v2/api/site/%s/bgp/config", site))
}

func (c *ApiClient) CreateBGPConfig(ctx context.Context, site string, d *BGPConfig) (*BGPConfig, error) {
	return bareCreate(ctx, c, http.MethodPost, fmt.Sprintf("v2/api/site/%s/bgp/config", site), d, func(v *BGPConfig) string { return v.ID })
}

// BGPConfigPatch is a partial write of BGPConfig: unset fields are not sent.
type BGPConfigPatch struct {
	Config                  Opt[string] `json:"frr_bgpd_config,omitzero"`
	Description             Opt[string] `json:"description,omitzero"`
	DeviceMAC               Opt[string] `json:"device_mac,omitzero"`
	Enabled                 Opt[bool]   `json:"enabled,omitzero"`
	RedistributeToSdWAN     Opt[bool]   `json:"redistribute_to_sd_wan,omitzero"`
	RedistributeToSdWANType Opt[string] `json:"redistribute_to_sd_wan_type,omitzero"`
	UploadedFileName        Opt[string] `json:"uploaded_file_name,omitzero"`
}
