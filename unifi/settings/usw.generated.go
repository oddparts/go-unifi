// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type Usw struct {
	BaseSetting

	DHCPSnoop *bool `json:"dhcp_snoop"`
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src Usw) MarshalJSON() ([]byte, error) {
	type Alias Usw
	src.DHCPSnoop = orZero(src.DHCPSnoop)
	return json.Marshal((*Alias)(&src))
}

func (dst *Usw) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias Usw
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

// UswPatch is a partial write of Usw: unset fields are not sent.
type UswPatch struct {
	DHCPSnoop types.Opt[bool] `json:"dhcp_snoop,omitzero"`
}

// SettingKey implements Patch.
func (*UswPatch) SettingKey() string { return "usw" }
