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

type ACLRule struct {
	ID     string `json:"_id,omitempty"`
	SiteID string `json:"site_id,omitempty"`

	Hidden   bool   `json:"attr_hidden,omitempty"`
	HiddenID string `json:"attr_hidden_id,omitempty"`
	NoDelete bool   `json:"attr_no_delete,omitempty"`
	NoEdit   bool   `json:"attr_no_edit,omitempty"`

	ACLIndex           *int64                     `json:"acl_index,omitempty"`
	Action             *string                    `json:"action,omitempty"`
	Description        *string                    `json:"description,omitempty"`
	Enabled            *bool                      `json:"enabled"`
	ExternalID         *string                    `json:"external_id,omitempty"`
	IPACLProtocol      *string                    `json:"ip_acl_protocol,omitempty"`
	MACACLNetworkID    *string                    `json:"mac_acl_network_id,omitempty"`
	Name               *string                    `json:"name,omitempty"`
	OriginID           *string                    `json:"origin_id,omitempty"`
	OriginType         *string                    `json:"origin_type,omitempty"`
	Predefined         *bool                      `json:"predefined"`
	SpecificEnforcers  []string                   `json:"specific_enforcers"`
	TrafficDestination *ACLRuleTrafficDestination `json:"traffic_destination,omitempty"`
	TrafficSource      *ACLRuleTrafficSource      `json:"traffic_source,omitempty"`
	Type               *string                    `json:"type,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// Slices marked nil-as-empty are sent as [] rather than null. They serialize
// unconditionally by design -- an empty list has to reach the wire to clear
// the value -- but a caller that never touched the field holds nil, and the
// controller rejects null where it expects an array.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src ACLRule) MarshalJSON() ([]byte, error) {
	type Alias ACLRule
	src.Action = nonZero(src.Action)
	src.Description = nonZero(src.Description)
	src.Enabled = orZero(src.Enabled)
	src.ExternalID = nonZero(src.ExternalID)
	src.IPACLProtocol = nonZero(src.IPACLProtocol)
	src.MACACLNetworkID = nonZero(src.MACACLNetworkID)
	src.Name = nonZero(src.Name)
	src.OriginID = nonZero(src.OriginID)
	src.OriginType = nonZero(src.OriginType)
	src.Predefined = orZero(src.Predefined)
	src.Type = nonZero(src.Type)
	return json.Marshal(&struct {
		SpecificEnforcers []string `json:"specific_enforcers"`
		*Alias
	}{
		SpecificEnforcers: emptyIfNil(src.SpecificEnforcers),
		Alias:             (*Alias)(&src),
	})
}

func (dst *ACLRule) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a ACLRule")
	}
	type Alias ACLRule
	aux := &struct {
		ACLIndex *types.Number `json:"acl_index"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.ACLIndex != nil {
		if val, err := aux.ACLIndex.Int64(); err == nil {
			dst.ACLIndex = &val
		} else if string(*aux.ACLIndex) == "" {
			dst.ACLIndex = new(int64)
		}
	}

	return nil
}

type ACLRuleTrafficDestination struct {
	IPsOrSubnets         []string `json:"ips_or_subnets,omitzero"`
	MACMask              *string  `json:"mac_mask,omitempty"`
	NetworkIDs           []string `json:"network_ids,omitzero"`
	Ports                []int64  `json:"ports,omitzero"`
	SpecificMACAddresses []string `json:"specific_mac_addresses,omitzero"`
	Type                 *string  `json:"type,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src ACLRuleTrafficDestination) MarshalJSON() ([]byte, error) {
	type Alias ACLRuleTrafficDestination
	src.MACMask = nonZero(src.MACMask)
	src.Type = nonZero(src.Type)
	return json.Marshal((*Alias)(&src))
}

func (dst *ACLRuleTrafficDestination) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias ACLRuleTrafficDestination
	aux := &struct {
		Ports []types.Number `json:"ports"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.Ports != nil {
		dst.Ports = make([]int64, len(aux.Ports))
	}
	for i, v := range aux.Ports {
		if val, err := v.Int64(); err == nil {
			dst.Ports[i] = val
		}
	}

	return nil
}

