// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type Broadcast struct {
	BaseSetting

	SoundAfterEnabled   *bool   `json:"sound_after_enabled"`
	SoundAfterResource  *string `json:"sound_after_resource,omitempty"`
	SoundAfterType      *string `json:"sound_after_type,omitempty"` // sample|media
	SoundBeforeEnabled  *bool   `json:"sound_before_enabled"`
	SoundBeforeResource *string `json:"sound_before_resource,omitempty"`
	SoundBeforeType     *string `json:"sound_before_type,omitempty"` // sample|media
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src Broadcast) MarshalJSON() ([]byte, error) {
	type Alias Broadcast
	src.SoundAfterEnabled = orZero(src.SoundAfterEnabled)
	src.SoundAfterResource = nonZero(src.SoundAfterResource)
	src.SoundAfterType = nonZero(src.SoundAfterType)
	src.SoundBeforeEnabled = orZero(src.SoundBeforeEnabled)
	src.SoundBeforeResource = nonZero(src.SoundBeforeResource)
	src.SoundBeforeType = nonZero(src.SoundBeforeType)
	return json.Marshal((*Alias)(&src))
}

func (dst *Broadcast) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias Broadcast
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

// BroadcastPatch is a partial write of Broadcast: unset fields are not sent.
type BroadcastPatch struct {
	SoundAfterEnabled   types.Opt[bool]   `json:"sound_after_enabled,omitzero"`
	SoundAfterResource  types.Opt[string] `json:"sound_after_resource,omitzero"`
	SoundAfterType      types.Opt[string] `json:"sound_after_type,omitzero"` // sample|media
	SoundBeforeEnabled  types.Opt[bool]   `json:"sound_before_enabled,omitzero"`
	SoundBeforeResource types.Opt[string] `json:"sound_before_resource,omitzero"`
	SoundBeforeType     types.Opt[string] `json:"sound_before_type,omitzero"` // sample|media
}

// SettingKey implements Patch.
func (*BroadcastPatch) SettingKey() string { return "broadcast" }
