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

type FirewallPolicy struct {
	ID     string `json:"_id,omitempty"`
	SiteID string `json:"site_id,omitempty"`

	Hidden   bool   `json:"attr_hidden,omitempty"`
	HiddenID string `json:"attr_hidden_id,omitempty"`
	NoDelete bool   `json:"attr_no_delete,omitempty"`
	NoEdit   bool   `json:"attr_no_edit,omitempty"`

	Action                *string                      `json:"action,omitempty"` // ALLOW|BLOCK|REJECT
	CloudTemplate         *FirewallPolicyCloudTemplate `json:"cloud_template,omitempty"`
	ConnectionStateType   *string                      `json:"connection_state_type,omitempty"` // ALL|CUSTOM|RESPOND_ONLY
	ConnectionStates      []string                     `json:"connection_states"`               // ESTABLISHED|INVALID|NEW|RELATED
	CreateAllowRespond    *bool                        `json:"create_allow_respond"`
	Description           *string                      `json:"description,omitempty"`
	Destination           *FirewallPolicyDestination   `json:"destination,omitempty"`
	Enabled               *bool                        `json:"enabled"`
	Hits                  *int64                       `json:"hits,omitempty"`
	ICMPTypename          *string                      `json:"icmp_typename,omitempty"`    // ADDRESS_MASK_REPLY|ADDRESS_MASK_REQUEST|ANY|COMMUNICATION_PROHIBITED|DESTINATION_UNREACHABLE|ECHO_REPLY|ECHO_REQUEST|FRAGMENTATION_NEEDED|HOST_PRECEDENCE_VIOLATION|HOST_PROHIBITED|HOST_REDIRECT|HOST_UNKNOWN|HOST_UNREACHABLE|IP_HEADER_BAD|NETWORK_PROHIBITED|NETWORK_REDIRECT|NETWORK_UNKNOWN|NETWORK_UNREACHABLE|PARAMETER_PROBLEM|PORT_UNREACHABLE|PRECEDENCE_CUTOFF|PROTOCOL_UNREACHABLE|REDIRECT|REQUIRED_OPTION_MISSING|ROUTER_ADVERTISEMENT|ROUTER_SOLICITATION|SOURCE_QUENCH|SOURCE_ROUTE_FAILED|TIMESTAMP_REPLY|TIMESTAMP_REQUEST|TIME_EXCEEDED|TOS_HOST_REDIRECT|TOS_HOST_UNREACHABLE|TOS_NETWORK_REDIRECT|TOS_NETWORK_UNREACHABLE|TTL_ZERO_DURING_REASSEMBLY|TTL_ZERO_DURING_TRANSIT
	ICMPV6Typename        *string                      `json:"icmp_v6_typename,omitempty"` // ADDRESS_UNREACHABLE|ANY|BAD_HEADER|BEYOND_SCOPE|COMMUNICATION_PROHIBITED|DESTINATION_UNREACHABLE|ECHO_REPLY|ECHO_REQUEST|FAILED_POLICY|NEIGHBOR_ADVERTISEMENT|NEIGHBOR_SOLICITATION|NO_ROUTE|PACKET_TOO_BIG|PARAMETER_PROBLEM|PORT_UNREACHABLE|REDIRECT|REJECT_ROUTE|ROUTER_ADVERTISEMENT|ROUTER_SOLICITATION|TIME_EXCEEDED|TTL_ZERO_DURING_REASSEMBLY|TTL_ZERO_DURING_TRANSIT|UNKNOWN_HEADER_TYPE|UNKNOWN_OPTION
	Index                 *int64                       `json:"index,omitempty"`
	LastHit               *int64                       `json:"last_hit,omitempty"`
	Logging               *bool                        `json:"logging"`
	MatchIPSec            *bool                        `json:"match_ip_sec"`
	MatchIPSecType        *string                      `json:"match_ip_sec_type,omitempty"` // MATCH_IP_SEC|MATCH_NON_IP_SEC
	MatchOppositeProtocol *bool                        `json:"match_opposite_protocol"`
	Name                  *string                      `json:"name,omitempty"`
	OriginID              *string                      `json:"origin_id,omitempty"`
	OriginType            *string                      `json:"origin_type,omitempty"`
	Predefined            *bool                        `json:"predefined"`
	Protocol              *string                      `json:"protocol,omitempty"`
	// Only on UniFi Network 11.1.61 and later.
	ReportFlow *bool `json:"report_flow,omitempty"`
	// Only on UniFi Network 11.1.61 and later.
	ReportFlowSupported *bool                   `json:"report_flow_supported,omitempty"`
	Schedule            *FirewallPolicySchedule `json:"schedule,omitempty"`
	Source              *FirewallPolicySource   `json:"source,omitempty"`
	Version             *string                 `json:"ip_version,omitempty"` // BOTH|IPV4|IPV6
}

