// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"errors"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type GlobalSwitch struct {
	BaseSetting

	AclDeviceIsolation             []string                            `json:"acl_device_isolation,omitempty"`
	AclL3Isolation                 []SettingGlobalSwitchAclL3Isolation `json:"acl_l3_isolation,omitempty"`
	AutoStpEdgeDetectionEnabled    *bool                               `json:"auto_stp_edge_detection_enabled"`
	DHCPSnoop                      *bool                               `json:"dhcp_snoop"`
	Dot1XFallbackNetworkID         *string                             `json:"dot1x_fallback_networkconf_id,omitempty"` // [\d\w-]+|
	Dot1XPortctrlEnabled           *bool                               `json:"dot1x_portctrl_enabled"`
	FloodKnownProtocols            *bool                               `json:"flood_known_protocols"`
	FlowctrlEnabled                *bool                               `json:"flowctrl_enabled"`
	ForwardUnknownMcastRouterPorts *bool                               `json:"forward_unknown_mcast_router_ports"`
	JumboframeEnabled              *bool                               `json:"jumboframe_enabled"`
	LinkDebounce                   *int64                              `json:"link_debounce,omitempty"`          // 0|[1-9]00|[1-4][0-9]00|5000
	PoeStagingDelayMsec            *int64                              `json:"poe_staging_delay_msec,omitempty"` // 0|200|400|600|800|1000|1200|1400|1600|1800|2000
	// Only on UniFi Network 11.1.61 and later.
	PortAutomationIDentificationWaitMinutes *int64   `json:"port_automation_identification_wait_minutes,omitempty"` // [1-9]|[1-5][0-9]|60
	RADIUSProfileID                         *string  `json:"radiusprofile_id,omitempty"`
	StpVersion                              *string  `json:"stp_version,omitempty"`       // stp|rstp|disabled
	SwitchExclusions                        []string `json:"switch_exclusions,omitempty"` // ^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src GlobalSwitch) MarshalJSON() ([]byte, error) {
	type Alias GlobalSwitch
	src.AutoStpEdgeDetectionEnabled = orZero(src.AutoStpEdgeDetectionEnabled)
	src.DHCPSnoop = orZero(src.DHCPSnoop)
	src.Dot1XFallbackNetworkID = nonZero(src.Dot1XFallbackNetworkID)
	src.Dot1XPortctrlEnabled = orZero(src.Dot1XPortctrlEnabled)
	src.FloodKnownProtocols = orZero(src.FloodKnownProtocols)
	src.FlowctrlEnabled = orZero(src.FlowctrlEnabled)
	src.ForwardUnknownMcastRouterPorts = orZero(src.ForwardUnknownMcastRouterPorts)
	src.JumboframeEnabled = orZero(src.JumboframeEnabled)
	src.RADIUSProfileID = nonZero(src.RADIUSProfileID)
	src.StpVersion = nonZero(src.StpVersion)
	return json.Marshal((*Alias)(&src))
}

func (dst *GlobalSwitch) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias GlobalSwitch
	aux := &struct {
		LinkDebounce                            *types.Number `json:"link_debounce"`
		PoeStagingDelayMsec                     *types.Number `json:"poe_staging_delay_msec"`
		PortAutomationIDentificationWaitMinutes *types.Number `json:"port_automation_identification_wait_minutes"`

		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	// First unmarshal base setting
	if err := json.Unmarshal(b, &dst.BaseSetting); err != nil {
		return fmt.Errorf("unable to unmarshal base setting: %w", err)
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}
	if aux.LinkDebounce != nil {
		if val, err := aux.LinkDebounce.Int64(); err == nil {
			dst.LinkDebounce = &val
		} else if string(*aux.LinkDebounce) == "" {
			dst.LinkDebounce = new(int64)
		}
	}
	if aux.PoeStagingDelayMsec != nil {
		if val, err := aux.PoeStagingDelayMsec.Int64(); err == nil {
			dst.PoeStagingDelayMsec = &val
		} else if string(*aux.PoeStagingDelayMsec) == "" {
			dst.PoeStagingDelayMsec = new(int64)
		}
	}
	if aux.PortAutomationIDentificationWaitMinutes != nil {
		if val, err := aux.PortAutomationIDentificationWaitMinutes.Int64(); err == nil {
			dst.PortAutomationIDentificationWaitMinutes = &val
		} else if string(*aux.PortAutomationIDentificationWaitMinutes) == "" {
			dst.PortAutomationIDentificationWaitMinutes = new(int64)
		}
	}

	return nil
}

type SettingGlobalSwitchAclL3Isolation struct {
	DestinationNetworks []string `json:"destination_networks,omitempty"`
	SourceNetwork       *string  `json:"source_network,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src SettingGlobalSwitchAclL3Isolation) MarshalJSON() ([]byte, error) {
	type Alias SettingGlobalSwitchAclL3Isolation
	src.SourceNetwork = nonZero(src.SourceNetwork)
	return json.Marshal((*Alias)(&src))
}

func (dst *SettingGlobalSwitchAclL3Isolation) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a SettingGlobalSwitchAclL3Isolation")
	}
	type Alias SettingGlobalSwitchAclL3Isolation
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

// GlobalSwitchPatch is a partial write of GlobalSwitch: unset fields are not sent.
type GlobalSwitchPatch struct {
	AclDeviceIsolation             types.OptSlice[string]                            `json:"acl_device_isolation,omitzero"`
	AclL3Isolation                 types.OptSlice[SettingGlobalSwitchAclL3Isolation] `json:"acl_l3_isolation,omitzero"`
	AutoStpEdgeDetectionEnabled    types.Opt[bool]                                   `json:"auto_stp_edge_detection_enabled,omitzero"`
	DHCPSnoop                      types.Opt[bool]                                   `json:"dhcp_snoop,omitzero"`
	Dot1XFallbackNetworkID         types.Opt[string]                                 `json:"dot1x_fallback_networkconf_id,omitzero"` // [\d\w-]+|
	Dot1XPortctrlEnabled           types.Opt[bool]                                   `json:"dot1x_portctrl_enabled,omitzero"`
	FloodKnownProtocols            types.Opt[bool]                                   `json:"flood_known_protocols,omitzero"`
	FlowctrlEnabled                types.Opt[bool]                                   `json:"flowctrl_enabled,omitzero"`
	ForwardUnknownMcastRouterPorts types.Opt[bool]                                   `json:"forward_unknown_mcast_router_ports,omitzero"`
	JumboframeEnabled              types.Opt[bool]                                   `json:"jumboframe_enabled,omitzero"`
	LinkDebounce                   types.Opt[int64]                                  `json:"link_debounce,omitzero"`          // 0|[1-9]00|[1-4][0-9]00|5000
	PoeStagingDelayMsec            types.Opt[int64]                                  `json:"poe_staging_delay_msec,omitzero"` // 0|200|400|600|800|1000|1200|1400|1600|1800|2000
	// Only on UniFi Network 11.1.61 and later.
	PortAutomationIDentificationWaitMinutes types.Opt[int64]       `json:"port_automation_identification_wait_minutes,omitzero"` // [1-9]|[1-5][0-9]|60
	RADIUSProfileID                         types.Opt[string]      `json:"radiusprofile_id,omitzero"`
	StpVersion                              types.Opt[string]      `json:"stp_version,omitzero"`       // stp|rstp|disabled
	SwitchExclusions                        types.OptSlice[string] `json:"switch_exclusions,omitzero"` // ^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$
}

// SettingKey implements Patch.
func (*GlobalSwitchPatch) SettingKey() string { return "global_switch" }
