// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type DeviceSupervision struct {
	BaseSetting

	GlobalSupervisionEnabled *bool  `json:"global_supervision_enabled"`
	HeartbeatIntervalSeconds *int64 `json:"heartbeat_interval_seconds,omitempty"` // ^([6-9][0-9]|[1-2][0-9][0-9]|300)$
	PowerOffDurationSeconds  *int64 `json:"power_off_duration_seconds,omitempty"` // ^([6-9][0-9]|[1-9][0-9]{2}|[1-8][0-9]{3}|9000)$
	SilenceThresholdSeconds  *int64 `json:"silence_threshold_seconds,omitempty"`  // ^(300|[3-9][0-9][0-9]|[1-8][0-9]{3}|9000)$
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src DeviceSupervision) MarshalJSON() ([]byte, error) {
	type Alias DeviceSupervision
	src.GlobalSupervisionEnabled = orZero(src.GlobalSupervisionEnabled)
	return json.Marshal((*Alias)(&src))
}

func (dst *DeviceSupervision) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias DeviceSupervision
	aux := &struct {
		HeartbeatIntervalSeconds *types.Number `json:"heartbeat_interval_seconds"`
		PowerOffDurationSeconds  *types.Number `json:"power_off_duration_seconds"`
		SilenceThresholdSeconds  *types.Number `json:"silence_threshold_seconds"`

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
	if aux.HeartbeatIntervalSeconds != nil {
		if val, err := aux.HeartbeatIntervalSeconds.Int64(); err == nil {
			dst.HeartbeatIntervalSeconds = &val
		} else if string(*aux.HeartbeatIntervalSeconds) == "" {
			dst.HeartbeatIntervalSeconds = new(int64)
		}
	}
	if aux.PowerOffDurationSeconds != nil {
		if val, err := aux.PowerOffDurationSeconds.Int64(); err == nil {
			dst.PowerOffDurationSeconds = &val
		} else if string(*aux.PowerOffDurationSeconds) == "" {
			dst.PowerOffDurationSeconds = new(int64)
		}
	}
	if aux.SilenceThresholdSeconds != nil {
		if val, err := aux.SilenceThresholdSeconds.Int64(); err == nil {
			dst.SilenceThresholdSeconds = &val
		} else if string(*aux.SilenceThresholdSeconds) == "" {
			dst.SilenceThresholdSeconds = new(int64)
		}
	}

	return nil
}

// DeviceSupervisionPatch is a partial write of DeviceSupervision: unset fields are not sent.
type DeviceSupervisionPatch struct {
	GlobalSupervisionEnabled types.Opt[bool]  `json:"global_supervision_enabled,omitzero"`
	HeartbeatIntervalSeconds types.Opt[int64] `json:"heartbeat_interval_seconds,omitzero"` // ^([6-9][0-9]|[1-2][0-9][0-9]|300)$
	PowerOffDurationSeconds  types.Opt[int64] `json:"power_off_duration_seconds,omitzero"` // ^([6-9][0-9]|[1-9][0-9]{2}|[1-8][0-9]{3}|9000)$
	SilenceThresholdSeconds  types.Opt[int64] `json:"silence_threshold_seconds,omitzero"`  // ^(300|[3-9][0-9][0-9]|[1-8][0-9]{3}|9000)$
}

// SettingKey implements Patch.
func (*DeviceSupervisionPatch) SettingKey() string { return "device_supervision" }
