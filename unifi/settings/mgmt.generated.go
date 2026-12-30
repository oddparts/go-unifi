// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"errors"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type Mgmt struct {
	BaseSetting

	AdvancedFeatureEnabled       *bool                `json:"advanced_feature_enabled"`
	AlertEnabled                 *bool                `json:"alert_enabled"`
	AutoUpgrade                  *bool                `json:"auto_upgrade"`
	AutoUpgradeHour              *int64               `json:"auto_upgrade_hour,omitempty"` // [0-9]|1[0-9]|2[0-3]|^$
	BootSound                    *bool                `json:"boot_sound"`
	DebugToolsEnabled            *bool                `json:"debug_tools_enabled"`
	DirectConnectEnabled         *bool                `json:"direct_connect_enabled"`
	LedEnabled                   *bool                `json:"led_enabled"`
	MgmtKey                      *string              `json:"x_mgmt_key,omitempty"` // [0-9a-f]{32}
	OutdoorModeEnabled           *bool                `json:"outdoor_mode_enabled"`
	SSHAuthPasswordEnabled       *bool                `json:"x_ssh_auth_password_enabled"`
	SSHBindWildcard              *bool                `json:"x_ssh_bind_wildcard"`
	SSHEnabled                   *bool                `json:"x_ssh_enabled"`
	SSHKeys                      []SettingMgmtSSHKeys `json:"x_ssh_keys,omitempty"`
	SSHMd5Passwd                 *string              `json:"x_ssh_md5passwd,omitempty"`
	SSHPassword                  *string              `json:"x_ssh_password,omitempty"` // .{1,128}
	SSHSha512Passwd              *string              `json:"x_ssh_sha512passwd,omitempty"`
	SSHUsername                  *string              `json:"x_ssh_username,omitempty"` // ^[_A-Za-z0-9][-_.A-Za-z0-9]{0,29}$
	UniFiIdentityProviderEnabled *bool                `json:"unifi_idp_enabled"`
	WifimanEnabled               *bool                `json:"wifiman_enabled"`
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src Mgmt) MarshalJSON() ([]byte, error) {
	type Alias Mgmt
	src.AdvancedFeatureEnabled = orZero(src.AdvancedFeatureEnabled)
	src.AlertEnabled = orZero(src.AlertEnabled)
	src.AutoUpgrade = orZero(src.AutoUpgrade)
	src.BootSound = orZero(src.BootSound)
	src.DebugToolsEnabled = orZero(src.DebugToolsEnabled)
	src.DirectConnectEnabled = orZero(src.DirectConnectEnabled)
	src.LedEnabled = orZero(src.LedEnabled)
	src.MgmtKey = nonZero(src.MgmtKey)
	src.OutdoorModeEnabled = orZero(src.OutdoorModeEnabled)
	src.SSHAuthPasswordEnabled = orZero(src.SSHAuthPasswordEnabled)
	src.SSHBindWildcard = orZero(src.SSHBindWildcard)
	src.SSHEnabled = orZero(src.SSHEnabled)
	src.SSHMd5Passwd = nonZero(src.SSHMd5Passwd)
	src.SSHPassword = nonZero(src.SSHPassword)
	src.SSHSha512Passwd = nonZero(src.SSHSha512Passwd)
	src.SSHUsername = nonZero(src.SSHUsername)
	src.UniFiIdentityProviderEnabled = orZero(src.UniFiIdentityProviderEnabled)
	src.WifimanEnabled = orZero(src.WifimanEnabled)
	return json.Marshal((*Alias)(&src))
}

func (dst *Mgmt) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias Mgmt
	aux := &struct {
		AutoUpgradeHour *types.Number `json:"auto_upgrade_hour"`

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
	if aux.AutoUpgradeHour != nil {
		if val, err := aux.AutoUpgradeHour.Int64(); err == nil {
			dst.AutoUpgradeHour = &val
		} else if string(*aux.AutoUpgradeHour) == "" {
			dst.AutoUpgradeHour = new(int64)
		}
	}

	return nil
}

type SettingMgmtSSHKeys struct {
	Comment     *string `json:"comment"`
	Date        *string `json:"date"`
	Fingerprint *string `json:"fingerprint"`
	Key         *string `json:"key"`
	KeyType     *string `json:"type"`
	Name        *string `json:"name"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src SettingMgmtSSHKeys) MarshalJSON() ([]byte, error) {
	type Alias SettingMgmtSSHKeys
	src.Comment = orZero(src.Comment)
	src.Date = orZero(src.Date)
	src.Fingerprint = orZero(src.Fingerprint)
	src.Key = orZero(src.Key)
	src.KeyType = orZero(src.KeyType)
	src.Name = orZero(src.Name)
	return json.Marshal((*Alias)(&src))
}

func (dst *SettingMgmtSSHKeys) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a SettingMgmtSSHKeys")
	}
	type Alias SettingMgmtSSHKeys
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

// MgmtPatch is a partial write of Mgmt: unset fields are not sent.
type MgmtPatch struct {
	AdvancedFeatureEnabled       types.Opt[bool]                    `json:"advanced_feature_enabled,omitzero"`
	AlertEnabled                 types.Opt[bool]                    `json:"alert_enabled,omitzero"`
	AutoUpgrade                  types.Opt[bool]                    `json:"auto_upgrade,omitzero"`
	AutoUpgradeHour              types.Opt[int64]                   `json:"auto_upgrade_hour,omitzero"` // [0-9]|1[0-9]|2[0-3]|^$
	BootSound                    types.Opt[bool]                    `json:"boot_sound,omitzero"`
	DebugToolsEnabled            types.Opt[bool]                    `json:"debug_tools_enabled,omitzero"`
	DirectConnectEnabled         types.Opt[bool]                    `json:"direct_connect_enabled,omitzero"`
	LedEnabled                   types.Opt[bool]                    `json:"led_enabled,omitzero"`
	MgmtKey                      types.Opt[string]                  `json:"x_mgmt_key,omitzero"` // [0-9a-f]{32}
	OutdoorModeEnabled           types.Opt[bool]                    `json:"outdoor_mode_enabled,omitzero"`
	SSHAuthPasswordEnabled       types.Opt[bool]                    `json:"x_ssh_auth_password_enabled,omitzero"`
	SSHBindWildcard              types.Opt[bool]                    `json:"x_ssh_bind_wildcard,omitzero"`
	SSHEnabled                   types.Opt[bool]                    `json:"x_ssh_enabled,omitzero"`
	SSHKeys                      types.OptSlice[SettingMgmtSSHKeys] `json:"x_ssh_keys,omitzero"`
	SSHMd5Passwd                 types.Opt[string]                  `json:"x_ssh_md5passwd,omitzero"`
	SSHPassword                  types.Opt[string]                  `json:"x_ssh_password,omitzero"` // .{1,128}
	SSHSha512Passwd              types.Opt[string]                  `json:"x_ssh_sha512passwd,omitzero"`
	SSHUsername                  types.Opt[string]                  `json:"x_ssh_username,omitzero"` // ^[_A-Za-z0-9][-_.A-Za-z0-9]{0,29}$
	UniFiIdentityProviderEnabled types.Opt[bool]                    `json:"unifi_idp_enabled,omitzero"`
	WifimanEnabled               types.Opt[bool]                    `json:"wifiman_enabled,omitzero"`
}

// SettingKey implements Patch.
func (*MgmtPatch) SettingKey() string { return "mgmt" }
