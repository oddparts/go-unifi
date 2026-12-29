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

type Account struct {
	ID     string `json:"_id,omitempty"`
	SiteID string `json:"site_id,omitempty"`

	Hidden   bool   `json:"attr_hidden,omitempty"`
	HiddenID string `json:"attr_hidden_id,omitempty"`
	NoDelete bool   `json:"attr_no_delete,omitempty"`
	NoEdit   bool   `json:"attr_no_edit,omitempty"`

	FilterIDs        []string `json:"filter_ids,omitempty"`
	IP               *string  `json:"ip,omitempty"`   // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	Name             *string  `json:"name,omitempty"` // ^[^"' ]+$
	NetworkID        *string  `json:"networkconf_id,omitempty"`
	Password         *string  `json:"x_password,omitempty"`
	TunnelConfigType *string  `json:"tunnel_config_type,omitempty"` // vpn|802.1x|custom
	TunnelMediumType *int64   `json:"tunnel_medium_type,omitempty"` // [1-9]|1[0-5]|^$
	TunnelType       *int64   `json:"tunnel_type,omitempty"`        // [1-9]|1[0-3]|^$
	UlpUserID        *string  `json:"ulp_user_id,omitempty"`
	VLAN             *int64   `json:"vlan,omitempty"` // [2-9]|[1-9][0-9]{1,2}|[1-3][0-9]{3}|400[0-9]|^$
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src Account) MarshalJSON() ([]byte, error) {
	type Alias Account
	src.IP = nonZero(src.IP)
	src.Name = nonZero(src.Name)
	src.NetworkID = nonZero(src.NetworkID)
	src.Password = nonZero(src.Password)
	src.TunnelConfigType = nonZero(src.TunnelConfigType)
	src.UlpUserID = nonZero(src.UlpUserID)
	return json.Marshal((*Alias)(&src))
}

func (dst *Account) UnmarshalJSON(b []byte) error {
	type Alias Account
	aux := &struct {
		TunnelMediumType *types.Number `json:"tunnel_medium_type"`
		TunnelType       *types.Number `json:"tunnel_type"`
		VLAN             *types.Number `json:"vlan"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.TunnelMediumType != nil {
		if val, err := aux.TunnelMediumType.Int64(); err == nil {
			dst.TunnelMediumType = &val
		} else if string(*aux.TunnelMediumType) == "" {
			dst.TunnelMediumType = new(int64)
		}
	}
	if aux.TunnelType != nil {
		if val, err := aux.TunnelType.Int64(); err == nil {
			dst.TunnelType = &val
		} else if string(*aux.TunnelType) == "" {
			dst.TunnelType = new(int64)
		}
	}
	if aux.VLAN != nil {
		if val, err := aux.VLAN.Int64(); err == nil {
			dst.VLAN = &val
		} else if string(*aux.VLAN) == "" {
			dst.VLAN = new(int64)
		}
	}

	return nil
}

func (c *ApiClient) ListAccount(ctx context.Context, site string) ([]Account, error) {
	return envelopeList[Account](ctx, c, fmt.Sprintf("api/s/%s/rest/account", site))
}

func (c *ApiClient) GetAccount(ctx context.Context, site string, id string) (*Account, error) {
	return envelopeOne[Account](ctx, c, http.MethodGet, fmt.Sprintf("api/s/%s/rest/account/%s", site, id), nil)
}

func (c *ApiClient) DeleteAccount(ctx context.Context, site string, id string) error {
	return deleteResource(ctx, c, fmt.Sprintf("api/s/%s/rest/account/%s", site, id))
}

func (c *ApiClient) CreateAccount(ctx context.Context, site string, d *Account) (*Account, error) {
	return envelopeCreate(ctx, c, http.MethodPost, fmt.Sprintf("api/s/%s/rest/account", site), d, func(v *Account) string { return v.ID })
}

// UpdateAccountFields writes only the named wire fields and leaves
// the rest of the stored object untouched. Use it when the caller models some
// of the object rather than all of it: an unnamed field keeps its stored
// value, where a full write would assert this struct's zero value for it.
// See maskedBody for how the named fields become the request body.
func (c *ApiClient) UpdateAccountFields(ctx context.Context, site string, d *Account, fields ...string) (*Account, error) {
	return envelopeMasked(ctx, c, fmt.Sprintf("api/s/%s/rest/account/%s", site, d.ID), d, fields, func() (*Account, error) { return c.GetAccount(ctx, site, d.ID) })
}

func (c *ApiClient) UpdateAccount(ctx context.Context, site string, d *Account) (*Account, error) {
	return envelopeUpdate(ctx, c, fmt.Sprintf("api/s/%s/rest/account/%s", site, d.ID), d, func() (*Account, error) { return c.GetAccount(ctx, site, d.ID) })
}

// AccountPatch is a partial write of Account: unset fields are not sent.
type AccountPatch struct {
	FilterIDs        OptSlice[string] `json:"filter_ids,omitzero"`
	IP               Opt[string]      `json:"ip,omitzero"`   // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$|^$
	Name             Opt[string]      `json:"name,omitzero"` // ^[^"' ]+$
	NetworkID        Opt[string]      `json:"networkconf_id,omitzero"`
	Password         Opt[string]      `json:"x_password,omitzero"`
	TunnelConfigType Opt[string]      `json:"tunnel_config_type,omitzero"` // vpn|802.1x|custom
	TunnelMediumType Opt[int64]       `json:"tunnel_medium_type,omitzero"` // [1-9]|1[0-5]|^$
	TunnelType       Opt[int64]       `json:"tunnel_type,omitzero"`        // [1-9]|1[0-3]|^$
	UlpUserID        Opt[string]      `json:"ulp_user_id,omitzero"`
	VLAN             Opt[int64]       `json:"vlan,omitzero"` // [2-9]|[1-9][0-9]{1,2}|[1-3][0-9]{3}|400[0-9]|^$
}

// PatchAccount writes only the fields set in p; the controller keeps the rest.
// A set object or array is sent whole, and Delete() is refused.
func (c *ApiClient) PatchAccount(ctx context.Context, site, id string, p *AccountPatch) (*Account, error) {
	return mergePut(ctx, c, fmt.Sprintf("api/s/%s/rest/account/%s", site, id), p, func(ctx context.Context) (*Account, error) {
		return c.GetAccount(ctx, site, id)
	})
}
