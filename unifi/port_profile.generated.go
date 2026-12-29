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

type PortProfile struct {
	ID     string `json:"_id,omitempty"`
	SiteID string `json:"site_id,omitempty"`

	Hidden   bool   `json:"attr_hidden,omitempty"`
	HiddenID string `json:"attr_hidden_id,omitempty"`
	NoDelete bool   `json:"attr_no_delete,omitempty"`
	NoEdit   bool   `json:"attr_no_edit,omitempty"`

	Autoneg   *bool   `json:"autoneg,omitempty"`
	Dot1XCtrl *string `json:"dot1x_ctrl,omitempty"` // auto|force_authorized|force_unauthorized|mac_based|multi_host|identity
	// Only on UniFi Network 11.1.61 and later.
	Dot1XIDentityScope *string `json:"dot1x_identity_scope,omitempty"` // all|users|user_groups
	// Only on UniFi Network 11.1.61 and later.
	Dot1XIDentityUlpUserGroupIDs []string `json:"dot1x_identity_ulp_user_group_ids,omitempty"`
	// Only on UniFi Network 11.1.61 and later.
	Dot1XIDentityUlpUserIDs      []string               `json:"dot1x_identity_ulp_user_ids,omitempty"`
	Dot1XIDleTimeout             *int64                 `json:"dot1x_idle_timeout,omitempty"` // [0-9]|[1-9][0-9]{1,3}|[1-5][0-9]{4}|6[0-4][0-9]{3}|65[0-4][0-9]{2}|655[0-2][0-9]|6553[0-5]
	EeeEnabled                   *bool                  `json:"eee_enabled"`
	EgressRateLimitKbps          *int64                 `json:"egress_rate_limit_kbps,omitempty"` // 6[4-9]|[7-9][0-9]|[1-9][0-9]{2,6}
	EgressRateLimitKbpsEnabled   *bool                  `json:"egress_rate_limit_kbps_enabled"`
	ExcludedNetworkIDs           []string               `json:"excluded_networkconf_ids,omitempty"`
	FecMode                      *string                `json:"fec_mode,omitempty"` // rs-fec|fc-fec|default|disabled
	FlowControlEnabled           *bool                  `json:"flow_control_enabled"`
	Forward                      *string                `json:"forward,omitempty"` // all|native|customize|disabled
	FullDuplex                   *bool                  `json:"full_duplex"`
	Isolation                    *bool                  `json:"isolation"`
	LdStatus                     *bool                  `json:"ld_status"`
	LinkDebounce                 *int64                 `json:"link_debounce,omitempty"` // 0|[1-9]00|[1-4][0-9]00|5000
	LinkDebounceAuto             *bool                  `json:"link_debounce_auto"`
	LldpmedEnabled               *bool                  `json:"lldpmed_enabled"`
	LldpmedNotifyEnabled         *bool                  `json:"lldpmed_notify_enabled"`
	MulticastRouterMode          *string                `json:"multicast_router_mode,omitempty"` // ALL|CUSTOM|NONE
	MulticastRouterNetworkIDs    []string               `json:"multicast_router_networkconf_ids,omitempty"`
	NATiveNetworkID              *string                `json:"native_networkconf_id,omitempty"`
	Name                         *string                `json:"name,omitempty"`
	OpMode                       *string                `json:"op_mode,omitempty"`  // switch
	PoeMode                      *string                `json:"poe_mode,omitempty"` // auto|off
	PortKeepaliveEnabled         *bool                  `json:"port_keepalive_enabled"`
	PortSecurityEnabled          *bool                  `json:"port_security_enabled"`
	PortSecurityMACAddress       []string               `json:"port_security_mac_address,omitempty"` // ^([0-9A-Fa-f]{2}[:]){5}([0-9A-Fa-f]{2})$
	PrecisionTimeProtocolEnabled *bool                  `json:"precision_time_protocol_enabled"`
	PriorityQueue1Level          *int64                 `json:"priority_queue1_level,omitempty"` // [0-9]|[1-9][0-9]|100
	PriorityQueue2Level          *int64                 `json:"priority_queue2_level,omitempty"` // [0-9]|[1-9][0-9]|100
	PriorityQueue3Level          *int64                 `json:"priority_queue3_level,omitempty"` // [0-9]|[1-9][0-9]|100
	PriorityQueue4Level          *int64                 `json:"priority_queue4_level,omitempty"` // [0-9]|[1-9][0-9]|100
	QOSProfile                   *PortProfileQOSProfile `json:"qos_profile,omitempty"`
	SettingPreference            *string                `json:"setting_preference,omitempty"` // auto|manual
	Speed                        *int64                 `json:"speed,omitempty"`              // 10|100|1000|2500|5000|10000|20000|25000|40000|50000|100000
	StablePortEnabled            *bool                  `json:"stable_port_enabled"`
	StormctrlBroadcastastEnabled *bool                  `json:"stormctrl_bcast_enabled"`
	StormctrlBroadcastastLevel   *int64                 `json:"stormctrl_bcast_level,omitempty"` // [0-9]|[1-9][0-9]|100
	StormctrlBroadcastastRate    *int64                 `json:"stormctrl_bcast_rate,omitempty"`  // [0-9]|[1-9][0-9]{1,6}|1[0-3][0-9]{6}|14[0-7][0-9]{5}|148[0-7][0-9]{4}|14880000
	StormctrlMcastEnabled        *bool                  `json:"stormctrl_mcast_enabled"`
	StormctrlMcastLevel          *int64                 `json:"stormctrl_mcast_level,omitempty"` // [0-9]|[1-9][0-9]|100
	StormctrlMcastRate           *int64                 `json:"stormctrl_mcast_rate,omitempty"`  // [0-9]|[1-9][0-9]{1,6}|1[0-3][0-9]{6}|14[0-7][0-9]{5}|148[0-7][0-9]{4}|14880000
	StormctrlType                *string                `json:"stormctrl_type,omitempty"`        // level|rate
	StormctrlUcastEnabled        *bool                  `json:"stormctrl_ucast_enabled"`
	StormctrlUcastLevel          *int64                 `json:"stormctrl_ucast_level,omitempty"` // [0-9]|[1-9][0-9]|100
	StormctrlUcastRate           *int64                 `json:"stormctrl_ucast_rate,omitempty"`  // [0-9]|[1-9][0-9]{1,6}|1[0-3][0-9]{6}|14[0-7][0-9]{5}|148[0-7][0-9]{4}|14880000
	StpBpduGuardEnabled          *bool                  `json:"stp_bpdu_guard_enabled"`
	StpEdgeState                 *string                `json:"stp_edge_state,omitempty"` // enabled|disabled
	StpPortMode                  *bool                  `json:"stp_port_mode"`
	StpUplink                    *bool                  `json:"stp_uplink"`
	TaggedVLANMgmt               *string                `json:"tagged_vlan_mgmt,omitempty"` // auto|block_all|custom
	VoiceNetworkID               *string                `json:"voice_networkconf_id,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src PortProfile) MarshalJSON() ([]byte, error) {
	type Alias PortProfile
	src.Dot1XCtrl = nonZero(src.Dot1XCtrl)
	src.Dot1XIDentityScope = nonZero(src.Dot1XIDentityScope)
	src.EeeEnabled = orZero(src.EeeEnabled)
	src.EgressRateLimitKbpsEnabled = orZero(src.EgressRateLimitKbpsEnabled)
	src.FecMode = nonZero(src.FecMode)
	src.FlowControlEnabled = orZero(src.FlowControlEnabled)
	src.Forward = nonZero(src.Forward)
	src.FullDuplex = orZero(src.FullDuplex)
	src.Isolation = orZero(src.Isolation)
	src.LdStatus = orZero(src.LdStatus)
	src.LinkDebounceAuto = orZero(src.LinkDebounceAuto)
	src.LldpmedEnabled = orZero(src.LldpmedEnabled)
	src.LldpmedNotifyEnabled = orZero(src.LldpmedNotifyEnabled)
	src.MulticastRouterMode = nonZero(src.MulticastRouterMode)
	src.NATiveNetworkID = nonZero(src.NATiveNetworkID)
	src.Name = nonZero(src.Name)
	src.OpMode = nonZero(src.OpMode)
	src.PoeMode = nonZero(src.PoeMode)
	src.PortKeepaliveEnabled = orZero(src.PortKeepaliveEnabled)
	src.PortSecurityEnabled = orZero(src.PortSecurityEnabled)
	src.PrecisionTimeProtocolEnabled = orZero(src.PrecisionTimeProtocolEnabled)
	src.SettingPreference = nonZero(src.SettingPreference)
	src.StablePortEnabled = orZero(src.StablePortEnabled)
	src.StormctrlBroadcastastEnabled = orZero(src.StormctrlBroadcastastEnabled)
	src.StormctrlMcastEnabled = orZero(src.StormctrlMcastEnabled)
	src.StormctrlType = nonZero(src.StormctrlType)
	src.StormctrlUcastEnabled = orZero(src.StormctrlUcastEnabled)
	src.StpBpduGuardEnabled = orZero(src.StpBpduGuardEnabled)
	src.StpEdgeState = nonZero(src.StpEdgeState)
	src.StpPortMode = orZero(src.StpPortMode)
	src.StpUplink = orZero(src.StpUplink)
	src.TaggedVLANMgmt = nonZero(src.TaggedVLANMgmt)
	src.VoiceNetworkID = nonZero(src.VoiceNetworkID)
	return json.Marshal((*Alias)(&src))
}

func (dst *PortProfile) UnmarshalJSON(b []byte) error {
	type Alias PortProfile
	aux := &struct {
		Dot1XIDleTimeout           *types.Number `json:"dot1x_idle_timeout"`
		EgressRateLimitKbps        *types.Number `json:"egress_rate_limit_kbps"`
		LinkDebounce               *types.Number `json:"link_debounce"`
		PriorityQueue1Level        *types.Number `json:"priority_queue1_level"`
		PriorityQueue2Level        *types.Number `json:"priority_queue2_level"`
		PriorityQueue3Level        *types.Number `json:"priority_queue3_level"`
		PriorityQueue4Level        *types.Number `json:"priority_queue4_level"`
		Speed                      *types.Number `json:"speed"`
		StormctrlBroadcastastLevel *types.Number `json:"stormctrl_bcast_level"`
		StormctrlBroadcastastRate  *types.Number `json:"stormctrl_bcast_rate"`
		StormctrlMcastLevel        *types.Number `json:"stormctrl_mcast_level"`
		StormctrlMcastRate         *types.Number `json:"stormctrl_mcast_rate"`
		StormctrlUcastLevel        *types.Number `json:"stormctrl_ucast_level"`
		StormctrlUcastRate         *types.Number `json:"stormctrl_ucast_rate"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.Dot1XIDleTimeout != nil {
		if val, err := aux.Dot1XIDleTimeout.Int64(); err == nil {
			dst.Dot1XIDleTimeout = &val
		} else if string(*aux.Dot1XIDleTimeout) == "" {
			dst.Dot1XIDleTimeout = new(int64)
		}
	}
	if aux.EgressRateLimitKbps != nil {
		if val, err := aux.EgressRateLimitKbps.Int64(); err == nil {
			dst.EgressRateLimitKbps = &val
		} else if string(*aux.EgressRateLimitKbps) == "" {
			dst.EgressRateLimitKbps = new(int64)
		}
	}
	if aux.LinkDebounce != nil {
		if val, err := aux.LinkDebounce.Int64(); err == nil {
			dst.LinkDebounce = &val
		} else if string(*aux.LinkDebounce) == "" {
			dst.LinkDebounce = new(int64)
		}
	}
	if aux.PriorityQueue1Level != nil {
		if val, err := aux.PriorityQueue1Level.Int64(); err == nil {
			dst.PriorityQueue1Level = &val
		} else if string(*aux.PriorityQueue1Level) == "" {
			dst.PriorityQueue1Level = new(int64)
		}
	}
	if aux.PriorityQueue2Level != nil {
		if val, err := aux.PriorityQueue2Level.Int64(); err == nil {
			dst.PriorityQueue2Level = &val
		} else if string(*aux.PriorityQueue2Level) == "" {
			dst.PriorityQueue2Level = new(int64)
		}
	}
	if aux.PriorityQueue3Level != nil {
		if val, err := aux.PriorityQueue3Level.Int64(); err == nil {
			dst.PriorityQueue3Level = &val
		} else if string(*aux.PriorityQueue3Level) == "" {
			dst.PriorityQueue3Level = new(int64)
		}
	}
	if aux.PriorityQueue4Level != nil {
		if val, err := aux.PriorityQueue4Level.Int64(); err == nil {
			dst.PriorityQueue4Level = &val
		} else if string(*aux.PriorityQueue4Level) == "" {
			dst.PriorityQueue4Level = new(int64)
		}
	}
	if aux.Speed != nil {
		if val, err := aux.Speed.Int64(); err == nil {
			dst.Speed = &val
		} else if string(*aux.Speed) == "" {
			dst.Speed = new(int64)
		}
	}
	if aux.StormctrlBroadcastastLevel != nil {
		if val, err := aux.StormctrlBroadcastastLevel.Int64(); err == nil {
			dst.StormctrlBroadcastastLevel = &val
		} else if string(*aux.StormctrlBroadcastastLevel) == "" {
			dst.StormctrlBroadcastastLevel = new(int64)
		}
	}
	if aux.StormctrlBroadcastastRate != nil {
		if val, err := aux.StormctrlBroadcastastRate.Int64(); err == nil {
			dst.StormctrlBroadcastastRate = &val
		} else if string(*aux.StormctrlBroadcastastRate) == "" {
			dst.StormctrlBroadcastastRate = new(int64)
		}
	}
	if aux.StormctrlMcastLevel != nil {
		if val, err := aux.StormctrlMcastLevel.Int64(); err == nil {
			dst.StormctrlMcastLevel = &val
		} else if string(*aux.StormctrlMcastLevel) == "" {
			dst.StormctrlMcastLevel = new(int64)
		}
	}
	if aux.StormctrlMcastRate != nil {
		if val, err := aux.StormctrlMcastRate.Int64(); err == nil {
			dst.StormctrlMcastRate = &val
		} else if string(*aux.StormctrlMcastRate) == "" {
			dst.StormctrlMcastRate = new(int64)
		}
	}
	if aux.StormctrlUcastLevel != nil {
		if val, err := aux.StormctrlUcastLevel.Int64(); err == nil {
			dst.StormctrlUcastLevel = &val
		} else if string(*aux.StormctrlUcastLevel) == "" {
			dst.StormctrlUcastLevel = new(int64)
		}
	}
	if aux.StormctrlUcastRate != nil {
		if val, err := aux.StormctrlUcastRate.Int64(); err == nil {
			dst.StormctrlUcastRate = &val
		} else if string(*aux.StormctrlUcastRate) == "" {
			dst.StormctrlUcastRate = new(int64)
		}
	}

	return nil
}

