// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type SuperSmtp struct {
	BaseSetting

	Enabled   *bool   `json:"enabled"`
	Host      *string `json:"host,omitempty"`
	Password  *string `json:"x_password,omitempty"`
	Port      *int64  `json:"port,omitempty"` // [1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5]|^$
	Sender    *string `json:"sender,omitempty"`
	UseAuth   *bool   `json:"use_auth"`
	UseSender *bool   `json:"use_sender"`
	UseSsl    *bool   `json:"use_ssl"`
	Username  *string `json:"username,omitempty"`
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src SuperSmtp) MarshalJSON() ([]byte, error) {
	type Alias SuperSmtp
	src.Enabled = orZero(src.Enabled)
	src.Host = nonZero(src.Host)
	src.Password = nonZero(src.Password)
	src.Sender = nonZero(src.Sender)
	src.UseAuth = orZero(src.UseAuth)
	src.UseSender = orZero(src.UseSender)
	src.UseSsl = orZero(src.UseSsl)
	src.Username = nonZero(src.Username)
	return json.Marshal((*Alias)(&src))
}

func (dst *SuperSmtp) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias SuperSmtp
	aux := &struct {
		Port *types.Number `json:"port"`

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
	if aux.Port != nil {
		if val, err := aux.Port.Int64(); err == nil {
			dst.Port = &val
		} else if string(*aux.Port) == "" {
			dst.Port = new(int64)
		}
	}

	return nil
}

// SuperSmtpPatch is a partial write of SuperSmtp: unset fields are not sent.
type SuperSmtpPatch struct {
	Enabled   types.Opt[bool]   `json:"enabled,omitzero"`
	Host      types.Opt[string] `json:"host,omitzero"`
	Password  types.Opt[string] `json:"x_password,omitzero"`
	Port      types.Opt[int64]  `json:"port,omitzero"` // [1-9][0-9]{0,3}|[1-5][0-9]{4}|[6][0-4][0-9]{3}|[6][5][0-4][0-9]{2}|[6][5][5][0-2][0-9]|[6][5][5][3][0-5]|^$
	Sender    types.Opt[string] `json:"sender,omitzero"`
	UseAuth   types.Opt[bool]   `json:"use_auth,omitzero"`
	UseSender types.Opt[bool]   `json:"use_sender,omitzero"`
	UseSsl    types.Opt[bool]   `json:"use_ssl,omitzero"`
	Username  types.Opt[string] `json:"username,omitzero"`
}

// SettingKey implements Patch.
func (*SuperSmtpPatch) SettingKey() string { return "super_smtp" }
