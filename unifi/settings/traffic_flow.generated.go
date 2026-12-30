// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type TrafficFlow struct {
	BaseSetting

	EnabledAllowedTraffic        *bool `json:"enabled_allowed_traffic"`
	GatewayDNSEnabled            *bool `json:"gateway_dns_enabled"`
	UnifiDeviceManagementEnabled *bool `json:"unifi_device_management_enabled"`
	UnifiServicesEnabled         *bool `json:"unifi_services_enabled"`
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src TrafficFlow) MarshalJSON() ([]byte, error) {
	type Alias TrafficFlow
	src.EnabledAllowedTraffic = orZero(src.EnabledAllowedTraffic)
	src.GatewayDNSEnabled = orZero(src.GatewayDNSEnabled)
	src.UnifiDeviceManagementEnabled = orZero(src.UnifiDeviceManagementEnabled)
	src.UnifiServicesEnabled = orZero(src.UnifiServicesEnabled)
	return json.Marshal((*Alias)(&src))
}

func (dst *TrafficFlow) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias TrafficFlow
	aux := &struct {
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

	return nil
}

// TrafficFlowPatch is a partial write of TrafficFlow: unset fields are not sent.
type TrafficFlowPatch struct {
	EnabledAllowedTraffic        types.Opt[bool] `json:"enabled_allowed_traffic,omitzero"`
	GatewayDNSEnabled            types.Opt[bool] `json:"gateway_dns_enabled,omitzero"`
	UnifiDeviceManagementEnabled types.Opt[bool] `json:"unifi_device_management_enabled,omitzero"`
	UnifiServicesEnabled         types.Opt[bool] `json:"unifi_services_enabled,omitzero"`
}

// SettingKey implements Patch.
func (*TrafficFlowPatch) SettingKey() string { return "traffic_flow" }
