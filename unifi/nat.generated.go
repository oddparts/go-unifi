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

type Nat struct {
	ID     string `json:"_id,omitempty"`
	SiteID string `json:"site_id,omitempty"`

	Hidden   bool   `json:"attr_hidden,omitempty"`
	HiddenID string `json:"attr_hidden_id,omitempty"`
	NoDelete bool   `json:"attr_no_delete,omitempty"`
	NoEdit   bool   `json:"attr_no_edit,omitempty"`

	Description           *string               `json:"description,omitempty"`
	DestinationFilter     *NatDestinationFilter `json:"destination_filter,omitempty"`
	Enabled               *bool                 `json:"enabled"`
	Exclude               *bool                 `json:"exclude"`
	IPAddress             *string               `json:"ip_address,omitempty"`
	InInterface           *string               `json:"in_interface,omitempty"`
	IsPredefined          *bool                 `json:"is_predefined"`
	Logging               *bool                 `json:"logging"`
	OutInterface          *string               `json:"out_interface,omitempty"`
	Port                  *string               `json:"port,omitempty"`
	PppoeUseBaseInterface *bool                 `json:"pppoe_use_base_interface"`
	Protocol              *string               `json:"protocol"`
	RuleIndex             *int64                `json:"rule_index,omitempty"`
	SettingPreference     *string               `json:"setting_preference,omitempty"` // auto|manual
	SourceFilter          *NatSourceFilter      `json:"source_filter,omitempty"`
	Type                  *string               `json:"type,omitempty"`       // DNAT|MASQUERADE|SNAT
	Version               *string               `json:"ip_version,omitempty"` // IPV4|IPV6
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src Nat) MarshalJSON() ([]byte, error) {
	type Alias Nat
	src.Description = nonZero(src.Description)
	src.Enabled = orZero(src.Enabled)
	src.Exclude = orZero(src.Exclude)
	src.IPAddress = nonZero(src.IPAddress)
	src.InInterface = nonZero(src.InInterface)
	src.IsPredefined = orZero(src.IsPredefined)
	src.Logging = orZero(src.Logging)
	src.OutInterface = nonZero(src.OutInterface)
	src.Port = nonZero(src.Port)
	src.PppoeUseBaseInterface = orZero(src.PppoeUseBaseInterface)
	src.Protocol = orZero(src.Protocol)
	src.SettingPreference = nonZero(src.SettingPreference)
	src.Type = nonZero(src.Type)
	src.Version = nonZero(src.Version)
	return json.Marshal((*Alias)(&src))
}

