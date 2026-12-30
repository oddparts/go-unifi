// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type SuperFwupdate struct {
	BaseSetting

	ControllerChannel *string `json:"controller_channel,omitempty"` // dev|qa|internal|alpha|beta|release-candidate|lts|release
	FirmwareChannel   *string `json:"firmware_channel,omitempty"`   // dev|qa|internal|alpha|beta|release-candidate|lts|release
	SsoEnabled        *bool   `json:"sso_enabled"`
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src SuperFwupdate) MarshalJSON() ([]byte, error) {
	type Alias SuperFwupdate
	src.ControllerChannel = nonZero(src.ControllerChannel)
	src.FirmwareChannel = nonZero(src.FirmwareChannel)
	src.SsoEnabled = orZero(src.SsoEnabled)
	return json.Marshal((*Alias)(&src))
}

func (dst *SuperFwupdate) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias SuperFwupdate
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

// SuperFwupdatePatch is a partial write of SuperFwupdate: unset fields are not sent.
type SuperFwupdatePatch struct {
	ControllerChannel types.Opt[string] `json:"controller_channel,omitzero"` // dev|qa|internal|alpha|beta|release-candidate|lts|release
	FirmwareChannel   types.Opt[string] `json:"firmware_channel,omitzero"`   // dev|qa|internal|alpha|beta|release-candidate|lts|release
	SsoEnabled        types.Opt[bool]   `json:"sso_enabled,omitzero"`
}

// SettingKey implements Patch.
func (*SuperFwupdatePatch) SettingKey() string { return "super_fwupdate" }
