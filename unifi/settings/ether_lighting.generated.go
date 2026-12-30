// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"errors"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type EtherLighting struct {
	BaseSetting

	NetworkOverrides []SettingEtherLightingNetworkOverrides `json:"network_overrides,omitempty"`
	SpeedOverrides   []SettingEtherLightingSpeedOverrides   `json:"speed_overrides,omitempty"`
}

func (dst *EtherLighting) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias EtherLighting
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

type SettingEtherLightingNetworkOverrides struct {
	Key         *string `json:"key,omitempty"`
	RawColorHex *string `json:"raw_color_hex,omitempty"` // [0-9A-Fa-f]{6}
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src SettingEtherLightingNetworkOverrides) MarshalJSON() ([]byte, error) {
	type Alias SettingEtherLightingNetworkOverrides
	src.Key = nonZero(src.Key)
	src.RawColorHex = nonZero(src.RawColorHex)
	return json.Marshal((*Alias)(&src))
}

func (dst *SettingEtherLightingNetworkOverrides) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a SettingEtherLightingNetworkOverrides")
	}
	type Alias SettingEtherLightingNetworkOverrides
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

type SettingEtherLightingSpeedOverrides struct {
	Key         *string `json:"key,omitempty"`           // FE|GbE|2.5GbE|5GbE|10GbE|25GbE|40GbE|100GbE
	RawColorHex *string `json:"raw_color_hex,omitempty"` // [0-9A-Fa-f]{6}
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src SettingEtherLightingSpeedOverrides) MarshalJSON() ([]byte, error) {
	type Alias SettingEtherLightingSpeedOverrides
	src.Key = nonZero(src.Key)
	src.RawColorHex = nonZero(src.RawColorHex)
	return json.Marshal((*Alias)(&src))
}

func (dst *SettingEtherLightingSpeedOverrides) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a SettingEtherLightingSpeedOverrides")
	}
	type Alias SettingEtherLightingSpeedOverrides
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

// EtherLightingPatch is a partial write of EtherLighting: unset fields are not sent.
type EtherLightingPatch struct {
	NetworkOverrides types.OptSlice[SettingEtherLightingNetworkOverrides] `json:"network_overrides,omitzero"`
	SpeedOverrides   types.OptSlice[SettingEtherLightingSpeedOverrides]   `json:"speed_overrides,omitzero"`
}

// SettingKey implements Patch.
func (*EtherLightingPatch) SettingKey() string { return "ether_lighting" }
