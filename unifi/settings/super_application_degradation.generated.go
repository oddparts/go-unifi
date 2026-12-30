// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"
)

type SuperApplicationDegradation struct {
	BaseSetting

	Enabled *bool `json:"enabled"`
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src SuperApplicationDegradation) MarshalJSON() ([]byte, error) {
	type Alias SuperApplicationDegradation
	src.Enabled = orZero(src.Enabled)
	return json.Marshal((*Alias)(&src))
}

func (dst *SuperApplicationDegradation) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias SuperApplicationDegradation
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
