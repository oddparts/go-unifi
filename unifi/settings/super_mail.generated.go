// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type SuperMail struct {
	BaseSetting

	Provider *string `json:"provider,omitempty"` // smtp|cloud|disabled
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src SuperMail) MarshalJSON() ([]byte, error) {
	type Alias SuperMail
	src.Provider = nonZero(src.Provider)
	return json.Marshal((*Alias)(&src))
}

func (dst *SuperMail) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias SuperMail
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

// SuperMailPatch is a partial write of SuperMail: unset fields are not sent.
type SuperMailPatch struct {
	Provider types.Opt[string] `json:"provider,omitzero"` // smtp|cloud|disabled
}

// SettingKey implements Patch.
func (*SuperMailPatch) SettingKey() string { return "super_mail" }
