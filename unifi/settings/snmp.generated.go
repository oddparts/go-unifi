// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type Snmp struct {
	BaseSetting

	Community *string `json:"community,omitempty"` // .{1,256}
	Enabled   *bool   `json:"enabled"`
	EnabledV3 *bool   `json:"enabledV3"`
	Password  *string `json:"x_password,omitempty"` // [^'"]{8,32}
	Username  *string `json:"username,omitempty"`   // [a-zA-Z0-9_-]{1,30}
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src Snmp) MarshalJSON() ([]byte, error) {
	type Alias Snmp
	src.Community = nonZero(src.Community)
	src.Enabled = orZero(src.Enabled)
	src.EnabledV3 = orZero(src.EnabledV3)
	src.Password = nonZero(src.Password)
	src.Username = nonZero(src.Username)
	return json.Marshal((*Alias)(&src))
}

func (dst *Snmp) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias Snmp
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

// SnmpPatch is a partial write of Snmp: unset fields are not sent.
type SnmpPatch struct {
	Community types.Opt[string] `json:"community,omitzero"` // .{1,256}
	Enabled   types.Opt[bool]   `json:"enabled,omitzero"`
	EnabledV3 types.Opt[bool]   `json:"enabledV3,omitzero"`
	Password  types.Opt[string] `json:"x_password,omitzero"` // [^'"]{8,32}
	Username  types.Opt[string] `json:"username,omitzero"`   // [a-zA-Z0-9_-]{1,30}
}

// SettingKey implements Patch.
func (*SnmpPatch) SettingKey() string { return "snmp" }
