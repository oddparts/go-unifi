// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type GlobalNat struct {
	BaseSetting

	ExcludedNetworkIDs []string `json:"excluded_network_ids,omitempty"`
	Mode               *string  `json:"mode,omitempty"` // auto|custom|off
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src GlobalNat) MarshalJSON() ([]byte, error) {
	type Alias GlobalNat
	src.Mode = nonZero(src.Mode)
	return json.Marshal((*Alias)(&src))
}

func (dst *GlobalNat) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias GlobalNat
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

// GlobalNatPatch is a partial write of GlobalNat: unset fields are not sent.
type GlobalNatPatch struct {
	ExcludedNetworkIDs types.OptSlice[string] `json:"excluded_network_ids,omitzero"`
	Mode               types.Opt[string]      `json:"mode,omitzero"` // auto|custom|off
}

// SettingKey implements Patch.
func (*GlobalNatPatch) SettingKey() string { return "global_nat" }
