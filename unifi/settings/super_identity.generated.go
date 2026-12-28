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

	Hostname string `json:"hostname,omitempty"`
	Name     string `json:"name,omitempty"`
}

func (dst *SuperIdentity) UnmarshalJSON(b []byte) error {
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
