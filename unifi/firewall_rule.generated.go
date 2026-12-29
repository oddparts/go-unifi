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

type FirewallRule struct {
	ID     string `json:"_id,omitempty"`
	SiteID string `json:"site_id,omitempty"`

	Hidden   bool   `json:"attr_hidden,omitempty"`
	HiddenID string `json:"attr_hidden_id,omitempty"`
	NoDelete bool   `json:"attr_no_delete,omitempty"`
	NoEdit   bool   `json:"attr_no_edit,omitempty"`

	Action                *string  `json:"action"` // drop|reject|accept
	DstAddress            *string  `json:"dst_address,omitempty"`
	DstAddressIPV6        *string  `json:"dst_address_ipv6,omitempty"`
	DstFirewallGroupIDs   []string `json:"dst_firewallgroup_ids,omitempty"` // [\d\w-]+
	DstNetworkID          *string  `json:"dst_networkconf_id"`              // [\d\w-]+|^$
	DstNetworkType        *string  `json:"dst_networkconf_type,omitempty"`  // ADDRv4|NETv4
	DstPort               *string  `json:"dst_port,omitempty"`
	Enabled               *bool    `json:"enabled"`
	ICMPTypename          *string  `json:"icmp_typename"`   // ^$|address-mask-reply|address-mask-request|any|communication-prohibited|destination-unreachable|echo-reply|echo-request|fragmentation-needed|host-precedence-violation|host-prohibited|host-redirect|host-unknown|host-unreachable|ip-header-bad|network-prohibited|network-redirect|network-unknown|network-unreachable|parameter-problem|port-unreachable|precedence-cutoff|protocol-unreachable|redirect|required-option-missing|router-advertisement|router-solicitation|source-quench|source-route-failed|time-exceeded|timestamp-reply|timestamp-request|TOS-host-redirect|TOS-host-unreachable|TOS-network-redirect|TOS-network-unreachable|ttl-zero-during-reassembly|ttl-zero-during-transit
	ICMPv6Typename        *string  `json:"icmpv6_typename"` // ^$|address-unreachable|bad-header|beyond-scope|communication-prohibited|destination-unreachable|echo-reply|echo-request|failed-policy|neighbor-advertisement|neighbor-solicitation|no-route|packet-too-big|parameter-problem|port-unreachable|redirect|reject-route|router-advertisement|router-solicitation|time-exceeded|ttl-zero-during-reassembly|ttl-zero-during-transit|unknown-header-type|unknown-option
	IPSec                 *string  `json:"ipsec"`           // match-ipsec|match-none|^$
	Logging               *bool    `json:"logging"`
	Name                  *string  `json:"name,omitempty"` // .{1,128}
	Protocol              *string  `json:"protocol"`       // ^$|all|([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])|tcp_udp|ah|ax.25|dccp|ddp|egp|eigrp|encap|esp|etherip|fc|ggp|gre|hip|hmp|icmp|idpr-cmtp|idrp|igmp|igp|ip|ipcomp|ipencap|ipip|ipv6|ipv6-frag|ipv6-icmp|ipv6-nonxt|ipv6-opts|ipv6-route|isis|iso-tp4|l2tp|manet|mobility-header|mpls-in-ip|ospf|pim|pup|rdp|rohc|rspf|rsvp|sctp|shim6|skip|st|tcp|udp|udplite|vmtp|vrrp|wesp|xns-idp|xtp
	ProtocolMatchExcepted *bool    `json:"protocol_match_excepted"`
	ProtocolV6            *string  `json:"protocol_v6"`                  // ^$|([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])|ah|all|dccp|eigrp|esp|gre|icmpv6|ipcomp|ipv6|ipv6-frag|ipv6-icmp|ipv6-nonxt|ipv6-opts|ipv6-route|isis|l2tp|manet|mobility-header|mpls-in-ip|ospf|pim|rsvp|sctp|shim6|tcp|tcp_udp|udp|vrrp
	RuleIndex             *int64   `json:"rule_index,omitempty"`         // 2[0-9]{3,4}|4[0-9]{3,4}
	Ruleset               *string  `json:"ruleset"`                      // WAN_IN|WAN_OUT|WAN_LOCAL|LAN_IN|LAN_OUT|LAN_LOCAL|GUEST_IN|GUEST_OUT|GUEST_LOCAL|WANv6_IN|WANv6_OUT|WANv6_LOCAL|LANv6_IN|LANv6_OUT|LANv6_LOCAL|GUESTv6_IN|GUESTv6_OUT|GUESTv6_LOCAL
	SettingPreference     *string  `json:"setting_preference,omitempty"` // auto|manual
	SrcAddress            *string  `json:"src_address,omitempty"`
	SrcAddressIPV6        *string  `json:"src_address_ipv6,omitempty"`
	SrcFirewallGroupIDs   []string `json:"src_firewallgroup_ids,omitempty"` // [\d\w-]+
	SrcMACAddress         *string  `json:"src_mac_address"`                 // ^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$|^$
	SrcNetworkID          *string  `json:"src_networkconf_id"`              // [\d\w-]+|^$
	SrcNetworkType        *string  `json:"src_networkconf_type,omitempty"`  // ADDRv4|NETv4
	SrcPort               *string  `json:"src_port,omitempty"`
	StateEstablished      *bool    `json:"state_established"`
	StateInvalid          *bool    `json:"state_invalid"`
	StateNew              *bool    `json:"state_new"`
	StateRelated          *bool    `json:"state_related"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src FirewallRule) MarshalJSON() ([]byte, error) {
	type Alias FirewallRule
	src.Action = orZero(src.Action)
	src.DstAddress = nonZero(src.DstAddress)
	src.DstAddressIPV6 = nonZero(src.DstAddressIPV6)
	src.DstNetworkID = orZero(src.DstNetworkID)
	src.DstNetworkType = nonZero(src.DstNetworkType)
	src.DstPort = nonZero(src.DstPort)
	src.Enabled = orZero(src.Enabled)
	src.ICMPTypename = orZero(src.ICMPTypename)
	src.ICMPv6Typename = orZero(src.ICMPv6Typename)
	src.IPSec = orZero(src.IPSec)
	src.Logging = orZero(src.Logging)
	src.Name = nonZero(src.Name)
	src.Protocol = orZero(src.Protocol)
	src.ProtocolMatchExcepted = orZero(src.ProtocolMatchExcepted)
	src.ProtocolV6 = orZero(src.ProtocolV6)
	src.Ruleset = orZero(src.Ruleset)
	src.SettingPreference = nonZero(src.SettingPreference)
	src.SrcAddress = nonZero(src.SrcAddress)
	src.SrcAddressIPV6 = nonZero(src.SrcAddressIPV6)
	src.SrcMACAddress = orZero(src.SrcMACAddress)
	src.SrcNetworkID = orZero(src.SrcNetworkID)
	src.SrcNetworkType = nonZero(src.SrcNetworkType)
	src.SrcPort = nonZero(src.SrcPort)
	src.StateEstablished = orZero(src.StateEstablished)
	src.StateInvalid = orZero(src.StateInvalid)
	src.StateNew = orZero(src.StateNew)
	src.StateRelated = orZero(src.StateRelated)
	return json.Marshal((*Alias)(&src))
}

func (dst *FirewallRule) UnmarshalJSON(b []byte) error {
	type Alias FirewallRule
	aux := &struct {
		Protocol   *types.Number `json:"protocol"`
		ProtocolV6 *types.Number `json:"protocol_v6"`
		RuleIndex  *types.Number `json:"rule_index"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.Protocol != nil {
		dst.Protocol = new(aux.Protocol.String())
	}
	if aux.ProtocolV6 != nil {
		dst.ProtocolV6 = new(aux.ProtocolV6.String())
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

func (c *ApiClient) ListFirewallRule(ctx context.Context, site string) ([]FirewallRule, error) {
	return envelopeList[FirewallRule](ctx, c, fmt.Sprintf("api/s/%s/rest/firewallrule", site))
}

func (c *ApiClient) GetFirewallRule(ctx context.Context, site string, id string) (*FirewallRule, error) {
	return envelopeOne[FirewallRule](ctx, c, http.MethodGet, fmt.Sprintf("api/s/%s/rest/firewallrule/%s", site, id), nil)
}

func (c *ApiClient) DeleteFirewallRule(ctx context.Context, site string, id string) error {
	return deleteResource(ctx, c, fmt.Sprintf("api/s/%s/rest/firewallrule/%s", site, id))
}

func (c *ApiClient) CreateFirewallRule(ctx context.Context, site string, d *FirewallRule) (*FirewallRule, error) {
	return envelopeCreate(ctx, c, http.MethodPost, fmt.Sprintf("api/s/%s/rest/firewallrule", site), d, func(v *FirewallRule) string { return v.ID })
}

// UpdateFirewallRuleFields writes only the named wire fields and leaves
// the rest of the stored object untouched. Use it when the caller models some
// of the object rather than all of it: an unnamed field keeps its stored
// value, where a full write would assert this struct's zero value for it.
// See maskedBody for how the named fields become the request body.
func (c *ApiClient) UpdateFirewallRuleFields(ctx context.Context, site string, d *FirewallRule, fields ...string) (*FirewallRule, error) {
	return envelopeMasked(ctx, c, fmt.Sprintf("api/s/%s/rest/firewallrule/%s", site, d.ID), d, fields, func() (*FirewallRule, error) { return c.GetFirewallRule(ctx, site, d.ID) })
}

func (c *ApiClient) UpdateFirewallRule(ctx context.Context, site string, d *FirewallRule) (*FirewallRule, error) {
	return envelopeUpdate(ctx, c, fmt.Sprintf("api/s/%s/rest/firewallrule/%s", site, d.ID), d, func() (*FirewallRule, error) { return c.GetFirewallRule(ctx, site, d.ID) })
}

// FirewallRulePatch is a partial write of FirewallRule: unset fields are not sent.
type FirewallRulePatch struct {
	Action                Opt[string]      `json:"action,omitzero"` // drop|reject|accept
	DstAddress            Opt[string]      `json:"dst_address,omitzero"`
	DstAddressIPV6        Opt[string]      `json:"dst_address_ipv6,omitzero"`
	DstFirewallGroupIDs   OptSlice[string] `json:"dst_firewallgroup_ids,omitzero"` // [\d\w-]+
	DstNetworkID          Opt[string]      `json:"dst_networkconf_id,omitzero"`    // [\d\w-]+|^$
	DstNetworkType        Opt[string]      `json:"dst_networkconf_type,omitzero"`  // ADDRv4|NETv4
	DstPort               Opt[string]      `json:"dst_port,omitzero"`
	Enabled               Opt[bool]        `json:"enabled,omitzero"`
	ICMPTypename          Opt[string]      `json:"icmp_typename,omitzero"`   // ^$|address-mask-reply|address-mask-request|any|communication-prohibited|destination-unreachable|echo-reply|echo-request|fragmentation-needed|host-precedence-violation|host-prohibited|host-redirect|host-unknown|host-unreachable|ip-header-bad|network-prohibited|network-redirect|network-unknown|network-unreachable|parameter-problem|port-unreachable|precedence-cutoff|protocol-unreachable|redirect|required-option-missing|router-advertisement|router-solicitation|source-quench|source-route-failed|time-exceeded|timestamp-reply|timestamp-request|TOS-host-redirect|TOS-host-unreachable|TOS-network-redirect|TOS-network-unreachable|ttl-zero-during-reassembly|ttl-zero-during-transit
	ICMPv6Typename        Opt[string]      `json:"icmpv6_typename,omitzero"` // ^$|address-unreachable|bad-header|beyond-scope|communication-prohibited|destination-unreachable|echo-reply|echo-request|failed-policy|neighbor-advertisement|neighbor-solicitation|no-route|packet-too-big|parameter-problem|port-unreachable|redirect|reject-route|router-advertisement|router-solicitation|time-exceeded|ttl-zero-during-reassembly|ttl-zero-during-transit|unknown-header-type|unknown-option
	IPSec                 Opt[string]      `json:"ipsec,omitzero"`           // match-ipsec|match-none|^$
	Logging               Opt[bool]        `json:"logging,omitzero"`
	Name                  Opt[string]      `json:"name,omitzero"`     // .{1,128}
	Protocol              Opt[string]      `json:"protocol,omitzero"` // ^$|all|([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])|tcp_udp|ah|ax.25|dccp|ddp|egp|eigrp|encap|esp|etherip|fc|ggp|gre|hip|hmp|icmp|idpr-cmtp|idrp|igmp|igp|ip|ipcomp|ipencap|ipip|ipv6|ipv6-frag|ipv6-icmp|ipv6-nonxt|ipv6-opts|ipv6-route|isis|iso-tp4|l2tp|manet|mobility-header|mpls-in-ip|ospf|pim|pup|rdp|rohc|rspf|rsvp|sctp|shim6|skip|st|tcp|udp|udplite|vmtp|vrrp|wesp|xns-idp|xtp
	ProtocolMatchExcepted Opt[bool]        `json:"protocol_match_excepted,omitzero"`
	ProtocolV6            Opt[string]      `json:"protocol_v6,omitzero"`        // ^$|([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])|ah|all|dccp|eigrp|esp|gre|icmpv6|ipcomp|ipv6|ipv6-frag|ipv6-icmp|ipv6-nonxt|ipv6-opts|ipv6-route|isis|l2tp|manet|mobility-header|mpls-in-ip|ospf|pim|rsvp|sctp|shim6|tcp|tcp_udp|udp|vrrp
	RuleIndex             Opt[int64]       `json:"rule_index,omitzero"`         // 2[0-9]{3,4}|4[0-9]{3,4}
	Ruleset               Opt[string]      `json:"ruleset,omitzero"`            // WAN_IN|WAN_OUT|WAN_LOCAL|LAN_IN|LAN_OUT|LAN_LOCAL|GUEST_IN|GUEST_OUT|GUEST_LOCAL|WANv6_IN|WANv6_OUT|WANv6_LOCAL|LANv6_IN|LANv6_OUT|LANv6_LOCAL|GUESTv6_IN|GUESTv6_OUT|GUESTv6_LOCAL
	SettingPreference     Opt[string]      `json:"setting_preference,omitzero"` // auto|manual
	SrcAddress            Opt[string]      `json:"src_address,omitzero"`
	SrcAddressIPV6        Opt[string]      `json:"src_address_ipv6,omitzero"`
	SrcFirewallGroupIDs   OptSlice[string] `json:"src_firewallgroup_ids,omitzero"` // [\d\w-]+
	SrcMACAddress         Opt[string]      `json:"src_mac_address,omitzero"`       // ^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$|^$
	SrcNetworkID          Opt[string]      `json:"src_networkconf_id,omitzero"`    // [\d\w-]+|^$
	SrcNetworkType        Opt[string]      `json:"src_networkconf_type,omitzero"`  // ADDRv4|NETv4
	SrcPort               Opt[string]      `json:"src_port,omitzero"`
	StateEstablished      Opt[bool]        `json:"state_established,omitzero"`
	StateInvalid          Opt[bool]        `json:"state_invalid,omitzero"`
	StateNew              Opt[bool]        `json:"state_new,omitzero"`
	StateRelated          Opt[bool]        `json:"state_related,omitzero"`
}

// PatchFirewallRule writes only the fields set in p; the controller keeps the rest.
// A set object or array is sent whole, and Delete() is refused.
func (c *ApiClient) PatchFirewallRule(ctx context.Context, site, id string, p *FirewallRulePatch) (*FirewallRule, error) {
	return mergePut(ctx, c, fmt.Sprintf("api/s/%s/rest/firewallrule/%s", site, id), p, func(ctx context.Context) (*FirewallRule, error) {
		return c.GetFirewallRule(ctx, site, id)
	})
}
