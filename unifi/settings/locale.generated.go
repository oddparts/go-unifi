// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type Locale struct {
	BaseSetting

	Timezone *string `json:"timezone,omitempty"`
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src Locale) MarshalJSON() ([]byte, error) {
	type Alias Locale
	src.Timezone = nonZero(src.Timezone)
	return json.Marshal((*Alias)(&src))
}

func (dst *Locale) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias Locale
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

// LocalePatch is a partial write of Locale: unset fields are not sent.
type LocalePatch struct {
	Timezone types.Opt[string] `json:"timezone,omitzero"`
}

// SettingKey implements Patch.
func (*LocalePatch) SettingKey() string { return "locale" }
