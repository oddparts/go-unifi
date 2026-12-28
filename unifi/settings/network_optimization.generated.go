// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type NetworkOptimization struct {
	BaseSetting

	Enabled bool `json:"enabled"`
}

func (dst *NetworkOptimization) UnmarshalJSON(b []byte) error {
	type Alias NetworkOptimization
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

// NetworkOptimizationPatch is a partial write of NetworkOptimization: unset fields are not sent.
type NetworkOptimizationPatch struct {
	Enabled types.Opt[bool] `json:"enabled,omitzero"`
}

// SettingKey implements Patch.
func (*NetworkOptimizationPatch) SettingKey() string { return "network_optimization" }
