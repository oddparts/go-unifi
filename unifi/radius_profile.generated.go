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

type RADIUSProfile struct {
	ID     string `json:"_id,omitempty"`
	SiteID string `json:"site_id,omitempty"`

	Hidden   bool   `json:"attr_hidden,omitempty"`
	HiddenID string `json:"attr_hidden_id,omitempty"`
	NoDelete bool   `json:"attr_no_delete,omitempty"`
	NoEdit   bool   `json:"attr_no_edit,omitempty"`

	AccountingEnabled        *bool                      `json:"accounting_enabled"`
	AcctServers              []RADIUSProfileAcctServers `json:"acct_servers,omitempty"`
	AuthServers              []RADIUSProfileAuthServers `json:"auth_servers,omitempty"`
	CaCrts                   []RADIUSProfileCaCrts      `json:"x_ca_crts,omitempty"`
	ClientCrt                *string                    `json:"x_client_crt,omitempty"`
	ClientCrtFilename        *string                    `json:"x_client_crt_filename,omitempty"`
	ClientPrivateKey         *string                    `json:"x_client_private_key,omitempty"`
	ClientPrivateKeyFilename *string                    `json:"x_client_private_key_filename,omitempty"`
	ClientPrivateKeyPassword *string                    `json:"x_client_private_key_password,omitempty"`
	InterimUpdateEnabled     *bool                      `json:"interim_update_enabled"`
	InterimUpdateInterval    *int64                     `json:"interim_update_interval,omitempty"` // ^([6-9][0-9]|[1-9][0-9]{2,3}|[1-7][0-9]{4}|8[0-5][0-9]{3}|86[0-3][0-9][0-9]|86400)$
	Name                     *string                    `json:"name,omitempty"`                    // .{1,128}
	TlsEnabled               *bool                      `json:"tls_enabled"`
	UseUsgAcctServer         *bool                      `json:"use_usg_acct_server"`
	UseUsgAuthServer         *bool                      `json:"use_usg_auth_server"`
	VLANEnabled              *bool                      `json:"vlan_enabled"`
	VLANWLANMode             *string                    `json:"vlan_wlan_mode,omitempty"` // disabled|optional|required
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src RADIUSProfile) MarshalJSON() ([]byte, error) {
	type Alias RADIUSProfile
	src.AccountingEnabled = orZero(src.AccountingEnabled)
	src.ClientCrt = nonZero(src.ClientCrt)
	src.ClientCrtFilename = nonZero(src.ClientCrtFilename)
	src.ClientPrivateKey = nonZero(src.ClientPrivateKey)
	src.ClientPrivateKeyFilename = nonZero(src.ClientPrivateKeyFilename)
	src.ClientPrivateKeyPassword = nonZero(src.ClientPrivateKeyPassword)
	src.InterimUpdateEnabled = orZero(src.InterimUpdateEnabled)
	src.Name = nonZero(src.Name)
	src.TlsEnabled = orZero(src.TlsEnabled)
	src.UseUsgAcctServer = orZero(src.UseUsgAcctServer)
	src.UseUsgAuthServer = orZero(src.UseUsgAuthServer)
	src.VLANEnabled = orZero(src.VLANEnabled)
	src.VLANWLANMode = nonZero(src.VLANWLANMode)
	return json.Marshal((*Alias)(&src))
}

