// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type Radius struct {
	BaseSetting

	AccountingEnabled     *bool   `json:"accounting_enabled"`
	AcctPort              *int64  `json:"acct_port,omitempty"` // [1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5]
	AuthPort              *int64  `json:"auth_port,omitempty"` // [1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5]
	ConfigureWholeNetwork *bool   `json:"configure_whole_network"`
	Enabled               *bool   `json:"enabled"`
	InterimUpdateInterval *int64  `json:"interim_update_interval,omitempty"` // ^([6-9][0-9]|[1-9][0-9]{2,3}|[1-7][0-9]{4}|8[0-5][0-9]{3}|86[0-3][0-9][0-9]|86400)$
	Secret                *string `json:"x_secret,omitempty"`                // ^[^\\"' ]{1,48}$
	TunneledReply         *bool   `json:"tunneled_reply"`
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src Radius) MarshalJSON() ([]byte, error) {
	type Alias Radius
	src.AccountingEnabled = orZero(src.AccountingEnabled)
	src.ConfigureWholeNetwork = orZero(src.ConfigureWholeNetwork)
	src.Enabled = orZero(src.Enabled)
	src.Secret = nonZero(src.Secret)
	src.TunneledReply = orZero(src.TunneledReply)
	return json.Marshal((*Alias)(&src))
}

func (dst *Radius) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias Radius
	aux := &struct {
		AcctPort              *types.Number `json:"acct_port"`
		AuthPort              *types.Number `json:"auth_port"`
		InterimUpdateInterval *types.Number `json:"interim_update_interval"`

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
	if aux.AcctPort != nil {
		if val, err := aux.AcctPort.Int64(); err == nil {
			dst.AcctPort = &val
		} else if string(*aux.AcctPort) == "" {
			dst.AcctPort = new(int64)
		}
	}
	if aux.AuthPort != nil {
		if val, err := aux.AuthPort.Int64(); err == nil {
			dst.AuthPort = &val
		} else if string(*aux.AuthPort) == "" {
			dst.AuthPort = new(int64)
		}
	}
	if aux.InterimUpdateInterval != nil {
		if val, err := aux.InterimUpdateInterval.Int64(); err == nil {
			dst.InterimUpdateInterval = &val
		} else if string(*aux.InterimUpdateInterval) == "" {
			dst.InterimUpdateInterval = new(int64)
		}
	}

	return nil
}

// RadiusPatch is a partial write of Radius: unset fields are not sent.
type RadiusPatch struct {
	AccountingEnabled     types.Opt[bool]   `json:"accounting_enabled,omitzero"`
	AcctPort              types.Opt[int64]  `json:"acct_port,omitzero"` // [1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5]
	AuthPort              types.Opt[int64]  `json:"auth_port,omitzero"` // [1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5]
	ConfigureWholeNetwork types.Opt[bool]   `json:"configure_whole_network,omitzero"`
	Enabled               types.Opt[bool]   `json:"enabled,omitzero"`
	InterimUpdateInterval types.Opt[int64]  `json:"interim_update_interval,omitzero"` // ^([6-9][0-9]|[1-9][0-9]{2,3}|[1-7][0-9]{4}|8[0-5][0-9]{3}|86[0-3][0-9][0-9]|86400)$
	Secret                types.Opt[string] `json:"x_secret,omitzero"`                // ^[^\\"' ]{1,48}$
	TunneledReply         types.Opt[bool]   `json:"tunneled_reply,omitzero"`
}

// SettingKey implements Patch.
func (*RadiusPatch) SettingKey() string { return "radius" }
