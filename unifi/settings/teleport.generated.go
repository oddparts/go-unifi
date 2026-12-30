// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type Teleport struct {
	BaseSetting

	Enabled    *bool   `json:"enabled"`
	SubnetCidr *string `json:"subnet_cidr"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([8-9]|[1-2][0-9]|3[0-2])$|^$
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src Teleport) MarshalJSON() ([]byte, error) {
	type Alias Teleport
	src.Enabled = orZero(src.Enabled)
	src.SubnetCidr = orZero(src.SubnetCidr)
	return json.Marshal((*Alias)(&src))
}

func (dst *Teleport) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias Teleport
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

// TeleportPatch is a partial write of Teleport: unset fields are not sent.
type TeleportPatch struct {
	Enabled    types.Opt[bool]   `json:"enabled,omitzero"`
	SubnetCidr types.Opt[string] `json:"subnet_cidr,omitzero"` // ^(([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\.){3}([0-9]|[1-9][0-9]|1[0-9]{2}|2[0-4][0-9]|25[0-5])\/([8-9]|[1-2][0-9]|3[0-2])$|^$
}

// SettingKey implements Patch.
func (*TeleportPatch) SettingKey() string { return "teleport" }
