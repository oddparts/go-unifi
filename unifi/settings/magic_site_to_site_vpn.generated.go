// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type MagicSiteToSiteVpn struct {
	BaseSetting

	Enabled *bool `json:"enabled"`
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src MagicSiteToSiteVpn) MarshalJSON() ([]byte, error) {
	type Alias MagicSiteToSiteVpn
	src.Enabled = orZero(src.Enabled)
	return json.Marshal((*Alias)(&src))
}

func (dst *MagicSiteToSiteVpn) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias MagicSiteToSiteVpn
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

// MagicSiteToSiteVpnPatch is a partial write of MagicSiteToSiteVpn: unset fields are not sent.
type MagicSiteToSiteVpnPatch struct {
	Enabled types.Opt[bool] `json:"enabled,omitzero"`
}

// SettingKey implements Patch.
func (*MagicSiteToSiteVpnPatch) SettingKey() string { return "magic_site_to_site_vpn" }
