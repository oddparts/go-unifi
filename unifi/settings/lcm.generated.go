// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type Lcm struct {
	BaseSetting

	Brightness  *int64 `json:"brightness,omitempty"` // [1-9]|[1-9][0-9]|100
	Enabled     *bool  `json:"enabled"`
	IDleTimeout *int64 `json:"idle_timeout,omitempty"` // [1-9][0-9]|[1-9][0-9][0-9]|[1-2][0-9][0-9][0-9]|3[0-5][0-9][0-9]|3600
	Sync        *bool  `json:"sync"`
	TouchEvent  *bool  `json:"touch_event"`
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src Lcm) MarshalJSON() ([]byte, error) {
	type Alias Lcm
	src.Enabled = orZero(src.Enabled)
	src.Sync = orZero(src.Sync)
	src.TouchEvent = orZero(src.TouchEvent)
	return json.Marshal((*Alias)(&src))
}

func (dst *Lcm) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias Lcm
	aux := &struct {
		Brightness  *types.Number `json:"brightness"`
		IDleTimeout *types.Number `json:"idle_timeout"`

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
	if aux.Brightness != nil {
		if val, err := aux.Brightness.Int64(); err == nil {
			dst.Brightness = &val
		} else if string(*aux.Brightness) == "" {
			dst.Brightness = new(int64)
		}
	}
	if aux.IDleTimeout != nil {
		if val, err := aux.IDleTimeout.Int64(); err == nil {
			dst.IDleTimeout = &val
		} else if string(*aux.IDleTimeout) == "" {
			dst.IDleTimeout = new(int64)
		}
	}

	return nil
}

// LcmPatch is a partial write of Lcm: unset fields are not sent.
type LcmPatch struct {
	Brightness  types.Opt[int64] `json:"brightness,omitzero"` // [1-9]|[1-9][0-9]|100
	Enabled     types.Opt[bool]  `json:"enabled,omitzero"`
	IDleTimeout types.Opt[int64] `json:"idle_timeout,omitzero"` // [1-9][0-9]|[1-9][0-9][0-9]|[1-2][0-9][0-9][0-9]|3[0-5][0-9][0-9]|3600
	Sync        types.Opt[bool]  `json:"sync,omitzero"`
	TouchEvent  types.Opt[bool]  `json:"touch_event,omitzero"`
}

// SettingKey implements Patch.
func (*LcmPatch) SettingKey() string { return "lcm" }
