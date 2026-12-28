// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type SuperEvents struct {
	BaseSetting

	Ignored string `json:"_ignored,omitempty"`
}

func (dst *SuperEvents) UnmarshalJSON(b []byte) error {
	type Alias SuperEvents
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

// SuperEventsPatch is a partial write of SuperEvents: unset fields are not sent.
type SuperEventsPatch struct {
	Ignored types.Opt[string] `json:"_ignored,omitzero"`
}

// SettingKey implements Patch.
func (*SuperEventsPatch) SettingKey() string { return "super_events" }
