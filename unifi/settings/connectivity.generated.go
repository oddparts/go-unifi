// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type Connectivity struct {
	BaseSetting

	EnableIsolatedWLAN bool   `json:"enable_isolated_wlan"`
	Enabled            bool   `json:"enabled"`
	MeshEssid          string `json:"x_mesh_essid,omitempty"`
	MeshPsk            string `json:"x_mesh_psk,omitempty"`
	MloMeshEnabled     bool   `json:"mlo_mesh_enabled"`
	UplinkHost         string `json:"uplink_host,omitempty"`
	UplinkType         string `json:"uplink_type,omitempty"`
}

func (dst *Connectivity) UnmarshalJSON(b []byte) error {
	type Alias Connectivity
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

// ConnectivityPatch is a partial write of Connectivity: unset fields are not sent.
type ConnectivityPatch struct {
	EnableIsolatedWLAN types.Opt[bool]   `json:"enable_isolated_wlan,omitzero"`
	Enabled            types.Opt[bool]   `json:"enabled,omitzero"`
	MeshEssid          types.Opt[string] `json:"x_mesh_essid,omitzero"`
	MeshPsk            types.Opt[string] `json:"x_mesh_psk,omitzero"`
	MloMeshEnabled     types.Opt[bool]   `json:"mlo_mesh_enabled,omitzero"`
	UplinkHost         types.Opt[string] `json:"uplink_host,omitzero"`
	UplinkType         types.Opt[string] `json:"uplink_type,omitzero"`
}

// SettingKey implements Patch.
func (*ConnectivityPatch) SettingKey() string { return "connectivity" }
