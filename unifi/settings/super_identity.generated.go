// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type SuperIdentity struct {
	BaseSetting

	Hostname *string `json:"hostname,omitempty"`
	Name     *string `json:"name,omitempty"`
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src SuperIdentity) MarshalJSON() ([]byte, error) {
	type Alias SuperIdentity
	src.Hostname = nonZero(src.Hostname)
	src.Name = nonZero(src.Name)
	return json.Marshal((*Alias)(&src))
}

func (dst *SuperIdentity) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias SuperIdentity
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

// SuperIdentityPatch is a partial write of SuperIdentity: unset fields are not sent.
type SuperIdentityPatch struct {
	Hostname types.Opt[string] `json:"hostname,omitzero"`
	Name     types.Opt[string] `json:"name,omitzero"`
}

// SettingKey implements Patch.
func (*SuperIdentityPatch) SettingKey() string { return "super_identity" }
