// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type SslInspection struct {
	BaseSetting

	State *string `json:"state,omitempty"` // off|simple|advanced
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src SslInspection) MarshalJSON() ([]byte, error) {
	type Alias SslInspection
	src.State = nonZero(src.State)
	return json.Marshal((*Alias)(&src))
}

func (dst *SslInspection) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias SslInspection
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

// SslInspectionPatch is a partial write of SslInspection: unset fields are not sent.
type SslInspectionPatch struct {
	State types.Opt[string] `json:"state,omitzero"` // off|simple|advanced
}

// SettingKey implements Patch.
func (*SslInspectionPatch) SettingKey() string { return "ssl_inspection" }
