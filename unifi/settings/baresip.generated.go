// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type Baresip struct {
	BaseSetting

	Enabled       *bool   `json:"enabled"`
	OutboundProxy *string `json:"outbound_proxy,omitempty"`
	PackageUrl    *string `json:"package_url,omitempty"`
	Server        *string `json:"server,omitempty"`
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src Baresip) MarshalJSON() ([]byte, error) {
	type Alias Baresip
	src.Enabled = orZero(src.Enabled)
	src.OutboundProxy = nonZero(src.OutboundProxy)
	src.PackageUrl = nonZero(src.PackageUrl)
	src.Server = nonZero(src.Server)
	return json.Marshal((*Alias)(&src))
}

func (dst *Baresip) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias Baresip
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

// BaresipPatch is a partial write of Baresip: unset fields are not sent.
type BaresipPatch struct {
	Enabled       types.Opt[bool]   `json:"enabled,omitzero"`
	OutboundProxy types.Opt[string] `json:"outbound_proxy,omitzero"`
	PackageUrl    types.Opt[string] `json:"package_url,omitzero"`
	Server        types.Opt[string] `json:"server,omitzero"`
}

// SettingKey implements Patch.
func (*BaresipPatch) SettingKey() string { return "baresip" }