func (dst *RADIUSProfile) UnmarshalJSON(b []byte) error {
	type Alias RADIUSProfile
	aux := &struct {
		InterimUpdateInterval *types.Number `json:"interim_update_interval"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.InterimUpdateInterval != nil {
		if val, err := aux.InterimUpdateInterval.Int64(); err == nil {
			dst.InterimUpdateInterval = &val
		} else if string(*aux.InterimUpdateInterval) == "" {
			dst.InterimUpdateInterval = new(int64)
		}
	}

	return nil
}

type RADIUSProfileAcctServers struct {
	IP     *string `json:"ip"`             // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	Port   *int64  `json:"port,omitempty"` // ^([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])$|^$
	Secret *string `json:"x_secret"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src RADIUSProfileAcctServers) MarshalJSON() ([]byte, error) {
	type Alias RADIUSProfileAcctServers
	src.IP = orZero(src.IP)
	src.Secret = orZero(src.Secret)
	return json.Marshal((*Alias)(&src))
}

func (dst *RADIUSProfileAcctServers) UnmarshalJSON(b []byte) error {
	type Alias RADIUSProfileAcctServers
	aux := &struct {
		Port *types.Number `json:"port"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.Port != nil {
		if val, err := aux.Port.Int64(); err == nil {
			dst.Port = &val
		} else if string(*aux.Port) == "" {
			dst.Port = new(int64)
		}
	}

	return nil
}

type RADIUSProfileAuthServers struct {
	IP     *string `json:"ip"`             // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])$
	Port   *int64  `json:"port,omitempty"` // ^([1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5])$|^$
	Secret *string `json:"x_secret"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src RADIUSProfileAuthServers) MarshalJSON() ([]byte, error) {
	type Alias RADIUSProfileAuthServers
	src.IP = orZero(src.IP)
	src.Secret = orZero(src.Secret)
	return json.Marshal((*Alias)(&src))
}

func (dst *RADIUSProfileAuthServers) UnmarshalJSON(b []byte) error {
	type Alias RADIUSProfileAuthServers
	aux := &struct {
		Port *types.Number `json:"port"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.Port != nil {
		if val, err := aux.Port.Int64(); err == nil {
			dst.Port = &val
		} else if string(*aux.Port) == "" {
			dst.Port = new(int64)
		}
	}

	return nil
}

type RADIUSProfileCaCrts struct {
	CaCrt    *string `json:"x_ca_crt,omitempty"`
	Filename *string `json:"filename,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src RADIUSProfileCaCrts) MarshalJSON() ([]byte, error) {
	type Alias RADIUSProfileCaCrts
	src.CaCrt = nonZero(src.CaCrt)
	src.Filename = nonZero(src.Filename)
	return json.Marshal((*Alias)(&src))
}

func (dst *RADIUSProfileCaCrts) UnmarshalJSON(b []byte) error {
	type Alias RADIUSProfileCaCrts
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

func (c *ApiClient) ListRADIUSProfile(ctx context.Context, site string) ([]RADIUSProfile, error) {
	return envelopeList[RADIUSProfile](ctx, c, fmt.Sprintf("api/s/%s/rest/radiusprofile", site))
}

func (c *ApiClient) GetRADIUSProfile(ctx context.Context, site string, id string) (*RADIUSProfile, error) {
	return envelopeOne[RADIUSProfile](ctx, c, http.MethodGet, fmt.Sprintf("api/s/%s/rest/radiusprofile/%s", site, id), nil)
}

func (c *ApiClient) DeleteRADIUSProfile(ctx context.Context, site string, id string) error {
	return deleteResource(ctx, c, fmt.Sprintf("api/s/%s/rest/radiusprofile/%s", site, id))
}

func (c *ApiClient) CreateRADIUSProfile(ctx context.Context, site string, d *RADIUSProfile) (*RADIUSProfile, error) {
	return envelopeCreate(ctx, c, http.MethodPost, fmt.Sprintf("api/s/%s/rest/radiusprofile", site), d, func(v *RADIUSProfile) string { return v.ID })
}

// UpdateRADIUSProfileFields writes only the named wire fields and leaves
// the rest of the stored object untouched. Use it when the caller models some
// of the object rather than all of it: an unnamed field keeps its stored
// value, where a full write would assert this struct's zero value for it.
// See maskedBody for how the named fields become the request body.
func (c *ApiClient) UpdateRADIUSProfileFields(ctx context.Context, site string, d *RADIUSProfile, fields ...string) (*RADIUSProfile, error) {
	return envelopeMasked(ctx, c, fmt.Sprintf("api/s/%s/rest/radiusprofile/%s", site, d.ID), d, fields, func() (*RADIUSProfile, error) { return c.GetRADIUSProfile(ctx, site, d.ID) })
}

func (c *ApiClient) UpdateRADIUSProfile(ctx context.Context, site string, d *RADIUSProfile) (*RADIUSProfile, error) {
	return envelopeUpdate(ctx, c, fmt.Sprintf("api/s/%s/rest/radiusprofile/%s", site, d.ID), d, func() (*RADIUSProfile, error) { return c.GetRADIUSProfile(ctx, site, d.ID) })
}

// RADIUSProfilePatch is a partial write of RADIUSProfile: unset fields are not sent.
type RADIUSProfilePatch struct {
	AccountingEnabled        Opt[bool]                          `json:"accounting_enabled,omitzero"`
	AcctServers              OptSlice[RADIUSProfileAcctServers] `json:"acct_servers,omitzero"`
	AuthServers              OptSlice[RADIUSProfileAuthServers] `json:"auth_servers,omitzero"`
	CaCrts                   OptSlice[RADIUSProfileCaCrts]      `json:"x_ca_crts,omitzero"`
	ClientCrt                Opt[string]                        `json:"x_client_crt,omitzero"`
	ClientCrtFilename        Opt[string]                        `json:"x_client_crt_filename,omitzero"`
	ClientPrivateKey         Opt[string]                        `json:"x_client_private_key,omitzero"`
	ClientPrivateKeyFilename Opt[string]                        `json:"x_client_private_key_filename,omitzero"`
	ClientPrivateKeyPassword Opt[string]                        `json:"x_client_private_key_password,omitzero"`
	InterimUpdateEnabled     Opt[bool]                          `json:"interim_update_enabled,omitzero"`
	InterimUpdateInterval    Opt[int64]                         `json:"interim_update_interval,omitzero"` // ^([6-9][0-9]|[1-9][0-9]{2,3}|[1-7][0-9]{4}|8[0-5][0-9]{3}|86[0-3][0-9][0-9]|86400)$
	Name                     Opt[string]                        `json:"name,omitzero"`                    // .{1,128}
	TlsEnabled               Opt[bool]                          `json:"tls_enabled,omitzero"`
	UseUsgAcctServer         Opt[bool]                          `json:"use_usg_acct_server,omitzero"`
	UseUsgAuthServer         Opt[bool]                          `json:"use_usg_auth_server,omitzero"`
	VLANEnabled              Opt[bool]                          `json:"vlan_enabled,omitzero"`
	VLANWLANMode             Opt[string]                        `json:"vlan_wlan_mode,omitzero"` // disabled|optional|required
}

// PatchRADIUSProfile writes only the fields set in p; the controller keeps the rest.
// A set object or array is sent whole, and Delete() is refused.
func (c *ApiClient) PatchRADIUSProfile(ctx context.Context, site, id string, p *RADIUSProfilePatch) (*RADIUSProfile, error) {
	return mergePut(ctx, c, fmt.Sprintf("api/s/%s/rest/radiusprofile/%s", site, id), p, func(ctx context.Context) (*RADIUSProfile, error) {
		return c.GetRADIUSProfile(ctx, site, id)
	})
}
