// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type ElementAdopt struct {
	BaseSetting

	ElementEssid *string `json:"x_element_essid,omitempty"`
	ElementPsk   *string `json:"x_element_psk,omitempty"`
	Enabled      *bool   `json:"enabled"`
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src ElementAdopt) MarshalJSON() ([]byte, error) {
	type Alias ElementAdopt
	src.ElementEssid = nonZero(src.ElementEssid)
	src.ElementPsk = nonZero(src.ElementPsk)
	src.Enabled = orZero(src.Enabled)
	return json.Marshal((*Alias)(&src))
}

func (dst *ElementAdopt) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias ElementAdopt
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

// ElementAdoptPatch is a partial write of ElementAdopt: unset fields are not sent.
type ElementAdoptPatch struct {
	ElementEssid types.Opt[string] `json:"x_element_essid,omitzero"`
	ElementPsk   types.Opt[string] `json:"x_element_psk,omitzero"`
	Enabled      types.Opt[bool]   `json:"enabled,omitzero"`
}

// SettingKey implements Patch.
func (*ElementAdoptPatch) SettingKey() string { return "element_adopt" }
