// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type Porta struct {
	BaseSetting

	Ugw3WAN2Enabled *bool `json:"ugw3_wan2_enabled"`
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src Porta) MarshalJSON() ([]byte, error) {
	type Alias Porta
	src.Ugw3WAN2Enabled = orZero(src.Ugw3WAN2Enabled)
	return json.Marshal((*Alias)(&src))
}

func (dst *Porta) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias Porta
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

// PortaPatch is a partial write of Porta: unset fields are not sent.
type PortaPatch struct {
	Ugw3WAN2Enabled types.Opt[bool] `json:"ugw3_wan2_enabled,omitzero"`
}

// SettingKey implements Patch.
func (*PortaPatch) SettingKey() string { return "porta" }
