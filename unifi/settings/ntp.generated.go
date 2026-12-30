// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type Ntp struct {
	BaseSetting

	NtpServer1        *string `json:"ntp_server_1,omitempty"`
	NtpServer2        *string `json:"ntp_server_2,omitempty"`
	NtpServer3        *string `json:"ntp_server_3,omitempty"`
	NtpServer4        *string `json:"ntp_server_4,omitempty"`
	SettingPreference *string `json:"setting_preference,omitempty"` // auto|manual
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src Ntp) MarshalJSON() ([]byte, error) {
	type Alias Ntp
	src.NtpServer1 = nonZero(src.NtpServer1)
	src.NtpServer2 = nonZero(src.NtpServer2)
	src.NtpServer3 = nonZero(src.NtpServer3)
	src.NtpServer4 = nonZero(src.NtpServer4)
	src.SettingPreference = nonZero(src.SettingPreference)
	return json.Marshal((*Alias)(&src))
}

func (dst *Ntp) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias Ntp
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

// NtpPatch is a partial write of Ntp: unset fields are not sent.
type NtpPatch struct {
	NtpServer1        types.Opt[string] `json:"ntp_server_1,omitzero"`
	NtpServer2        types.Opt[string] `json:"ntp_server_2,omitzero"`
	NtpServer3        types.Opt[string] `json:"ntp_server_3,omitzero"`
	NtpServer4        types.Opt[string] `json:"ntp_server_4,omitzero"`
	SettingPreference types.Opt[string] `json:"setting_preference,omitzero"` // auto|manual
}

// SettingKey implements Patch.
func (*NtpPatch) SettingKey() string { return "ntp" }
