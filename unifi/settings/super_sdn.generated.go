// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type SuperSdn struct {
	BaseSetting

	AuthToken       string `json:"auth_token,omitempty"`
	DeviceID        string `json:"device_id,omitempty"`
	Enabled         bool   `json:"enabled"`
	Migrated        bool   `json:"migrated"`
	SsoLoginEnabled string `json:"sso_login_enabled,omitempty"`
	UbicUuid        string `json:"ubic_uuid,omitempty"`
}

func (dst *SuperSdn) UnmarshalJSON(b []byte) error {
	type Alias SuperSdn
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

// SuperSdnPatch is a partial write of SuperSdn: unset fields are not sent.
type SuperSdnPatch struct {
	AuthToken       types.Opt[string] `json:"auth_token,omitzero"`
	DeviceID        types.Opt[string] `json:"device_id,omitzero"`
	Enabled         types.Opt[bool]   `json:"enabled,omitzero"`
	Migrated        types.Opt[bool]   `json:"migrated,omitzero"`
	SsoLoginEnabled types.Opt[string] `json:"sso_login_enabled,omitzero"`
	UbicUuid        types.Opt[string] `json:"ubic_uuid,omitzero"`
}

// SettingKey implements Patch.
func (*SuperSdnPatch) SettingKey() string { return "super_sdn" }