// MarshalJSON fixes up the write shape of this type.
//
// Read-only fields are dropped: the controller reports them and rejects them
// on a write, so without this an update after a read fails on the
// server-assigned fields the read filled in.
//
// Slices marked nil-as-empty are sent as [] rather than null. They serialize
// unconditionally by design -- an empty list has to reach the wire to clear
// the value -- but a caller that never touched the field holds nil, and the
// controller rejects null where it expects an array.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src FirewallPolicy) MarshalJSON() ([]byte, error) {
	type Alias FirewallPolicy
	src.Action = nonZero(src.Action)
	src.ConnectionStateType = nonZero(src.ConnectionStateType)
	src.CreateAllowRespond = orZero(src.CreateAllowRespond)
	src.Description = nonZero(src.Description)
	src.Enabled = orZero(src.Enabled)
	src.ICMPTypename = nonZero(src.ICMPTypename)
	src.ICMPV6Typename = nonZero(src.ICMPV6Typename)
	src.Logging = orZero(src.Logging)
	src.MatchIPSec = orZero(src.MatchIPSec)
	src.MatchIPSecType = nonZero(src.MatchIPSecType)
	src.MatchOppositeProtocol = orZero(src.MatchOppositeProtocol)
	src.Name = nonZero(src.Name)
	src.OriginID = nonZero(src.OriginID)
	src.OriginType = nonZero(src.OriginType)
	src.Predefined = orZero(src.Predefined)
	src.Protocol = nonZero(src.Protocol)
	src.Version = nonZero(src.Version)
	return json.Marshal(&struct {
		ReportFlowSupported *struct{} `json:"report_flow_supported,omitempty"`
		ConnectionStates    []string  `json:"connection_states"`
		*Alias
	}{
		ConnectionStates: emptyIfNil(src.ConnectionStates),
		Alias:            (*Alias)(&src),
	})
}

// readOnlyWire names the fields MarshalJSON drops, for a write that starts
// from the stored object rather than from this struct; see bareMasked.
func (FirewallPolicy) readOnlyWire() []string {
	return []string{"report_flow_supported"}
}

