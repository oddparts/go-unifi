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

type TrafficRoute struct {
	ID     string `json:"_id,omitempty"`
	SiteID string `json:"site_id,omitempty"`

	Hidden   bool `json:"attr_hidden,omitempty"`
	NoDelete bool `json:"attr_no_delete,omitempty"`
	NoEdit   bool `json:"attr_no_edit,omitempty"`

	CloudTemplate     *TrafficRouteCloudTemplate  `json:"cloud_template,omitempty"`
	Description       *string                     `json:"description,omitempty"`
	Domains           []TrafficRouteDomains       `json:"domains,omitempty"`
	Enabled           *bool                       `json:"enabled"`
	HiddenID          *string                     `json:"hidden_id,omitempty"`
	IPAddresses       []TrafficRouteIPAddresses   `json:"ip_addresses,omitempty"`
	IPRanges          []TrafficRouteIPRanges      `json:"ip_ranges,omitempty"`
	KillSwitchEnabled *bool                       `json:"kill_switch_enabled"`
	MatchingTarget    *string                     `json:"matching_target"` // DOMAIN|INTERNET|IP|REGION
	NetworkID         *string                     `json:"network_id"`
	NextHop           *string                     `json:"next_hop,omitempty"`
	OriginID          *string                     `json:"origin_id,omitempty"`
	OriginType        *string                     `json:"origin_type,omitempty"`
	Predefined        *bool                       `json:"predefined"`
	Regions           []string                    `json:"regions,omitempty"`
	TargetDevices     []TrafficRouteTargetDevices `json:"target_devices,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src TrafficRoute) MarshalJSON() ([]byte, error) {
	type Alias TrafficRoute
	src.Description = nonZero(src.Description)
	src.Enabled = orZero(src.Enabled)
	src.HiddenID = nonZero(src.HiddenID)
	src.KillSwitchEnabled = orZero(src.KillSwitchEnabled)
	src.MatchingTarget = orZero(src.MatchingTarget)
	src.NetworkID = orZero(src.NetworkID)
	src.NextHop = nonZero(src.NextHop)
	src.OriginID = nonZero(src.OriginID)
	src.OriginType = nonZero(src.OriginType)
	src.Predefined = orZero(src.Predefined)
	return json.Marshal((*Alias)(&src))
}

func (dst *TrafficRoute) UnmarshalJSON(b []byte) error {
	type Alias TrafficRoute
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

type TrafficRouteCloudTemplate struct {
	AllowOverrides  *bool   `json:"allow_overrides"`
	ConfigID        *string `json:"config_id,omitempty"`
	Detached        *bool   `json:"detached"`
	OrchestrationID *string `json:"orchestration_id,omitempty"`
	Order           *int64  `json:"order,omitempty"`
	OrganizationID  *string `json:"organization_id,omitempty"`
	RevisionID      *string `json:"revision_id,omitempty"`
	TemplateID      *string `json:"template_id,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src TrafficRouteCloudTemplate) MarshalJSON() ([]byte, error) {
	type Alias TrafficRouteCloudTemplate
	src.AllowOverrides = orZero(src.AllowOverrides)
	src.ConfigID = nonZero(src.ConfigID)
	src.Detached = orZero(src.Detached)
	src.OrchestrationID = nonZero(src.OrchestrationID)
	src.OrganizationID = nonZero(src.OrganizationID)
	src.RevisionID = nonZero(src.RevisionID)
	src.TemplateID = nonZero(src.TemplateID)
	return json.Marshal((*Alias)(&src))
}

