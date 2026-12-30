// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"
)

type TestAndCommit struct {
	BaseSetting

	DeviceVLANTesting *bool                      `json:"device_vlan_testing"`
	Enabled           *bool                      `json:"enabled"`
	Mode              *string                    `json:"mode,omitempty"` // auto|custom
	Pages             *SettingTestAndCommitPages `json:"pages,omitempty"`
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src TestAndCommit) MarshalJSON() ([]byte, error) {
	type Alias TestAndCommit
	src.DeviceVLANTesting = orZero(src.DeviceVLANTesting)
	src.Enabled = orZero(src.Enabled)
	src.Mode = nonZero(src.Mode)
	return json.Marshal((*Alias)(&src))
}

func (dst *TestAndCommit) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias TestAndCommit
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

type SettingTestAndCommitPages struct {
	Internet        *bool `json:"internet"`
	NetworkSettings *bool `json:"network_settings"`
	VPN             *bool `json:"vpn"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src SettingTestAndCommitPages) MarshalJSON() ([]byte, error) {
	type Alias SettingTestAndCommitPages
	src.Internet = orZero(src.Internet)
	src.NetworkSettings = orZero(src.NetworkSettings)
	src.VPN = orZero(src.VPN)
	return json.Marshal((*Alias)(&src))
}

func (dst *SettingTestAndCommitPages) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	type Alias SettingTestAndCommitPages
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
