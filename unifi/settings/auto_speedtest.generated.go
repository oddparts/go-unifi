// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type AutoSpeedtest struct {
	BaseSetting

	CronExpr      *string  `json:"cron_expr,omitempty"`
	Enabled       *bool    `json:"enabled"`
	SpeedTestMode *string  `json:"speed_test_mode,omitempty"` // ALL|CUSTOM
	WANList       []string `json:"wan_list,omitempty"`        // WAN[2-9]?
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src AutoSpeedtest) MarshalJSON() ([]byte, error) {
	type Alias AutoSpeedtest
	src.CronExpr = nonZero(src.CronExpr)
	src.Enabled = orZero(src.Enabled)
	src.SpeedTestMode = nonZero(src.SpeedTestMode)
	return json.Marshal((*Alias)(&src))
}

func (dst *AutoSpeedtest) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias AutoSpeedtest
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

// AutoSpeedtestPatch is a partial write of AutoSpeedtest: unset fields are not sent.
type AutoSpeedtestPatch struct {
	CronExpr      types.Opt[string]      `json:"cron_expr,omitzero"`
	Enabled       types.Opt[bool]        `json:"enabled,omitzero"`
	SpeedTestMode types.Opt[string]      `json:"speed_test_mode,omitzero"` // ALL|CUSTOM
	WANList       types.OptSlice[string] `json:"wan_list,omitzero"`        // WAN[2-9]?
}

// SettingKey implements Patch.
func (*AutoSpeedtestPatch) SettingKey() string { return "auto_speedtest" }