func (dst *TrafficRouteCloudTemplate) UnmarshalJSON(b []byte) error {
	type Alias TrafficRouteCloudTemplate
	aux := &struct {
		Order *types.Number `json:"order"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.Order != nil {
		if val, err := aux.Order.Int64(); err == nil {
			dst.Order = &val
		} else if string(*aux.Order) == "" {
			dst.Order = new(int64)
		}
	}

	return nil
}

type TrafficRouteDomains struct {
	Domain     *string                  `json:"domain,omitempty"`
	PortRanges []TrafficRoutePortRanges `json:"port_ranges,omitempty"`
	Ports      []int64                  `json:"ports,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src TrafficRouteDomains) MarshalJSON() ([]byte, error) {
	type Alias TrafficRouteDomains
	src.Domain = nonZero(src.Domain)
	return json.Marshal((*Alias)(&src))
}

func (dst *TrafficRouteDomains) UnmarshalJSON(b []byte) error {
	type Alias TrafficRouteDomains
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

type TrafficRouteIPAddresses struct {
	Address    *string                  `json:"ip_or_subnet,omitempty"`
	PortRanges []TrafficRoutePortRanges `json:"port_ranges,omitempty"`
	Ports      []int64                  `json:"ports,omitempty"`
	Version    *string                  `json:"ip_version,omitempty"` // v4|v6
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src TrafficRouteIPAddresses) MarshalJSON() ([]byte, error) {
	type Alias TrafficRouteIPAddresses
	src.Address = nonZero(src.Address)
	src.Version = nonZero(src.Version)
	return json.Marshal((*Alias)(&src))
}

func (dst *TrafficRouteIPAddresses) UnmarshalJSON(b []byte) error {
	type Alias TrafficRouteIPAddresses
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

type TrafficRouteIPRanges struct {
	Start   *string `json:"ip_start,omitempty"`
	Stop    *string `json:"ip_stop,omitempty"`
	Version *string `json:"ip_version,omitempty"` // v4|v6
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src TrafficRouteIPRanges) MarshalJSON() ([]byte, error) {
	type Alias TrafficRouteIPRanges
	src.Start = nonZero(src.Start)
	src.Stop = nonZero(src.Stop)
	src.Version = nonZero(src.Version)
	return json.Marshal((*Alias)(&src))
}

func (dst *TrafficRouteIPRanges) UnmarshalJSON(b []byte) error {
	type Alias TrafficRouteIPRanges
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

type TrafficRoutePortRanges struct {
	Start *int64 `json:"port_start,omitempty"`
	Stop  *int64 `json:"port_stop,omitempty"`
}

func (dst *TrafficRoutePortRanges) UnmarshalJSON(b []byte) error {
	type Alias TrafficRoutePortRanges
	aux := &struct {
		Start *types.Number `json:"port_start"`
		Stop  *types.Number `json:"port_stop"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.Start != nil {
		if val, err := aux.Start.Int64(); err == nil {
			dst.Start = &val
		} else if string(*aux.Start) == "" {
			dst.Start = new(int64)
		}
	}
	if aux.Stop != nil {
		if val, err := aux.Stop.Int64(); err == nil {
			dst.Stop = &val
		} else if string(*aux.Stop) == "" {
			dst.Stop = new(int64)
		}
	}

	return nil
}

type TrafficRouteTargetDevices struct {
	ClientMAC *string `json:"client_mac,omitempty"`
	NetworkID *string `json:"network_id"`
	Type      *string `json:"type,omitempty"` // ALL_CLIENTS|CLIENT|NETWORK
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src TrafficRouteTargetDevices) MarshalJSON() ([]byte, error) {
	type Alias TrafficRouteTargetDevices
	src.ClientMAC = nonZero(src.ClientMAC)
	src.NetworkID = orZero(src.NetworkID)
	src.Type = nonZero(src.Type)
	return json.Marshal((*Alias)(&src))
}

func (dst *TrafficRouteTargetDevices) UnmarshalJSON(b []byte) error {
	type Alias TrafficRouteTargetDevices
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

func (c *ApiClient) ListTrafficRoute(ctx context.Context, site string) ([]TrafficRoute, error) {
	return bareList[TrafficRoute](ctx, c, fmt.Sprintf("v2/api/site/%s/trafficroutes", site))
}

func (c *ApiClient) GetTrafficRoute(ctx context.Context, site string, id string) (*TrafficRoute, error) {
	stored, err := c.ListTrafficRoute(ctx, site)
	if err != nil {
		return nil, err
	}
	return findByID(stored, id, func(v *TrafficRoute) string { return v.ID })
}

func (c *ApiClient) DeleteTrafficRoute(ctx context.Context, site string, id string) error {
	return deleteResource(ctx, c, fmt.Sprintf("v2/api/site/%s/trafficroutes/%s", site, id))
}

func (c *ApiClient) CreateTrafficRoute(ctx context.Context, site string, d *TrafficRoute) (*TrafficRoute, error) {
	return bareOne[TrafficRoute](ctx, c, http.MethodPost, fmt.Sprintf("v2/api/site/%s/trafficroutes", site), d)
}

// UpdateTrafficRouteFields writes only the named wire fields and leaves
// the rest of the stored object untouched. Use it when the caller models some
// of the object rather than all of it: an unnamed field keeps its stored
// value, where a full write would assert this struct's zero value for it.
// See maskedBody for how the named fields become the request body.
func (c *ApiClient) UpdateTrafficRouteFields(ctx context.Context, site string, d *TrafficRoute, fields ...string) (*TrafficRoute, error) {
	return bareMasked(ctx, c, fmt.Sprintf("v2/api/site/%s/trafficroutes", site), fmt.Sprintf("v2/api/site/%s/trafficroutes/%s", site, d.ID), d.ID, d, fields)
}

func (c *ApiClient) UpdateTrafficRoute(ctx context.Context, site string, d *TrafficRoute) (*TrafficRoute, error) {
	return bareOne[TrafficRoute](ctx, c, http.MethodPut, fmt.Sprintf("v2/api/site/%s/trafficroutes/%s", site, d.ID), d)
}

// TrafficRouteCloudTemplatePatch is a partial write of TrafficRouteCloudTemplate: unset fields are not sent.
type TrafficRouteCloudTemplatePatch struct {
	AllowOverrides  Opt[bool]   `json:"allow_overrides,omitzero"`
	ConfigID        Opt[string] `json:"config_id,omitzero"`
	Detached        Opt[bool]   `json:"detached,omitzero"`
	OrchestrationID Opt[string] `json:"orchestration_id,omitzero"`
	Order           Opt[int64]  `json:"order,omitzero"`
	OrganizationID  Opt[string] `json:"organization_id,omitzero"`
	RevisionID      Opt[string] `json:"revision_id,omitzero"`
	TemplateID      Opt[string] `json:"template_id,omitzero"`
}

// TrafficRoutePatch is a partial write of TrafficRoute: unset fields are not sent.
type TrafficRoutePatch struct {
	CloudTemplate     Opt[TrafficRouteCloudTemplatePatch] `json:"cloud_template,omitzero"`
	Description       Opt[string]                         `json:"description,omitzero"`
	Domains           OptSlice[TrafficRouteDomains]       `json:"domains,omitzero"`
	Enabled           Opt[bool]                           `json:"enabled,omitzero"`
	HiddenID          Opt[string]                         `json:"hidden_id,omitzero"`
	IPAddresses       OptSlice[TrafficRouteIPAddresses]   `json:"ip_addresses,omitzero"`
	IPRanges          OptSlice[TrafficRouteIPRanges]      `json:"ip_ranges,omitzero"`
	KillSwitchEnabled Opt[bool]                           `json:"kill_switch_enabled,omitzero"`
	MatchingTarget    Opt[string]                         `json:"matching_target,omitzero"` // DOMAIN|INTERNET|IP|REGION
	NetworkID         Opt[string]                         `json:"network_id,omitzero"`
	NextHop           Opt[string]                         `json:"next_hop,omitzero"`
	OriginID          Opt[string]                         `json:"origin_id,omitzero"`
	OriginType        Opt[string]                         `json:"origin_type,omitzero"`
	Predefined        Opt[bool]                           `json:"predefined,omitzero"`
	Regions           OptSlice[string]                    `json:"regions,omitzero"`
	TargetDevices     OptSlice[TrafficRouteTargetDevices] `json:"target_devices,omitzero"`
}

// PatchTrafficRoute overlays p on the stored object and writes it back,
// keeping keys this client does not model.
// A set array is replaced whole, losing unmodelled keys inside its elements.
func (c *ApiClient) PatchTrafficRoute(ctx context.Context, site, id string, p *TrafficRoutePatch) (*TrafficRoute, error) {
	return replaceRMW[TrafficRoute](ctx, c, c.listed(fmt.Sprintf("v2/api/site/%s/trafficroutes", site), id), p)
}
