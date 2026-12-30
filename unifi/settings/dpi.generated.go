// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type Dpi struct {
	BaseSetting

	Enabled               *bool `json:"enabled"`
	FingerprintingEnabled *bool `json:"fingerprintingEnabled"`
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src Dpi) MarshalJSON() ([]byte, error) {
	type Alias Dpi
	src.Enabled = orZero(src.Enabled)
	src.FingerprintingEnabled = orZero(src.FingerprintingEnabled)
	return json.Marshal((*Alias)(&src))
}

func (dst *Dpi) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias Dpi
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

// DpiPatch is a partial write of Dpi: unset fields are not sent.
type DpiPatch struct {
	Enabled               types.Opt[bool] `json:"enabled,omitzero"`
	FingerprintingEnabled types.Opt[bool] `json:"fingerprintingEnabled,omitzero"`
}

// SettingKey implements Patch.
func (*DpiPatch) SettingKey() string { return "dpi" }
