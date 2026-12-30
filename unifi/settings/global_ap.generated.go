// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type GlobalAp struct {
	BaseSetting

	ApExclusions    []string `json:"ap_exclusions,omitempty"`    // ^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$
	NaChannelSize   *int64   `json:"na_channel_size,omitempty"`  // 20|40|80|160
	NaTxPower       *int64   `json:"na_tx_power,omitempty"`      // [0-9]|[1-4][0-9]
	NaTxPowerMode   *string  `json:"na_tx_power_mode,omitempty"` // auto|medium|high|low|custom
	NgChannelSize   *int64   `json:"ng_channel_size,omitempty"`  // 20|40
	NgTxPower       *int64   `json:"ng_tx_power,omitempty"`      // [0-9]|[1-4][0-9]
	NgTxPowerMode   *string  `json:"ng_tx_power_mode,omitempty"` // auto|medium|high|low|custom
	SixEChannelSize *int64   `json:"6e_channel_size,omitempty"`  // 20|40|80|160
	SixETxPower     *int64   `json:"6e_tx_power,omitempty"`      // [0-9]|[1-4][0-9]
	SixETxPowerMode *string  `json:"6e_tx_power_mode,omitempty"` // auto|medium|high|low|custom
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src GlobalAp) MarshalJSON() ([]byte, error) {
	type Alias GlobalAp
	src.NaTxPowerMode = nonZero(src.NaTxPowerMode)
	src.NgTxPowerMode = nonZero(src.NgTxPowerMode)
	src.SixETxPowerMode = nonZero(src.SixETxPowerMode)
	return json.Marshal((*Alias)(&src))
}

func (dst *GlobalAp) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias GlobalAp
	aux := &struct {
		NaChannelSize   *types.Number `json:"na_channel_size"`
		NaTxPower       *types.Number `json:"na_tx_power"`
		NgChannelSize   *types.Number `json:"ng_channel_size"`
		NgTxPower       *types.Number `json:"ng_tx_power"`
		SixEChannelSize *types.Number `json:"6e_channel_size"`
		SixETxPower     *types.Number `json:"6e_tx_power"`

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
	if aux.NaChannelSize != nil {
		if val, err := aux.NaChannelSize.Int64(); err == nil {
			dst.NaChannelSize = &val
		} else if string(*aux.NaChannelSize) == "" {
			dst.NaChannelSize = new(int64)
		}
	}
	if aux.NaTxPower != nil {
		if val, err := aux.NaTxPower.Int64(); err == nil {
			dst.NaTxPower = &val
		} else if string(*aux.NaTxPower) == "" {
			dst.NaTxPower = new(int64)
		}
	}
	if aux.NgChannelSize != nil {
		if val, err := aux.NgChannelSize.Int64(); err == nil {
			dst.NgChannelSize = &val
		} else if string(*aux.NgChannelSize) == "" {
			dst.NgChannelSize = new(int64)
		}
	}
	if aux.NgTxPower != nil {
		if val, err := aux.NgTxPower.Int64(); err == nil {
			dst.NgTxPower = &val
		} else if string(*aux.NgTxPower) == "" {
			dst.NgTxPower = new(int64)
		}
	}
	if aux.SixEChannelSize != nil {
		if val, err := aux.SixEChannelSize.Int64(); err == nil {
			dst.SixEChannelSize = &val
		} else if string(*aux.SixEChannelSize) == "" {
			dst.SixEChannelSize = new(int64)
		}
	}
	if aux.SixETxPower != nil {
		if val, err := aux.SixETxPower.Int64(); err == nil {
			dst.SixETxPower = &val
		} else if string(*aux.SixETxPower) == "" {
			dst.SixETxPower = new(int64)
		}
	}

	return nil
}

// GlobalApPatch is a partial write of GlobalAp: unset fields are not sent.
type GlobalApPatch struct {
	ApExclusions    types.OptSlice[string] `json:"ap_exclusions,omitzero"`    // ^([0-9A-Fa-f]{2}:){5}([0-9A-Fa-f]{2})$
	NaChannelSize   types.Opt[int64]       `json:"na_channel_size,omitzero"`  // 20|40|80|160
	NaTxPower       types.Opt[int64]       `json:"na_tx_power,omitzero"`      // [0-9]|[1-4][0-9]
	NaTxPowerMode   types.Opt[string]      `json:"na_tx_power_mode,omitzero"` // auto|medium|high|low|custom
	NgChannelSize   types.Opt[int64]       `json:"ng_channel_size,omitzero"`  // 20|40
	NgTxPower       types.Opt[int64]       `json:"ng_tx_power,omitzero"`      // [0-9]|[1-4][0-9]
	NgTxPowerMode   types.Opt[string]      `json:"ng_tx_power_mode,omitzero"` // auto|medium|high|low|custom
	SixEChannelSize types.Opt[int64]       `json:"6e_channel_size,omitzero"`  // 20|40|80|160
	SixETxPower     types.Opt[int64]       `json:"6e_tx_power,omitzero"`      // [0-9]|[1-4][0-9]
	SixETxPowerMode types.Opt[string]      `json:"6e_tx_power_mode,omitzero"` // auto|medium|high|low|custom
}

// SettingKey implements Patch.
func (*GlobalApPatch) SettingKey() string { return "global_ap" }