type PortProfileQOSMarking struct {
	CosCode          *int64 `json:"cos_code,omitempty"`           // [0-7]
	DscpCode         *int64 `json:"dscp_code,omitempty"`          // 0|8|16|24|32|40|48|56|10|12|14|18|20|22|26|28|30|34|36|38|44|46
	IPPrecedenceCode *int64 `json:"ip_precedence_code,omitempty"` // [0-7]
	Queue            *int64 `json:"queue,omitempty"`              // [0-7]
}

func (dst *PortProfileQOSMarking) UnmarshalJSON(b []byte) error {
	type Alias PortProfileQOSMarking
	aux := &struct {
		CosCode          *types.Number `json:"cos_code"`
		DscpCode         *types.Number `json:"dscp_code"`
		IPPrecedenceCode *types.Number `json:"ip_precedence_code"`
		Queue            *types.Number `json:"queue"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.CosCode != nil {
		if val, err := aux.CosCode.Int64(); err == nil {
			dst.CosCode = &val
		} else if string(*aux.CosCode) == "" {
			dst.CosCode = new(int64)
		}
	}
	if aux.DscpCode != nil {
		if val, err := aux.DscpCode.Int64(); err == nil {
			dst.DscpCode = &val
		} else if string(*aux.DscpCode) == "" {
			dst.DscpCode = new(int64)
		}
	}
	if aux.IPPrecedenceCode != nil {
		if val, err := aux.IPPrecedenceCode.Int64(); err == nil {
			dst.IPPrecedenceCode = &val
		} else if string(*aux.IPPrecedenceCode) == "" {
			dst.IPPrecedenceCode = new(int64)
		}
	}
	if aux.Queue != nil {
		if val, err := aux.Queue.Int64(); err == nil {
			dst.Queue = &val
		} else if string(*aux.Queue) == "" {
			dst.Queue = new(int64)
		}
	}

	return nil
}

type PortProfileQOSMatching struct {
	CosCode          *int64  `json:"cos_code,omitempty"`           // [0-7]
	DscpCode         *int64  `json:"dscp_code,omitempty"`          // [0-9]|[1-5][0-9]|6[0-3]
	DstPort          *int64  `json:"dst_port,omitempty"`           // [0-9]|[1-9][0-9]|[1-9][0-9][0-9]|[1-9][0-9][0-9][0-9]|[1-5][0-9][0-9][0-9][0-9]|6[0-4][0-9][0-9][0-9]|65[0-4][0-9][0-9]|655[0-2][0-9]|6553[0-4]|65535
	IPPrecedenceCode *int64  `json:"ip_precedence_code,omitempty"` // [0-7]
	Protocol         *string `json:"protocol,omitempty"`           // ([0-9]|[1-9][0-9]|1[0-9][0-9]|2[0-4][0-9]|25[0-5])|ah|ax.25|dccp|ddp|egp|eigrp|encap|esp|etherip|fc|ggp|gre|hip|hmp|icmp|idpr-cmtp|idrp|igmp|igp|ip|ipcomp|ipencap|ipip|ipv6|ipv6-frag|ipv6-icmp|ipv6-nonxt|ipv6-opts|ipv6-route|isis|iso-tp4|l2tp|manet|mobility-header|mpls-in-ip|ospf|pim|pup|rdp|rohc|rspf|rsvp|sctp|shim6|skip|st|tcp|udp|udplite|vmtp|vrrp|wesp|xns-idp|xtp
	SrcPort          *int64  `json:"src_port,omitempty"`           // [0-9]|[1-9][0-9]|[1-9][0-9][0-9]|[1-9][0-9][0-9][0-9]|[1-5][0-9][0-9][0-9][0-9]|6[0-4][0-9][0-9][0-9]|65[0-4][0-9][0-9]|655[0-2][0-9]|6553[0-4]|65535
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src PortProfileQOSMatching) MarshalJSON() ([]byte, error) {
	type Alias PortProfileQOSMatching
	src.Protocol = nonZero(src.Protocol)
	return json.Marshal((*Alias)(&src))
}

func (dst *PortProfileQOSMatching) UnmarshalJSON(b []byte) error {
	type Alias PortProfileQOSMatching
	aux := &struct {
		CosCode          *types.Number `json:"cos_code"`
		DscpCode         *types.Number `json:"dscp_code"`
		DstPort          *types.Number `json:"dst_port"`
		IPPrecedenceCode *types.Number `json:"ip_precedence_code"`
		Protocol         *types.Number `json:"protocol"`
		SrcPort          *types.Number `json:"src_port"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.CosCode != nil {
		if val, err := aux.CosCode.Int64(); err == nil {
			dst.CosCode = &val
		} else if string(*aux.CosCode) == "" {
			dst.CosCode = new(int64)
		}
	}
	if aux.DscpCode != nil {
		if val, err := aux.DscpCode.Int64(); err == nil {
			dst.DscpCode = &val
		} else if string(*aux.DscpCode) == "" {
			dst.DscpCode = new(int64)
		}
	}
	if aux.DstPort != nil {
		if val, err := aux.DstPort.Int64(); err == nil {
			dst.DstPort = &val
		} else if string(*aux.DstPort) == "" {
			dst.DstPort = new(int64)
		}
	}
	if aux.IPPrecedenceCode != nil {
		if val, err := aux.IPPrecedenceCode.Int64(); err == nil {
			dst.IPPrecedenceCode = &val
		} else if string(*aux.IPPrecedenceCode) == "" {
			dst.IPPrecedenceCode = new(int64)
		}
	}
	if aux.Protocol != nil {
		dst.Protocol = new(aux.Protocol.String())
	}
	if aux.SrcPort != nil {
		if val, err := aux.SrcPort.Int64(); err == nil {
			dst.SrcPort = &val
		} else if string(*aux.SrcPort) == "" {
			dst.SrcPort = new(int64)
		}
	}

	return nil
}

type PortProfileQOSPolicies struct {
	QOSMarking  *PortProfileQOSMarking  `json:"qos_marking,omitempty"`
	QOSMatching *PortProfileQOSMatching `json:"qos_matching,omitempty"`
}

func (dst *PortProfileQOSPolicies) UnmarshalJSON(b []byte) error {
	type Alias PortProfileQOSPolicies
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

type PortProfileQOSProfile struct {
	QOSPolicies    []PortProfileQOSPolicies `json:"qos_policies,omitempty"`
	QOSProfileMode *string                  `json:"qos_profile_mode,omitempty"` // custom|unifi_play|aes67_audio|crestron_audio_video|dante_audio|ndi_aes67_audio|ndi_dante_audio|qsys_audio_video|qsys_video_dante_audio|sdvoe_aes67_audio|sdvoe_dante_audio|shure_audio
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src PortProfileQOSProfile) MarshalJSON() ([]byte, error) {
	type Alias PortProfileQOSProfile
	src.QOSProfileMode = nonZero(src.QOSProfileMode)
	return json.Marshal((*Alias)(&src))
}

func (dst *PortProfileQOSProfile) UnmarshalJSON(b []byte) error {
	type Alias PortProfileQOSProfile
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

func (c *ApiClient) ListPortProfile(ctx context.Context, site string) ([]PortProfile, error) {
	return envelopeList[PortProfile](ctx, c, fmt.Sprintf("api/s/%s/rest/portconf", site))
}

func (c *ApiClient) GetPortProfile(ctx context.Context, site string, id string) (*PortProfile, error) {
	return envelopeOne[PortProfile](ctx, c, http.MethodGet, fmt.Sprintf("api/s/%s/rest/portconf/%s", site, id), nil)
}

func (c *ApiClient) DeletePortProfile(ctx context.Context, site string, id string) error {
	return deleteResource(ctx, c, fmt.Sprintf("api/s/%s/rest/portconf/%s", site, id))
}

func (c *ApiClient) CreatePortProfile(ctx context.Context, site string, d *PortProfile) (*PortProfile, error) {
	return envelopeCreate(ctx, c, http.MethodPost, fmt.Sprintf("api/s/%s/rest/portconf", site), d, func(v *PortProfile) string { return v.ID })
}

// UpdatePortProfileFields writes only the named wire fields and leaves
// the rest of the stored object untouched. Use it when the caller models some
// of the object rather than all of it: an unnamed field keeps its stored
// value, where a full write would assert this struct's zero value for it.
// See maskedBody for how the named fields become the request body.
func (c *ApiClient) UpdatePortProfileFields(ctx context.Context, site string, d *PortProfile, fields ...string) (*PortProfile, error) {
	return envelopeMasked(ctx, c, fmt.Sprintf("api/s/%s/rest/portconf/%s", site, d.ID), d, fields, func() (*PortProfile, error) { return c.GetPortProfile(ctx, site, d.ID) })
}

func (c *ApiClient) UpdatePortProfile(ctx context.Context, site string, d *PortProfile) (*PortProfile, error) {
	return envelopeUpdate(ctx, c, fmt.Sprintf("api/s/%s/rest/portconf/%s", site, d.ID), d, func() (*PortProfile, error) { return c.GetPortProfile(ctx, site, d.ID) })
}

// PortProfilePatch is a partial write of PortProfile: unset fields are not sent.
type PortProfilePatch struct {
	Autoneg   Opt[bool]   `json:"autoneg,omitzero"`
	Dot1XCtrl Opt[string] `json:"dot1x_ctrl,omitzero"` // auto|force_authorized|force_unauthorized|mac_based|multi_host|identity
	// Only on UniFi Network 11.1.61 and later.
	Dot1XIDentityScope Opt[string] `json:"dot1x_identity_scope,omitzero"` // all|users|user_groups
	// Only on UniFi Network 11.1.61 and later.
	Dot1XIDentityUlpUserGroupIDs OptSlice[string] `json:"dot1x_identity_ulp_user_group_ids,omitzero"`
	// Only on UniFi Network 11.1.61 and later.
	Dot1XIDentityUlpUserIDs      OptSlice[string]           `json:"dot1x_identity_ulp_user_ids,omitzero"`
	Dot1XIDleTimeout             Opt[int64]                 `json:"dot1x_idle_timeout,omitzero"` // [0-9]|[1-9][0-9]{1,3}|[1-5][0-9]{4}|6[0-4][0-9]{3}|65[0-4][0-9]{2}|655[0-2][0-9]|6553[0-5]
	EeeEnabled                   Opt[bool]                  `json:"eee_enabled,omitzero"`
	EgressRateLimitKbps          Opt[int64]                 `json:"egress_rate_limit_kbps,omitzero"` // 6[4-9]|[7-9][0-9]|[1-9][0-9]{2,6}
	EgressRateLimitKbpsEnabled   Opt[bool]                  `json:"egress_rate_limit_kbps_enabled,omitzero"`
	ExcludedNetworkIDs           OptSlice[string]           `json:"excluded_networkconf_ids,omitzero"`
	FecMode                      Opt[string]                `json:"fec_mode,omitzero"` // rs-fec|fc-fec|default|disabled
	FlowControlEnabled           Opt[bool]                  `json:"flow_control_enabled,omitzero"`
	Forward                      Opt[string]                `json:"forward,omitzero"` // all|native|customize|disabled
	FullDuplex                   Opt[bool]                  `json:"full_duplex,omitzero"`
	Isolation                    Opt[bool]                  `json:"isolation,omitzero"`
	LdStatus                     Opt[bool]                  `json:"ld_status,omitzero"`
	LinkDebounce                 Opt[int64]                 `json:"link_debounce,omitzero"` // 0|[1-9]00|[1-4][0-9]00|5000
	LinkDebounceAuto             Opt[bool]                  `json:"link_debounce_auto,omitzero"`
	LldpmedEnabled               Opt[bool]                  `json:"lldpmed_enabled,omitzero"`
	LldpmedNotifyEnabled         Opt[bool]                  `json:"lldpmed_notify_enabled,omitzero"`
	MulticastRouterMode          Opt[string]                `json:"multicast_router_mode,omitzero"` // ALL|CUSTOM|NONE
	MulticastRouterNetworkIDs    OptSlice[string]           `json:"multicast_router_networkconf_ids,omitzero"`
	NATiveNetworkID              Opt[string]                `json:"native_networkconf_id,omitzero"`
	Name                         Opt[string]                `json:"name,omitzero"`
	OpMode                       Opt[string]                `json:"op_mode,omitzero"`  // switch
	PoeMode                      Opt[string]                `json:"poe_mode,omitzero"` // auto|off
	PortKeepaliveEnabled         Opt[bool]                  `json:"port_keepalive_enabled,omitzero"`
	PortSecurityEnabled          Opt[bool]                  `json:"port_security_enabled,omitzero"`
	PortSecurityMACAddress       OptSlice[string]           `json:"port_security_mac_address,omitzero"` // ^([0-9A-Fa-f]{2}[:]){5}([0-9A-Fa-f]{2})$
	PrecisionTimeProtocolEnabled Opt[bool]                  `json:"precision_time_protocol_enabled,omitzero"`
	PriorityQueue1Level          Opt[int64]                 `json:"priority_queue1_level,omitzero"` // [0-9]|[1-9][0-9]|100
	PriorityQueue2Level          Opt[int64]                 `json:"priority_queue2_level,omitzero"` // [0-9]|[1-9][0-9]|100
	PriorityQueue3Level          Opt[int64]                 `json:"priority_queue3_level,omitzero"` // [0-9]|[1-9][0-9]|100
	PriorityQueue4Level          Opt[int64]                 `json:"priority_queue4_level,omitzero"` // [0-9]|[1-9][0-9]|100
	QOSProfile                   Opt[PortProfileQOSProfile] `json:"qos_profile,omitzero"`
	SettingPreference            Opt[string]                `json:"setting_preference,omitzero"` // auto|manual
	Speed                        Opt[int64]                 `json:"speed,omitzero"`              // 10|100|1000|2500|5000|10000|20000|25000|40000|50000|100000
	StablePortEnabled            Opt[bool]                  `json:"stable_port_enabled,omitzero"`
	StormctrlBroadcastastEnabled Opt[bool]                  `json:"stormctrl_bcast_enabled,omitzero"`
	StormctrlBroadcastastLevel   Opt[int64]                 `json:"stormctrl_bcast_level,omitzero"` // [0-9]|[1-9][0-9]|100
	StormctrlBroadcastastRate    Opt[int64]                 `json:"stormctrl_bcast_rate,omitzero"`  // [0-9]|[1-9][0-9]{1,6}|1[0-3][0-9]{6}|14[0-7][0-9]{5}|148[0-7][0-9]{4}|14880000
	StormctrlMcastEnabled        Opt[bool]                  `json:"stormctrl_mcast_enabled,omitzero"`
	StormctrlMcastLevel          Opt[int64]                 `json:"stormctrl_mcast_level,omitzero"` // [0-9]|[1-9][0-9]|100
	StormctrlMcastRate           Opt[int64]                 `json:"stormctrl_mcast_rate,omitzero"`  // [0-9]|[1-9][0-9]{1,6}|1[0-3][0-9]{6}|14[0-7][0-9]{5}|148[0-7][0-9]{4}|14880000
	StormctrlType                Opt[string]                `json:"stormctrl_type,omitzero"`        // level|rate
	StormctrlUcastEnabled        Opt[bool]                  `json:"stormctrl_ucast_enabled,omitzero"`
	StormctrlUcastLevel          Opt[int64]                 `json:"stormctrl_ucast_level,omitzero"` // [0-9]|[1-9][0-9]|100
	StormctrlUcastRate           Opt[int64]                 `json:"stormctrl_ucast_rate,omitzero"`  // [0-9]|[1-9][0-9]{1,6}|1[0-3][0-9]{6}|14[0-7][0-9]{5}|148[0-7][0-9]{4}|14880000
	StpBpduGuardEnabled          Opt[bool]                  `json:"stp_bpdu_guard_enabled,omitzero"`
	StpEdgeState                 Opt[string]                `json:"stp_edge_state,omitzero"` // enabled|disabled
	StpPortMode                  Opt[bool]                  `json:"stp_port_mode,omitzero"`
	StpUplink                    Opt[bool]                  `json:"stp_uplink,omitzero"`
	TaggedVLANMgmt               Opt[string]                `json:"tagged_vlan_mgmt,omitzero"` // auto|block_all|custom
	VoiceNetworkID               Opt[string]                `json:"voice_networkconf_id,omitzero"`
}

// PatchPortProfile writes only the fields set in p; the controller keeps the rest.
// A set object or array is sent whole, and Delete() is refused.
func (c *ApiClient) PatchPortProfile(ctx context.Context, site, id string, p *PortProfilePatch) (*PortProfile, error) {
	return mergePut(ctx, c, fmt.Sprintf("api/s/%s/rest/portconf/%s", site, id), p, func(ctx context.Context) (*PortProfile, error) {
		return c.GetPortProfile(ctx, site, id)
	})
}
