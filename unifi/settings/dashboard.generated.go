// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"errors"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type Dashboard struct {
	BaseSetting

	LayoutPreference *string                   `json:"layout_preference,omitempty"` // auto|manual
	Widgets          []SettingDashboardWidgets `json:"widgets,omitempty"`
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src Dashboard) MarshalJSON() ([]byte, error) {
	type Alias Dashboard
	src.LayoutPreference = nonZero(src.LayoutPreference)
	return json.Marshal((*Alias)(&src))
}

func (dst *Dashboard) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias Dashboard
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

type SettingDashboardWidgets struct {
	Enabled *bool   `json:"enabled"`
	Name    *string `json:"name,omitempty"` // critical_traffic_prioritization|cybersecure|traffic_identification|wifi_technology|wifi_channels|wifi_client_experience|wifi_tx_retries|most_active_apps_aps_clients|most_active_apps_clients|most_active_aps_clients|most_active_apps_aps|most_active_apps|v2_most_active_aps|v2_most_active_clients|wifi_connectivity|ap_radio_density|wifi_channel_preset_configuration|most_common_client_fingerprints|wan_activity
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src SettingDashboardWidgets) MarshalJSON() ([]byte, error) {
	type Alias SettingDashboardWidgets
	src.Enabled = orZero(src.Enabled)
	src.Name = nonZero(src.Name)
	return json.Marshal((*Alias)(&src))
}

func (dst *SettingDashboardWidgets) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a SettingDashboardWidgets")
	}
	type Alias SettingDashboardWidgets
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

// DashboardPatch is a partial write of Dashboard: unset fields are not sent.
type DashboardPatch struct {
	LayoutPreference types.Opt[string]                       `json:"layout_preference,omitzero"` // auto|manual
	Widgets          types.OptSlice[SettingDashboardWidgets] `json:"widgets,omitzero"`
}

// SettingKey implements Patch.
func (*DashboardPatch) SettingKey() string { return "dashboard" }