type ACLRuleTrafficSource struct {
	IPsOrSubnets         []string `json:"ips_or_subnets,omitzero"`
	MACMask              *string  `json:"mac_mask,omitempty"`
	NetworkIDs           []string `json:"network_ids,omitzero"`
	Ports                []int64  `json:"ports,omitzero"`
	SpecificMACAddresses []string `json:"specific_mac_addresses,omitzero"`
	Type                 *string  `json:"type,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src ACLRuleTrafficSource) MarshalJSON() ([]byte, error) {
	type Alias ACLRuleTrafficSource
	src.MACMask = nonZero(src.MACMask)
	src.Type = nonZero(src.Type)
	return json.Marshal((*Alias)(&src))
}

func (dst *ACLRuleTrafficSource) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias ACLRuleTrafficSource
	aux := &struct {
		Ports []types.Number `json:"ports"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.Ports != nil {
		dst.Ports = make([]int64, len(aux.Ports))
	}
	for i, v := range aux.Ports {
		if val, err := v.Int64(); err == nil {
			dst.Ports[i] = val
		}
	}

	return nil
}

func (c *ApiClient) ListACLRule(ctx context.Context, site string) ([]ACLRule, error) {
	return bareList[ACLRule](ctx, c, fmt.Sprintf("v2/api/site/%s/acl-rules", site))
}

func (c *ApiClient) GetACLRule(ctx context.Context, site string, id string) (*ACLRule, error) {
	stored, err := c.ListACLRule(ctx, site)
	if err != nil {
		return nil, err
	}
	return findByID(stored, id, func(v *ACLRule) string { return v.ID })
}

func (c *ApiClient) DeleteACLRule(ctx context.Context, site string, id string) error {
	return deleteResource(ctx, c, fmt.Sprintf("v2/api/site/%s/acl-rules/%s", site, id))
}

func (c *ApiClient) CreateACLRule(ctx context.Context, site string, d *ACLRule) (*ACLRule, error) {
	return bareCreate(ctx, c, http.MethodPost, fmt.Sprintf("v2/api/site/%s/acl-rules", site), d, func(v *ACLRule) string { return v.ID })
}

// ACLRulePatch is a partial write of ACLRule: unset fields are not sent.
type ACLRulePatch struct {
	ACLIndex           Opt[int64]                          `json:"acl_index,omitzero"`
	Action             Opt[string]                         `json:"action,omitzero"`
	Description        Opt[string]                         `json:"description,omitzero"`
	Enabled            Opt[bool]                           `json:"enabled,omitzero"`
	ExternalID         Opt[string]                         `json:"external_id,omitzero"`
	IPACLProtocol      Opt[string]                         `json:"ip_acl_protocol,omitzero"`
	MACACLNetworkID    Opt[string]                         `json:"mac_acl_network_id,omitzero"`
	Name               Opt[string]                         `json:"name,omitzero"`
	OriginID           Opt[string]                         `json:"origin_id,omitzero"`
	OriginType         Opt[string]                         `json:"origin_type,omitzero"`
	Predefined         Opt[bool]                           `json:"predefined,omitzero"`
	SpecificEnforcers  OptSlice[string]                    `json:"specific_enforcers,omitzero"`
	TrafficDestination Opt[ACLRuleTrafficDestinationPatch] `json:"traffic_destination,omitzero"`
	TrafficSource      Opt[ACLRuleTrafficSourcePatch]      `json:"traffic_source,omitzero"`
	Type               Opt[string]                         `json:"type,omitzero"`
}

// ACLRuleTrafficDestinationPatch is a partial write of ACLRuleTrafficDestination: unset fields are not sent.
type ACLRuleTrafficDestinationPatch struct {
	IPsOrSubnets         OptSlice[string] `json:"ips_or_subnets,omitzero"`
	MACMask              Opt[string]      `json:"mac_mask,omitzero"`
	NetworkIDs           OptSlice[string] `json:"network_ids,omitzero"`
	Ports                OptSlice[int64]  `json:"ports,omitzero"`
	SpecificMACAddresses OptSlice[string] `json:"specific_mac_addresses,omitzero"`
	Type                 Opt[string]      `json:"type,omitzero"`
}

// ACLRuleTrafficSourcePatch is a partial write of ACLRuleTrafficSource: unset fields are not sent.
type ACLRuleTrafficSourcePatch struct {
	IPsOrSubnets         OptSlice[string] `json:"ips_or_subnets,omitzero"`
	MACMask              Opt[string]      `json:"mac_mask,omitzero"`
	NetworkIDs           OptSlice[string] `json:"network_ids,omitzero"`
	Ports                OptSlice[int64]  `json:"ports,omitzero"`
	SpecificMACAddresses OptSlice[string] `json:"specific_mac_addresses,omitzero"`
	Type                 Opt[string]      `json:"type,omitzero"`
}

// PatchACLRule overlays p on the stored object and writes it back,
// keeping keys this client does not model.
func (c *ApiClient) PatchACLRule(ctx context.Context, site, id string, p *ACLRulePatch) (*ACLRule, error) {
	return replaceRMW[ACLRule](ctx, c, c.listed(fmt.Sprintf("v2/api/site/%s/acl-rules", site), id), p)
}
