// Code generated from the controller schema in the capture lock
// DO NOT EDIT.

package settings

import (
	"encoding/json"
	"errors"
	"fmt"

	"oddparts.dev/go-unifi/unifi/types"
)

type Doh struct {
	BaseSetting

	CustomServers []SettingDohCustomServers `json:"custom_servers,omitempty"`
	ServerNames   []string                  `json:"server_names,omitempty"`
	State         *string                   `json:"state,omitempty"` // off|auto|manual|custom
}

// MarshalJSON sends an unset field and its zero alike, as whichever of the two
// this section has always sent. A patch tells them apart.
func (src Doh) MarshalJSON() ([]byte, error) {
	type Alias Doh
	src.State = nonZero(src.State)
	return json.Marshal((*Alias)(&src))
}

func (dst *Doh) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil // the client refuses a null section before it decodes one
	}
	type Alias Doh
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

type SettingDohCustomServers struct {
	Enabled    *bool   `json:"enabled"`
	SdnsStamp  *string `json:"sdns_stamp,omitempty"`
	ServerName *string `json:"server_name,omitempty"`
}

// MarshalJSON fixes up the write shape of this type.
//
// An unset field and its zero go out alike, as whichever of the two this
// type has always sent. A patch tells them apart.
func (src SettingDohCustomServers) MarshalJSON() ([]byte, error) {
	type Alias SettingDohCustomServers
	src.Enabled = orZero(src.Enabled)
	src.SdnsStamp = nonZero(src.SdnsStamp)
	src.ServerName = nonZero(src.ServerName)
	return json.Marshal((*Alias)(&src))
}

func (dst *SettingDohCustomServers) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return errors.New("null in place of a SettingDohCustomServers")
	}
	type Alias SettingDohCustomServers
	aux := &struct {
		*Alias
	}{
		Alias: (*Alias)(dst),
	}

	err := json.Unmarshal(b, &aux)
	if err != nil {
		return fmt.Errorf("unable to unmarshal alias: %w", err)
	}

	return nil
}

// DohPatch is a partial write of Doh: unset fields are not sent.
type DohPatch struct {
	CustomServers types.OptSlice[SettingDohCustomServers] `json:"custom_servers,omitzero"`
	ServerNames   types.OptSlice[string]                  `json:"server_names,omitzero"`
	State         types.Opt[string]                       `json:"state,omitzero"` // off|auto|manual|custom
}

// SettingKey implements Patch.
func (*DohPatch) SettingKey() string { return "doh" }