func (dst *Nat) UnmarshalJSON(b []byte) error {
	type Alias Nat
	aux := &struct {
		RuleIndex *types.Number `json:"rule_index"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.RuleIndex != nil {
		if val, err := aux.RuleIndex.Int64(); err == nil {
			dst.RuleIndex = &val
		} else if string(*aux.RuleIndex) == "" {
			dst.RuleIndex = new(int64)
		}
	}

	return nil
}

type NatDestinationFilter struct {
	Address             *string  `json:"address,omitempty"`
	AddressMatchingType *string  `json:"address_matching_type,omitempty"` // INTERFACE_ADDRESS|INTERFACE_MAIN|SPECIFIC
	FilterType          *string  `json:"filter_type,omitempty"`           // ADDRESS_AND_PORT|FIREWALL_GROUPS|IID_AND_PORT|NETWORK_CONF|NONE
	FirewallGroupIDs    []string `json:"firewall_group_ids,omitempty"`
	Iid                 *string  `json:"iid,omitempty"`
	InvertAddress       *bool    `json:"invert_address"`
	InvertPort          *bool    `json:"invert_port"`
	NetworkConfID       *string  `json:"network_conf_id,omitempty"`
	Port                *string  `json:"port,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src NatDestinationFilter) MarshalJSON() ([]byte, error) {
	type Alias NatDestinationFilter
	src.Address = nonZero(src.Address)
	src.AddressMatchingType = nonZero(src.AddressMatchingType)
	src.FilterType = nonZero(src.FilterType)
	src.Iid = nonZero(src.Iid)
	src.InvertAddress = orZero(src.InvertAddress)
	src.InvertPort = orZero(src.InvertPort)
	src.NetworkConfID = nonZero(src.NetworkConfID)
	src.Port = nonZero(src.Port)
	return json.Marshal((*Alias)(&src))
}

func (dst *NatDestinationFilter) UnmarshalJSON(b []byte) error {
	type Alias NatDestinationFilter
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

type NatSourceFilter struct {
	Address             *string  `json:"address,omitempty"`
	AddressMatchingType *string  `json:"address_matching_type,omitempty"`
	FilterType          *string  `json:"filter_type,omitempty"` // ADDRESS_AND_PORT|FIREWALL_GROUPS|IID_AND_PORT|NETWORK_CONF|NONE
	FirewallGroupIDs    []string `json:"firewall_group_ids,omitempty"`
	Iid                 *string  `json:"iid,omitempty"`
	InvertAddress       *bool    `json:"invert_address"`
	InvertPort          *bool    `json:"invert_port"`
	NetworkConfID       *string  `json:"network_conf_id,omitempty"`
	Port                *string  `json:"port,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src NatSourceFilter) MarshalJSON() ([]byte, error) {
	type Alias NatSourceFilter
	src.Address = nonZero(src.Address)
	src.AddressMatchingType = nonZero(src.AddressMatchingType)
	src.FilterType = nonZero(src.FilterType)
	src.Iid = nonZero(src.Iid)
	src.InvertAddress = orZero(src.InvertAddress)
	src.InvertPort = orZero(src.InvertPort)
	src.NetworkConfID = nonZero(src.NetworkConfID)
	src.Port = nonZero(src.Port)
	return json.Marshal((*Alias)(&src))
}

func (dst *NatSourceFilter) UnmarshalJSON(b []byte) error {
	type Alias NatSourceFilter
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

func (c *ApiClient) listNat(ctx context.Context, site string, query ...map[string]string) ([]Nat, error) {
	return bareList[Nat](ctx, c, fmt.Sprintf("v2/api/site/%s/nat", site), query...)
}

func (c *ApiClient) GetNat(ctx context.Context, site string, id string) (*Nat, error) {
	stored, err := c.listNat(ctx, site)
	if err != nil {
		return nil, err
	}
	return findByID(stored, id, func(v *Nat) string { return v.ID })
}

func (c *ApiClient) DeleteNat(ctx context.Context, site string, id string) error {
	return deleteResource(ctx, c, fmt.Sprintf("v2/api/site/%s/nat/%s", site, id))
}

func (c *ApiClient) CreateNat(ctx context.Context, site string, d *Nat) (*Nat, error) {
	return bareOne[Nat](ctx, c, http.MethodPost, fmt.Sprintf("v2/api/site/%s/nat", site), d)
}

// UpdateNatFields writes only the named wire fields and leaves
// the rest of the stored object untouched. Use it when the caller models some
// of the object rather than all of it: an unnamed field keeps its stored
// value, where a full write would assert this struct's zero value for it.
// See maskedBody for how the named fields become the request body.
func (c *ApiClient) UpdateNatFields(ctx context.Context, site string, d *Nat, fields ...string) (*Nat, error) {
	return bareMasked(ctx, c, fmt.Sprintf("v2/api/site/%s/nat", site), fmt.Sprintf("v2/api/site/%s/nat/%s", site, d.ID), d.ID, d, fields)
}

func (c *ApiClient) UpdateNat(ctx context.Context, site string, d *Nat) (*Nat, error) {
	return bareOne[Nat](ctx, c, http.MethodPut, fmt.Sprintf("v2/api/site/%s/nat/%s", site, d.ID), d)
}

// NatDestinationFilterPatch is a partial write of NatDestinationFilter: unset fields are not sent.
type NatDestinationFilterPatch struct {
	Address             Opt[string]      `json:"address,omitzero"`
	AddressMatchingType Opt[string]      `json:"address_matching_type,omitzero"` // INTERFACE_ADDRESS|INTERFACE_MAIN|SPECIFIC
	FilterType          Opt[string]      `json:"filter_type,omitzero"`           // ADDRESS_AND_PORT|FIREWALL_GROUPS|IID_AND_PORT|NETWORK_CONF|NONE
	FirewallGroupIDs    OptSlice[string] `json:"firewall_group_ids,omitzero"`
	Iid                 Opt[string]      `json:"iid,omitzero"`
	InvertAddress       Opt[bool]        `json:"invert_address,omitzero"`
	InvertPort          Opt[bool]        `json:"invert_port,omitzero"`
	NetworkConfID       Opt[string]      `json:"network_conf_id,omitzero"`
	Port                Opt[string]      `json:"port,omitzero"`
}

// NatPatch is a partial write of Nat: unset fields are not sent.
type NatPatch struct {
	Description           Opt[string]                    `json:"description,omitzero"`
	DestinationFilter     Opt[NatDestinationFilterPatch] `json:"destination_filter,omitzero"`
	Enabled               Opt[bool]                      `json:"enabled,omitzero"`
	Exclude               Opt[bool]                      `json:"exclude,omitzero"`
	IPAddress             Opt[string]                    `json:"ip_address,omitzero"`
	InInterface           Opt[string]                    `json:"in_interface,omitzero"`
	IsPredefined          Opt[bool]                      `json:"is_predefined,omitzero"`
	Logging               Opt[bool]                      `json:"logging,omitzero"`
	OutInterface          Opt[string]                    `json:"out_interface,omitzero"`
	Port                  Opt[string]                    `json:"port,omitzero"`
	PppoeUseBaseInterface Opt[bool]                      `json:"pppoe_use_base_interface,omitzero"`
	Protocol              Opt[string]                    `json:"protocol,omitzero"`
	RuleIndex             Opt[int64]                     `json:"rule_index,omitzero"`
	SettingPreference     Opt[string]                    `json:"setting_preference,omitzero"` // auto|manual
	SourceFilter          Opt[NatSourceFilterPatch]      `json:"source_filter,omitzero"`
	Type                  Opt[string]                    `json:"type,omitzero"`       // DNAT|MASQUERADE|SNAT
	Version               Opt[string]                    `json:"ip_version,omitzero"` // IPV4|IPV6
}

// NatSourceFilterPatch is a partial write of NatSourceFilter: unset fields are not sent.
type NatSourceFilterPatch struct {
	Address             Opt[string]      `json:"address,omitzero"`
	AddressMatchingType Opt[string]      `json:"address_matching_type,omitzero"`
	FilterType          Opt[string]      `json:"filter_type,omitzero"` // ADDRESS_AND_PORT|FIREWALL_GROUPS|IID_AND_PORT|NETWORK_CONF|NONE
	FirewallGroupIDs    OptSlice[string] `json:"firewall_group_ids,omitzero"`
	Iid                 Opt[string]      `json:"iid,omitzero"`
	InvertAddress       Opt[bool]        `json:"invert_address,omitzero"`
	InvertPort          Opt[bool]        `json:"invert_port,omitzero"`
	NetworkConfID       Opt[string]      `json:"network_conf_id,omitzero"`
	Port                Opt[string]      `json:"port,omitzero"`
}

// PatchNat overlays p on the stored object and writes it back,
// keeping keys this client does not model.
func (c *ApiClient) PatchNat(ctx context.Context, site, id string, p *NatPatch) (*Nat, error) {
	return replaceRMW[Nat](ctx, c, c.listed(fmt.Sprintf("v2/api/site/%s/nat", site), id), p)
}