func (dst *FirewallPolicy) UnmarshalJSON(b []byte) error {
	type Alias FirewallPolicy
	aux := &struct {
		Hits    *types.Number `json:"hits"`
		Index   *types.Number `json:"index"`
		LastHit *types.Number `json:"last_hit"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.Hits != nil {
		if val, err := aux.Hits.Int64(); err == nil {
			dst.Hits = &val
		} else if string(*aux.Hits) == "" {
			dst.Hits = new(int64)
		}
	}
	if aux.Index != nil {
		if val, err := aux.Index.Int64(); err == nil {
			dst.Index = &val
		} else if string(*aux.Index) == "" {
			dst.Index = new(int64)
		}
	}
	if aux.LastHit != nil {
		if val, err := aux.LastHit.Int64(); err == nil {
			dst.LastHit = &val
		} else if string(*aux.LastHit) == "" {
			dst.LastHit = new(int64)
		}
	}

	return nil
}

type FirewallPolicyCloudTemplate struct {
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
func (src FirewallPolicyCloudTemplate) MarshalJSON() ([]byte, error) {
	type Alias FirewallPolicyCloudTemplate
	src.AllowOverrides = orZero(src.AllowOverrides)
	src.ConfigID = nonZero(src.ConfigID)
	src.Detached = orZero(src.Detached)
	src.OrchestrationID = nonZero(src.OrchestrationID)
	src.OrganizationID = nonZero(src.OrganizationID)
	src.RevisionID = nonZero(src.RevisionID)
	src.TemplateID = nonZero(src.TemplateID)
	return json.Marshal((*Alias)(&src))
}

func (dst *FirewallPolicyCloudTemplate) UnmarshalJSON(b []byte) error {
	type Alias FirewallPolicyCloudTemplate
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

type FirewallPolicyDestination struct {
	AppCategoryIDs        []int64  `json:"app_category_ids,omitempty"`
	AppIDs                []int64  `json:"app_ids,omitempty"`
	IPGroupID             *string  `json:"ip_group_id,omitempty"`
	IPs                   []string `json:"ips,omitempty"`
	Iid                   *string  `json:"iid,omitempty"`
	MatchOppositeIPs      *bool    `json:"match_opposite_ips"`
	MatchOppositeIid      *bool    `json:"match_opposite_iid"`
	MatchOppositeNetworks *bool    `json:"match_opposite_networks"`
	MatchOppositePorts    *bool    `json:"match_opposite_ports"`
	MatchingTarget        *string  `json:"matching_target,omitempty"`
	MatchingTargetType    *string  `json:"matching_target_type,omitempty"`
	NetworkIDs            []string `json:"network_ids,omitempty"`
	Port                  *string  `json:"port,omitempty"`
	PortGroupID           *string  `json:"port_group_id,omitempty"`
	PortMatchingType      *string  `json:"port_matching_type,omitempty"`
	Regions               []string `json:"regions,omitempty"`
	WebDomains            []string `json:"web_domains,omitempty"`
	WebGroupID            *string  `json:"web_group_id,omitempty"`
	WebMatchingType       *string  `json:"web_matching_type,omitempty"`
	ZoneID                *string  `json:"zone_id"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src FirewallPolicyDestination) MarshalJSON() ([]byte, error) {
	type Alias FirewallPolicyDestination
	src.IPGroupID = nonZero(src.IPGroupID)
	src.Iid = nonZero(src.Iid)
	src.MatchOppositeIPs = orZero(src.MatchOppositeIPs)
	src.MatchOppositeIid = orZero(src.MatchOppositeIid)
	src.MatchOppositeNetworks = orZero(src.MatchOppositeNetworks)
	src.MatchOppositePorts = orZero(src.MatchOppositePorts)
	src.MatchingTarget = nonZero(src.MatchingTarget)
	src.MatchingTargetType = nonZero(src.MatchingTargetType)
	src.Port = nonZero(src.Port)
	src.PortGroupID = nonZero(src.PortGroupID)
	src.PortMatchingType = nonZero(src.PortMatchingType)
	src.WebGroupID = nonZero(src.WebGroupID)
	src.WebMatchingType = nonZero(src.WebMatchingType)
	src.ZoneID = orZero(src.ZoneID)
	return json.Marshal((*Alias)(&src))
}

func (dst *FirewallPolicyDestination) UnmarshalJSON(b []byte) error {
	type Alias FirewallPolicyDestination
	aux := &struct {
		AppCategoryIDs []types.Number `json:"app_category_ids"`
		AppIDs         []types.Number `json:"app_ids"`
		Port           *types.Number  `json:"port"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.AppCategoryIDs != nil {
		dst.AppCategoryIDs = make([]int64, len(aux.AppCategoryIDs))
	}
	for i, v := range aux.AppCategoryIDs {
		if val, err := v.Int64(); err == nil {
			dst.AppCategoryIDs[i] = val
		}
	}
	if aux.AppIDs != nil {
		dst.AppIDs = make([]int64, len(aux.AppIDs))
	}
	for i, v := range aux.AppIDs {
		if val, err := v.Int64(); err == nil {
			dst.AppIDs[i] = val
		}
	}
	if aux.Port != nil {
		dst.Port = new(aux.Port.String())
	}

	return nil
}

type FirewallPolicySchedule struct {
	Date           *string  `json:"date,omitempty"`
	DateEnd        *string  `json:"date_end,omitempty"`
	DateStart      *string  `json:"date_start,omitempty"`
	Mode           *string  `json:"mode,omitempty"`           // ALWAYS|CUSTOM|EVERY_DAY|EVERY_WEEK|ONE_TIME_ONLY
	RepeatOnDays   []string `json:"repeat_on_days,omitempty"` // fri|mon|sat|sun|thu|tue|wed
	TimeAllDay     *bool    `json:"time_all_day,omitempty"`
	TimeRangeEnd   *string  `json:"time_range_end,omitempty"`
	TimeRangeStart *string  `json:"time_range_start,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src FirewallPolicySchedule) MarshalJSON() ([]byte, error) {
	type Alias FirewallPolicySchedule
	src.Date = nonZero(src.Date)
	src.DateEnd = nonZero(src.DateEnd)
	src.DateStart = nonZero(src.DateStart)
	src.Mode = nonZero(src.Mode)
	src.TimeRangeEnd = nonZero(src.TimeRangeEnd)
	src.TimeRangeStart = nonZero(src.TimeRangeStart)
	return json.Marshal((*Alias)(&src))
}

func (dst *FirewallPolicySchedule) UnmarshalJSON(b []byte) error {
	type Alias FirewallPolicySchedule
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

type FirewallPolicySource struct {
	ClientMACs            []string `json:"client_macs,omitempty"`
	IPGroupID             *string  `json:"ip_group_id,omitempty"`
	IPs                   []string `json:"ips,omitempty"`
	Iid                   *string  `json:"iid,omitempty"`
	MAC                   *string  `json:"mac,omitempty"`
	MACGroupID            *string  `json:"mac_group_id,omitempty"`
	MACs                  []string `json:"macs,omitempty"`
	MatchMAC              *bool    `json:"match_mac"`
	MatchOppositeIPs      *bool    `json:"match_opposite_ips"`
	MatchOppositeIid      *bool    `json:"match_opposite_iid"`
	MatchOppositeNetworks *bool    `json:"match_opposite_networks"`
	MatchOppositePorts    *bool    `json:"match_opposite_ports"`
	MatchingTarget        *string  `json:"matching_target,omitempty"`
	MatchingTargetType    *string  `json:"matching_target_type,omitempty"`
	NetworkIDs            []string `json:"network_ids,omitempty"`
	Port                  *string  `json:"port,omitempty"`
	PortGroupID           *string  `json:"port_group_id,omitempty"`
	PortMatchingType      *string  `json:"port_matching_type,omitempty"`
	RADIUSUserIDs         []string `json:"radius_user_ids,omitempty"`
	Regions               []string `json:"regions,omitempty"`
	UlpUserGroupIDs       []string `json:"ulp_user_group_ids,omitempty"`
	UlpUserIDs            []string `json:"ulp_user_ids,omitempty"`
	WebDomains            []string `json:"web_domains,omitempty"`
	WebGroupID            *string  `json:"web_group_id,omitempty"`
	WebMatchingType       *string  `json:"web_matching_type,omitempty"`
	WireguardUserIDs      []string `json:"wireguard_user_ids,omitempty"`
	ZoneID                *string  `json:"zone_id"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src FirewallPolicySource) MarshalJSON() ([]byte, error) {
	type Alias FirewallPolicySource
	src.IPGroupID = nonZero(src.IPGroupID)
	src.Iid = nonZero(src.Iid)
	src.MAC = nonZero(src.MAC)
	src.MACGroupID = nonZero(src.MACGroupID)
	src.MatchMAC = orZero(src.MatchMAC)
	src.MatchOppositeIPs = orZero(src.MatchOppositeIPs)
	src.MatchOppositeIid = orZero(src.MatchOppositeIid)
	src.MatchOppositeNetworks = orZero(src.MatchOppositeNetworks)
	src.MatchOppositePorts = orZero(src.MatchOppositePorts)
	src.MatchingTarget = nonZero(src.MatchingTarget)
	src.MatchingTargetType = nonZero(src.MatchingTargetType)
	src.Port = nonZero(src.Port)
	src.PortGroupID = nonZero(src.PortGroupID)
	src.PortMatchingType = nonZero(src.PortMatchingType)
	src.WebGroupID = nonZero(src.WebGroupID)
	src.WebMatchingType = nonZero(src.WebMatchingType)
	src.ZoneID = orZero(src.ZoneID)
	return json.Marshal((*Alias)(&src))
}

func (dst *FirewallPolicySource) UnmarshalJSON(b []byte) error {
	type Alias FirewallPolicySource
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
		dst.Port = new(aux.Port.String())
	}

	return nil
}

func (c *ApiClient) ListFirewallPolicy(ctx context.Context, site string) ([]FirewallPolicy, error) {
	return bareList[FirewallPolicy](ctx, c, fmt.Sprintf("v2/api/site/%s/firewall-policies", site))
}

func (c *ApiClient) GetFirewallPolicy(ctx context.Context, site string, id string) (*FirewallPolicy, error) {
	stored, err := c.ListFirewallPolicy(ctx, site)
	if err != nil {
		return nil, err
	}
	return findByID(stored, id, func(v *FirewallPolicy) string { return v.ID })
}

func (c *ApiClient) DeleteFirewallPolicy(ctx context.Context, site string, id string) error {
	return deleteResource(ctx, c, fmt.Sprintf("v2/api/site/%s/firewall-policies/%s", site, id))
}

func (c *ApiClient) CreateFirewallPolicy(ctx context.Context, site string, d *FirewallPolicy) (*FirewallPolicy, error) {
	return bareOne[FirewallPolicy](ctx, c, http.MethodPost, fmt.Sprintf("v2/api/site/%s/firewall-policies", site), d)
}

// UpdateFirewallPolicyFields writes only the named wire fields and leaves
// the rest of the stored object untouched. Use it when the caller models some
// of the object rather than all of it: an unnamed field keeps its stored
// value, where a full write would assert this struct's zero value for it.
// See maskedBody for how the named fields become the request body.
func (c *ApiClient) UpdateFirewallPolicyFields(ctx context.Context, site string, d *FirewallPolicy, fields ...string) (*FirewallPolicy, error) {
	return bareMasked(ctx, c, fmt.Sprintf("v2/api/site/%s/firewall-policies", site), fmt.Sprintf("v2/api/site/%s/firewall-policies/%s", site, d.ID), d.ID, d, fields)
}

func (c *ApiClient) UpdateFirewallPolicy(ctx context.Context, site string, d *FirewallPolicy) (*FirewallPolicy, error) {
	return bareOne[FirewallPolicy](ctx, c, http.MethodPut, fmt.Sprintf("v2/api/site/%s/firewall-policies/%s", site, d.ID), d)
}

// FirewallPolicyCloudTemplatePatch is a partial write of FirewallPolicyCloudTemplate: unset fields are not sent.
type FirewallPolicyCloudTemplatePatch struct {
	AllowOverrides  Opt[bool]   `json:"allow_overrides,omitzero"`
	ConfigID        Opt[string] `json:"config_id,omitzero"`
	Detached        Opt[bool]   `json:"detached,omitzero"`
	OrchestrationID Opt[string] `json:"orchestration_id,omitzero"`
	Order           Opt[int64]  `json:"order,omitzero"`
	OrganizationID  Opt[string] `json:"organization_id,omitzero"`
	RevisionID      Opt[string] `json:"revision_id,omitzero"`
	TemplateID      Opt[string] `json:"template_id,omitzero"`
}

// FirewallPolicyDestinationPatch is a partial write of FirewallPolicyDestination: unset fields are not sent.
type FirewallPolicyDestinationPatch struct {
	AppCategoryIDs        OptSlice[int64]  `json:"app_category_ids,omitzero"`
	AppIDs                OptSlice[int64]  `json:"app_ids,omitzero"`
	IPGroupID             Opt[string]      `json:"ip_group_id,omitzero"`
	IPs                   OptSlice[string] `json:"ips,omitzero"`
	Iid                   Opt[string]      `json:"iid,omitzero"`
	MatchOppositeIPs      Opt[bool]        `json:"match_opposite_ips,omitzero"`
	MatchOppositeIid      Opt[bool]        `json:"match_opposite_iid,omitzero"`
	MatchOppositeNetworks Opt[bool]        `json:"match_opposite_networks,omitzero"`
	MatchOppositePorts    Opt[bool]        `json:"match_opposite_ports,omitzero"`
	MatchingTarget        Opt[string]      `json:"matching_target,omitzero"`
	MatchingTargetType    Opt[string]      `json:"matching_target_type,omitzero"`
	NetworkIDs            OptSlice[string] `json:"network_ids,omitzero"`
	Port                  Opt[string]      `json:"port,omitzero"`
	PortGroupID           Opt[string]      `json:"port_group_id,omitzero"`
	PortMatchingType      Opt[string]      `json:"port_matching_type,omitzero"`
	Regions               OptSlice[string] `json:"regions,omitzero"`
	WebDomains            OptSlice[string] `json:"web_domains,omitzero"`
	WebGroupID            Opt[string]      `json:"web_group_id,omitzero"`
	WebMatchingType       Opt[string]      `json:"web_matching_type,omitzero"`
	ZoneID                Opt[string]      `json:"zone_id,omitzero"`
}

// FirewallPolicyPatch is a partial write of FirewallPolicy: unset fields are not sent.
type FirewallPolicyPatch struct {
	Action                Opt[string]                           `json:"action,omitzero"` // ALLOW|BLOCK|REJECT
	CloudTemplate         Opt[FirewallPolicyCloudTemplatePatch] `json:"cloud_template,omitzero"`
	ConnectionStateType   Opt[string]                           `json:"connection_state_type,omitzero"` // ALL|CUSTOM|RESPOND_ONLY
	ConnectionStates      OptSlice[string]                      `json:"connection_states,omitzero"`     // ESTABLISHED|INVALID|NEW|RELATED
	CreateAllowRespond    Opt[bool]                             `json:"create_allow_respond,omitzero"`
	Description           Opt[string]                           `json:"description,omitzero"`
	Destination           Opt[FirewallPolicyDestinationPatch]   `json:"destination,omitzero"`
	Enabled               Opt[bool]                             `json:"enabled,omitzero"`
	Hits                  Opt[int64]                            `json:"hits,omitzero"`
	ICMPTypename          Opt[string]                           `json:"icmp_typename,omitzero"`    // ADDRESS_MASK_REPLY|ADDRESS_MASK_REQUEST|ANY|COMMUNICATION_PROHIBITED|DESTINATION_UNREACHABLE|ECHO_REPLY|ECHO_REQUEST|FRAGMENTATION_NEEDED|HOST_PRECEDENCE_VIOLATION|HOST_PROHIBITED|HOST_REDIRECT|HOST_UNKNOWN|HOST_UNREACHABLE|IP_HEADER_BAD|NETWORK_PROHIBITED|NETWORK_REDIRECT|NETWORK_UNKNOWN|NETWORK_UNREACHABLE|PARAMETER_PROBLEM|PORT_UNREACHABLE|PRECEDENCE_CUTOFF|PROTOCOL_UNREACHABLE|REDIRECT|REQUIRED_OPTION_MISSING|ROUTER_ADVERTISEMENT|ROUTER_SOLICITATION|SOURCE_QUENCH|SOURCE_ROUTE_FAILED|TIMESTAMP_REPLY|TIMESTAMP_REQUEST|TIME_EXCEEDED|TOS_HOST_REDIRECT|TOS_HOST_UNREACHABLE|TOS_NETWORK_REDIRECT|TOS_NETWORK_UNREACHABLE|TTL_ZERO_DURING_REASSEMBLY|TTL_ZERO_DURING_TRANSIT
	ICMPV6Typename        Opt[string]                           `json:"icmp_v6_typename,omitzero"` // ADDRESS_UNREACHABLE|ANY|BAD_HEADER|BEYOND_SCOPE|COMMUNICATION_PROHIBITED|DESTINATION_UNREACHABLE|ECHO_REPLY|ECHO_REQUEST|FAILED_POLICY|NEIGHBOR_ADVERTISEMENT|NEIGHBOR_SOLICITATION|NO_ROUTE|PACKET_TOO_BIG|PARAMETER_PROBLEM|PORT_UNREACHABLE|REDIRECT|REJECT_ROUTE|ROUTER_ADVERTISEMENT|ROUTER_SOLICITATION|TIME_EXCEEDED|TTL_ZERO_DURING_REASSEMBLY|TTL_ZERO_DURING_TRANSIT|UNKNOWN_HEADER_TYPE|UNKNOWN_OPTION
	Index                 Opt[int64]                            `json:"index,omitzero"`
	LastHit               Opt[int64]                            `json:"last_hit,omitzero"`
	Logging               Opt[bool]                             `json:"logging,omitzero"`
	MatchIPSec            Opt[bool]                             `json:"match_ip_sec,omitzero"`
	MatchIPSecType        Opt[string]                           `json:"match_ip_sec_type,omitzero"` // MATCH_IP_SEC|MATCH_NON_IP_SEC
	MatchOppositeProtocol Opt[bool]                             `json:"match_opposite_protocol,omitzero"`
	Name                  Opt[string]                           `json:"name,omitzero"`
	OriginID              Opt[string]                           `json:"origin_id,omitzero"`
	OriginType            Opt[string]                           `json:"origin_type,omitzero"`
	Predefined            Opt[bool]                             `json:"predefined,omitzero"`
	Protocol              Opt[string]                           `json:"protocol,omitzero"`
	// Only on UniFi Network 11.1.61 and later.
	ReportFlow Opt[bool]                        `json:"report_flow,omitzero"`
	Schedule   Opt[FirewallPolicySchedulePatch] `json:"schedule,omitzero"`
	Source     Opt[FirewallPolicySourcePatch]   `json:"source,omitzero"`
	Version    Opt[string]                      `json:"ip_version,omitzero"` // BOTH|IPV4|IPV6
}

// FirewallPolicySchedulePatch is a partial write of FirewallPolicySchedule: unset fields are not sent.
type FirewallPolicySchedulePatch struct {
	Date           Opt[string]      `json:"date,omitzero"`
	DateEnd        Opt[string]      `json:"date_end,omitzero"`
	DateStart      Opt[string]      `json:"date_start,omitzero"`
	Mode           Opt[string]      `json:"mode,omitzero"`           // ALWAYS|CUSTOM|EVERY_DAY|EVERY_WEEK|ONE_TIME_ONLY
	RepeatOnDays   OptSlice[string] `json:"repeat_on_days,omitzero"` // fri|mon|sat|sun|thu|tue|wed
	TimeAllDay     Opt[bool]        `json:"time_all_day,omitzero"`
	TimeRangeEnd   Opt[string]      `json:"time_range_end,omitzero"`
	TimeRangeStart Opt[string]      `json:"time_range_start,omitzero"`
}

// FirewallPolicySourcePatch is a partial write of FirewallPolicySource: unset fields are not sent.
type FirewallPolicySourcePatch struct {
	ClientMACs            OptSlice[string] `json:"client_macs,omitzero"`
	IPGroupID             Opt[string]      `json:"ip_group_id,omitzero"`
	IPs                   OptSlice[string] `json:"ips,omitzero"`
	Iid                   Opt[string]      `json:"iid,omitzero"`
	MAC                   Opt[string]      `json:"mac,omitzero"`
	MACGroupID            Opt[string]      `json:"mac_group_id,omitzero"`
	MACs                  OptSlice[string] `json:"macs,omitzero"`
	MatchMAC              Opt[bool]        `json:"match_mac,omitzero"`
	MatchOppositeIPs      Opt[bool]        `json:"match_opposite_ips,omitzero"`
	MatchOppositeIid      Opt[bool]        `json:"match_opposite_iid,omitzero"`
	MatchOppositeNetworks Opt[bool]        `json:"match_opposite_networks,omitzero"`
	MatchOppositePorts    Opt[bool]        `json:"match_opposite_ports,omitzero"`
	MatchingTarget        Opt[string]      `json:"matching_target,omitzero"`
	MatchingTargetType    Opt[string]      `json:"matching_target_type,omitzero"`
	NetworkIDs            OptSlice[string] `json:"network_ids,omitzero"`
	Port                  Opt[string]      `json:"port,omitzero"`
	PortGroupID           Opt[string]      `json:"port_group_id,omitzero"`
	PortMatchingType      Opt[string]      `json:"port_matching_type,omitzero"`
	RADIUSUserIDs         OptSlice[string] `json:"radius_user_ids,omitzero"`
	Regions               OptSlice[string] `json:"regions,omitzero"`
	UlpUserGroupIDs       OptSlice[string] `json:"ulp_user_group_ids,omitzero"`
	UlpUserIDs            OptSlice[string] `json:"ulp_user_ids,omitzero"`
	WebDomains            OptSlice[string] `json:"web_domains,omitzero"`
	WebGroupID            Opt[string]      `json:"web_group_id,omitzero"`
	WebMatchingType       Opt[string]      `json:"web_matching_type,omitzero"`
	WireguardUserIDs      OptSlice[string] `json:"wireguard_user_ids,omitzero"`
	ZoneID                Opt[string]      `json:"zone_id,omitzero"`
}

// PatchFirewallPolicy overlays p on the stored object and writes it back,
// keeping keys this client does not model.
func (c *ApiClient) PatchFirewallPolicy(ctx context.Context, site, id string, p *FirewallPolicyPatch) (*FirewallPolicy, error) {
	return replaceRMW[FirewallPolicy](ctx, c, c.listed(fmt.Sprintf("v2/api/site/%s/firewall-policies", site), id), p)
}
